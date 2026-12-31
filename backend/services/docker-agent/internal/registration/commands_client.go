package registration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/domain"
)

const commandsPath = "/api/v1/agents/commands"

func (c *Client) PollContainerCommand(
	ctx context.Context,
	credentials Credentials,
) (*domain.ContainerCommand, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+commandsPath, nil)
	if err != nil {
		return nil, fmt.Errorf("create container command poll: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+credentials.Credential)
	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("poll container commands: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNoContent {
		return nil, nil
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("agent connector command poll returned status %d", response.StatusCode)
	}
	var command domain.ContainerCommand
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&command); err != nil {
		return nil, fmt.Errorf("decode container command: %w", err)
	}
	if command.ID == "" || command.ContainerID == "" || command.Action == "" {
		return nil, fmt.Errorf("agent connector returned an incomplete container command")
	}
	return &command, nil
}

func (c *Client) CompleteContainerCommand(
	ctx context.Context,
	credentials Credentials,
	commandID string,
	result domain.ContainerCommandResult,
) error {
	encoded, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("encode container command result: %w", err)
	}
	path := commandsPath + "/" + url.PathEscape(commandID) + "/result"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(encoded))
	if err != nil {
		return fmt.Errorf("create container command result request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+credentials.Credential)
	request.Header.Set("Content-Type", "application/json")
	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("report container command result: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		return fmt.Errorf("agent connector command result returned status %d", response.StatusCode)
	}
	return nil
}
