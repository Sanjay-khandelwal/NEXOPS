package docker

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/domain"
	cerrdefs "github.com/containerd/errdefs"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

type Client struct {
	cli *client.Client
}

type ContainerDetails struct {
	ID           string             `json:"id"`
	Name         string             `json:"name"`
	Image        string             `json:"image"`
	State        string             `json:"state"`
	RestartCount int                `json:"restart_count"`
	StartedAt    string             `json:"started_at"`
	HealthStatus string             `json:"health_status,omitempty"`
	CPU          *domain.CPUMetrics `json:"cpu,omitempty"`
}

func NewClient() (*Client, error) {
	cli, err := client.New(client.FromEnv)
	if err != nil {
		return nil, err
	}
	return &Client{
		cli: cli,
	}, nil
}

func (c *Client) Ping(ctx context.Context) error {
	_, err := c.cli.Ping(ctx, client.PingOptions{})
	if err != nil {
		return fmt.Errorf("ping Docker daemon: %w", err)
	}
	return nil
}

func (c *Client) InspectContainer(ctx context.Context, id string) (ContainerDetails, error) {
	result, err := c.cli.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
	if err != nil {
		if cerrdefs.IsNotFound(err) {
			return ContainerDetails{}, fmt.Errorf("container %q not found", id)
		}
		return ContainerDetails{}, fmt.Errorf("inspect container %q: %w", id, err)
	}

	container := result.Container
	image := container.Image
	if container.Config != nil && container.Config.Image != "" {
		image = container.Config.Image
	}

	details := ContainerDetails{
		ID:           container.ID,
		Name:         strings.TrimPrefix(container.Name, "/"),
		Image:        image,
		RestartCount: container.RestartCount,
	}
	if container.HostConfig != nil {
		limit, err := configuredCPULimit(container.HostConfig)
		if err != nil {
			return ContainerDetails{}, fmt.Errorf("read CPU limits for container %q: %w", id, err)
		}
		details.CPU = &domain.CPUMetrics{
			LimitAvailable: true,
			LimitCores:     limit,
		}
	}
	if container.State != nil {
		details.State = string(container.State.Status)
		details.StartedAt = container.State.StartedAt
		if container.State.Health != nil {
			details.HealthStatus = string(container.State.Health.Status)
		}
	}

	return details, nil
}

func configuredCPULimit(hostConfig *container.HostConfig) (*float64, error) {
	resources := hostConfig.Resources
	limits := make([]float64, 0, 3)
	if resources.NanoCPUs > 0 {
		limits = append(limits, float64(resources.NanoCPUs)/1e9)
	}
	if resources.CPUQuota > 0 {
		if resources.CPUPeriod <= 0 {
			return nil, fmt.Errorf("CPU quota and period must both be positive")
		}
		limits = append(limits, float64(resources.CPUQuota)/float64(resources.CPUPeriod))
	}
	if strings.TrimSpace(resources.CpusetCpus) != "" {
		count, err := countCPUsInSet(resources.CpusetCpus)
		if err != nil {
			return nil, err
		}
		limits = append(limits, float64(count))
	}
	if len(limits) == 0 {
		return nil, nil
	}
	cores := limits[0]
	for _, limit := range limits[1:] {
		cores = math.Min(cores, limit)
	}
	return &cores, nil
}

func countCPUsInSet(value string) (int, error) {
	total := 0
	for _, entry := range strings.Split(value, ",") {
		parts := strings.Split(strings.TrimSpace(entry), "-")
		if len(parts) == 1 {
			cpu, err := strconv.Atoi(parts[0])
			if err != nil || cpu < 0 {
				return 0, fmt.Errorf("invalid CPU set %q", value)
			}
			total++
			continue
		}
		if len(parts) != 2 {
			return 0, fmt.Errorf("invalid CPU set %q", value)
		}
		first, firstErr := strconv.Atoi(parts[0])
		last, lastErr := strconv.Atoi(parts[1])
		if firstErr != nil || lastErr != nil || first < 0 || last < first {
			return 0, fmt.Errorf("invalid CPU set %q", value)
		}
		total += last - first + 1
	}
	if total == 0 {
		return 0, fmt.Errorf("CPU set %q contains no CPUs", value)
	}
	return total, nil
}
