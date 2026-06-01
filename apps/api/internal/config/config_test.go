package config

import "testing"

func TestLoadUsesDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("APP_PORT", "")
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_PORT", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "")
	t.Setenv("REDIS_ADDR", "")
	t.Setenv("REDIS_PASSWORD", "")
	t.Setenv("REDIS_DB", "")

	cfg := Load()

	if cfg.AppEnv != "development" {
		t.Fatalf("expected default APP_ENV development, got %q", cfg.AppEnv)
	}
	if cfg.AppPort != "8080" {
		t.Fatalf("expected default APP_PORT 8080, got %q", cfg.AppPort)
	}
	if cfg.DBHost != "localhost" {
		t.Fatalf("expected default DB_HOST localhost, got %q", cfg.DBHost)
	}
	if cfg.RedisAddr != "localhost:6379" {
		t.Fatalf("expected default REDIS_ADDR localhost:6379, got %q", cfg.RedisAddr)
	}
	if cfg.RedisDB != 0 {
		t.Fatalf("expected default REDIS_DB 0, got %d", cfg.RedisDB)
	}
}

func TestLoadUsesEnvironment(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("APP_PORT", "9090")
	t.Setenv("DB_HOST", "db")
	t.Setenv("DB_PORT", "3307")
	t.Setenv("DB_USER", "user")
	t.Setenv("DB_PASSWORD", "password")
	t.Setenv("DB_NAME", "database")
	t.Setenv("REDIS_ADDR", "redis:6380")
	t.Setenv("REDIS_PASSWORD", "secret")
	t.Setenv("REDIS_DB", "2")

	cfg := Load()

	if cfg.AppEnv != "test" {
		t.Fatalf("expected APP_ENV test, got %q", cfg.AppEnv)
	}
	if cfg.AppPort != "9090" {
		t.Fatalf("expected APP_PORT 9090, got %q", cfg.AppPort)
	}
	if cfg.DBHost != "db" || cfg.DBPort != "3307" || cfg.DBUser != "user" || cfg.DBPassword != "password" || cfg.DBName != "database" {
		t.Fatalf("database config did not load from environment: %+v", cfg)
	}
	if cfg.RedisAddr != "redis:6380" || cfg.RedisPassword != "secret" || cfg.RedisDB != 2 {
		t.Fatalf("redis config did not load from environment: %+v", cfg)
	}
}

func TestLoadFallsBackOnInvalidRedisDB(t *testing.T) {
	t.Setenv("REDIS_DB", "not-a-number")

	cfg := Load()

	if cfg.RedisDB != 0 {
		t.Fatalf("expected invalid REDIS_DB to fall back to 0, got %d", cfg.RedisDB)
	}
}
