package docker

import (
	"context"
	"errors"

	"github.com/moby/moby/api/types/events"
	"github.com/moby/moby/client"
)

func (c *Client) WatchEvents(ctx context.Context, handle func(action, id, name string)) error {
	filters := make(client.Filters).
		Add("type", string(events.ContainerEventType)).
		Add("event", "create", "start", "stop", "die", "destroy", "rename", "restart", "pause", "unpause")

	res := c.cli.Events(ctx, client.EventsListOptions{Filters: filters})

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg, ok := <-res.Messages:
			if !ok {
				return errors.New("Docker event stream closed")
			}
			handle(string(msg.Action), msg.Actor.ID, msg.Actor.Attributes["name"])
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
