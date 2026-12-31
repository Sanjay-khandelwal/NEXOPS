package docker

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/domain"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

const maxConcurrentContainerEnrichment = 8

func (c *Client) DiscoverContainers(ctx context.Context, all bool) ([]domain.Container, error) {
	result, err := c.cli.ContainerList(ctx, client.ContainerListOptions{All: all})
	if err != nil {
		return nil, fmt.Errorf("discover containers: %w", err)
	}

	containers := make([]domain.Container, 0, len(result.Items))
	for _, item := range result.Items {
		name := ""
		if len(item.Names) > 0 {
			name = strings.TrimPrefix(item.Names[0], "/")
		}
		ports := make([]domain.ContainerPort, 0, len(item.Ports))
		for _, port := range item.Ports {
			mappedPort := domain.ContainerPort{
				PrivatePort: port.PrivatePort,
				PublicPort:  port.PublicPort,
				Protocol:    port.Type,
			}
			if port.IP.IsValid() {
				mappedPort.IP = port.IP.String()
			}
			ports = append(ports, mappedPort)
		}
		entry := domain.Container{
			ID:     item.ID,
			Name:   name,
			Image:  item.Image,
			State:  string(item.State),
			Status: item.Status,
			Ports:  ports,
		}
		containers = append(containers, entry)
	}

	if len(containers) == 0 {
		return containers, nil
	}

	workerCount := min(maxConcurrentContainerEnrichment, len(containers))
	jobs := make(chan int, len(containers))
	for index := range containers {
		jobs <- index
	}
	close(jobs)

	var workers sync.WaitGroup
	workers.Add(workerCount)
	for range workerCount {
		go func() {
			defer workers.Done()
			for index := range jobs {
				c.enrichContainer(ctx, result.Items[index], &containers[index])
			}
		}()
	}
	workers.Wait()
	return containers, nil
}

func (c *Client) enrichContainer(ctx context.Context, item container.Summary, entry *domain.Container) {
	details, err := c.InspectContainer(ctx, item.ID)
	if err != nil {
		slog.Warn("inspect Docker container for monitoring metadata", "container_id", item.ID, "error", err)
	} else {
		entry.StartedAt = details.StartedAt
		entry.HealthStatus = details.HealthStatus
		restartCount := details.RestartCount
		entry.RestartCount = &restartCount
		entry.Metrics = &domain.ContainerMetrics{CPU: details.CPU}
	}

	if entry.State == "running" {
		stats, err := c.ContainerStats(ctx, item.ID)
		if err != nil {
			slog.Warn("collect Docker container resource metrics", "container_id", item.ID, "error", err)
		} else {
			if stats.CPU != nil && entry.Metrics != nil && entry.Metrics.CPU != nil {
				stats.CPU.LimitAvailable = entry.Metrics.CPU.LimitAvailable
				stats.CPU.LimitCores = entry.Metrics.CPU.LimitCores
			}
			entry.Metrics = &stats
		}
	}
}
