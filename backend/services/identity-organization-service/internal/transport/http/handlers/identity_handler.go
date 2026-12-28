package handlers

import (
	"errors"
	"net/http"

	appidentity "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/application/identity"
	domainuser "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/domain/user"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/transport/http/dto/request"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/transport/http/dto/response"
	"github.com/gin-gonic/gin"
)

type IdentityHandler struct {
	authService appidentity.AuthService
}

func NewIdentityHandler(authService appidentity.AuthService) *IdentityHandler {
	return &IdentityHandler{authService: authService}
}

func (h *IdentityHandler) Register(c *gin.Context) {
	req := &request.RegisterRequest{}
	if err := request.BindAndValidate(c, req); err != nil {
		response.Respond(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	user, err := h.authService.Register(c.Request.Context(), req.Email, req.FullName, req.Password)
	if errors.Is(err, appidentity.ErrInvalidRegistration) {
		response.Respond(c, http.StatusBadRequest, "invalid registration details", nil)
		return
	}
	if errors.Is(err, domainuser.ErrEmailAlreadyExists) {
		response.Respond(c, http.StatusConflict, "email already registered", nil)
		return
	}
	if err != nil {
		_ = c.Error(err)
		response.Respond(c, http.StatusInternalServerError, "internal server error", nil)
		return
	}
	if user == nil {
		_ = c.Error(errors.New("register user: auth service returned a nil user"))
		response.Respond(c, http.StatusInternalServerError, "internal server error", nil)
		return
	}

	response.Respond(c, http.StatusCreated, "registration successful", response.UserResponse{
		ID:            user.ID,
		Email:         user.Email,
		FullName:      user.FullName,
		Status:        user.Status,
		EmailVerified: user.EmailVerified,
		CreatedAt:     user.CreatedAt,
	})
}

func (h *IdentityHandler) VerifyEmail(c *gin.Context) {
	req := &request.VerifyEmailRequest{}
	if err := request.BindAndValidate(c, req); err != nil {
		response.Respond(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	if err := h.authService.VerifyEmail(c.Request.Context(), req.Token); errors.Is(err, domainuser.ErrInvalidEmailVerificationToken) {
		response.Respond(c, http.StatusBadRequest, "invalid or expired email verification token", nil)
		return
	} else if err != nil {
		_ = c.Error(err)
		response.Respond(c, http.StatusInternalServerError, "internal server error", nil)
		return
	}

	response.Respond(c, http.StatusOK, "email verified", nil)
}
