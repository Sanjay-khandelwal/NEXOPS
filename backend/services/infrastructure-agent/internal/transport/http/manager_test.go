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
	createCalled bool
	listOrgID    string
}

func (*agentServiceStub) Ping(context.Context) error {
	return nil
}

func (s *agentServiceStub) CreateEnrollment(context.Context, string, string, string) (string, time.Time, error) {
	s.createCalled = true
	return "enrollment-token", time.Now().Add(time.Minute), nil
}

func (*agentServiceStub) Enroll(context.Context, string, string, string) (domain.Agent, string, error) {
	return domain.Agent{}, "", nil
}

func (*agentServiceStub) Heartbeat(context.Context, string, string, string) error {
	return nil
}

func (s *agentServiceStub) List(_ context.Context, organizationID string) ([]domain.Agent, error) {
	s.listOrgID = organizationID
	return []domain.Agent{}, nil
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
