package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/alexedwards/scs/v2"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"museum-portal/api/internal/gen/openapi"
)

const defaultSessionLifetime = 24 * time.Hour

type HandlerOption func(*Handler)

func WithSessionLifetime(d time.Duration) HandlerOption {
	return func(h *Handler) {
		if d > 0 {
			h.sessionLifetime = d
		}
	}
}

func WithClock(now func() time.Time) HandlerOption {
	return func(h *Handler) {
		if now != nil {
			h.now = now
		}
	}
}

type Handler struct {
	service         *Service
	sessionMgr      *scs.SessionManager
	sessionLifetime time.Duration
	now             func() time.Time
}

func NewHandler(service *Service, sessionMgr *scs.SessionManager, opts ...HandlerOption) *Handler {
	h := &Handler{
		service:         service,
		sessionMgr:      sessionMgr,
		sessionLifetime: defaultSessionLifetime,
		now:             time.Now,
	}
	for _, opt := range opts {
		opt(h)
	}
	return h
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
			return openapi.PostAuthLogin401ApplicationProblemPlusJSONResponse(
				unauthorizedProblem("Invalid email or password.", "/api/v1/auth/login"),
			), nil
		}
		return nil, err
	}

	resp, err := toStaffMemberResponse(record)
	if err != nil {
		return nil, err
	}

	if err := h.sessionMgr.RenewToken(ctx); err != nil {
		return nil, fmt.Errorf("renew session token: %w", err)
	}
	stayLoggedIn := request.Body.StayLoggedIn != nil && *request.Body.StayLoggedIn
	h.sessionMgr.RememberMe(ctx, stayLoggedIn)
	h.sessionMgr.Put(ctx, SessionStaffMemberIDKey, record.ID)
	if stayLoggedIn {
		h.sessionMgr.Remove(ctx, SessionExpiresAtKey)
	} else {
		expiresAt := h.now().UTC().Add(h.sessionLifetime).Unix()
		h.sessionMgr.Put(ctx, SessionExpiresAtKey, expiresAt)
	}

	return openapi.PostAuthLogin200JSONResponse(resp), nil
}

func (h *Handler) GetAuthMe(ctx context.Context, _ openapi.GetAuthMeRequestObject) (openapi.GetAuthMeResponseObject, error) {
	rawID := h.sessionMgr.GetString(ctx, SessionStaffMemberIDKey)
	if rawID == "" {
		return openapi.GetAuthMe401ApplicationProblemPlusJSONResponse(
			unauthorizedProblem("Authentication required.", "/api/v1/auth/me"),
		), nil
	}

	if h.sessionMgr.Exists(ctx, SessionExpiresAtKey) {
		expiresAt := h.sessionMgr.GetInt64(ctx, SessionExpiresAtKey)
		if h.now().UTC().Unix() > expiresAt {
			if destroyErr := h.sessionMgr.Destroy(ctx); destroyErr != nil {
				return nil, fmt.Errorf("destroy session: %w", destroyErr)
			}
			return openapi.GetAuthMe401ApplicationProblemPlusJSONResponse(
				unauthorizedProblem("Authentication required.", "/api/v1/auth/me"),
			), nil
		}
	}

	record, err := h.service.CurrentStaff(ctx, rawID)
	if err != nil {
		if errors.Is(err, ErrUnauthorized) {
			if destroyErr := h.sessionMgr.Destroy(ctx); destroyErr != nil {
				return nil, fmt.Errorf("destroy session: %w", destroyErr)
			}
			return openapi.GetAuthMe401ApplicationProblemPlusJSONResponse(
				unauthorizedProblem("Authentication required.", "/api/v1/auth/me"),
			), nil
		}
		return nil, err
	}

	resp, err := toStaffMemberResponse(record)
	if err != nil {
		return nil, err
	}

	return openapi.GetAuthMe200JSONResponse(resp), nil
}

func (h *Handler) PostAuthLogout(ctx context.Context, _ openapi.PostAuthLogoutRequestObject) (openapi.PostAuthLogoutResponseObject, error) {
	if err := h.sessionMgr.Destroy(ctx); err != nil {
		return nil, fmt.Errorf("destroy session: %w", err)
	}
	return openapi.PostAuthLogout204Response{}, nil
}

func toStaffMemberResponse(record StaffRecord) (openapi.StaffMember, error) {
	var staffID openapi_types.UUID
	if err := staffID.UnmarshalText([]byte(record.ID)); err != nil {
		return openapi.StaffMember{}, fmt.Errorf("parse staff member id: %w", err)
	}
	return openapi.StaffMember{
		Id:          staffID,
		Email:       openapi_types.Email(record.Email),
		DisplayName: record.DisplayName,
		Roles:       record.Roles,
	}, nil
}

func unauthorizedProblem(detail, instance string) openapi.ProblemDetails {
	return openapi.ProblemDetails{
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
