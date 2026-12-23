package staff

import (
	"errors"
	"strings"
	"time"
)

var ErrNotFound = errors.New("staff member not found")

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

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
