package staff

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	gendb "museum-portal/api/internal/gen/db"
)

// Repository persists Staff Members and Roles in PostgreSQL via sqlc queries.
type Repository struct {
	queries *gendb.Queries
}

// NewRepository constructs a staff Repository backed by the given sqlc DBTX (e.g. *pgxpool.Pool).
func NewRepository(dbtx gendb.DBTX) *Repository {
	return &Repository{
		queries: gendb.New(dbtx),
	}
}

// GetByEmail fetches a Staff Member and their assigned Role names by normalized email.
func (r *Repository) GetByEmail(ctx context.Context, email string) (StaffMember, error) {
	row, err := r.queries.GetStaffMemberByEmail(ctx, NormalizeEmail(email))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return StaffMember{}, ErrNotFound
		}
		return StaffMember{}, fmt.Errorf("get staff member by email: %w", err)
	}
	return r.hydrateRoles(ctx, row)
}

// GetByID fetches a Staff Member and their assigned Role names by UUID string.
func (r *Repository) GetByID(ctx context.Context, id string) (StaffMember, error) {
	var pgID pgtype.UUID
	if err := pgID.Scan(id); err != nil {
		return StaffMember{}, ErrNotFound
	}
	row, err := r.queries.GetStaffMemberByID(ctx, pgID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return StaffMember{}, ErrNotFound
		}
		return StaffMember{}, fmt.Errorf("get staff member by id: %w", err)
	}
	return r.hydrateRoles(ctx, row)
}

// UpsertInput holds fields for creating or updating a Staff Member with a Role.
type UpsertInput struct {
	Email        string
	DisplayName  string
	PasswordHash *string
	IsActive     bool
	RoleName     string
}

// UpsertWithRole creates or updates a Staff Member by normalized email and assigns the given Role.
func (r *Repository) UpsertWithRole(ctx context.Context, input UpsertInput) (StaffMember, error) {
	role, err := r.queries.GetRoleByName(ctx, input.RoleName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return StaffMember{}, fmt.Errorf("role %q not found: %w", input.RoleName, ErrNotFound)
		}
		return StaffMember{}, fmt.Errorf("get role %q: %w", input.RoleName, err)
	}

	newID, err := newUUIDv4()
	if err != nil {
		return StaffMember{}, fmt.Errorf("generate staff member id: %w", err)
	}

	var pwHash pgtype.Text
	if input.PasswordHash != nil {
		pwHash = pgtype.Text{String: *input.PasswordHash, Valid: true}
	}

	row, err := r.queries.UpsertStaffMember(ctx, gendb.UpsertStaffMemberParams{
		ID:           newID,
		Email:        NormalizeEmail(input.Email),
		DisplayName:  input.DisplayName,
		PasswordHash: pwHash,
		IsActive:     input.IsActive,
	})
	if err != nil {
		return StaffMember{}, fmt.Errorf("upsert staff member: %w", err)
	}

	if err := r.queries.AssignStaffMemberRole(ctx, gendb.AssignStaffMemberRoleParams{
		StaffMemberID: row.ID,
		RoleID:        role.ID,
	}); err != nil {
		return StaffMember{}, fmt.Errorf("assign role %q: %w", input.RoleName, err)
	}

	return r.hydrateRoles(ctx, row)
}

func (r *Repository) hydrateRoles(ctx context.Context, row gendb.StaffMember) (StaffMember, error) {
	roleRows, err := r.queries.ListRolesByStaffMemberID(ctx, row.ID)
	if err != nil {
		return StaffMember{}, fmt.Errorf("list roles for staff member: %w", err)
	}

	roles := make([]string, 0, len(roleRows))
	for _, rr := range roleRows {
		roles = append(roles, rr.Name)
	}

	var passwordHash *string
	if row.PasswordHash.Valid {
		h := row.PasswordHash.String
		passwordHash = &h
	}

	return StaffMember{
		ID:           row.ID.String(),
		Email:        row.Email,
		DisplayName:  row.DisplayName,
		PasswordHash: passwordHash,
		IsActive:     row.IsActive,
		Roles:        roles,
		CreatedAt:    row.CreatedAt.Time,
		UpdatedAt:    row.UpdatedAt.Time,
	}, nil
}

func newUUIDv4() (pgtype.UUID, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return pgtype.UUID{}, err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return pgtype.UUID{Bytes: b, Valid: true}, nil
}
