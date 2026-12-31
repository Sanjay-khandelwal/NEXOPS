package docker

import (
	"context"
	"fmt"

	"github.com/moby/moby/client"
)

func (c *Client) ExecuteContainerAction(ctx context.Context, containerID, action string) error {
	switch action {
	case "start":
		_, err := c.cli.ContainerStart(ctx, containerID, client.ContainerStartOptions{})
		if err != nil {
			return fmt.Errorf("start container %q: %w", containerID, err)
		}
	case "stop":
		_, err := c.cli.ContainerStop(ctx, containerID, client.ContainerStopOptions{})
		if err != nil {
			return fmt.Errorf("stop container %q: %w", containerID, err)
		}
	case "restart":
		_, err := c.cli.ContainerRestart(ctx, containerID, client.ContainerRestartOptions{})
		if err != nil {
			return fmt.Errorf("restart container %q: %w", containerID, err)
		}
	case "pause":
		_, err := c.cli.ContainerPause(ctx, containerID, client.ContainerPauseOptions{})
		if err != nil {
			return fmt.Errorf("pause container %q: %w", containerID, err)
		}
	case "unpause":
		_, err := c.cli.ContainerUnpause(ctx, containerID, client.ContainerUnpauseOptions{})
		if err != nil {
			return fmt.Errorf("resume container %q: %w", containerID, err)
		}
	case "kill":
		_, err := c.cli.ContainerKill(ctx, containerID, client.ContainerKillOptions{Signal: "SIGKILL"})
		if err != nil {
			return fmt.Errorf("kill container %q: %w", containerID, err)
		}
	case "remove":
		_, err := c.cli.ContainerRemove(ctx, containerID, client.ContainerRemoveOptions{})
		if err != nil {
			return fmt.Errorf("remove container %q: %w", containerID, err)
		}
	default:
		return fmt.Errorf("unsupported container action %q", action)
	}
	return nil
}
