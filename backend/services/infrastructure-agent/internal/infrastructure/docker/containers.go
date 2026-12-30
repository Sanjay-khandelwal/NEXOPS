package docker

import (
	"context"
	"fmt"
	"strings"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/domain"
	"github.com/moby/moby/client"
)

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
		containers = append(containers, domain.Container{
			ID:     item.ID,
			Name:   name,
			Image:  item.Image,
			State:  string(item.State),
			Status: item.Status,
		})
	}
	return containers, nil
}
