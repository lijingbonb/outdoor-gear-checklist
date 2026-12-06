package db

import (
	"reflect"
	"strings"
	"testing"
)

func TestSplitStatements(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"empty", "", nil},
		{"only whitespace and semicolons", " ; \n;\t", nil},
		{"two statements", "SELECT 1;\nSELECT 2;", []string{"SELECT 1", "SELECT 2"}},
		{"trailing statement without semicolon", "SELECT 1;\nSELECT 2", []string{"SELECT 1", "SELECT 2"}},
		{"semicolon inside single quotes", "INSERT INTO t VALUES ('a;b');", []string{"INSERT INTO t VALUES ('a;b')"}},
		{"semicolon inside double quotes", `INSERT INTO t VALUES ("a;b");`, []string{`INSERT INTO t VALUES ("a;b")`}},
		{"semicolon inside backticks", "INSERT INTO `a;b` VALUES (1);", []string{"INSERT INTO `a;b` VALUES (1)"}},
		{"doubled quote inside string", "INSERT INTO t VALUES ('it''s;fine');", []string{"INSERT INTO t VALUES ('it''s;fine')"}},
		{"backslash-escaped quote", `INSERT INTO t VALUES ('it\'s;fine');`, []string{`INSERT INTO t VALUES ('it\'s;fine')`}},
		{"line comments", "SELECT 1; -- trailing; comment\n-- whole; line\nSELECT 2;\n# hash; comment\nSELECT 3", []string{"SELECT 1", "SELECT 2", "SELECT 3"}},
		{"block comments", "/* leading; comment */ SELECT 1 /* inner; */;", []string{"SELECT 1"}},
		{"unterminated block comment", "SELECT 1; /* never; closed", []string{"SELECT 1"}},
		{"unterminated string keeps the rest", "SELECT 'abc;", []string{"SELECT 'abc;"}},
		{"DDL like the real migration", "-- CreateTable\nCREATE TABLE `User` (\n  `id` VARCHAR(191) NOT NULL,\n  `name` VARCHAR(191) NOT NULL DEFAULT 'x;y'\n);\n\n-- AddForeignKey\nALTER TABLE `Project` ADD CONSTRAINT `Project_userId_fkey` FOREIGN KEY (`userId`) REFERENCES `User`(`id`) ON DELETE CASCADE;",
			[]string{
				"CREATE TABLE `User` (\n  `id` VARCHAR(191) NOT NULL,\n  `name` VARCHAR(191) NOT NULL DEFAULT 'x;y'\n)",
				"ALTER TABLE `Project` ADD CONSTRAINT `Project_userId_fkey` FOREIGN KEY (`userId`) REFERENCES `User`(`id`) ON DELETE CASCADE",
			}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := splitStatements(c.in)
			if len(got) == 0 && len(c.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestLoadMigrations(t *testing.T) {
	migrations, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	if len(migrations) != 1 || migrations[0].version != 1 || migrations[0].name != "init" {
		t.Fatalf("got %d migrations, first = %+v", len(migrations), migrations)
	}

	if len(migrations[0].statements) != 9 {
		t.Fatalf("0001_init has %d statements, want 9:\n%s", len(migrations[0].statements), strings.Join(migrations[0].statements, "\n---\n"))
	}
	for _, table := range RequiredTables {
		if !strings.Contains(strings.Join(migrations[0].statements, "\n"), "CREATE TABLE `"+table+"`") {
			t.Errorf("0001_init does not create table %s", table)
		}
	}
}
