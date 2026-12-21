package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testYAML = `
server:
  port: 9862
mysql:
  dsn: "root:root@tcp(127.0.0.1:3306)/forum?charset=utf8mb4&parseTime=True&loc=Local"
  max_open_conns: 50
  max_idle_conns: 10
redis:
  addr: "127.0.0.1:6379"
  db: 0
  password: ""
jwt:
  secret: "test-secret"
  access_ttl: "2h"
  issuer: "forum"
admin:
  username: "admin"
  password: "change-me"
log:
  level: info
  dir: ./logs
  max_size_mb: 100
  max_backups: 7
  max_age_days: 30
`

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(testYAML), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.Server.Port != 9862 {
		t.Errorf("port = %d, want 9862", cfg.Server.Port)
	}
	if cfg.MySQL.DSN == "" {
		t.Error("dsn empty")
	}
	if cfg.JWT.Secret != "test-secret" {
		t.Errorf("secret = %q", cfg.JWT.Secret)
	}
	if cfg.Admin.Username != "admin" {
		t.Errorf("admin user = %q", cfg.Admin.Username)
	}
}

func TestLoadRejectsEmptySecurityConfig(t *testing.T) {
	cases := []struct {
		name string
		yaml string
	}{
		{"empty-jwt-secret", strings.Replace(testYAML, `secret: "test-secret"`, `secret: "  "`, 1)},
		{"empty-admin", strings.Replace(testYAML, `password: "change-me"`, `password: ""`, 1)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "config.yaml")
			if err := os.WriteFile(path, []byte(tc.yaml), 0644); err != nil {
				t.Fatal(err)
			}
			if _, err := Load(path); err == nil {
				t.Fatal("Load should reject insecure config")
			}
		})
	}
}
