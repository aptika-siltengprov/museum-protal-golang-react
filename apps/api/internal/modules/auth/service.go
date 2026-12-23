package auth

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	platformauth "museum-portal/api/internal/platform/auth"
)

// Service orchestrates Staff Member authentication use cases.
type Service struct {
	staff    StaffReader
	verifier platformauth.PasswordVerifier
}

// NewService constructs an auth Service.
func NewService(staff StaffReader, verifier platformauth.PasswordVerifier) *Service {
	return &Service{
		staff:    staff,
		verifier: verifier,
	}
}

// Login validates credentials and returns the authenticated Staff Member projection.
func (s *Service) Login(ctx context.Context, email, password string) (StaffRecord, error) {
	normalizedEmail := strings.ToLower(strings.TrimSpace(email))
	if normalizedEmail == "" {
		return StaffRecord{}, ValidationError{Detail: "Email is required."}
	}
	if _, err := mail.ParseAddress(normalizedEmail); err != nil {
		return StaffRecord{}, ValidationError{Detail: "Email must be a valid email address."}
	}
	if password == "" {
		return StaffRecord{}, ValidationError{Detail: "Password is required."}
	}

	record, err := s.staff.GetByEmail(ctx, normalizedEmail)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			_ = s.verifier.VerifyDummy(password)
			return StaffRecord{}, ErrInvalidCredentials
		}
		return StaffRecord{}, err
	}

	if record.PasswordHash == nil || *record.PasswordHash == "" {
		_ = s.verifier.VerifyDummy(password)
		return StaffRecord{}, ErrInvalidCredentials
	}

	ok, err := s.verifier.Verify(password, *record.PasswordHash)
	if err != nil {
		return StaffRecord{}, ErrInvalidCredentials
	}
	if !ok || !record.IsActive {
		return StaffRecord{}, ErrInvalidCredentials
	}

	if record.Roles == nil {
		record.Roles = []string{}
	}
	return record, nil
}
