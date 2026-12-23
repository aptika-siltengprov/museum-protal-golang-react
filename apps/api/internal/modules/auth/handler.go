package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/alexedwards/scs/v2"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"museum-portal/api/internal/gen/openapi"
)

// Handler implements OpenAPI authentication endpoints.
type Handler struct {
	service    *Service
	sessionMgr *scs.SessionManager
}

// NewHandler constructs an auth Handler.
func NewHandler(service *Service, sessionMgr *scs.SessionManager) *Handler {
	return &Handler{
		service:    service,
		sessionMgr: sessionMgr,
	}
}

// PostAuthLogin implements the OpenAPI POST /api/v1/auth/login operation.
func (h *Handler) PostAuthLogin(ctx context.Context, request openapi.PostAuthLoginRequestObject) (openapi.PostAuthLoginResponseObject, error) {
	if request.Body == nil {
		detail := "Request body is required."
		instance := "/api/v1/auth/login"
		return openapi.PostAuthLogin422ApplicationProblemPlusJSONResponse{
			Type:     "https://museum-portal.local/problems/validation-error",
			Title:    "Unprocessable Entity",
			Status:   422,
			Detail:   &detail,
			Instance: &instance,
		}, nil
	}

	record, err := h.service.Login(ctx, request.Body.Email, request.Body.Password)
	if err != nil {
		var valErr ValidationError
		if errors.As(err, &valErr) {
			detail := valErr.Detail
			instance := "/api/v1/auth/login"
			return openapi.PostAuthLogin422ApplicationProblemPlusJSONResponse{
				Type:     "https://museum-portal.local/problems/validation-error",
				Title:    "Unprocessable Entity",
				Status:   422,
				Detail:   &detail,
				Instance: &instance,
			}, nil
		}
		if errors.Is(err, ErrInvalidCredentials) {
			detail := "Invalid email or password."
			instance := "/api/v1/auth/login"
			return openapi.PostAuthLogin401ApplicationProblemPlusJSONResponse{
				Type:     "https://museum-portal.local/problems/unauthorized",
				Title:    "Unauthorized",
				Status:   401,
				Detail:   &detail,
				Instance: &instance,
			}, nil
		}
		return nil, err
	}

	var staffID openapi_types.UUID
	if err := staffID.UnmarshalText([]byte(record.ID)); err != nil {
		return nil, fmt.Errorf("parse staff member id: %w", err)
	}

	if err := h.sessionMgr.RenewToken(ctx); err != nil {
		return nil, fmt.Errorf("renew session token: %w", err)
	}
	h.sessionMgr.Put(ctx, SessionStaffMemberIDKey, record.ID)

	roles := record.Roles
	if roles == nil {
		roles = []string{}
	}

	return openapi.PostAuthLogin200JSONResponse{
		Id:          staffID,
		Email:       openapi_types.Email(record.Email),
		DisplayName: record.DisplayName,
		Roles:       roles,
	}, nil
}
