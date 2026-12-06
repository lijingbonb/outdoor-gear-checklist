//go:build integration

package api_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"gear-checklist-api/internal/api"
	"gear-checklist-api/internal/auth"
	"gear-checklist-api/internal/config"
	"gear-checklist-api/internal/db"
	"gear-checklist-api/internal/store"
)

const (
	testSecret = "integration-test-secret"
	password   = "password123"
)

var (
	baseURL  string
	database *sql.DB
)

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	databaseURL := os.Getenv("GEAR_TEST_DATABASE_URL")
	if databaseURL == "" {
		fmt.Fprintln(os.Stderr, "GEAR_TEST_DATABASE_URL is required when running with -tags=integration")
		return 1
	}
	cfg, err := config.MySQLConfig(databaseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if !strings.Contains(strings.ToLower(cfg.DBName), "test") {
		fmt.Fprintf(os.Stderr, "refusing to run: database %q does not look like a test database\n", cfg.DBName)
		return 1
	}

	ctx := context.Background()
	database, err = db.Open(ctx, cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer database.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if db.CheckSchema(ctx, database) != nil {
		if err := db.Migrate(ctx, database, logger); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	if err := emptyTables(ctx, database); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	server := httptest.NewServer(api.New(store.New(database), auth.NewTokens(testSecret), logger).Routes())
	defer server.Close()
	baseURL = server.URL
	return m.Run()
}

func emptyTables(ctx context.Context, database *sql.DB) error {
	conn, err := database.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	statements := []string{"SET FOREIGN_KEY_CHECKS = 0"}
	for _, table := range []string{"Equipment", "Category", "LibraryItem", "Project", "User"} {
		statements = append(statements, "TRUNCATE TABLE "+table)
	}
	statements = append(statements, "SET FOREIGN_KEY_CHECKS = 1")
	for _, statement := range statements {
		if _, err := conn.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("%s: %w", statement, err)
		}
	}
	return nil
}

type result struct {
	status int
	body   map[string]any
	raw    string
}

func call(t testing.TB, method, path, token, body string) result {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, baseURL+path, reader)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := result{status: res.StatusCode, raw: string(raw), body: map[string]any{}}
	_ = json.Unmarshal(raw, &out.body)
	return out
}

func signUp(t testing.TB, email string) (token, id string) {
	t.Helper()
	res := call(t, "POST", "/api/auth/register", "", `{"email":"`+email+`","password":"`+password+`"}`)
	if res.status != http.StatusCreated {
		t.Fatalf("register %s: %d %s", email, res.status, res.raw)
	}
	return text(res.body["token"]), text(res.body["user"].(map[string]any)["id"])
}

func pull(t testing.TB, token string) map[string]any {
	t.Helper()
	res := call(t, "GET", "/api/sync", token, "")
	if res.status != http.StatusOK {
		t.Fatalf("pull: %d %s", res.status, res.raw)
	}
	return res.body
}

func push(t testing.TB, token, body string) result {
	t.Helper()
	res := call(t, "POST", "/api/sync", token, body)
	if res.status != http.StatusOK {
		t.Fatalf("push: %d %s", res.status, res.raw)
	}
	return res
}

func del(t testing.TB, token, body string) {
	t.Helper()
	res := call(t, "POST", "/api/sync/delete", token, body)
	if res.status != http.StatusOK {
		t.Fatalf("delete: %d %s", res.status, res.raw)
	}
}

func rows(data map[string]any, key string) []map[string]any {
	list, _ := data[key].([]any)
	out := make([]map[string]any, 0, len(list))
	for _, item := range list {
		if m, ok := item.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func ids(items []map[string]any) []string {
	out := make([]string, len(items))
	for i, item := range items {
		out[i] = text(item["id"])
	}
	return out
}

func row(items []map[string]any, id string) map[string]any {
	for _, item := range items {
		if item["id"] == id {
			return item
		}
	}
	return nil
}

func text(v any) string {
	s, _ := v.(string)
	return s
}

func requireIDs(t testing.TB, what string, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func scalar(t testing.TB, query string, args ...any) sql.NullString {
	t.Helper()
	var out sql.NullString
	if err := database.QueryRowContext(context.Background(), query, args...).Scan(&out); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return out
}

func timeValue(t testing.TB, query string, args ...any) sql.NullTime {
	t.Helper()
	var out sql.NullTime
	if err := database.QueryRowContext(context.Background(), query, args...).Scan(&out); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return out
}

func countRows(t testing.TB) int {
	t.Helper()
	total := 0
	for _, table := range []string{"User", "Project", "Category", "Equipment", "LibraryItem"} {
		var n int
		if err := database.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		total += n
	}
	return total
}

func TestRegisterAndLogin(t *testing.T) {
	token, id := signUp(t, "alice@example.com")

	res := call(t, "POST", "/api/auth/register", "", `{"email":"alice@example.com","password":"`+password+`"}`)
	if res.status != http.StatusConflict || res.body["error"] != "该邮箱已注册" {
		t.Errorf("duplicate register: %d %s", res.status, res.raw)
	}

	for _, body := range []string{
		`{"email":"alice@example.com","password":"wrong-password"}`,
		`{"email":"nobody@example.com","password":"` + password + `"}`,
	} {
		if res := call(t, "POST", "/api/auth/login", "", body); res.status != http.StatusUnauthorized || res.body["error"] != "邮箱或密码错误" {
			t.Errorf("login %s: %d %s", body, res.status, res.raw)
		}
	}
	res = call(t, "POST", "/api/auth/login", "", `{"email":"alice@example.com","password":"`+password+`"}`)
	if res.status != http.StatusOK {
		t.Fatalf("login: %d %s", res.status, res.raw)
	}
	if who, err := auth.NewTokens(testSecret).Verify(text(res.body["token"])); err != nil || who != id {
		t.Errorf("token verifies to %q, %v", who, err)
	}
	if _, err := auth.NewTokens("another-secret").Verify(token); err == nil {
		t.Error("a token signed with another secret was accepted")
	}

	if !auth.VerifyPassword(scalar(t, "SELECT password FROM User WHERE id = ?", id).String, password) {
		t.Error("the stored hash does not verify against the password")
	}
	if len(id) != 36 || id[14] != '4' {
		t.Errorf("id = %q, want a UUID v4", id)
	}
	var createdAt time.Time
	if err := database.QueryRow("SELECT createdAt FROM User WHERE id = ?", id).Scan(&createdAt); err != nil {
		t.Fatal(err)
	}
	if d := time.Since(createdAt); d < -time.Minute || d > 5*time.Minute {
		t.Errorf("createdAt = %s, %v from now: the server clock or the time zone is off", createdAt, d)
	}

	if res := call(t, "GET", "/api/sync", token, ""); res.raw != `{"projects":[],"categories":[],"equipment":[],"library":[]}` {
		t.Errorf("fresh account pulls %s", res.raw)
	}
}

func TestLastWriteWins(t *testing.T) {
	token, id := signUp(t, "lww@example.com")
	push(t, token, `{
	  "projects":  [{"id":"w-p1","name":"初版","createdAt":"2026-01-01T00:00:00.000Z","updatedAt":"2026-01-01T00:00:00.000Z"}],
	  "categories":[{"id":"w-c1","projectId":"w-p1","parentId":null,"name":"睡眠","updatedAt":"2026-01-01T00:00:00.000Z"}],
	  "equipment":[{"id":"w-e1","projectId":"w-p1","categoryId":"w-c1","name":"帐篷","weight":1.5,"price":0,"notes":"旧备注","updatedAt":"2026-01-01T00:00:00.000Z"}],
	  "library":  [{"id":"w-l1","name":"炉头","updatedAt":"2026-01-01T00:00:00.000Z"}]}`)

	initial := `{"projects":[{"id":"w-p1","userId":"` + id + `","name":"初版","createdAt":"2026-01-01T00:00:00.000Z","updatedAt":"2026-01-01T00:00:00.000Z","deletedAt":null}],` +
		`"categories":[{"id":"w-c1","projectId":"w-p1","parentId":null,"name":"睡眠","updatedAt":"2026-01-01T00:00:00.000Z","deletedAt":null}],` +
		`"equipment":[{"id":"w-e1","projectId":"w-p1","categoryId":"w-c1","name":"帐篷","weight":1.5,"price":0,"notes":"旧备注","updatedAt":"2026-01-01T00:00:00.000Z","deletedAt":null}],` +
		`"library":[{"id":"w-l1","userId":"` + id + `","name":"炉头","weight":null,"price":null,"notes":null,"updatedAt":"2026-01-01T00:00:00.000Z","deletedAt":null}]}`
	if got := call(t, "GET", "/api/sync", token, "").raw; got != initial {
		t.Fatalf("after the first push:\n got %s\nwant %s", got, initial)
	}

	push(t, token, `{
	  "projects":  [{"id":"w-p1","name":"OLDER","updatedAt":"2025-12-31T23:59:59.999Z"}],
	  "categories":[{"id":"w-c1","projectId":"w-p1","name":"OLDER","updatedAt":"2025-12-31T23:59:59.999Z"}],
	  "equipment":[{"id":"w-e1","projectId":"w-p1","name":"OLDER","weight":9,"updatedAt":"2025-12-31T23:59:59.999Z"}],
	  "library":  [{"id":"w-l1","name":"OLDER","updatedAt":"2025-12-31T23:59:59.999Z"}]}`)
	if got := call(t, "GET", "/api/sync", token, "").raw; got != initial {
		t.Errorf("an older push changed the data:\n got %s\nwant %s", got, initial)
	}

	push(t, token, `{"projects":[{"id":"w-p1","name":"同时","updatedAt":"2026-01-01T00:00:00.000Z"}]}`)
	if name := text(row(rows(pull(t, token), "projects"), "w-p1")["name"]); name != "同时" {
		t.Errorf("an equal timestamp was ignored: name = %q", name)
	}

	push(t, token, `{
	  "projects":  [{"id":"w-p1","name":"新版","createdAt":"2099-01-01T00:00:00.000Z","updatedAt":"2026-02-01T00:00:00.000Z"}],
	  "categories":[{"id":"w-c1","projectId":"w-p1","parentId":"w-c-root","name":"睡眠系统","updatedAt":"2026-02-01T00:00:00.000Z"}],
	  "equipment":[{"id":"w-e1","projectId":"w-p1","categoryId":null,"name":"帐篷","weight":"2.5","price":null,"notes":null,"updatedAt":"2026-02-01T00:00:00.000Z"}],
	  "library":  [{"id":"w-l1","name":"炉头","weight":300,"updatedAt":"2026-02-01T00:00:00.000Z"}]}`)
	want := `{"projects":[{"id":"w-p1","userId":"` + id + `","name":"新版","createdAt":"2026-01-01T00:00:00.000Z","updatedAt":"2026-02-01T00:00:00.000Z","deletedAt":null}],` +
		`"categories":[{"id":"w-c1","projectId":"w-p1","parentId":"w-c-root","name":"睡眠系统","updatedAt":"2026-02-01T00:00:00.000Z","deletedAt":null}],` +
		`"equipment":[{"id":"w-e1","projectId":"w-p1","categoryId":null,"name":"帐篷","weight":2.5,"price":null,"notes":null,"updatedAt":"2026-02-01T00:00:00.000Z","deletedAt":null}],` +
		`"library":[{"id":"w-l1","userId":"` + id + `","name":"炉头","weight":300,"price":null,"notes":null,"updatedAt":"2026-02-01T00:00:00.000Z","deletedAt":null}]}`
	if got := call(t, "GET", "/api/sync", token, "").raw; got != want {
		t.Errorf("after the newer push:\n got %s\nwant %s", got, want)
	}
}

func TestUsersCannotTouchEachOthersData(t *testing.T) {
	alice, _ := signUp(t, "owner@example.com")
	push(t, alice, `{
	  "projects":  [{"id":"o-p1","name":"A 的项目","updatedAt":"2026-01-01T00:00:00.000Z"}],
	  "categories":[{"id":"o-c1","projectId":"o-p1","name":"A 的分类","updatedAt":"2026-01-01T00:00:00.000Z"}],
	  "equipment":[{"id":"o-e1","projectId":"o-p1","name":"A 的装备","updatedAt":"2026-01-01T00:00:00.000Z"}],
	  "library":  [{"id":"o-l1","name":"A 的收藏","updatedAt":"2026-01-01T00:00:00.000Z"}]}`)
	before := pull(t, alice)
	bob, _ := signUp(t, "intruder@example.com")

	push(t, bob, `{
	  "projects":  [{"id":"o-bp1","name":"B 的项目","updatedAt":"2026-09-01T00:00:00.000Z"},
	                {"id":"o-p1","name":"改名","updatedAt":"2026-09-01T00:00:00.000Z"}],
	  "categories":[{"id":"o-bc1","projectId":"o-bp1","name":"B 的分类","updatedAt":"2026-09-01T00:00:00.000Z"},
	                {"id":"o-c1","projectId":"o-bp1","name":"搬走","updatedAt":"2026-09-01T00:00:00.000Z"},
	                {"id":"o-bc2","projectId":"o-p1","name":"塞进 A 的项目","updatedAt":"2026-09-01T00:00:00.000Z"}],
	  "equipment": [{"id":"o-be1","projectId":"o-bp1","name":"B 的装备","updatedAt":"2026-09-01T00:00:00.000Z"},
	                {"id":"o-e1","projectId":"o-bp1","name":"搬走","updatedAt":"2026-09-01T00:00:00.000Z"}],
	  "library":  [{"id":"o-bl1","name":"B 的收藏","updatedAt":"2026-09-01T00:00:00.000Z"},
	               {"id":"o-l1","name":"改名","updatedAt":"2026-09-01T00:00:00.000Z"}]}`)

	if !equalDocs(before, pull(t, alice)) {
		t.Errorf("Bob's push changed Alice's data:\nbefore %v\nafter  %v", before, pull(t, alice))
	}
	requireIDs(t, "bob's projects", ids(rows(pull(t, bob), "projects")), "o-bp1")
	requireIDs(t, "bob's categories", ids(rows(pull(t, bob), "categories")), "o-bc1")
	requireIDs(t, "bob's equipment", ids(rows(pull(t, bob), "equipment")), "o-be1")
	requireIDs(t, "bob's library", ids(rows(pull(t, bob), "library")), "o-bl1")

	del(t, bob, `{"projects":["o-p1"],"categories":["o-c1"],"equipment":["o-e1"],"library":["o-l1"]}`)
	if !equalDocs(before, pull(t, alice)) {
		t.Errorf("Bob's delete changed Alice's data:\nbefore %v\nafter  %v", before, pull(t, alice))
	}
	bobs := pull(t, bob)
	requireIDs(t, "bob's projects after his delete", ids(rows(bobs, "projects")), "o-bp1")
	requireIDs(t, "bob's categories after his delete", ids(rows(bobs, "categories")), "o-bc1")
	requireIDs(t, "bob's equipment after his delete", ids(rows(bobs, "equipment")), "o-be1")
	requireIDs(t, "bob's library after his delete", ids(rows(bobs, "library")), "o-bl1")
}

func equalDocs(a, b map[string]any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

func TestSoftDelete(t *testing.T) {
	token, _ := signUp(t, "deleter@example.com")
	push(t, token, `{
	  "projects":  [{"id":"d-p1","name":"项目一","updatedAt":"2026-01-01T00:00:00.000Z"},
	                {"id":"d-p2","name":"项目二","updatedAt":"2026-01-01T00:00:00.000Z"}],
	  "categories":[{"id":"d-c1","projectId":"d-p1","name":"睡眠","updatedAt":"2026-01-01T00:00:00.000Z"},
	                {"id":"d-c2","projectId":"d-p1","parentId":"d-c1","name":"帐篷","updatedAt":"2026-01-01T00:00:00.000Z"},
	                {"id":"d-c3","projectId":"d-p2","name":"炊事","updatedAt":"2026-01-01T00:00:00.000Z"}],
	  "equipment":[{"id":"d-e1","projectId":"d-p1","categoryId":"d-c1","name":"睡袋","updatedAt":"2026-01-01T00:00:00.000Z"},
	               {"id":"d-e2","projectId":"d-p1","categoryId":"d-c2","name":"帐篷","updatedAt":"2026-01-01T00:00:00.000Z"},
	               {"id":"d-e3","projectId":"d-p2","categoryId":"d-c3","name":"炉头","updatedAt":"2026-01-01T00:00:00.000Z"}],
	  "library":  [{"id":"d-l1","name":"收藏一","updatedAt":"2026-01-01T00:00:00.000Z"},
	               {"id":"d-l2","name":"收藏二","updatedAt":"2026-01-01T00:00:00.000Z"}]}`)

	del(t, token, `{"categories":["d-c2","d-c1","d-c1"],"equipment":["d-e2","d-e1"]}`)
	data := pull(t, token)
	requireIDs(t, "projects", ids(rows(data, "projects")), "d-p1", "d-p2")
	requireIDs(t, "categories", ids(rows(data, "categories")), "d-c3")
	requireIDs(t, "equipment", ids(rows(data, "equipment")), "d-e3")

	push(t, token, `{"categories":[{"id":"d-c1","projectId":"d-p1","name":"复活","updatedAt":"2026-12-01T00:00:00.000Z"}],
	                 "equipment":[{"id":"d-e1","projectId":"d-p1","name":"复活","updatedAt":"2026-12-01T00:00:00.000Z"}]}`)
	requireIDs(t, "categories after re-pushing deleted rows", ids(rows(pull(t, token), "categories")), "d-c3")

	del(t, token, `{"projects":["d-p2"],"categories":["d-c3"],"equipment":["d-e3"]}`)
	del(t, token, `{"library":["d-l2"]}`)
	data = pull(t, token)
	requireIDs(t, "projects", ids(rows(data, "projects")), "d-p1")
	requireIDs(t, "categories", ids(rows(data, "categories")))
	requireIDs(t, "equipment", ids(rows(data, "equipment")))
	requireIDs(t, "library", ids(rows(data, "library")), "d-l1")
	push(t, token, `{"projects":[{"id":"d-p2","name":"复活","updatedAt":"2026-12-01T00:00:00.000Z"}]}`)
	requireIDs(t, "projects after re-pushing a deleted one", ids(rows(pull(t, token), "projects")), "d-p1")

	for _, q := range []struct{ table, id string }{
		{"Project", "d-p2"},
		{"Category", "d-c1"},
		{"Equipment", "d-e1"},
		{"LibraryItem", "d-l2"},
	} {
		when := timeValue(t, "SELECT deletedAt FROM "+q.table+" WHERE id = ?", q.id)
		if !when.Valid {
			t.Errorf("%s has no deletedAt", q.id)
			continue
		}
		if d := time.Since(when.Time); d < -time.Minute || d > 5*time.Minute {
			t.Errorf("%s: deletedAt = %s, %v from now: the time zone is off", q.id, when.Time, d)
		}
	}
	if alive := timeValue(t, "SELECT deletedAt FROM Project WHERE id = ?", "d-p1"); alive.Valid {
		t.Errorf("d-p1 was marked deleted: %s", alive.Time)
	}
}

func TestPullOrder(t *testing.T) {
	token, _ := signUp(t, "ordered@example.com")
	push(t, token, `{"projects":[{"id":"zeta","updatedAt":"2026-01-01T00:00:00.000Z"},{"id":"alpha","updatedAt":"2026-01-01T00:00:00.000Z"},
	                         {"id":"Beta","updatedAt":"2026-01-01T00:00:00.000Z"},{"id":"gamma","updatedAt":"2026-01-01T00:00:00.000Z"}],
	  "equipment":[{"id":"e-d","projectId":"zeta","updatedAt":"2026-01-01T00:00:00.000Z"},{"id":"e-a","projectId":"zeta","updatedAt":"2026-01-01T00:00:00.000Z"},
	               {"id":"e-c","projectId":"zeta","updatedAt":"2026-01-01T00:00:00.000Z"},{"id":"e-b","projectId":"zeta","updatedAt":"2026-01-01T00:00:00.000Z"}]}`)
	data := pull(t, token)

	requireIDs(t, "projects", ids(rows(data, "projects")), "alpha", "Beta", "gamma", "zeta")
	requireIDs(t, "equipment", ids(rows(data, "equipment")), "e-a", "e-b", "e-c", "e-d")
}

func TestRejectedPushWritesNothing(t *testing.T) {
	token, _ := signUp(t, "atomic@example.com")

	res := call(t, "POST", "/api/sync", token, `{"projects":[{"id":"p-ok","name":"好的"}],
	                                               "equipment":[1]}`)
	if res.status != http.StatusBadRequest || res.body["error"] != "equipment[0] 必须是一个对象" {
		t.Fatalf("rejected push: %d %s", res.status, res.raw)
	}
	if n := len(rows(pull(t, token), "projects")); n != 0 {
		t.Errorf("%d project(s) were stored by a push that was rejected", n)
	}

	tooLong := strings.Repeat("长", 200)
	res = call(t, "POST", "/api/sync", token, `{"projects":[{"id":"p-ok","name":"好的"},{"id":"p-long","name":"`+tooLong+`"}],
	                                               "library":[{"id":"l-ok","name":"好的"}]}`)
	if res.status != http.StatusInternalServerError || res.body["error"] != "服务器内部错误" {
		t.Fatalf("push MySQL rejects: %d %s", res.status, res.raw)
	}
	data := pull(t, token)
	if len(rows(data, "projects"))+len(rows(data, "library")) != 0 {
		t.Errorf("a push that failed mid-way left rows behind: %v", data)
	}

	push(t, token, `{"projects":[{"id":"p-ok","name":"好的"}],"library":[{"id":"l-ok","name":"好的"}],"equipment":[{"id":"e-bad","projectId":"p-ok","weight":1}]}`)
	requireIDs(t, "projects", ids(rows(pull(t, token), "projects")), "p-ok")
	requireIDs(t, "library", ids(rows(pull(t, token), "library")), "l-ok")
	requireIDs(t, "equipment", ids(rows(pull(t, token), "equipment")), "e-bad")
}

func TestRowsWithoutTimestampsGetTheServerClock(t *testing.T) {
	token, _ := signUp(t, "clock@example.com")
	push(t, token, `{"projects":[{"id":"k-p1","name":"没有时间"}],"library":[{"id":"k-l1","name":null}]}`)
	data := pull(t, token)
	p := row(rows(data, "projects"), "k-p1")
	for _, field := range []string{"createdAt", "updatedAt"} {
		when, err := time.Parse("2006-01-02T15:04:05.000Z", text(p[field]))
		if err != nil {
			t.Errorf("%s = %q: %v", field, p[field], err)
			continue
		}
		if d := time.Since(when); d < -time.Minute || d > 5*time.Minute {
			t.Errorf("%s = %s, %v from now", field, when, d)
		}
	}
	if text(row(rows(data, "library"), "k-l1")["name"]) != "未命名装备" {
		t.Error("a null name did not get the default")
	}
}

func TestLongIdLists(t *testing.T) {
	token, id := signUp(t, "long-lists@example.com")
	const count = 1001

	ctx := context.Background()
	stamp := time.Now().UTC().Format("2006-01-02 15:04:05.000")
	for start := 0; start < count; start += 250 {
		var values []string
		var args []any
		for i := start; i < min(start+250, count); i++ {
			values = append(values, "(?, ?, ?, NULL, NULL, NULL, ?, NULL)")
			args = append(args, fmt.Sprintf("long-%04d", i), id, "收藏 "+strconv.Itoa(i), stamp)
		}
		query := "INSERT INTO LibraryItem (id, userId, name, weight, price, notes, updatedAt, deletedAt) VALUES " + strings.Join(values, ",")
		if _, err := database.ExecContext(ctx, query, args...); err != nil {
			t.Fatalf("inserting rows: %v", err)
		}
	}
	library := rows(pull(t, token), "library")
	if len(library) != count {
		t.Fatalf("pull returned %d rows, want %d", len(library), count)
	}
	for i, item := range library {
		if text(item["id"]) != fmt.Sprintf("long-%04d", i) {
			t.Fatalf("row %d is %q", i, text(item["id"]))
		}
	}

	all := make([]string, count)
	for i := range all {
		all[i] = fmt.Sprintf(`"long-%04d"`, i)
	}

	del(t, token, `{"library":[`+strings.Join(all, ",")+`,"long-0000","long-1000"]}`)
	if left := len(rows(pull(t, token), "library")); left != 0 {
		t.Errorf("%d rows survived the delete", left)
	}
	if n := scalar(t, "SELECT COUNT(*) FROM LibraryItem WHERE userId = ? AND deletedAt IS NULL", id).String; n != "0" {
		t.Errorf("%s rows are still live in the table", n)
	}
}

func TestMoreProjectsThanFitOneInList(t *testing.T) {
	token, id := signUp(t, "many-projects@example.com")
	const count = 501

	ctx := context.Background()
	stamp := time.Now().UTC().Format("2006-01-02 15:04:05.000")
	for start := 0; start < count; start += 250 {
		var values []string
		var args []any
		for i := start; i < min(start+250, count); i++ {
			values = append(values, "(?, ?, ?, ?, ?, NULL)")
			args = append(args, fmt.Sprintf("mp-%04d", i), id, "项目 "+strconv.Itoa(i), stamp, stamp)
		}
		query := "INSERT INTO Project (id, userId, name, createdAt, updatedAt, deletedAt) VALUES " + strings.Join(values, ",")
		if _, err := database.ExecContext(ctx, query, args...); err != nil {
			t.Fatalf("inserting projects: %v", err)
		}
	}

	last := fmt.Sprintf("mp-%04d", count-1)

	var pushedProjects []string
	for i := 0; i < count; i++ {
		pushedProjects = append(pushedProjects, fmt.Sprintf(`{"id":"mp-%04d"}`, i))
	}
	children := func(name, stamp string) string {
		return `{"projects":[` + strings.Join(pushedProjects, ",") + `],"categories":[{"id":"mp-c","projectId":"` + last + `","name":"` + name + `","updatedAt":"` + stamp + `"}],` +
			`"equipment":[{"id":"mp-e","projectId":"` + last + `","name":"` + name + `","updatedAt":"` + stamp + `"}],` +
			`"library":[{"id":"mp-l","name":"` + name + `","updatedAt":"` + stamp + `"}]}`
	}
	push(t, token, children("第一版", "2026-05-01T00:00:00.000Z"))
	data := pull(t, token)
	if got := len(rows(data, "projects")); got != count {
		t.Fatalf("pull returned %d projects, want %d", got, count)
	}
	for _, list := range []string{"categories", "equipment", "library"} {
		if ids := ids(rows(data, list)); len(ids) != 1 || ids[0] != "mp-"+list[:1] {
			t.Errorf("%s after the first push: %v", list, ids)
		}
	}

	push(t, token, children("第二版", "2026-05-02T00:00:00.000Z"))
	data = pull(t, token)
	for key, want := range map[string]string{"mp-c": "categories", "mp-e": "equipment", "mp-l": "library"} {
		if got := text(row(rows(data, want), key)["name"]); got != "第二版" {
			t.Errorf("%s is still named %q", want, got)
		}
	}
}

func TestUnpairedSurrogates(t *testing.T) {
	internal := `{"error":"服务器内部错误"}`
	token, _ := signUp(t, "surrogates@example.com")
	push(t, token, `{"projects":[{"id":"s-p1","name":"好的"}]}`)

	res := call(t, "POST", "/api/sync", token,
		`{"projects":[{"id":"s-p2","name":"先写的一行"}],"library":[{"id":"s-l1","name":"\ud800"}]}`)
	if res.status != http.StatusInternalServerError || res.raw != internal {
		t.Fatalf("push with an unpaired surrogate: %d %s", res.status, res.raw)
	}
	data := pull(t, token)
	requireIDs(t, "projects", ids(rows(data, "projects")), "s-p1")
	requireIDs(t, "library", ids(rows(data, "library")))

	push(t, token, `{"categories":[{"id":"s-skip\ud800","projectId":"someone-elses","name":"\ud800"}]}`)
	requireIDs(t, "categories", ids(rows(pull(t, token), "categories")))

	for _, body := range []string{
		`{"library":[{"id":"s-l2","notes":"\ud800"}]}`,
		`{"projects":[{"id":"s-p1"}],"categories":[{"id":"s-c1","projectId":"s-p1","parentId":"\udc00"}]}`,
		`{"projects":[{"id":"s-p1"}],"equipment":[{"id":"s-e1","projectId":"s-p1","name":"好的","notes":"x\udfff y"}]}`,
		`{"projects":[{"id":"s-p3","name":"好的"},{"id":"\ud800","name":"好的"}]}`,
	} {
		if res := call(t, "POST", "/api/sync", token, body); res.status != http.StatusInternalServerError || res.raw != internal {
			t.Errorf("%s: %d %s", body, res.status, res.raw)
		}
	}

	for _, body := range []string{`{"library":["\ud800"]}`, `{"projects":["\ud800"]}`, `{"categories":["\ud800"]}`} {
		if res := call(t, "POST", "/api/sync/delete", token, body); res.status != http.StatusInternalServerError || res.raw != internal {
			t.Errorf("delete %s: %d %s", body, res.status, res.raw)
		}
	}

	other, _ := signUp(t, "surrogates-2@example.com")
	del(t, other, `{"categories":["\ud800"],"equipment":["\udc00"]}`)
	if res := call(t, "POST", "/api/sync/delete", other, `{"library":["\ud800"]}`); res.status != http.StatusInternalServerError {
		t.Errorf("delete with an unpaired surrogate in a library id: %d %s", res.status, res.raw)
	}

	push(t, token, `{"library":[{"id":"s-l3","name":"😀 a\u0000b \u2028 c\ud83d\ude00d","updatedAt":"2026-07-01T00:00:00.000Z"}]}`)
	data = pull(t, token)
	requireIDs(t, "library", ids(rows(data, "library")), "s-l3")
	if got := text(row(rows(data, "library"), "s-l3")["name"]); got != "😀 a\x00b \u2028 c😀d" {
		t.Errorf("name = %q", got)
	}
}

func TestHeadIsServedWithoutABody(t *testing.T) {
	res, err := http.Head(baseURL + "/API/Health/")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK || len(body) != 0 || res.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("HEAD = %d %q, origin %q", res.StatusCode, body, res.Header.Get("Access-Control-Allow-Origin"))
	}
}

func TestMigrateAdoptsExistingTables(t *testing.T) {

	if _, err := database.Exec("DELETE FROM schema_migrations"); err != nil {
		t.Fatal(err)
	}
	before := countRows(t)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := db.Migrate(context.Background(), database, logger); err != nil {
		t.Fatal(err)
	}
	if versions := scalar(t, "SELECT COUNT(*) FROM schema_migrations").String; versions != "1" {
		t.Errorf("schema_migrations has %s rows after adopting, want 1", versions)
	}
	if after := countRows(t); after != before {
		t.Errorf("adopting changed the data: %d rows before, %d after", before, after)
	}

	if err := db.Migrate(context.Background(), database, logger); err != nil {
		t.Fatal(err)
	}
	if versions := scalar(t, "SELECT COUNT(*) FROM schema_migrations").String; versions != "1" {
		t.Errorf("schema_migrations has %s rows after a second run, want 1", versions)
	}
}
