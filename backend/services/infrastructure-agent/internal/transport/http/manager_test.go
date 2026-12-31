package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/domain"
	"github.com/gin-gonic/gin"
)

type identityResolverStub struct {
	identity domain.UserIdentity
	err      error
}

func (s identityResolverStub) Resolve(_ context.Context, token string) (domain.UserIdentity, error) {
	if token != "access-token" {
		return domain.UserIdentity{}, domain.ErrInvalidUserIdentity
	}
	return s.identity, s.err
}

type agentServiceStub struct {
	createCalled        bool
	resetCalled         bool
	resetOwnerID        string
	resetOrgID          string
	resetName           string
	resetOldToken       string
	listOrgID           string
	heartbeatSeen       bool
	heartbeatContainers *[]domain.Container
	heartbeatEvent      *domain.ContainerEvent
	subscribedOrgID     string
	createControl       bool
	resetControl        bool
	containerControl    bool
	actionAgentID       string
	actionContainerID   string
	actionName          string
	containerLogs       string
}

func (*agentServiceStub) Ping(context.Context) error {
	return nil
}

func (s *agentServiceStub) CreateEnrollment(
	_ context.Context,
	_, _, _ string,
	containerControlEnabled bool,
) (string, time.Time, error) {
	s.createCalled = true
	s.createControl = containerControlEnabled
	return "enrollment-token", time.Now().Add(time.Minute), nil
}

func (s *agentServiceStub) ReplaceEnrollment(
	_ context.Context,
	ownerUserID, organizationID, name, previousToken string,
	containerControlEnabled bool,
) (string, time.Time, error) {
	s.resetCalled = true
	s.resetOwnerID = ownerUserID
	s.resetOrgID = organizationID
	s.resetName = name
	s.resetOldToken = previousToken
	s.resetControl = containerControlEnabled
	return "replacement-token", time.Now().Add(time.Minute), nil
}

func (*agentServiceStub) Enroll(context.Context, string, string, string) (domain.Agent, string, error) {
	return domain.Agent{}, "", nil
}

func (s *agentServiceStub) Heartbeat(
	_ context.Context,
	_, _, _ string,
	containers *[]domain.Container,
	event *domain.ContainerEvent,
) error {
	s.heartbeatSeen = true
	s.heartbeatContainers = containers
	s.heartbeatEvent = event
	return nil
}

func (s *agentServiceStub) SubscribeInventory(organizationID string) (<-chan struct{}, func()) {
	s.subscribedOrgID = organizationID
	return make(chan struct{}), func() {}
}

func (s *agentServiceStub) SubscribeContainerEvents(string) (<-chan domain.ContainerEvent, func()) {
	return make(chan domain.ContainerEvent), func() {}
}

func (s *agentServiceStub) List(_ context.Context, organizationID string) ([]domain.Agent, error) {
	s.listOrgID = organizationID
	return []domain.Agent{}, nil
}

func (s *agentServiceStub) SetContainerControlEnabled(
	_ context.Context,
	_, _ string,
	enabled bool,
) (bool, error) {
	s.containerControl = enabled
	return true, nil
}

func (s *agentServiceStub) ExecuteContainerAction(
	_ context.Context,
	_, agentID, containerID, action string,
) error {
	s.actionAgentID = agentID
	s.actionContainerID = containerID
	s.actionName = action
	return nil
}

func (s *agentServiceStub) FetchContainerLogs(
	_ context.Context,
	_, _, _ string,
) (string, error) {
	return s.containerLogs, nil
}

func (*agentServiceStub) NextContainerCommand(context.Context, string) (*domain.ContainerCommand, error) {
	return nil, nil
}

func (*agentServiceStub) CompleteContainerCommand(
	context.Context,
	string,
	string,
	domain.ContainerCommandResult,
) error {
	return nil
}

func (*agentServiceStub) Revoke(context.Context, string, string) (bool, error) {
	return true, nil
}

func TestManagerRequiresOrganizationMembership(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &agentServiceStub{}
	router := NewManagerRouter(service, identityResolverStub{
		identity: domain.UserIdentity{UserID: "user-1", OrganizationIDs: []string{"org-1"}},
	})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/agents/enrollment-tokens", strings.NewReader(
		`{"organization_id":"org-2","name":"host-2"}`,
	))
	request.Header.Set("Authorization", "Bearer access-token")
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
	if service.createCalled {
		t.Fatal("created an enrollment for an organization the user does not belong to")
	}
}

func TestManagerResetsEnrollmentForAuthorizedOrganization(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &agentServiceStub{}
	router := NewManagerRouter(service, identityResolverStub{
		identity: domain.UserIdentity{UserID: "user-1", OrganizationIDs: []string{"org-1"}},
	})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/agents/enrollment-tokens/reset", strings.NewReader(
		`{"organization_id":"org-1","name":"docker-host","token":"old-token"}`,
	))
	request.Header.Set("Authorization", "Bearer access-token")
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusCreated, recorder.Body.String())
	}
	if !service.resetCalled ||
		service.resetOwnerID != "user-1" ||
		service.resetOrgID != "org-1" ||
		service.resetName != "docker-host" ||
		service.resetOldToken != "old-token" {
		t.Fatalf("reset arguments = %+v", service)
	}
	if !strings.Contains(recorder.Body.String(), `"enrollment_token":"replacement-token"`) {
		t.Fatalf("response does not contain replacement token: %s", recorder.Body.String())
	}
}

func TestManagerAcceptsHeartbeatContainerInventory(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &agentServiceStub{}
	router := NewManagerRouter(service, identityResolverStub{})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/agents/heartbeat", strings.NewReader(
		`{"containers":[{"id":"container-1","name":"web","image":"nginx:latest","state":"running","status":"Up 3 minutes"}]}`,
	))
	request.Header.Set("Authorization", "Bearer agent-credential")
	request.Header.Set("X-Agent-Version", "v1")
	request.Header.Set("X-Agent-Runtime-Status", "connected")
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusNoContent, recorder.Body.String())
	}
	if !service.heartbeatSeen ||
		service.heartbeatContainers == nil ||
		len(*service.heartbeatContainers) != 1 ||
		(*service.heartbeatContainers)[0].Name != "web" {
		t.Fatalf("heartbeat containers = %+v", service.heartbeatContainers)
	}
}

func TestManagerAcceptsContainerControlActionForOrganizationMember(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &agentServiceStub{}
	router := NewManagerRouter(service, identityResolverStub{
		identity: domain.UserIdentity{UserID: "user-1", OrganizationIDs: []string{"org-1"}},
	})
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/agents/agent-1/containers/container-1/actions?organization_id=org-1",
		strings.NewReader(`{"action":"restart"}`),
	)
	request.Header.Set("Authorization", "Bearer access-token")
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK ||
		service.actionAgentID != "agent-1" ||
		service.actionContainerID != "container-1" ||
		service.actionName != "restart" {
		t.Fatalf("status=%d action=%+v body=%s", recorder.Code, service, recorder.Body.String())
	}
}

func TestManagerRejectsContainerControlOutsideOrganization(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &agentServiceStub{}
	router := NewManagerRouter(service, identityResolverStub{
		identity: domain.UserIdentity{UserID: "user-1", OrganizationIDs: []string{"org-1"}},
	})
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/agents/agent-1/containers/container-1/actions?organization_id=org-2",
		strings.NewReader(`{"action":"remove"}`),
	)
	request.Header.Set("Authorization", "Bearer access-token")
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden || service.actionName != "" {
		t.Fatalf("status=%d action=%+v body=%s", recorder.Code, service, recorder.Body.String())
	}
}

func TestManagerReturnsContainerLogsForOrganizationMember(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &agentServiceStub{containerLogs: "[stdout]\nserver started"}
	router := NewManagerRouter(service, identityResolverStub{
		identity: domain.UserIdentity{UserID: "user-1", OrganizationIDs: []string{"org-1"}},
	})
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/agents/agent-1/containers/container-1/logs?organization_id=org-1",
		nil,
	)
	request.Header.Set("Authorization", "Bearer access-token")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK ||
		!strings.Contains(recorder.Body.String(), `"logs":"[stdout]\nserver started"`) ||
		!strings.Contains(recorder.Body.String(), `"tail":100`) {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestManagerRejectsContainerLogsOutsideOrganization(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &agentServiceStub{}
	router := NewManagerRouter(service, identityResolverStub{
		identity: domain.UserIdentity{UserID: "user-1", OrganizationIDs: []string{"org-1"}},
	})
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/agents/agent-1/containers/container-1/logs?organization_id=org-2",
		nil,
	)
	request.Header.Set("Authorization", "Bearer access-token")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestManagerUpdatesContainerControlPermission(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &agentServiceStub{}
	router := NewManagerRouter(service, identityResolverStub{
		identity: domain.UserIdentity{UserID: "user-1", OrganizationIDs: []string{"org-1"}},
	})
	request := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/agents/agent-1/container-control?organization_id=org-1",
		strings.NewReader(`{"enabled":false}`),
	)
	request.Header.Set("Authorization", "Bearer access-token")
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK || service.containerControl {
		t.Fatalf("status=%d permission=%t body=%s", recorder.Code, service.containerControl, recorder.Body.String())
	}
}

func TestManagerAcceptsDockerContainerEvent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &agentServiceStub{}
	router := NewManagerRouter(service, identityResolverStub{})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/agents/heartbeat", strings.NewReader(
		`{"event":{"action":"stop","container_id":"container-1","container_name":"web","occurred_at":"2026-12-31T06:00:00Z"}}`,
	))
	request.Header.Set("Authorization", "Bearer agent-credential")
	request.Header.Set("X-Agent-Version", "v1")
	request.Header.Set("X-Agent-Runtime-Status", "connected")
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusNoContent, recorder.Body.String())
	}
	if service.heartbeatEvent == nil ||
		service.heartbeatEvent.Action != "stop" ||
		service.heartbeatEvent.ContainerID != "container-1" {
		t.Fatalf("heartbeat event = %+v", service.heartbeatEvent)
	}
}

func TestManagerStreamsInventoryForAuthorizedOrganization(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &agentServiceStub{}
	router := NewManagerRouter(service, identityResolverStub{
		identity: domain.UserIdentity{UserID: "user-1", OrganizationIDs: []string{"org-1"}},
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/agents/events?organization_id=org-1",
		nil,
	).WithContext(ctx)
	request.Header.Set("Authorization", "Bearer access-token")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if !strings.HasPrefix(recorder.Header().Get("Content-Type"), "text/event-stream") {
		t.Fatalf("content type = %q, want text/event-stream", recorder.Header().Get("Content-Type"))
	}
	if service.subscribedOrgID != "org-1" || !strings.Contains(recorder.Body.String(), "event:container-inventory") {
		t.Fatalf("stream subscription/event = %q, %q", service.subscribedOrgID, recorder.Body.String())
	}
}

func TestManagerListsAgentsForAuthorizedOrganization(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &agentServiceStub{}
	router := NewManagerRouter(service, identityResolverStub{
		identity: domain.UserIdentity{UserID: "user-1", OrganizationIDs: []string{"org-1"}},
	})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/agents?organization_id=org-1", nil)
	request.Header.Set("Authorization", "Bearer access-token")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if recorder.Body.String() != "[]" {
		t.Fatalf("body = %q, want empty JSON array", recorder.Body.String())
	}
	if service.listOrgID != "org-1" {
		t.Fatalf("listed organization = %q, want org-1", service.listOrgID)
	}
}

func TestManagerRejectsInvalidUserToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewManagerRouter(&agentServiceStub{}, identityResolverStub{
		err: errors.New("identity service unavailable"),
	})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/agents?organization_id=org-1", nil)
	request.Header.Set("Authorization", "Bearer invalid-token")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
}
