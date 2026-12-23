package staff

import (
	"errors"
	"strings"
	"time"
)

// ErrNotFound is returned when a Staff Member or Role does not exist.
var ErrNotFound = errors.New("staff member not found")

// Role represents a named permission set assigned to a Staff Member.
type Role struct {
	ID          string
	Name        string
	Description string
}

// StaffMember represents an authenticated museum employee or contributor.
type StaffMember struct {
	ID           string
	Email        string
	DisplayName  string
	PasswordHash *string
	IsActive     bool
	Roles        []string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// NormalizeEmail trims surrounding whitespace and lowercases an email address.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
