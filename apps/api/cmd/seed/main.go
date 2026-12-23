package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"museum-portal/api/internal/modules/staff"
	platformauth "museum-portal/api/internal/platform/auth"
	"museum-portal/api/internal/platform/db"
)

type seedConfig struct {
	databaseURL string
	email       string
	password    string
	displayName string
	role        string
}

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	cfg, err := parseConfig(os.Args[1:], os.Getenv)
	if err != nil {
		log.Error("failed to parse seed flags", slog.String("error", err.Error()))
		os.Exit(1)
	}

	if err := validate(cfg); err != nil {
		log.Error("invalid seed configuration", slog.String("error", err.Error()))
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg.databaseURL)
	if err != nil {
		log.Error("failed to connect to database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	repo := staff.NewRepository(pool)
	member, err := seedStaff(ctx, repo, cfg)
	if err != nil {
		log.Error("failed to seed staff member", slog.String("error", err.Error()))
		os.Exit(1)
	}

	log.Info("seeded staff member",
		slog.String("id", member.ID),
		slog.String("email", member.Email),
		slog.String("display_name", member.DisplayName),
		slog.Any("roles", member.Roles),
	)
}

func seedStaff(ctx context.Context, repo *staff.Repository, cfg seedConfig) (staff.StaffMember, error) {
	hasher := platformauth.NewArgon2idHasher()
	passwordHash, err := hasher.Hash(cfg.password)
	if err != nil {
		return staff.StaffMember{}, fmt.Errorf("hash password: %w", err)
	}

	member, err := repo.UpsertWithRole(ctx, staff.UpsertInput{
		Email:        cfg.email,
		DisplayName:  cfg.displayName,
		PasswordHash: &passwordHash,
		IsActive:     true,
		RoleName:     cfg.role,
	})
	if err != nil {
		return staff.StaffMember{}, fmt.Errorf("upsert staff member: %w", err)
	}
	return member, nil
}

func parseConfig(args []string, getenv func(string) string) (seedConfig, error) {
	var cfg seedConfig
	fs := flag.NewFlagSet("seed", flag.ContinueOnError)
	fs.StringVar(&cfg.databaseURL, "database-url", getenv("DATABASE_URL"), "PostgreSQL connection URL (env: DATABASE_URL)")
	fs.StringVar(&cfg.email, "email", getenv("SEED_STAFF_EMAIL"), "Staff Member email (env: SEED_STAFF_EMAIL)")
	fs.StringVar(&cfg.password, "password", getenv("SEED_STAFF_PASSWORD"), "Staff Member password (env: SEED_STAFF_PASSWORD)")
	fs.StringVar(&cfg.displayName, "display-name", envOrDefault(getenv, "SEED_STAFF_DISPLAY_NAME", "Museum Administrator"), "Staff Member display name (env: SEED_STAFF_DISPLAY_NAME)")
	fs.StringVar(&cfg.role, "role", envOrDefault(getenv, "SEED_STAFF_ROLE", "administrator"), "Staff Member role (env: SEED_STAFF_ROLE)")
	if err := fs.Parse(args); err != nil {
		return seedConfig{}, err
	}

	cfg.email = staff.NormalizeEmail(cfg.email)
	cfg.displayName = strings.TrimSpace(cfg.displayName)
	cfg.role = strings.ToLower(strings.TrimSpace(cfg.role))
	return cfg, nil
}

func validate(cfg seedConfig) error {
	if cfg.databaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.email == "" {
		return fmt.Errorf("SEED_STAFF_EMAIL (or -email) is required")
	}
	if cfg.password == "" {
		return fmt.Errorf("SEED_STAFF_PASSWORD (or -password) is required")
	}
	if cfg.displayName == "" {
		return fmt.Errorf("display name must not be empty")
	}
	if cfg.role == "" {
		return fmt.Errorf("role must not be empty")
	}
	return nil
}

func envOrDefault(getenv func(string) string, key, fallback string) string {
	if v := strings.TrimSpace(getenv(key)); v != "" {
		return v
	}
	return fallback
}
