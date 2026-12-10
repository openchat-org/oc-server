package config

import (
	"reflect"
	"testing"
	"time"

	pkgconfig "github.com/openchat-org/oc-server/pkg/config"
)

func TestLoadConfig(t *testing.T) {
	cfg, err := pkgconfig.Load[Config]("../../../config/tenant.yaml")
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	t.Run("Server", func(t *testing.T) {
		want := ServerConfig{
			Host:           "0.0.0.0",
			Port:           9001,
			ReadTimeout:    60 * time.Second,
			WriteTimeout:   60 * time.Second,
			IdleTimeout:    120 * time.Second,
			MaxHeaderBytes: 1048576,
			MaxBodyBytes:   10485760,
			TLS: TLSConfig{
				Enabled:  false,
				CertFile: "",
				KeyFile:  "",
			},
		}
		if cfg.Server != want {
			t.Errorf("unexpected server: got %+v, want %+v", cfg.Server, want)
		}
	})

	t.Run("JWT", func(t *testing.T) {
		want := JWTConfig{
			AccessSecret:  "oc-access-secret",
			RefreshSecret: "oc-refresh-secret",
			AccessExpire:  10 * time.Minute,
			RefreshExpire: 24 * time.Hour,
			Issuer:        "oc",
		}
		if cfg.JWT != want {
			t.Errorf("unexpected jwt: got %+v, want %+v", cfg.JWT, want)
		}
	})

	t.Run("Database", func(t *testing.T) {
		want := PostgresConfig{
			Hosts: []HostConfig{
				{
					Host:     "127.0.0.1",
					Port:     3306,
					IsMaster: true,
				},
			},
			User:            "postgres",
			Password:        "123456",
			DBName:          "openchat",
			MaxOpenConns:    100,
			MaxIdleConns:    50,
			ConnMaxLifetime: 1 * time.Hour,
			ConnMaxIdleTime: 20 * time.Minute,
			ReadTimeout:     30 * time.Second,
			WriteTimeout:    30 * time.Second,
		}
		if !reflect.DeepEqual(cfg.Postgres, want) {
			t.Errorf("unexpected database: got %+v, want %+v", cfg.Postgres, want)
		}
	})

	t.Run("Redis", func(t *testing.T) {
		want := RedisConfig{
			Addrs:        []string{"127.0.0.1:6379"},
			DB:           0,
			PoolSize:     100,
			DialTimeout:  5 * time.Second,
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 10 * time.Second,
		}
		if !reflect.DeepEqual(cfg.Redis, want) {
			t.Errorf("unexpected redis: got %+v, want %+v", cfg.Redis, want)
		}
	})
}

func TestLoadConfigInvalidPath(t *testing.T) {
	if _, err := pkgconfig.Load[Config](""); err == nil {
		t.Fatal("expected error for empty path, got nil")
	}

	if _, err := pkgconfig.Load[Config]("not_exist.yaml"); err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}
