package auth

import (
	"context"
	"errors"
)

const (
	SessionStaffMemberIDKey = "staff_member_id"
	SessionExpiresAtKey     = "session_expires_at"
)

var (
	// Returned when email, password, or Staff Member status prevents login.
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrNotFound           = errors.New("staff member not found")
)

type ValidationError struct {
	Detail string
}

func (e ValidationError) Error() string {
	return e.Detail
}

type StaffRecord struct {
	ID           string
	Email        string
	DisplayName  string
	PasswordHash *string
	IsActive     bool
	Roles        []string
}

type StaffReader interface {
	GetByEmail(ctx context.Context, email string) (StaffRecord, error)
	GetByID(ctx context.Context, id string) (StaffRecord, error)
}
