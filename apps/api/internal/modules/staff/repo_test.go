package staff_test

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"museum-portal/api/internal/modules/staff"
	platformauth "museum-portal/api/internal/platform/auth"
)

func openTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set; skipping PostgreSQL persistence test")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Skipf("DATABASE_URL unreachable (%v); skipping PostgreSQL persistence test", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Skipf("DATABASE_URL ping failed (%v); skipping PostgreSQL persistence test", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestRepository_UpsertAndRetrieveCaseInsensitive(t *testing.T) {
	pool := openTestPool(t)
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback(ctx) }()

	repo := staff.NewRepository(tx)
	hasher := platformauth.NewArgon2idHasher()
	hash, err := hasher.Hash("InitialPassword123!")
	require.NoError(t, err)

	email := "seed-test-staff@museum.org"
	created, err := repo.UpsertWithRole(ctx, staff.UpsertInput{
		Email:        "  SEED-TEST-STAFF@museum.org  ",
		DisplayName:  "Seed Test Curator",
		PasswordHash: &hash,
		IsActive:     true,
		RoleName:     "administrator",
	})
	require.NoError(t, err)
	assert.Equal(t, email, created.Email)
	assert.Equal(t, "Seed Test Curator", created.DisplayName)
	assert.Contains(t, created.Roles, "administrator")

	// Idempotent re-run preserves ID and keeps role assignment without error.
	updated, err := repo.UpsertWithRole(ctx, staff.UpsertInput{
		Email:        email,
		DisplayName:  "Seed Test Admin",
		PasswordHash: &hash,
		IsActive:     true,
		RoleName:     "curator",
	})
	require.NoError(t, err)
	assert.Equal(t, created.ID, updated.ID)
	assert.Equal(t, "Seed Test Admin", updated.DisplayName)
	assert.Equal(t, []string{"administrator", "curator"}, updated.Roles)

	fetched, err := repo.GetByEmail(ctx, "SEED-TEST-STAFF@MUSEUM.ORG")
	require.NoError(t, err)
	assert.Equal(t, updated.ID, fetched.ID)
	require.NotNil(t, fetched.PasswordHash)

	ok, err := hasher.Verify("InitialPassword123!", *fetched.PasswordHash)
	require.NoError(t, err)
	assert.True(t, ok)

	// Canonical roles seeded by migration must all exist.
	for _, roleName := range []string{"administrator", "curator", "editor"} {
		var exists bool
		err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM roles WHERE name = $1)", roleName).Scan(&exists)
		require.NoError(t, err)
		assert.True(t, exists, "expected canonical role %q to be seeded", roleName)
	}
}
