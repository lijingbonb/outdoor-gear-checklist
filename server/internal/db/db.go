package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

var RequiredTables = []string{"User", "Project", "Category", "Equipment", "LibraryItem"}

func Open(ctx context.Context, cfg *mysql.Config) (*sql.DB, error) {
	connector, err := mysql.NewConnector(cfg)
	if err != nil {
		return nil, fmt.Errorf("数据库配置无效: %w", err)
	}
	database := sql.OpenDB(connector)
	database.SetMaxOpenConns(10)
	database.SetMaxIdleConns(10)
	database.SetConnMaxLifetime(time.Hour)

	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := database.PingContext(pingCtx); err != nil {
		database.Close()
		return nil, fmt.Errorf("连不上数据库 %s/%s: %w", cfg.Addr, cfg.DBName, err)
	}
	return database, nil
}

func CheckSchema(ctx context.Context, database *sql.DB) error {
	missing, err := missingTables(ctx, database)
	if err != nil {
		return err
	}
	if len(missing) > 0 {
		return fmt.Errorf("数据库里缺少表 %s，请先执行 gear-api migrate", strings.Join(missing, "、"))
	}
	return nil
}

type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func missingTables(ctx context.Context, q querier) ([]string, error) {
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(RequiredTables)), ",")
	args := make([]any, len(RequiredTables))
	for i, name := range RequiredTables {
		args[i] = name
	}
	rows, err := q.QueryContext(ctx,
		"SELECT `TABLE_NAME`, @@lower_case_table_names FROM information_schema.`TABLES` WHERE `TABLE_SCHEMA` = DATABASE() AND `TABLE_NAME` IN ("+placeholders+")",
		args...)
	if err != nil {
		return nil, fmt.Errorf("读取数据库结构失败: %w", err)
	}
	defer rows.Close()

	found := map[string]bool{}
	foldNames := false
	for rows.Next() {
		var name string
		var lowerCaseTableNames int
		if err := rows.Scan(&name, &lowerCaseTableNames); err != nil {
			return nil, err
		}

		foldNames = lowerCaseTableNames != 0
		if foldNames {
			name = strings.ToLower(name)
		}
		found[name] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var missing []string
	for _, name := range RequiredTables {
		key := name
		if foldNames {
			key = strings.ToLower(key)
		}
		if !found[key] {
			missing = append(missing, name)
		}
	}
	return missing, nil
}
