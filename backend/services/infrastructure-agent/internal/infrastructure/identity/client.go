package identity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/domain"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string) (*Client, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, errors.New("identity service URL is required")
	}
	return &Client{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 4 * time.Second},
	}, nil
}

func (c *Client) Resolve(ctx context.Context, accessToken string) (domain.UserIdentity, error) {
	if strings.TrimSpace(accessToken) == "" {
		return domain.UserIdentity{}, domain.ErrInvalidUserIdentity
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/v1/identity/me/organizations", nil)
	if err != nil {
		return domain.UserIdentity{}, fmt.Errorf("create identity request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+accessToken)

	response, err := c.httpClient.Do(request)
	if err != nil {
		return domain.UserIdentity{}, fmt.Errorf("request identity service: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden {
		return domain.UserIdentity{}, domain.ErrInvalidUserIdentity
	}
	if response.StatusCode != http.StatusOK {
		return domain.UserIdentity{}, fmt.Errorf("identity service returned status %d", response.StatusCode)
	}

	var result struct {
		Success bool `json:"success"`
		Data    struct {
			UserID          string   `json:"user_id"`
			OrganizationIDs []string `json:"organization_ids"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&result); err != nil {
		return domain.UserIdentity{}, fmt.Errorf("decode identity response: %w", err)
	}
	if !result.Success || result.Data.UserID == "" {
		return domain.UserIdentity{}, domain.ErrInvalidUserIdentity
	}
	if result.Data.OrganizationIDs == nil {
		result.Data.OrganizationIDs = []string{}
	}
	return domain.UserIdentity{
		UserID:          result.Data.UserID,
		OrganizationIDs: result.Data.OrganizationIDs,
	}, nil
}
