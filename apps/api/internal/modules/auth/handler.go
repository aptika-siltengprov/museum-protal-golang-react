package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/alexedwards/scs/v2"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"museum-portal/api/internal/gen/openapi"
)

type Handler struct {
	service    *Service
	sessionMgr *scs.SessionManager
}

func NewHandler(service *Service, sessionMgr *scs.SessionManager) *Handler {
	return &Handler{
		service:    service,
		sessionMgr: sessionMgr,
	}
}

func (h *Handler) PostAuthLogin(ctx context.Context, request openapi.PostAuthLoginRequestObject) (openapi.PostAuthLoginResponseObject, error) {
	if request.Body == nil {
		return loginValidationProblem("Request body is required."), nil
	}

	record, err := h.service.Login(ctx, request.Body.Email, request.Body.Password)
	if err != nil {
		var valErr ValidationError
		if errors.As(err, &valErr) {
			return loginValidationProblem(valErr.Detail), nil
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

	return openapi.PostAuthLogin200JSONResponse{
		Id:          staffID,
		Email:       openapi_types.Email(record.Email),
		DisplayName: record.DisplayName,
		Roles:       record.Roles,
	}, nil
}

func (h *Handler) GetAuthMe(ctx context.Context, _ openapi.GetAuthMeRequestObject) (openapi.GetAuthMeResponseObject, error) {
	rawID := h.sessionMgr.GetString(ctx, SessionStaffMemberIDKey)
	if rawID == "" {
		return meUnauthorizedProblem(), nil
	}

	record, err := h.service.CurrentStaff(ctx, rawID)
	if err != nil {
		if errors.Is(err, ErrUnauthorized) {
			if destroyErr := h.sessionMgr.Destroy(ctx); destroyErr != nil {
				return nil, fmt.Errorf("destroy session: %w", destroyErr)
			}
			return meUnauthorizedProblem(), nil
		}
		return nil, err
	}

	var staffID openapi_types.UUID
	if err := staffID.UnmarshalText([]byte(record.ID)); err != nil {
		return nil, fmt.Errorf("parse staff member id: %w", err)
	}

	return openapi.GetAuthMe200JSONResponse{
		Id:          staffID,
		Email:       openapi_types.Email(record.Email),
		DisplayName: record.DisplayName,
		Roles:       record.Roles,
	}, nil
}

func (h *Handler) PostAuthLogout(ctx context.Context, _ openapi.PostAuthLogoutRequestObject) (openapi.PostAuthLogoutResponseObject, error) {
	if err := h.sessionMgr.Destroy(ctx); err != nil {
		return nil, fmt.Errorf("destroy session: %w", err)
	}
	return openapi.PostAuthLogout204Response{}, nil
}

func meUnauthorizedProblem() openapi.GetAuthMe401ApplicationProblemPlusJSONResponse {
	detail := "Authentication required."
	instance := "/api/v1/auth/me"
	return openapi.GetAuthMe401ApplicationProblemPlusJSONResponse{
		Type:     "https://museum-portal.local/problems/unauthorized",
		Title:    "Unauthorized",
		Status:   401,
		Detail:   &detail,
		Instance: &instance,
	}
}

func loginValidationProblem(detail string) openapi.PostAuthLogin422ApplicationProblemPlusJSONResponse {
	instance := "/api/v1/auth/login"
	return openapi.PostAuthLogin422ApplicationProblemPlusJSONResponse{
		Type:     "https://museum-portal.local/problems/validation-error",
		Title:    "Unprocessable Entity",
		Status:   422,
		Detail:   &detail,
		Instance: &instance,
	}
}
