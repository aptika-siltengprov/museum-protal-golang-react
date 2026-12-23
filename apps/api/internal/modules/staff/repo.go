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

type txBeginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

type Repository struct {
	dbtx    gendb.DBTX
	queries *gendb.Queries
}

func NewRepository(dbtx gendb.DBTX) *Repository {
	return &Repository{
		dbtx:    dbtx,
		queries: gendb.New(dbtx),
	}
}

func (r *Repository) GetByEmail(ctx context.Context, email string) (StaffMember, error) {
	row, err := r.queries.GetStaffMemberByEmail(ctx, NormalizeEmail(email))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return StaffMember{}, ErrNotFound
		}
		return StaffMember{}, fmt.Errorf("get staff member by email: %w", err)
	}
	return hydrateRoles(ctx, r.queries, row)
}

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
	return hydrateRoles(ctx, r.queries, row)
}

type UpsertInput struct {
	Email        string
	DisplayName  string
	PasswordHash *string
	IsActive     bool
	RoleName     string
}

func (r *Repository) UpsertWithRole(ctx context.Context, input UpsertInput) (StaffMember, error) {
	q := r.queries
	var tx pgx.Tx
	if b, ok := r.dbtx.(txBeginner); ok {
		var err error
		tx, err = b.Begin(ctx)
		if err != nil {
			return StaffMember{}, fmt.Errorf("begin transaction: %w", err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		q = r.queries.WithTx(tx)
	}

	role, err := q.GetRoleByName(ctx, input.RoleName)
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

	row, err := q.UpsertStaffMember(ctx, gendb.UpsertStaffMemberParams{
		ID:           newID,
		Email:        NormalizeEmail(input.Email),
		DisplayName:  input.DisplayName,
		PasswordHash: pwHash,
		IsActive:     input.IsActive,
	})
	if err != nil {
		return StaffMember{}, fmt.Errorf("upsert staff member: %w", err)
	}

	if err := q.AssignStaffMemberRole(ctx, gendb.AssignStaffMemberRoleParams{
		StaffMemberID: row.ID,
		RoleID:        role.ID,
	}); err != nil {
		return StaffMember{}, fmt.Errorf("assign role %q: %w", input.RoleName, err)
	}

	member, err := hydrateRoles(ctx, q, row)
	if err != nil {
		return StaffMember{}, err
	}

	if tx != nil {
		if err := tx.Commit(ctx); err != nil {
			return StaffMember{}, fmt.Errorf("commit transaction: %w", err)
		}
	}
	return member, nil
}

func hydrateRoles(ctx context.Context, q *gendb.Queries, row gendb.StaffMember) (StaffMember, error) {
	roleRows, err := q.ListRolesByStaffMemberID(ctx, row.ID)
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
