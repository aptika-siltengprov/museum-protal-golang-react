package auth

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	platformauth "museum-portal/api/internal/platform/auth"
)

type Service struct {
	staff    StaffReader
	verifier platformauth.PasswordVerifier
}

func NewService(staff StaffReader, verifier platformauth.PasswordVerifier) *Service {
	return &Service{
		staff:    staff,
		verifier: verifier,
	}
}

func (s *Service) Login(ctx context.Context, email, password string) (StaffRecord, error) {
	normalizedEmail := strings.ToLower(strings.TrimSpace(email))
	if normalizedEmail == "" {
		return StaffRecord{}, ValidationError{Detail: "Email is required."}
	}
	addr, err := mail.ParseAddress(normalizedEmail)
	if err != nil || addr.Address != normalizedEmail {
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

func (s *Service) CurrentStaff(ctx context.Context, id string) (StaffRecord, error) {
	if strings.TrimSpace(id) == "" {
		return StaffRecord{}, ErrUnauthorized
	}

	record, err := s.staff.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return StaffRecord{}, ErrUnauthorized
		}
		return StaffRecord{}, err
	}

	if !record.IsActive {
		return StaffRecord{}, ErrUnauthorized
	}

	if record.Roles == nil {
		record.Roles = []string{}
	}
	return record, nil
}
