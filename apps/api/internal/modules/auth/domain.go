package auth

import (
	"context"
	"errors"
)

// SessionStaffMemberIDKey is the scs session key storing the signed-in Staff Member ID.
const SessionStaffMemberIDKey = "staff_member_id"

var (
	// ErrInvalidCredentials is returned when email, password, or account status prevents login.
	ErrInvalidCredentials = errors.New("invalid email or password")
	// ErrNotFound is returned by StaffReader when no matching Staff Member exists.
	ErrNotFound = errors.New("staff member not found")
)

// ValidationError reports field-level input validation failures.
type ValidationError struct {
	Detail string
}

func (e ValidationError) Error() string {
	return e.Detail
}

// StaffRecord is the narrow read projection required for authentication.
type StaffRecord struct {
	ID           string
	Email        string
	DisplayName  string
	PasswordHash *string
	IsActive     bool
	Roles        []string
}

// StaffReader loads Staff Member credentials and Roles for authentication.
type StaffReader interface {
	GetByEmail(ctx context.Context, email string) (StaffRecord, error)
}
