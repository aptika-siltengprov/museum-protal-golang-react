package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-playground/validator/v10"

	"museum-portal/api/internal/modules/auth"
	"museum-portal/api/internal/modules/health"
	"museum-portal/api/internal/modules/staff"
	platformauth "museum-portal/api/internal/platform/auth"
	"museum-portal/api/internal/platform/config"
	"museum-portal/api/internal/platform/db"
	"museum-portal/api/internal/platform/httpserver"
	"museum-portal/api/internal/platform/logger"
	"museum-portal/api/internal/platform/session"
	"museum-portal/api/internal/platform/storage"
)

type (
	healthHandler = health.Handler
	authHandler   = auth.Handler
)

// apiServer composes module handlers implementing openapi.StrictServerInterface.
type apiServer struct {
	*healthHandler
	*authHandler
}

type staffReaderAdapter struct {
	repo *staff.Repository
}

func (a staffReaderAdapter) GetByEmail(ctx context.Context, email string) (auth.StaffRecord, error) {
	member, err := a.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, staff.ErrNotFound) {
			return auth.StaffRecord{}, auth.ErrNotFound
		}
		return auth.StaffRecord{}, err
	}
	return auth.StaffRecord{
		ID:           member.ID,
		Email:        member.Email,
		DisplayName:  member.DisplayName,
		PasswordHash: member.PasswordHash,
		IsActive:     member.IsActive,
		Roles:        member.Roles,
	}, nil
}

func (a staffReaderAdapter) GetByID(ctx context.Context, id string) (auth.StaffRecord, error) {
	member, err := a.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, staff.ErrNotFound) {
			return auth.StaffRecord{}, auth.ErrNotFound
		}
		return auth.StaffRecord{}, err
	}
	return auth.StaffRecord{
		ID:           member.ID,
		Email:        member.Email,
		DisplayName:  member.DisplayName,
		PasswordHash: member.PasswordHash,
		IsActive:     member.IsActive,
		Roles:        member.Roles,
	}, nil
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.New(slog.NewTextHandler(os.Stderr, nil)).Error("failed to load configuration", slog.String("error", err.Error()))
		os.Exit(1)
	}

	log := logger.New(cfg.AppEnv, cfg.LogLevel)
	log.Info("starting museum portal api",
		slog.String("env", cfg.AppEnv),
		slog.String("version", cfg.AppVersion),
		slog.String("addr", cfg.Addr()),
	)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("failed to initialize database pool", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	// Initialize shared platform dependencies (wired manually).
	_ = validator.New()
	if _, err := storage.NewLocal(cfg.StorageLocalDir, cfg.StoragePublicBaseURL); err != nil {
		log.Error("failed to initialize local storage", slog.String("error", err.Error()))
		os.Exit(1)
	}

	sessionMgr := session.NewManager(pool, cfg.SessionCookieName, cfg.SessionLifetime(), cfg.SessionCookieSecure)

	staffRepo := staff.NewRepository(pool)
	passwordVerifier := platformauth.NewArgon2idHasher()
	authSvc := auth.NewService(staffReaderAdapter{repo: staffRepo}, passwordVerifier)

	server := &apiServer{
		healthHandler: health.NewHandler(pool, cfg.AppVersion),
		authHandler:   auth.NewHandler(authSvc, sessionMgr),
	}

	router := httpserver.NewRouter(httpserver.Options{
		Logger:          log,
		SessionManager:  sessionMgr,
		OpenAPISpecPath: cfg.OpenAPISpecPath,
		StrictServer:    server,
	})

	httpSrv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		log.Error("http server error", slog.String("error", err.Error()))
		os.Exit(1)
	case <-ctx.Done():
		log.Info("shutting down gracefully")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	log.Info("server stopped")
}
