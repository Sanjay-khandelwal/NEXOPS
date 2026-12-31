package registration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/domain"
)

const (
	enrollmentPath = "/api/v1/agents/enroll"
	heartbeatPath  = "/api/v1/agents/heartbeat"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

type Credentials struct {
	AgentID    string `json:"agent_id"`
	Credential string `json:"credential"`
}

func NewClient(baseURL string) (*Client, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("AGENT_MANAGER_URL must be an absolute HTTP or HTTPS URL")
	}
	return &Client{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}, nil
}

func (c *Client) Enroll(ctx context.Context, token, version string) (Credentials, error) {
	requestBody := struct {
		Token   string `json:"token"`
		Runtime string `json:"runtime"`
		Version string `json:"version"`
	}{
		Token:   token,
		Runtime: "docker",
		Version: version,
	}
	var response struct {
		Agent struct {
			ID string `json:"id"`
		} `json:"agent"`
		Credential string `json:"credential"`
	}
	if err := c.doJSON(ctx, http.MethodPost, enrollmentPath, requestBody, http.StatusCreated, &response); err != nil {
		return Credentials{}, fmt.Errorf("enroll with agent connector: %w", err)
	}
	if response.Agent.ID == "" || response.Credential == "" {
		return Credentials{}, fmt.Errorf("agent connector returned incomplete enrollment credentials")
	}
	return Credentials{AgentID: response.Agent.ID, Credential: response.Credential}, nil
}

func (c *Client) Heartbeat(
	ctx context.Context,
	credentials Credentials,
	version, runtimeStatus string,
	containers *[]domain.Container,
	event *domain.ContainerEvent,
) error {
	var body io.Reader
	if containers != nil || event != nil {
		payload := struct {
			Containers []domain.Container     `json:"containers"`
			Event      *domain.ContainerEvent `json:"event,omitempty"`
		}{Event: event}
		if containers != nil {
			payload.Containers = *containers
		}
		encoded, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("encode agent container inventory: %w", err)
		}
		body = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+heartbeatPath, body)
	if err != nil {
		return fmt.Errorf("create agent heartbeat request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+credentials.Credential)
	request.Header.Set("X-Agent-Version", version)
	request.Header.Set("X-Agent-Runtime-Status", runtimeStatus)
	if containers != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("send agent heartbeat: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		return fmt.Errorf("agent connector heartbeat returned status %d", response.StatusCode)
	}
	return nil
}

func (c *Client) doJSON(
	ctx context.Context,
	method, path string,
	requestBody any,
	wantStatus int,
	responseBody any,
) error {
	encoded, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("encode request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bytes.NewReader(encoded))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("request agent connector: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != wantStatus {
		return fmt.Errorf("agent connector returned status %d", response.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(responseBody); err != nil {
		return fmt.Errorf("decode agent connector response: %w", err)
	}
	return nil
}
