package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMySQLConfig(t *testing.T) {
	t.Run("production-style URL", func(t *testing.T) {
		cfg, err := MySQLConfig("mysql://gear:secret@127.0.0.1:3306/gear_checklist")
		if err != nil {
			t.Fatal(err)
		}
		if cfg.User != "gear" || cfg.Passwd != "secret" || cfg.Addr != "127.0.0.1:3306" || cfg.DBName != "gear_checklist" {
			t.Errorf("got user=%q pass=%q addr=%q db=%q", cfg.User, cfg.Passwd, cfg.Addr, cfg.DBName)
		}
		if cfg.Net != "tcp" || !cfg.ParseTime || cfg.Loc != time.UTC || cfg.TLS != nil || cfg.TLSConfig != "false" {
			t.Errorf("unexpected net/tls/time settings: %+v", cfg)
		}
	})

	t.Run("Prisma-only parameters are ignored", func(t *testing.T) {
		cfg, err := MySQLConfig("mysql://u:p@db.internal:3307/gear?connection_limit=5&pool_timeout=3&socket_timeout=10&timezone=UTC")
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Addr != "db.internal:3307" || cfg.DBName != "gear" {
			t.Errorf("addr=%q db=%q", cfg.Addr, cfg.DBName)
		}
	})

	t.Run("default port", func(t *testing.T) {
		cfg, err := MySQLConfig("mysql://u:p@localhost/db")
		if err != nil || cfg.Addr != "localhost:3306" {
			t.Fatalf("addr=%q err=%v", cfg.Addr, err)
		}
	})

	t.Run("percent-encoded credentials and name", func(t *testing.T) {
		cfg, err := MySQLConfig("mysql://ge%40ar:p%40ss%3Aw%2Frd@localhost:3306/gear%20db")
		if err != nil || cfg.User != "ge@ar" || cfg.Passwd != "p@ss:w/rd" || cfg.DBName != "gear db" {
			t.Fatalf("user=%q pass=%q db=%q err=%v", cfg.User, cfg.Passwd, cfg.DBName, err)
		}
	})

	t.Run("IPv6 host", func(t *testing.T) {
		cfg, err := MySQLConfig("mysql://u:p@[::1]:3306/db")
		if err != nil || cfg.Addr != "[::1]:3306" {
			t.Fatalf("addr=%q err=%v", cfg.Addr, err)
		}
	})

	t.Run("no password", func(t *testing.T) {
		cfg, err := MySQLConfig("mysql://u@localhost/db")
		if err != nil || cfg.User != "u" || cfg.Passwd != "" {
			t.Fatalf("user=%q pass=%q err=%v", cfg.User, cfg.Passwd, err)
		}
	})

	bad := map[string]string{
		"mysql://u:p@h/db?sslmode=whatever":       "sslmode",
		"mysql://u:p@h/db?timezone=Asia/Shanghai": "timezone",
		"postgres://u:p@h/db":                     "mysql://",
		"mysql://u:p@localhost":                   "数据库名",
		"mysql://u:p@localhost/a/b":               "数据库名",
		"mysql://u:p@localhost:abc/db":            "格式",
		"mysql://u:p@[::1/db":                     "格式",
		"://missing":                              "格式",
	}
	for url, want := range bad {
		if _, err := MySQLConfig(url); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("MySQLConfig(%q) error = %v, want one mentioning %q", url, err, want)
		}
	}
}

func TestLoad(t *testing.T) {
	t.Chdir(t.TempDir())
	keys := []string{"PORT", "DATABASE_URL", "JWT_SECRET"}
	for _, key := range keys {
		t.Setenv(key, "")
	}

	unset := func() {
		for _, key := range keys {
			os.Unsetenv(key)
		}
	}
	unset()

	set := func(port, url, secret string) {
		t.Setenv("PORT", port)
		t.Setenv("DATABASE_URL", url)
		t.Setenv("JWT_SECRET", secret)
	}

	t.Run("reads the three variables", func(t *testing.T) {
		set("3002", "mysql://u:p@localhost/db", "s3cret")
		cfg, err := Load()
		if err != nil || cfg.Port != "3002" || cfg.DatabaseURL != "mysql://u:p@localhost/db" || cfg.JWTSecret != "s3cret" {
			t.Fatalf("cfg=%+v err=%v", cfg, err)
		}
	})

	t.Run("PORT defaults to 3001", func(t *testing.T) {
		set("", "mysql://u:p@localhost/db", "s3cret")
		cfg, err := Load()
		if err != nil || cfg.Port != DefaultPort {
			t.Fatalf("port=%q err=%v", cfg.Port, err)
		}
	})

	t.Run("missing or invalid values fail loudly", func(t *testing.T) {
		for _, c := range []struct{ port, url, secret, want string }{
			{"3001", "", "s", "DATABASE_URL"},
			{"3001", "mysql://u@h/db", "", "JWT_SECRET"},
			{"abc", "mysql://u@h/db", "s", "PORT"},
			{"70000", "mysql://u@h/db", "s", "PORT"},
		} {
			set(c.port, c.url, c.secret)
			if _, err := Load(); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Load(%q,%q) error = %v, want one mentioning %q", c.port, c.url, err, c.want)
			}
		}
	})

	t.Run(".env supplies values, the environment wins over it", func(t *testing.T) {
		env := "PORT=3003\nDATABASE_URL=\"mysql://file:file@localhost/filedb\"\nJWT_SECRET='from file'\n"
		if err := os.WriteFile(filepath.Join(".", ".env"), []byte(env), 0o600); err != nil {
			t.Fatal(err)
		}
		unset()
		cfg, err := Load()
		if err != nil || cfg.Port != "3003" || cfg.DatabaseURL != "mysql://file:file@localhost/filedb" || cfg.JWTSecret != "from file" {
			t.Fatalf("from .env: cfg=%+v err=%v", cfg, err)
		}
		t.Setenv("PORT", "3004")
		cfg, err = Load()
		if err != nil || cfg.Port != "3004" || cfg.DatabaseURL != "mysql://file:file@localhost/filedb" {
			t.Fatalf("env override: cfg=%+v err=%v", cfg, err)
		}
	})
}
