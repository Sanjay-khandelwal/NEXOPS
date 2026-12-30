package docker

import (
	"context"

	"github.com/moby/moby/api/types/events"
	"github.com/moby/moby/client"
)

func (c *Client) WatchEvents(ctx context.Context, handle func(action, id, name string)) error {
	filters := make(client.Filters).
		Add("type", string(events.ContainerEventType)).
		Add("event", "start", "stop", "die", "destroy", "rename")

	res := c.cli.Events(ctx, client.EventsListOptions{Filters: filters})

	for {
		select {
		case msg := <-res.Messages:
			handle(string(msg.Action), msg.Actor.ID, msg.Actor.Attributes["name"])
		case err := <-res.Err:
			return err
		}
	}
}

func (c *Client) Close() error {
	return c.cli.Close()
}
