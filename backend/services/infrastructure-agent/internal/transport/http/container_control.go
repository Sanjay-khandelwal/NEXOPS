package http

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/application"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/domain"
	"github.com/gin-gonic/gin"
)

func (h *ManagerHandler) setContainerControl(c *gin.Context) {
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
	var request struct {
		Enabled *bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&request); err != nil || request.Enabled == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid container control permission"})
		return
	}
	updated, err := h.service.SetContainerControlEnabled(
		c.Request.Context(),
		organizationID,
		c.Param("id"),
		*request.Enabled,
	)
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update container control permission"})
		return
	}
	if !updated {
		c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"enabled": *request.Enabled})
}

func (h *ManagerHandler) containerAction(c *gin.Context) {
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
	var request struct {
		Action string `json:"action"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid container action"})
		return
	}
	actionCtx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()
	err := h.service.ExecuteContainerAction(
		actionCtx,
		organizationID,
		c.Param("id"),
		c.Param("container_id"),
		request.Action,
	)
	switch {
	case errors.Is(err, application.ErrInvalidContainerAction):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, application.ErrContainerControlDisabled):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, application.ErrContainerAgentNotFound), errors.Is(err, application.ErrContainerNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, application.ErrContainerAgentOffline), errors.Is(err, application.ErrContainerCommandQueueFull):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		c.JSON(http.StatusGatewayTimeout, gin.H{"error": "the container agent did not complete the action in time"})
	case err != nil:
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusOK, gin.H{"success": true, "action": request.Action})
	}
}

func (h *ManagerHandler) containerLogs(c *gin.Context) {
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
	logsCtx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()
	logs, err := h.service.FetchContainerLogs(
		logsCtx,
		organizationID,
		c.Param("id"),
		c.Param("container_id"),
	)
	switch {
	case errors.Is(err, application.ErrContainerAgentNotFound), errors.Is(err, application.ErrContainerNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, application.ErrContainerAgentOffline), errors.Is(err, application.ErrContainerCommandQueueFull):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		c.JSON(http.StatusGatewayTimeout, gin.H{"error": "the container agent did not return logs in time"})
	case err != nil:
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusOK, gin.H{"logs": logs, "tail": 100})
	}
}

func (h *ManagerHandler) pollContainerCommand(c *gin.Context) {
	pollCtx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	command, err := h.service.NextContainerCommand(pollCtx, bearerToken(c.GetHeader("Authorization")))
	if errors.Is(err, context.DeadlineExceeded) {
		c.Status(http.StatusNoContent)
		return
	}
	if errors.Is(err, domain.ErrAgentCredentialRejected) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or revoked agent credential"})
		return
	}
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not poll container commands"})
		return
	}
	if command == nil {
		c.Status(http.StatusNoContent)
		return
	}
	c.JSON(http.StatusOK, command)
}

func (h *ManagerHandler) completeContainerCommand(c *gin.Context) {
	var result domain.ContainerCommandResult
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 70<<10)
	if err := c.ShouldBindJSON(&result); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "container command result is too large"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid container command result"})
		return
	}
	err := h.service.CompleteContainerCommand(
		c.Request.Context(),
		bearerToken(c.GetHeader("Authorization")),
		c.Param("command_id"),
		result,
	)
	switch {
	case errors.Is(err, domain.ErrAgentCredentialRejected):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or revoked agent credential"})
	case errors.Is(err, application.ErrContainerCommandNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, application.ErrInvalidContainerCommandResult):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case err != nil:
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not record container command result"})
	default:
		c.Status(http.StatusNoContent)
	}
}
