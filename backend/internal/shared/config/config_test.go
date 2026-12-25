package config

import (
	"os"
	"testing"
)

func TestLoadBuildsDatabaseURLFromDiscreteVars(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DB_HOST", "postgres")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_USER", "hercules")
	t.Setenv("DB_PASS", "p@ss/w#rd:123!")
	t.Setenv("DB_NAME", "hercules_prod")
	t.Setenv("DB_SSLMODE", "require")

	cfg := Load()
	want := "postgres://hercules:p%40ss%2Fw%23rd%3A123%21@postgres:5432/hercules_prod?sslmode=require"
	if cfg.DatabaseURL != want {
		t.Fatalf("got DatabaseURL=%q, want %q", cfg.DatabaseURL, want)
	}
}

func TestLoadAcceptsDBPasswordAlias(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DB_HOST", "db.internal")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_USER", "app")
	t.Setenv("DB_PASS", "")
	t.Setenv("DB_PASSWORD", "secret123")
	t.Setenv("DB_NAME", "hercules")
	t.Setenv("DB_SSLMODE", "disable")

	cfg := Load()
	want := "postgres://app:secret123@db.internal:5433/hercules?sslmode=disable"
	if cfg.DatabaseURL != want {
		t.Fatalf("got DatabaseURL=%q, want %q", cfg.DatabaseURL, want)
	}
}

func TestLoadRespectsExplicitDatabaseURLOverride(t *testing.T) {
	explicit := "postgres://custom:pw@127.0.0.1:5439/testdb?sslmode=disable"
	t.Setenv("DATABASE_URL", explicit)

	cfg := Load()
	if cfg.DatabaseURL != explicit {
		t.Fatalf("got DatabaseURL=%q, want %q", cfg.DatabaseURL, explicit)
	}
}

func TestLoadObservabilityDefaultsAndOverrides(t *testing.T) {
	for _, key := range []string{"LOG_FORMAT", "LOG_LEVEL", "METRICS_TOKEN"} {
		oldVal, existed := os.LookupEnv(key)
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}
		t.Cleanup(func() {
			if existed {
				_ = os.Setenv(key, oldVal)
			} else {
				_ = os.Unsetenv(key)
			}
		})
	}

	cfg := Load()
	if cfg.LogFormat != "json" || cfg.LogLevel != "info" || cfg.MetricsToken != "" {
		t.Fatalf("unexpected observability defaults: format=%q level=%q token=%q", cfg.LogFormat, cfg.LogLevel, cfg.MetricsToken)
	}

	t.Setenv("LOG_FORMAT", "text")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("METRICS_TOKEN", "obs-secret-token")
	cfg = Load()
	if cfg.LogFormat != "text" || cfg.LogLevel != "debug" || cfg.MetricsToken != "obs-secret-token" {
		t.Fatalf("unexpected observability overrides: format=%q level=%q token=%q", cfg.LogFormat, cfg.LogLevel, cfg.MetricsToken)
	}
}
