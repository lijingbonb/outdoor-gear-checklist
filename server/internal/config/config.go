package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
}

const DefaultPort = "3001"

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("读取 .env 失败: %w", err)
	}
	cfg := &Config{
		Port:        strings.TrimSpace(os.Getenv("PORT")),
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
		JWTSecret:   os.Getenv("JWT_SECRET"),
	}
	if cfg.Port == "" {
		cfg.Port = DefaultPort
	}
	if n, err := strconv.Atoi(cfg.Port); err != nil || n < 1 || n > 65535 {
		return nil, fmt.Errorf("PORT 配置无效：%q（应为 1–65535 的端口号）", cfg.Port)
	}
	if cfg.DatabaseURL == "" {
		return nil, errors.New("缺少 DATABASE_URL 配置（数据库连接串，例如 mysql://用户:密码@127.0.0.1:3306/gear_checklist）")
	}
	if cfg.JWTSecret == "" {
		return nil, errors.New("缺少 JWT_SECRET 配置（签发登录凭证用的密钥）")
	}
	return cfg, nil
}

func MySQLConfig(databaseURL string) (*mysql.Config, error) {
	const usage = "DATABASE_URL 格式不正确，应形如 mysql://用户:密码@主机:3306/数据库名"

	u, err := url.Parse(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("%s（%v）", usage, err)
	}
	if u.Opaque != "" || !strings.EqualFold(u.Scheme, "mysql") {
		return nil, errors.New(usage)
	}
	name := strings.TrimPrefix(u.Path, "/")
	if name == "" || strings.Contains(name, "/") {
		return nil, errors.New(usage)
	}
	port := u.Port()
	if port == "" {
		port = "3306"
	}
	if _, err := strconv.Atoi(port); err != nil {
		return nil, fmt.Errorf("DATABASE_URL 里的端口无效：%q", port)
	}
	password, _ := u.User.Password()

	cfg := mysql.NewConfig()
	cfg.User = u.User.Username()
	cfg.Passwd = password
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(u.Hostname(), port)
	cfg.DBName = name
	cfg.Timeout = 10 * time.Second

	cfg.ReadTimeout = 30 * time.Second
	cfg.WriteTimeout = 30 * time.Second

	cfg.ParseTime = true
	cfg.Loc = time.UTC
	query := u.Query()

	if tz := query.Get("timezone"); tz != "" && !isUTC(tz) {
		return nil, fmt.Errorf("DATABASE_URL 里的 timezone=%q 暂不支持：本服务按 UTC 读写时间", tz)
	}
	if err := applyTLS(cfg, query, u.Hostname()); err != nil {
		return nil, err
	}
	return cfg, nil
}

func isUTC(tz string) bool {
	switch strings.ToUpper(tz) {
	case "UTC", "Z", "GMT", "ETC/UTC", "ETC/GMT", "+00:00", "+0000", "-00:00", "-0000", "0":
		return true
	}
	return false
}
