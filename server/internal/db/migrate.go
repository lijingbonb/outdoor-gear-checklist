package db

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

const migrationsTable = "schema_migrations"

type migration struct {
	version    int
	name       string
	statements []string
}

func Migrate(ctx context.Context, database *sql.DB, log *slog.Logger) error {
	migrations, err := loadMigrations()
	if err != nil {
		return err
	}
	conn, err := database.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	_, err = conn.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS `"+migrationsTable+"` ("+
		"`version` INT NOT NULL, `name` VARCHAR(255) NOT NULL, `applied_at` DATETIME(3) NOT NULL, "+
		"PRIMARY KEY (`version`))")
	if err != nil {
		return fmt.Errorf("创建 %s 表失败: %w", migrationsTable, err)
	}

	applied, err := appliedVersions(ctx, conn)
	if err != nil {
		return err
	}
	if len(applied) == 0 {
		missing, err := missingTables(ctx, conn)
		if err != nil {
			return err
		}
		switch {
		case len(missing) == 0:
			first := migrations[0]
			if err := recordMigration(ctx, conn, first); err != nil {
				return err
			}
			applied[first.version] = true
			log.Info("数据库已有所需的表，记为版本 1，现有表未改动", "migration", first.name)
		case len(missing) < len(RequiredTables):
			return fmt.Errorf("数据库结构不完整：缺少表 %s，其余表却已存在，请人工检查后再迁移", strings.Join(missing, "、"))
		}
	}

	for _, m := range migrations {
		if applied[m.version] {
			continue
		}
		for i, statement := range m.statements {
			if _, err := conn.ExecContext(ctx, statement); err != nil {
				return fmt.Errorf("迁移 %s 的第 %d 条语句失败: %w", m.name, i+1, err)
			}
		}
		if err := recordMigration(ctx, conn, m); err != nil {
			return err
		}
		log.Info("已应用迁移", "migration", m.name, "statements", len(m.statements))
	}

	missing, err := missingTables(ctx, conn)
	if err != nil {
		return err
	}
	if len(missing) > 0 {
		return fmt.Errorf("迁移结束后仍缺少表 %s", strings.Join(missing, "、"))
	}
	return nil
}

func recordMigration(ctx context.Context, conn *sql.Conn, m migration) error {
	_, err := conn.ExecContext(ctx, "INSERT INTO `"+migrationsTable+"` (`version`, `name`, `applied_at`) VALUES (?, ?, ?)",
		m.version, m.name, time.Now().UTC().Truncate(time.Millisecond))
	if err != nil {
		return fmt.Errorf("记录迁移 %s 失败: %w", m.name, err)
	}
	return nil
}

func appliedVersions(ctx context.Context, conn *sql.Conn) (map[int]bool, error) {
	rows, err := conn.QueryContext(ctx, "SELECT `version` FROM `"+migrationsTable+"`")
	if err != nil {
		return nil, fmt.Errorf("读取 %s 失败: %w", migrationsTable, err)
	}
	defer rows.Close()
	applied := map[int]bool{}
	for rows.Next() {
		var version int
		if err := rows.Scan(&version); err != nil {
			return nil, err
		}
		applied[version] = true
	}
	return applied, rows.Err()
}

func loadMigrations() ([]migration, error) {
	entries, err := fs.ReadDir(migrationFS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("读取嵌入的迁移文件失败: %w", err)
	}
	var migrations []migration
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		number, name, ok := strings.Cut(strings.TrimSuffix(entry.Name(), ".sql"), "_")
		version, convErr := strconv.Atoi(number)
		if !ok || convErr != nil {
			return nil, fmt.Errorf("迁移文件 %q 的名字应为 NNNN_名称.sql", entry.Name())
		}
		content, err := migrationFS.ReadFile("migrations/" + entry.Name())
		if err != nil {
			return nil, err
		}
		statements := splitStatements(string(content))
		if len(statements) == 0 {
			return nil, fmt.Errorf("迁移文件 %q 里没有语句", entry.Name())
		}
		migrations = append(migrations, migration{version: version, name: name, statements: statements})
	}
	if len(migrations) == 0 {
		return nil, fmt.Errorf("没有嵌入任何迁移文件")
	}
	sort.Slice(migrations, func(i, j int) bool { return migrations[i].version < migrations[j].version })
	for i, m := range migrations {
		if m.version != i+1 {
			return nil, fmt.Errorf("迁移文件的编号应为 1, 2, 3… 且不重复，当前第 %d 个的编号是 %d", i+1, m.version)
		}
	}
	return migrations, nil
}

func splitStatements(script string) []string {
	var statements []string
	var current strings.Builder
	flush := func() {
		if statement := strings.TrimSpace(current.String()); statement != "" {
			statements = append(statements, statement)
		}
		current.Reset()
	}

	for i := 0; i < len(script); {
		c := script[i]
		switch {
		case c == '\'' || c == '"' || c == '`':

			current.WriteByte(c)
			i++
			for i < len(script) {
				if script[i] == '\\' && c != '`' && i+1 < len(script) {
					current.WriteString(script[i : i+2])
					i += 2
					continue
				}
				current.WriteByte(script[i])
				i++
				if script[i-1] == byte(c) {
					if i < len(script) && script[i] == c {
						current.WriteByte(c)
						i++
						continue
					}
					break
				}
			}
		case c == '-' && strings.HasPrefix(script[i:], "--"):
			for i < len(script) && script[i] != '\n' {
				i++
			}
		case c == '#':
			for i < len(script) && script[i] != '\n' {
				i++
			}
		case c == '/' && strings.HasPrefix(script[i:], "/*"):
			end := strings.Index(script[i+2:], "*/")
			if end < 0 {
				i = len(script)
			} else {
				i += 2 + end + 2
			}
		case c == ';':
			flush()
			i++
		default:
			current.WriteByte(c)
			i++
		}
	}
	flush()
	return statements
}
