package handlers

import (
	"errors"
	"net/http"
	"strings"

	appidentity "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/application/identity"
	domainidentity "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/domain/identity"
	domainuser "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/domain/user"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/transport/http/dto/request"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/transport/http/dto/response"
	"github.com/gin-gonic/gin"
)

type IdentityHandler struct {
	authService         appidentity.AuthService
	organizationService *appidentity.OrganizationMembershipService
}

func NewIdentityHandler(
	authService appidentity.AuthService,
	organizationService *appidentity.OrganizationMembershipService,
) *IdentityHandler {
	return &IdentityHandler{
		authService:         authService,
		organizationService: organizationService,
	}
}

func (h *IdentityHandler) CurrentOrganizations(c *gin.Context) {
	const prefix = "Bearer "
	header := c.GetHeader("Authorization")
	if !strings.HasPrefix(header, prefix) {
		response.Respond(c, http.StatusUnauthorized, "unauthorized", nil)
		return
	}
	accessToken := strings.TrimSpace(strings.TrimPrefix(header, prefix))

	organizations, err := h.organizationService.ListForAccessToken(c.Request.Context(), accessToken)
	if errors.Is(err, appidentity.ErrInvalidAccessToken) {
		response.Respond(c, http.StatusUnauthorized, "unauthorized", nil)
		return
	}
	if err != nil {
		_ = c.Error(err)
		response.Respond(c, http.StatusInternalServerError, "internal server error", nil)
		return
	}
	response.Respond(c, http.StatusOK, "organizations retrieved", organizations)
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

	response.Respond(c, http.StatusCreated, "registration successful", toUserResponse(user))
}

func (h *IdentityHandler) Login(c *gin.Context) {
	req := &request.LoginRequest{}
	if err := request.BindAndValidate(c, req); err != nil {
		response.Respond(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	result, err := h.authService.Login(c.Request.Context(), req.Email, req.Password)
	switch {
	case errors.Is(err, appidentity.ErrInvalidCredentials):
		response.Respond(c, http.StatusUnauthorized, "invalid email or password", nil)
		return
	case errors.Is(err, appidentity.ErrEmailNotVerified):
		response.Respond(c, http.StatusForbidden, "email verification is required before login", nil)
		return
	case err != nil:
		_ = c.Error(err)
		response.Respond(c, http.StatusInternalServerError, "internal server error", nil)
		return
	case result == nil || result.User == nil:
		_ = c.Error(errors.New("login: auth service returned an incomplete result"))
		response.Respond(c, http.StatusInternalServerError, "internal server error", nil)
		return
	}

	response.Respond(c, http.StatusOK, "login successful", tokenResponse(&result.Tokens, result.User))
}

func (h *IdentityHandler) Refresh(c *gin.Context) {
	req := &request.RefreshTokenRequest{}
	if err := request.BindAndValidate(c, req); err != nil {
		response.Respond(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	tokens, err := h.authService.Refresh(c.Request.Context(), req.RefreshToken)
	if errors.Is(err, domainidentity.ErrInvalidRefreshToken) {
		response.Respond(c, http.StatusUnauthorized, "invalid or expired refresh token", nil)
		return
	}
	if err != nil {
		_ = c.Error(err)
		response.Respond(c, http.StatusInternalServerError, "internal server error", nil)
		return
	}
	if tokens == nil {
		_ = c.Error(errors.New("refresh tokens: auth service returned no tokens"))
		response.Respond(c, http.StatusInternalServerError, "internal server error", nil)
		return
	}

	response.Respond(c, http.StatusOK, "tokens refreshed", tokenResponse(tokens, nil))
}

func (h *IdentityHandler) Logout(c *gin.Context) {
	req := &request.RefreshTokenRequest{}
	if err := request.BindAndValidate(c, req); err != nil {
		response.Respond(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	err := h.authService.Logout(c.Request.Context(), req.RefreshToken)
	if errors.Is(err, domainidentity.ErrInvalidRefreshToken) {
		response.Respond(c, http.StatusOK, "logged out", nil)
		return
	}
	if err != nil {
		_ = c.Error(err)
		response.Respond(c, http.StatusInternalServerError, "internal server error", nil)
		return
	}
	response.Respond(c, http.StatusOK, "logged out", nil)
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

func toUserResponse(user *domainuser.User) response.UserResponse {
	return response.UserResponse{
		ID:                    user.ID,
		Email:                 user.Email,
		FullName:              user.FullName,
		Status:                user.Status,
		EmailVerified:         user.EmailVerified,
		DefaultOrganizationID: user.DefaultOrganizationID,
		CreatedAt:             user.CreatedAt,
	}
}

func tokenResponse(tokens *domainidentity.TokenPair, user *domainuser.User) response.TokenResponse {
	result := response.TokenResponse{
		AccessToken:      tokens.AccessToken,
		RefreshToken:     tokens.RefreshToken,
		TokenType:        "Bearer",
		AccessExpiresAt:  tokens.AccessExpiresAt,
		RefreshExpiresAt: tokens.RefreshExpiresAt,
	}
	if user != nil {
		userResponse := toUserResponse(user)
		result.User = &userResponse
	}
	return result
}
