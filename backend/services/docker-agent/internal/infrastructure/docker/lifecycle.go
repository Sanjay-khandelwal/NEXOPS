package docker

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/client"
)

const (
	maxContainerLogOutputBytes = 64 * 1024
	maxContainerLogStreamBytes = 1 << 20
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

func (c *Client) ContainerLogs(ctx context.Context, containerID string, tail int) (string, error) {
	if tail < 1 || tail > 100 {
		tail = 100
	}
	inspect, err := c.cli.ContainerInspect(ctx, containerID, client.ContainerInspectOptions{})
	if err != nil {
		return "", fmt.Errorf("inspect container %q for logs: %w", containerID, err)
	}
	tty := inspect.Container.Config != nil && inspect.Container.Config.Tty
	logs, err := c.cli.ContainerLogs(ctx, containerID, client.ContainerLogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Timestamps: true,
		Tail:       strconv.Itoa(tail),
	})
	if err != nil {
		return "", fmt.Errorf("read logs for container %q: %w", containerID, err)
	}
	defer logs.Close()

	limitedLogs := &io.LimitedReader{R: logs, N: maxContainerLogStreamBytes}
	streamLimit := maxContainerLogOutputBytes/2 - 64
	stdout := &boundedLogBuffer{limit: streamLimit}
	stderr := &boundedLogBuffer{limit: streamLimit}
	if tty {
		if _, err := io.Copy(stdout, limitedLogs); err != nil {
			return "", fmt.Errorf("read TTY logs for container %q: %w", containerID, err)
		}
	} else if _, err := stdcopy.StdCopy(stdout, stderr, limitedLogs); err != nil && limitedLogs.N > 0 {
		return "", fmt.Errorf("decode logs for container %q: %w", containerID, err)
	}

	var output strings.Builder
	if stdout.Len() > 0 {
		output.WriteString("[stdout]\n")
		output.Write(stdout.Bytes())
	}
	if stderr.Len() > 0 {
		if output.Len() > 0 {
			output.WriteByte('\n')
		}
		output.WriteString("[stderr]\n")
		output.Write(stderr.Bytes())
	}
	if limitedLogs.N == 0 || stdout.truncated || stderr.truncated {
		output.WriteString("\n[log output truncated]")
	}
	return output.String(), nil
}

type boundedLogBuffer struct {
	bytes.Buffer
	limit     int
	truncated bool
}

func (b *boundedLogBuffer) Write(value []byte) (int, error) {
	remaining := b.limit - b.Len()
	if remaining > 0 {
		count := min(remaining, len(value))
		_, _ = b.Buffer.Write(value[:count])
	}
	if len(value) > remaining {
		b.truncated = true
	}
	return len(value), nil
}
