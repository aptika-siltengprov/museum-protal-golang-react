package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mapGetenv(values map[string]string) func(string) string {
	return func(key string) string {
		return values[key]
	}
}

func TestParseConfig_DefaultsFromEnv(t *testing.T) {
	cfg, err := parseConfig(nil, mapGetenv(map[string]string{
		"DATABASE_URL":        "postgres://localhost/museum",
		"SEED_STAFF_EMAIL":    "  ADMIN@Museum.org  ",
		"SEED_STAFF_PASSWORD": "secret",
	}))
	require.NoError(t, err)
	assert.Equal(t, seedConfig{
		databaseURL: "postgres://localhost/museum",
		email:       "admin@museum.org",
		password:    "secret",
		displayName: "Museum Administrator",
		role:        "administrator",
	}, cfg)
}

func TestParseConfig_FlagsOverrideEnvAndNormalize(t *testing.T) {
	cfg, err := parseConfig([]string{
		"-database-url", "postgres://override/museum",
		"-email", "  Curator@Museum.org ",
		"-password", "override-pass",
		"-display-name", "  Ada Lovelace  ",
		"-role", "  CURATOR ",
	}, mapGetenv(map[string]string{
		"DATABASE_URL":            "postgres://env/museum",
		"SEED_STAFF_EMAIL":        "env@museum.org",
		"SEED_STAFF_PASSWORD":     "env-pass",
		"SEED_STAFF_DISPLAY_NAME": "Env Admin",
		"SEED_STAFF_ROLE":         "editor",
	}))
	require.NoError(t, err)
	assert.Equal(t, seedConfig{
		databaseURL: "postgres://override/museum",
		email:       "curator@museum.org",
		password:    "override-pass",
		displayName: "Ada Lovelace",
		role:        "curator",
	}, cfg)
}

func TestParseConfig_UnknownFlagError(t *testing.T) {
	_, err := parseConfig([]string{"-unknown-flag"}, mapGetenv(nil))
	require.Error(t, err)
}

func TestValidate(t *testing.T) {
	valid := seedConfig{
		databaseURL: "postgres://localhost/museum",
		email:       "admin@museum.org",
		password:    "secret",
		displayName: "Museum Administrator",
		role:        "administrator",
	}
	assert.NoError(t, validate(valid))

	cases := []struct {
		name   string
		mutate func(*seedConfig)
		errMsg string
	}{
		{name: "missing database url", mutate: func(c *seedConfig) { c.databaseURL = "" }, errMsg: "DATABASE_URL is required"},
		{name: "missing email", mutate: func(c *seedConfig) { c.email = "" }, errMsg: "SEED_STAFF_EMAIL"},
		{name: "missing password", mutate: func(c *seedConfig) { c.password = "" }, errMsg: "SEED_STAFF_PASSWORD"},
		{name: "empty display name", mutate: func(c *seedConfig) { c.displayName = "" }, errMsg: "display name must not be empty"},
		{name: "empty role", mutate: func(c *seedConfig) { c.role = "" }, errMsg: "role must not be empty"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := valid
			tc.mutate(&cfg)
			err := validate(cfg)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.errMsg)
		})
	}
}
