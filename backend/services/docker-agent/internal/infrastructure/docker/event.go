package docker

import (
	"context"
	"errors"
	"time"

	"github.com/moby/moby/api/types/events"
	"github.com/moby/moby/client"
)

type ContainerEvent struct {
	Action        string
	ContainerID   string
	ContainerName string
	OccurredAt    time.Time
}

func (c *Client) WatchEvents(ctx context.Context, handle func(ContainerEvent)) error {
	filters := make(client.Filters).
		Add("type", string(events.ContainerEventType)).
		Add(
			"event",
			"create", "start", "stop", "die", "destroy", "rename", "restart",
			"pause", "unpause", "update", "kill", "oom",
			"health_status: healthy", "health_status: unhealthy",
		)

	res := c.cli.Events(ctx, client.EventsListOptions{Filters: filters})

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg, ok := <-res.Messages:
			if !ok {
				return errors.New("Docker event stream closed")
			}
			occurredAt := time.Unix(0, msg.TimeNano).UTC()
			if msg.TimeNano == 0 {
				occurredAt = time.Unix(msg.Time, 0).UTC()
			}
			handle(ContainerEvent{
				Action:        string(msg.Action),
				ContainerID:   msg.Actor.ID,
				ContainerName: msg.Actor.Attributes["name"],
				OccurredAt:    occurredAt,
			})
		case err, ok := <-res.Err:
			if !ok || err == nil {
				return errors.New("Docker event stream ended")
			}
			return err
		}
	}
}

func (c *Client) Close() error {
	return c.cli.Close()
}
