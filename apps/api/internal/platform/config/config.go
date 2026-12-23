package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	AppEnv     string `envconfig:"APP_ENV" default:"development"`
	AppVersion string `envconfig:"APP_VERSION" default:"0.1.0"`
	LogLevel   string `envconfig:"LOG_LEVEL" default:"debug"`

	APIHost string `envconfig:"API_HOST" default:"0.0.0.0"`
	APIPort int    `envconfig:"API_PORT" default:"8080"`

	DatabaseURL string `envconfig:"DATABASE_URL" required:"true"`

	StorageLocalDir      string `envconfig:"STORAGE_LOCAL_DIR" default:"./uploads"`
	StoragePublicBaseURL string `envconfig:"STORAGE_PUBLIC_BASE_URL" default:"/uploads"`

	SessionCookieName            string `envconfig:"SESSION_COOKIE_NAME" default:"museum_session"`
	SessionLifetimeHours         int    `envconfig:"SESSION_LIFETIME_HOURS" default:"24"`
	SessionRememberLifetimeHours int    `envconfig:"SESSION_REMEMBER_LIFETIME_HOURS" default:"720"`
	SessionCookieSecure          bool   `envconfig:"SESSION_COOKIE_SECURE" default:"false"`

	OpenAPISpecPath string `envconfig:"OPENAPI_SPEC_PATH" default:"../../api/openapi.yaml"`
}

// Load parses configuration from environment variables.
func Load() (Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	return cfg, nil
}

// Addr returns host:port for net/http server binding.
func (c Config) Addr() string {
	return fmt.Sprintf("%s:%d", c.APIHost, c.APIPort)
}

// SessionLifetime returns the configured server-side cap for non-persistent sessions.
func (c Config) SessionLifetime() time.Duration {
	if c.SessionLifetimeHours <= 0 {
		return 24 * time.Hour
	}
	return time.Duration(c.SessionLifetimeHours) * time.Hour
}

// SessionRememberLifetime returns the configured lifetime for persistent sessions.
func (c Config) SessionRememberLifetime() time.Duration {
	if c.SessionRememberLifetimeHours <= 0 {
		return 720 * time.Hour
	}
	return time.Duration(c.SessionRememberLifetimeHours) * time.Hour
}

// IsProduction reports whether the server is running in production mode.
func (c Config) IsProduction() bool {
	return c.AppEnv == "production"
}
