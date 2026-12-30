package docker

import (
	"context"
	"fmt"
	"strings"

	cerrdefs "github.com/containerd/errdefs"
	"github.com/moby/moby/client"
)

type Client struct {
	cli *client.Client
}

type ContainerDetails struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Image        string `json:"image"`
	State        string `json:"state"`
	RestartCount int    `json:"restart_count"`
	StartedAt    string `json:"started_at"`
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
	if container.State != nil {
		details.State = string(container.State.Status)
		details.StartedAt = container.State.StartedAt
	}

	return details, nil
}
