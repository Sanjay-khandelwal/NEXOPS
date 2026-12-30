package http

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/application"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/domain"
	"github.com/gin-gonic/gin"
)

type AgentService interface {
	Ping(ctx context.Context) error
	CreateEnrollment(ctx context.Context, ownerUserID, organizationID, name string) (string, time.Time, error)
	ReplaceEnrollment(ctx context.Context, ownerUserID, organizationID, name, previousToken string) (string, time.Time, error)
	Enroll(ctx context.Context, token, runtime, version string) (domain.Agent, string, error)
	Heartbeat(ctx context.Context, credential, version, runtimeStatus string) error
	List(ctx context.Context, organizationID string) ([]domain.Agent, error)
	Revoke(ctx context.Context, organizationID, agentID string) (bool, error)
}

type UserIdentityResolver interface {
	Resolve(ctx context.Context, token string) (domain.UserIdentity, error)
}

type ManagerHandler struct {
	service  AgentService
	identity UserIdentityResolver
}

func NewManagerRouter(service AgentService, identity UserIdentityResolver) *gin.Engine {
	handler := &ManagerHandler{service: service, identity: identity}
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := service.Ping(ctx); err != nil {
			_ = c.Error(err)
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	router.POST("/api/v1/agents/enrollment-tokens", handler.requireUser(), handler.createEnrollment)
	router.POST("/api/v1/agents/enrollment-tokens/reset", handler.requireUser(), handler.resetEnrollment)
	router.GET("/api/v1/agents", handler.requireUser(), handler.listAgents)
	router.DELETE("/api/v1/agents/:id", handler.requireUser(), handler.revokeAgent)
	router.POST("/api/v1/agents/enroll", handler.enrollAgent)
	router.POST("/api/v1/agents/heartbeat", handler.heartbeat)
	return router
}

func (h *ManagerHandler) requireUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		identity, err := h.identity.Resolve(c.Request.Context(), bearerToken(c.GetHeader("Authorization")))
		if err != nil {
			if errors.Is(err, domain.ErrInvalidUserIdentity) {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			} else {
				_ = c.Error(err)
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "identity service unavailable"})
			}
			c.Abort()
			return
		}
		c.Set("user_identity", identity)
		c.Next()
	}
}

func (h *ManagerHandler) createEnrollment(c *gin.Context) {
	var request struct {
		Name           string `json:"name"`
		OrganizationID string `json:"organization_id"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	identity := userIdentity(c)
	if request.OrganizationID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": application.ErrInvalidOrganizationID.Error()})
		return
	}
	if !hasOrganization(identity, request.OrganizationID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "organization access denied"})
		return
	}

	token, expiresAt, err := h.service.CreateEnrollment(c.Request.Context(), identity.UserID, request.OrganizationID, request.Name)
	if errors.Is(err, application.ErrInvalidAgentName) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if errors.Is(err, application.ErrInvalidOrganizationID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create enrollment token"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"enrollment_token": token, "expires_at": expiresAt})
}

func (h *ManagerHandler) resetEnrollment(c *gin.Context) {
	var request struct {
		Token          string `json:"token"`
		Name           string `json:"name"`
		OrganizationID string `json:"organization_id"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	identity := userIdentity(c)
	if request.OrganizationID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": application.ErrInvalidOrganizationID.Error()})
		return
	}
	if !hasOrganization(identity, request.OrganizationID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "organization access denied"})
		return
	}

	token, expiresAt, err := h.service.ReplaceEnrollment(
		c.Request.Context(),
		identity.UserID,
		request.OrganizationID,
		request.Name,
		request.Token,
	)
	switch {
	case errors.Is(err, application.ErrInvalidAgentName), errors.Is(err, application.ErrInvalidOrganizationID):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrEnrollmentRejected):
		c.JSON(http.StatusConflict, gin.H{"error": "the current enrollment token is no longer valid"})
	case err != nil:
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not reset enrollment token"})
	default:
		c.JSON(http.StatusCreated, gin.H{"enrollment_token": token, "expires_at": expiresAt})
	}
}

func (h *ManagerHandler) enrollAgent(c *gin.Context) {
	var request struct {
		Token   string `json:"token"`
		Runtime string `json:"runtime"`
		Version string `json:"version"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	agent, credential, err := h.service.Enroll(c.Request.Context(), request.Token, request.Runtime, request.Version)
	switch {
	case errors.Is(err, domain.ErrEnrollmentRejected):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired enrollment token"})
	case errors.Is(err, application.ErrInvalidAgentRuntime), errors.Is(err, application.ErrInvalidAgentVersion):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case err != nil:
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not enroll agent"})
	default:
		c.JSON(http.StatusCreated, gin.H{"agent": agent, "credential": credential})
	}
}

func (h *ManagerHandler) heartbeat(c *gin.Context) {
	err := h.service.Heartbeat(
		c.Request.Context(),
		bearerToken(c.GetHeader("Authorization")),
		c.GetHeader("X-Agent-Version"),
		c.GetHeader("X-Agent-Runtime-Status"),
	)
	switch {
	case errors.Is(err, domain.ErrAgentCredentialRejected):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or revoked agent credential"})
	case errors.Is(err, application.ErrInvalidAgentVersion), errors.Is(err, application.ErrInvalidAgentRuntimeStatus):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case err != nil:
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not record heartbeat"})
	default:
		c.Status(http.StatusNoContent)
	}
}

func (h *ManagerHandler) listAgents(c *gin.Context) {
	identity := userIdentity(c)
	organizationID := c.Query("organization_id")
	if organizationID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": application.ErrInvalidOrganizationID.Error()})
		return
	}
	if !hasOrganization(identity, organizationID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "organization access denied"})
		return
	}
	agents, err := h.service.List(c.Request.Context(), organizationID)
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list agents"})
		return
	}
	c.JSON(http.StatusOK, agents)
}

func (h *ManagerHandler) revokeAgent(c *gin.Context) {
	identity := userIdentity(c)
	organizationID := c.Query("organization_id")
	if organizationID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": application.ErrInvalidOrganizationID.Error()})
		return
	}
	if !hasOrganization(identity, organizationID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "organization access denied"})
		return
	}
	revoked, err := h.service.Revoke(c.Request.Context(), organizationID, c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not revoke agent"})
		return
	}
	if !revoked {
		c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
		return
	}
	c.Status(http.StatusNoContent)
}

func userIdentity(c *gin.Context) domain.UserIdentity {
	value, _ := c.Get("user_identity")
	identity, _ := value.(domain.UserIdentity)
	return identity
}

func hasOrganization(identity domain.UserIdentity, organizationID string) bool {
	if organizationID == "" {
		return false
	}
	for _, id := range identity.OrganizationIDs {
		if id == organizationID {
			return true
		}
	}
	return false
}

func bearerToken(header string) string {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(header, prefix))
}
