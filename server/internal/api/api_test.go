package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gear-checklist-api/internal/auth"
	"gear-checklist-api/internal/store"
)

type fakeStore struct {
	byEmail   map[string]store.User
	data      map[string]store.SyncData
	findErr   error
	createErr error
	pullErr   error
	pushErr   error
	deleteErr error
	pullPanic bool

	pushed  []pushedCall
	deleted []deletedCall
}

type pushedCall struct {
	userID string
	in     *store.PushInput
}

type deletedCall struct {
	userID string
	in     *store.DeleteInput
}

func newFakeStore() *fakeStore {
	return &fakeStore{byEmail: map[string]store.User{}, data: map[string]store.SyncData{}}
}

var _ Store = (*fakeStore)(nil)

func (f *fakeStore) CreateUser(_ context.Context, email, passwordHash string) (store.User, error) {
	if f.createErr != nil {
		return store.User{}, f.createErr
	}
	if _, taken := f.byEmail[email]; taken {
		return store.User{}, store.ErrEmailTaken
	}
	user := store.User{ID: "user-" + email, Email: email, PasswordHash: passwordHash}
	f.byEmail[email] = user
	return user, nil
}

func (f *fakeStore) FindUserByEmail(_ context.Context, email string) (*store.User, error) {
	if f.findErr != nil {
		return nil, f.findErr
	}
	user, ok := f.byEmail[email]
	if !ok {
		return nil, nil
	}
	return &user, nil
}

func (f *fakeStore) Pull(_ context.Context, userID string) (store.SyncData, error) {
	if f.pullPanic {
		panic("database exploded")
	}
	if f.pullErr != nil {
		return store.SyncData{}, f.pullErr
	}
	return f.data[userID], nil
}

func (f *fakeStore) Push(_ context.Context, userID string, in *store.PushInput) error {
	if f.pushErr != nil {
		return f.pushErr
	}
	f.pushed = append(f.pushed, pushedCall{userID, in})
	return nil
}

func (f *fakeStore) SoftDelete(_ context.Context, userID string, in *store.DeleteInput) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	f.deleted = append(f.deleted, deletedCall{userID, in})
	return nil
}

func emptyData() store.SyncData {
	return store.SyncData{
		Projects:   []store.Project{},
		Categories: []store.Category{},
		Equipment:  []store.Equipment{},
		Library:    []store.LibraryItem{},
	}
}

type harness struct {
	t      *testing.T
	st     *fakeStore
	tokens *auth.Tokens
	srv    http.Handler
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	st := newFakeStore()
	tokens := auth.NewTokens("test-secret")
	api := New(st, tokens, slog.New(slog.NewTextHandler(io.Discard, nil)))
	return &harness{t: t, st: st, tokens: tokens, srv: api.Routes()}
}

type response struct {
	status int
	header http.Header
	body   string
}

func (h *harness) do(method, path, token, body string, header ...string) response {
	h.t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	req.Header.Set("Content-Type", "application/json")
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	rec := httptest.NewRecorder()
	h.srv.ServeHTTP(rec, req)
	return response{status: rec.Code, header: rec.Header(), body: rec.Body.String()}
}

func (r response) is(t testing.TB, status int, body string) {
	t.Helper()
	if r.status != status {
		t.Errorf("status = %d, want %d (body %s)", r.status, status, r.body)
	}
	if body != "" && r.body != body {
		t.Errorf("body = %s, want %s", r.body, body)
	}
	if !strings.HasPrefix(r.header.Get("Content-Type"), "application/json") {
		t.Errorf("Content-Type = %q, want JSON", r.header.Get("Content-Type"))
	}
}

func (r response) json(t testing.TB) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(r.body), &out); err != nil {
		t.Fatalf("body is not a JSON object: %v (%s)", err, r.body)
	}
	return out
}

func (h *harness) signedUp(email string) (token, id string) {
	h.t.Helper()
	res := h.do("POST", "/api/auth/register", "", `{"email":"`+email+`","password":"password123"}`)
	res.is(h.t, http.StatusCreated, "")
	body := res.json(h.t)
	token = body["token"].(string)
	id = body["user"].(map[string]any)["id"].(string)
	return token, id
}

func TestHealth(t *testing.T) {
	h := newHarness(t)
	h.do("GET", "/api/health", "", "").is(t, http.StatusOK, `{"ok":true}`)
}

func TestRegister(t *testing.T) {
	bad := map[string]string{

		`{"email":"not-an-email","password":"password123"}`: msgEmailFormat,
		`{"email":123,"password":"password123"}`:            msgEmailFormat,
		`{"password":"password123"}`:                        msgEmailFormat,
		``:                                                  msgEmailFormat,
		`{}`:                                                msgEmailFormat,
		`{"email":"a@b.com","password":"12345"}`:            msgPasswordShort,
		`{"email":"a@b.com","password":123456}`:             msgPasswordShort,
		`{"email":"a@b.com"}`:                               msgPasswordShort,
		`{"email":"bad","password":"12345"}`:                msgEmailFormat,
	}
	for body, want := range bad {
		h := newHarness(t)
		res := h.do("POST", "/api/auth/register", "", body)
		res.is(t, http.StatusBadRequest, `{"error":"`+want+`"}`)
		if len(h.st.byEmail) != 0 {
			t.Errorf("%s: an account was created", body)
		}
	}

	t.Run("accepted", func(t *testing.T) {
		h := newHarness(t)
		res := h.do("POST", "/api/auth/register", "", `{"email":"a@b.com","password":"密码密码密码","extra":true}`)
		res.is(t, http.StatusCreated, "")
		body := res.json(t)
		user := body["user"].(map[string]any)
		if user["email"] != "a@b.com" || user["id"] == "" || len(user) != 2 {
			t.Errorf("user = %v", user)
		}
		if _, exposed := user["password"]; exposed {
			t.Error("the response exposes the password hash")
		}

		id, err := h.tokens.Verify(body["token"].(string))
		if err != nil || id != user["id"] {
			t.Fatalf("token verifies to %q, %v", id, err)
		}
		if !auth.VerifyPassword(h.st.byEmail["a@b.com"].PasswordHash, "密码密码密码") {
			t.Error("the stored hash does not verify against the password")
		}
	})

	t.Run("length counts UTF-16 units, like JavaScript", func(t *testing.T) {
		h := newHarness(t)
		h.do("POST", "/api/auth/register", "", `{"email":"a@b.com","password":"😀😀😀"}`).is(t, http.StatusCreated, "")
	})

	t.Run("a password longer than 72 bytes is accepted, as bcryptjs accepted it", func(t *testing.T) {
		h := newHarness(t)
		h.do("POST", "/api/auth/register", "", `{"email":"a@b.com","password":"`+strings.Repeat("x", 100)+`"}`).is(t, http.StatusCreated, "")
	})

	t.Run("an address can register once", func(t *testing.T) {
		h := newHarness(t)
		h.do("POST", "/api/auth/register", "", `{"email":"a@b.com","password":"password123"}`).is(t, http.StatusCreated, "")
		h.do("POST", "/api/auth/register", "", `{"email":"a@b.com","password":"password123"}`).is(t, http.StatusConflict, `{"error":"`+msgEmailTaken+`"}`)
	})

	t.Run("a body that is not JSON", func(t *testing.T) {
		h := newHarness(t)
		for _, body := range []string{`{`, `null`, `"text"`, `5`, `true`} {
			h.do("POST", "/api/auth/register", "", body).is(t, http.StatusBadRequest, `{"error":"`+msgBadJSON+`"}`)
		}

		for _, path := range []string{"/api/auth/register", "/api/auth/login"} {
			want := msgEmailFormat
			if path == "/api/auth/login" {
				want = msgLoginFormat
			}
			h.do("POST", path, "", `[]`).is(t, http.StatusBadRequest, `{"error":"`+want+`"}`)
			h.do("POST", path, "", `[1]`).is(t, http.StatusBadRequest, `{"error":"`+want+`"}`)
		}
	})

	t.Run("database failures are a bare 500", func(t *testing.T) {
		h := newHarness(t)
		h.st.findErr = errors.New("connection refused")
		h.do("POST", "/api/auth/register", "", `{"email":"a@b.com","password":"password123"}`).is(t, http.StatusInternalServerError, `{"error":"`+msgInternal+`"}`)
	})
}

func TestLogin(t *testing.T) {
	const password = "password123"

	t.Run("accepted", func(t *testing.T) {
		h := newHarness(t)
		_, id := h.signedUp("a@b.com")
		res := h.do("POST", "/api/auth/login", "", `{"email":"a@b.com","password":"`+password+`"}`)
		res.is(t, http.StatusOK, "")
		body := res.json(t)
		if body["user"].(map[string]any)["id"] != id {
			t.Errorf("user = %v, want id %s", body["user"], id)
		}
		if got, err := h.tokens.Verify(body["token"].(string)); err != nil || got != id {
			t.Fatalf("token verifies to %q, %v", got, err)
		}
	})

	bad := map[string]string{
		`{"email":"a@b.com","password":"wrong-password"}`:        msgBadCredentials,
		`{"email":"nobody@b.com","password":"` + password + `"}`: msgBadCredentials,
		`{"email":"not-an-email","password":"` + password + `"}`: msgLoginFormat,
		`{"email":"a@b.com","password":12345678}`:                msgLoginFormat,
		`{"email":"a@b.com"}`:                                    msgLoginFormat,
		``:                                                       msgLoginFormat,
	}
	for body, want := range bad {
		h := newHarness(t)
		h.signedUp("a@b.com")
		res := h.do("POST", "/api/auth/login", "", body)
		if want == msgBadCredentials {
			res.is(t, http.StatusUnauthorized, `{"error":"`+want+`"}`)
		} else {
			res.is(t, http.StatusBadRequest, `{"error":"`+want+`"}`)
		}
	}

	t.Run("long password", func(t *testing.T) {
		h := newHarness(t)
		long := strings.Repeat("y", 90)
		h.do("POST", "/api/auth/register", "", `{"email":"a@b.com","password":"`+long+`"}`).is(t, http.StatusCreated, "")
		h.do("POST", "/api/auth/login", "", `{"email":"a@b.com","password":"`+long+`"}`).is(t, http.StatusOK, "")
	})
}

func TestAuthMiddleware(t *testing.T) {
	h := newHarness(t)
	token, _ := h.signedUp("a@b.com")
	h.st.data["user-a@b.com"] = emptyData()

	for name, header := range map[string]string{
		"no header":        "",
		"empty token":      "Bearer ",
		"lowercase":        "bearer " + token,
		"another scheme":   "Basic abc",
		"no Bearer prefix": token,
	} {
		req := httptest.NewRequest("GET", "/api/sync", nil)
		if header != "" {
			req.Header.Set("Authorization", header)
		}
		rec := httptest.NewRecorder()
		h.srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized || rec.Body.String() != `{"error":"`+msgNoToken+`"}` {
			t.Errorf("%s: got %d %s", name, rec.Code, rec.Body.String())
		}
	}

	forever, _ := auth.NewTokens("another-secret").Sign("someone")
	for _, bad := range []string{"not.a.token", forever, token + "x"} {
		h.do("GET", "/api/sync", bad, "").is(t, http.StatusUnauthorized, `{"error":"`+msgBadToken+`"}`)
	}

	h.do("GET", "/api/sync", token, "").is(t, http.StatusOK, "")
}

func TestPullShape(t *testing.T) {
	h := newHarness(t)
	token, id := h.signedUp("a@b.com")

	h.st.data[id] = emptyData()
	res := h.do("GET", "/api/sync", token, "")
	want := `{"projects":[],"categories":[],"equipment":[],"library":[]}`
	if res.status != http.StatusOK || res.body != want {
		t.Fatalf("empty data: %d %s", res.status, res.body)
	}

	updatedAt := time.Date(2026, 7, 2, 3, 4, 5, 678000000, time.UTC)
	parent, notes, weight := "c0", "note <b>&", store.Float(1.5)
	h.st.data[id] = store.SyncData{
		Projects:   []store.Project{{ID: "p1", UserID: id, Name: "<帐篷> & co", CreatedAt: store.DateTime{Time: updatedAt}, UpdatedAt: store.DateTime{Time: updatedAt}}},
		Categories: []store.Category{{ID: "c1", ProjectID: "p1", ParentID: &parent, Name: "睡眠", UpdatedAt: store.DateTime{Time: updatedAt}}},
		Equipment:  []store.Equipment{{ID: "e1", ProjectID: "p1", Name: "睡袋", Weight: &weight, Notes: &notes, UpdatedAt: store.DateTime{Time: updatedAt}}},
		Library:    []store.LibraryItem{{ID: "l1", UserID: id, Name: "炉头", UpdatedAt: store.DateTime{Time: updatedAt}}},
	}
	res = h.do("GET", "/api/sync", token, "")
	want = `{"projects":[{"id":"p1","userId":"` + id + `","name":"<帐篷> & co","createdAt":"2026-07-02T03:04:05.678Z","updatedAt":"2026-07-02T03:04:05.678Z","deletedAt":null}],` +
		`"categories":[{"id":"c1","projectId":"p1","parentId":"c0","name":"睡眠","updatedAt":"2026-07-02T03:04:05.678Z","deletedAt":null}],` +
		`"equipment":[{"id":"e1","projectId":"p1","categoryId":null,"name":"睡袋","weight":1.5,"price":null,"notes":"note <b>&","updatedAt":"2026-07-02T03:04:05.678Z","deletedAt":null}],` +
		`"library":[{"id":"l1","userId":"` + id + `","name":"炉头","weight":null,"price":null,"notes":null,"updatedAt":"2026-07-02T03:04:05.678Z","deletedAt":null}]}`
	if res.status != http.StatusOK || res.body != want {
		t.Errorf("populated data:\n got %d %s\nwant %s", res.status, res.body, want)
	}
}

func TestPushAndDelete(t *testing.T) {
	h := newHarness(t)
	token, id := h.signedUp("a@b.com")
	h.st.data[id] = emptyData()

	body := `{"projects":[{"id":"p1","name":"乌孙古道","updatedAt":"2026-07-01T00:00:00.000Z"}],"library":[{"id":"l1","name":"炉头"}]}`
	h.do("POST", "/api/sync", token, body).is(t, http.StatusOK, `{"projects":[],"categories":[],"equipment":[],"library":[]}`)

	if len(h.st.pushed) != 1 {
		t.Fatalf("Push called %d times", len(h.st.pushed))
	}
	call := h.st.pushed[0]
	if call.userID != id {
		t.Errorf("pushed as %q, want %q", call.userID, id)
	}
	if p := call.in.Projects; len(p) != 1 || p[0].ID != "p1" || p[0].UserID != id || p[0].Name != "乌孙古道" {
		t.Errorf("projects = %+v", p)
	}
	if l := call.in.Library; len(l) != 1 || l[0].UserID != id || l[0].UpdatedAt.IsZero() {
		t.Errorf("library = %+v", l)
	}

	h.do("POST", "/api/sync", token, "").is(t, http.StatusOK, "")
	if len(h.st.pushed) != 2 || len(h.st.pushed[1].in.Projects) != 0 {
		t.Errorf("an empty body should produce an empty push, got %+v", h.st.pushed)
	}

	h.do("POST", "/api/sync/delete", token, `{"projects":["p1","p1"],"library":["l1",2]}`).is(t, http.StatusOK, "")
	if len(h.st.deleted) != 1 {
		t.Fatalf("SoftDelete called %d times", len(h.st.deleted))
	}
	if got := h.st.deleted[0]; got.userID != id || len(got.in.Projects) != 1 || len(got.in.Library) != 2 || len(got.in.Equipment) != 0 {
		t.Errorf("deleted = %+v", got)
	}

	for body, want := range map[string]string{
		`{"projects":[1]}`:    `projects[0] 必须是一个对象`,
		`{"projects":[null]}`: `projects[0] 必须是一个对象`,
		`5`:                   "请求体必须是一个 JSON 对象",
		`{`:                   msgBadJSON,
	} {
		h := newHarness(t)
		token, id := h.signedUp("a@b.com")
		h.st.data[id] = emptyData()
		h.do("POST", "/api/sync", token, body).is(t, http.StatusBadRequest, `{"error":"`+want+`"}`)
		if len(h.st.pushed) != 0 {
			t.Errorf("%s: the push reached the store", body)
		}
	}

	h3 := newHarness(t)
	token3, id3 := h3.signedUp("a@b.com")
	h3.st.data[id3] = emptyData()
	h3.do("POST", "/api/sync", token3, `{"projects":[{"name":"没有 id"}],"library":[{"id":"l1","weight":"abc","price":"1e999","notes":[1,2]}]}`).
		is(t, http.StatusOK, "")
	got := h3.st.pushed[0].in
	if len(got.Projects) != 1 || got.Projects[0].ID != "undefined" || got.Projects[0].Name != "没有 id" {
		t.Errorf("projects = %+v", got.Projects)
	}
	if l := got.Library[0]; l.Weight != nil || l.Price != nil || *l.Notes != "1,2" {
		t.Errorf("library = %+v", l)
	}

	h2 := newHarness(t)
	token2, id2 := h2.signedUp("a@b.com")
	h2.st.data[id2] = emptyData()
	h2.do("POST", "/api/sync", token2, strings.Repeat(" ", maxBody+1)).is(t, http.StatusRequestEntityTooLarge, `{"error":"`+msgBodyTooLarge+`"}`)
	if len(h2.st.pushed) != 0 {
		t.Error("an oversized body reached the store")
	}
}

func TestSyncEndpointsRequireAuth(t *testing.T) {
	h := newHarness(t)
	for _, req := range [][2]string{{"GET", "/api/sync"}, {"POST", "/api/sync"}, {"POST", "/api/sync/delete"}} {
		h.do(req[0], req[1], "", `{}`).is(t, http.StatusUnauthorized, `{"error":"`+msgNoToken+`"}`)
	}
	if len(h.st.pushed)+len(h.st.deleted) != 0 {
		t.Error("an unauthenticated request reached the store")
	}
}

func TestStoreFailures(t *testing.T) {
	h := newHarness(t)
	token, id := h.signedUp("a@b.com")
	h.st.data[id] = emptyData()
	internal := `{"error":"` + msgInternal + `"}`

	h.st.pullErr = errors.New("select: connection reset")
	h.do("GET", "/api/sync", token, "").is(t, http.StatusInternalServerError, internal)
	h.st.pullErr = nil

	h.st.pushErr = errors.New("Error 1406: Data too long")
	h.do("POST", "/api/sync", token, `{"projects":[{"id":"p1"}]}`).is(t, http.StatusInternalServerError, internal)
	h.st.pushErr = nil

	h.st.deleteErr = errors.New("deadlock found")
	h.do("POST", "/api/sync/delete", token, `{"projects":["p1"]}`).is(t, http.StatusInternalServerError, internal)
	h.st.deleteErr = nil

	h.st.pullPanic = true
	h.do("GET", "/api/sync", token, "").is(t, http.StatusInternalServerError, internal)
}

func TestUnknownRoutes(t *testing.T) {
	h := newHarness(t)
	notFound := `{"error":"` + msgNotFound + `"}`
	for _, req := range [][2]string{
		{"GET", "/api/nope"}, {"GET", "/api"}, {"GET", "/"}, {"GET", "/api/auth"},
		{"GET", "/api/auth/register"}, {"DELETE", "/api/health"}, {"PUT", "/api/sync"},
		{"GET", "/api/sync/delete"}, {"POST", "/api/health/"},

		{"GET", "/api/health//"}, {"GET", "//api/health"}, {"GET", "/api//health"},
		{"GET", "/api/health/../sync"}, {"GET", "/api/health/."},
	} {
		h.do(req[0], req[1], "ignored", `{}`).is(t, http.StatusNotFound, notFound)
	}
}

func TestRoutesMatchLikeExpress(t *testing.T) {
	h := newHarness(t)
	for _, path := range []string{"/api/health", "/api/health/", "/API/health", "/Api/Health/"} {
		h.do("GET", path, "", "").is(t, http.StatusOK, `{"ok":true}`)
	}

	credentials := `{"email":"a@b.com","password":"password123"}`
	h.do("POST", "/API/AUTH/REGISTER/", "", credentials).is(t, http.StatusCreated, "")
	h.do("POST", "/Api/Auth/Login/", "", credentials).is(t, http.StatusOK, "")

	needToken := `{"error":"` + msgNoToken + `"}`
	h.do("GET", "/API/SYNC/", "", "").is(t, http.StatusUnauthorized, needToken)
	h.do("POST", "/Api/Sync/Delete/", "", "{}").is(t, http.StatusUnauthorized, needToken)

	res := h.do("HEAD", "/api/health/", "", "")
	if res.status != http.StatusOK || res.body != `{"ok":true}` || !strings.HasPrefix(res.header.Get("Content-Type"), "application/json") {
		t.Errorf("HEAD = %d %q %q", res.status, res.body, res.header.Get("Content-Type"))
	}
}

func TestEveryOptionsRequestIsAPreflightAnswer(t *testing.T) {
	h := newHarness(t)
	always := map[string]string{
		"Access-Control-Allow-Origin":  "*",
		"Access-Control-Allow-Methods": "GET,HEAD,PUT,PATCH,POST,DELETE",
		"Vary":                         "Access-Control-Request-Headers",
	}
	for _, c := range []struct {
		path, requestHeaders, wantAllowedHeaders string
	}{
		{"/api/sync", "authorization,content-type", "authorization,content-type"},
		{"/api/sync", "", ""},
		{"/api/nope", "", ""},
		{"/", "", ""},
	} {
		res := h.do("OPTIONS", c.path, "", "", "Access-Control-Request-Method", "POST",
			"Access-Control-Request-Headers", c.requestHeaders)
		if res.status != http.StatusNoContent || res.body != "" {
			t.Errorf("OPTIONS %s = %d %q", c.path, res.status, res.body)
		}
		for name, value := range always {
			if got := res.header.Get(name); got != value {
				t.Errorf("OPTIONS %s: %s = %q, want %q", c.path, name, got, value)
			}
		}
		if got := res.header.Get("Access-Control-Allow-Headers"); got != c.wantAllowedHeaders {
			t.Errorf("OPTIONS %s: Access-Control-Allow-Headers = %q, want %q", c.path, got, c.wantAllowedHeaders)
		}
	}
}

func TestCORS(t *testing.T) {
	h := newHarness(t)
	res := h.do("GET", "/api/health", "", "")
	if got := res.header.Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("Access-Control-Allow-Origin = %q", got)
	}

	res = h.do("OPTIONS", "/api/sync", "", "", "Access-Control-Request-Method", "POST",
		"Access-Control-Request-Headers", "authorization,content-type")
	if res.status != http.StatusNoContent || res.body != "" {
		t.Fatalf("preflight = %d %q", res.status, res.body)
	}
	want := map[string]string{
		"Access-Control-Allow-Origin":  "*",
		"Access-Control-Allow-Methods": "GET,HEAD,PUT,PATCH,POST,DELETE",
		"Access-Control-Allow-Headers": "authorization,content-type",
		"Vary":                         "Access-Control-Request-Headers",
	}
	for name, value := range want {
		if got := res.header.Get(name); got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}
}

func TestUnpairedSurrogatesFailWherePrismaFailed(t *testing.T) {
	internal := `{"error":"` + msgInternal + `"}`
	credentials := `{"error":"` + msgBadCredentials + `"}`
	h := newHarness(t)

	h.do("POST", "/api/auth/register", "", `{"email":"a@b.com","password":"password123","note":"\ud800"}`).is(t, http.StatusCreated, "")

	h.do("POST", "/api/auth/register", "", `{"email":"x\ud800@b.com","password":"password123"}`).is(t, http.StatusInternalServerError, internal)

	h.do("POST", "/api/auth/register", "", `{"email":"nope\ud800","password":"password123"}`).is(t, http.StatusBadRequest, `{"error":"`+msgEmailFormat+`"}`)

	h.do("POST", "/api/auth/register", "", `{"email":"a@b.com","password":"pass\ud800word123"}`).is(t, http.StatusConflict, `{"error":"`+msgEmailTaken+`"}`)

	h.do("POST", "/api/auth/register", "", `{"email":"new@b.com","password":"pass\ud800word123"}`).is(t, http.StatusInternalServerError, internal)
	if len(h.st.byEmail) != 1 {
		t.Errorf("failed registrations left %d accounts", len(h.st.byEmail))
	}

	h.do("POST", "/api/auth/login", "", `{"email":"nobody@b.com","password":"pass\ud800word123"}`).is(t, http.StatusUnauthorized, credentials)
	h.do("POST", "/api/auth/login", "", `{"email":"a@b.com","password":"pass\ud800word123"}`).is(t, http.StatusInternalServerError, internal)
	h.do("POST", "/api/auth/login", "", `{"email":"a@b.com","password":"wrong-password"}`).is(t, http.StatusUnauthorized, credentials)

	h.do("POST", "/api/auth/login", "", `{"email":"nobody\ud800@b.com","password":"password123"}`).is(t, http.StatusInternalServerError, internal)
	h.do("POST", "/api/auth/login", "", `{"email":"nope\ud800","password":"password123"}`).is(t, http.StatusBadRequest, `{"error":"`+msgLoginFormat+`"}`)

	h.do("POST", "/api/auth/login", "", `{"email":"a@b.com","password":"password\ud83d\ude00123"}`).is(t, http.StatusUnauthorized, credentials)
}

func TestValidatorAndNotModified(t *testing.T) {
	h := newHarness(t)
	const healthTag = `W/"b-Ai2R8hgEarLmHKwesT1qcY913ys"`
	res := h.do("GET", "/api/health", "", "")
	if got := res.header.Get("ETag"); got != healthTag || res.header.Get("Content-Length") != "11" {
		t.Errorf("ETag = %q, Content-Length = %q", got, res.header.Get("Content-Length"))
	}

	since := "Wed, 21 Oct 2015 07:28:00 GMT"
	for _, c := range []struct {
		header []string
		status int
	}{
		{[]string{"If-None-Match", healthTag}, http.StatusNotModified},
		{[]string{"If-None-Match", `"other", ` + healthTag}, http.StatusNotModified},
		{[]string{"If-None-Match", `"b-Ai2R8hgEarLmHKwesT1qcY913ys"`}, http.StatusNotModified},
		{[]string{"If-None-Match", `*`}, http.StatusNotModified},
		{[]string{"If-None-Match", `W/"0-other"`}, http.StatusOK},
		{[]string{"If-None-Match", healthTag, "Cache-Control", "max-age=0, no-cache"}, http.StatusOK},
		{[]string{"If-None-Match", healthTag, "Cache-Control", "no-cache-store"}, http.StatusNotModified},
		{[]string{"If-Modified-Since", since}, http.StatusOK},
		{[]string{"If-None-Match", `*`, "If-Modified-Since", since}, http.StatusOK},
	} {
		res := h.do("GET", "/api/health", "", "", c.header...)
		if res.status != c.status {
			t.Errorf("%v: status = %d, want %d", c.header, res.status, c.status)
		}
		if c.status == http.StatusNotModified &&
			(res.body != "" || res.header.Get("Content-Type") != "" || res.header.Get("Content-Length") != "" || res.header.Get("ETag") != healthTag) {
			t.Errorf("%v: the 304 came with %q and %v", c.header, res.body, res.header)
		}
	}

	credentials := `{"email":"a@b.com","password":"password123"}`
	res = h.do("POST", "/api/auth/login", "", credentials)
	tag := res.header.Get("ETag")
	if res.status != http.StatusUnauthorized || !strings.HasPrefix(tag, `W/"21-`) {
		t.Errorf("login = %d with ETag %q", res.status, tag)
	}
	if res = h.do("POST", "/api/auth/login", "", credentials, "If-None-Match", tag); res.status != http.StatusUnauthorized {
		t.Errorf("a POST answered %d", res.status)
	}
}

func TestBodiesAreReadOnlyWhenDeclaredJSON(t *testing.T) {
	const credentials = `{"email":"a@b.com","password":"password123"}`
	const unread = `{"error":"` + msgEmailFormat + `"}`
	const internal = `{"error":"` + msgInternal + `"}`
	for _, c := range []struct {
		contentType string
		status      int
		body        string
	}{
		{"", http.StatusBadRequest, unread},
		{"text/plain", http.StatusBadRequest, unread},
		{"application/x-www-form-urlencoded", http.StatusBadRequest, unread},
		{"application/vnd.api+json", http.StatusBadRequest, unread},
		{"application/json; charset=gbk", http.StatusInternalServerError, internal},
		{"application/json; charset=ascii", http.StatusInternalServerError, internal},
		{"Application/JSON; Charset=UTF-8", http.StatusCreated, ""},
		{"application/json; boundary=x", http.StatusCreated, ""},
	} {
		newHarness(t).do("POST", "/api/auth/register", "", credentials, "Content-Type", c.contentType).is(t, c.status, c.body)
	}

	h := newHarness(t)
	token, id := h.signedUp("a@b.com")
	h.st.data[id] = emptyData()
	h.do("POST", "/api/sync", token, `{"projects":[{"id":"p1","name":"x"}]}`, "Content-Type", "text/plain").is(t, http.StatusOK, "")
	h.do("POST", "/api/sync/delete", token, `{"library":["l1"]}`, "Content-Type", "").is(t, http.StatusOK, "")
	h.do("POST", "/api/sync", token, strings.Repeat(" ", maxBody+1), "Content-Type", "").is(t, http.StatusOK, "")
	for _, pushed := range h.st.pushed {
		if in := pushed.in; len(in.Projects)+len(in.Categories)+len(in.Equipment)+len(in.Library) != 0 {
			t.Errorf("an undeclared body reached the store: %+v", in)
		}
	}
	for _, deleted := range h.st.deleted {
		if in := deleted.in; len(in.Projects)+len(in.Categories)+len(in.Equipment)+len(in.Library) != 0 {
			t.Errorf("an undeclared delete reached the store: %+v", in)
		}
	}
}

func TestAccessLogNamesTheUser(t *testing.T) {
	var log bytes.Buffer
	tokens := auth.NewTokens("test-secret")
	srv := New(newFakeStore(), tokens, slog.New(slog.NewTextHandler(&log, nil))).Routes()
	get := func(path, token string) {
		req := httptest.NewRequest("GET", path, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		srv.ServeHTTP(httptest.NewRecorder(), req)
	}

	get("/api/health", "")
	get("/api/sync", "")
	token, err := tokens.Sign("user-1")
	if err != nil {
		t.Fatal(err)
	}
	get("/api/sync", token)
	get("/api/nope", token)

	lines := strings.Split(strings.TrimSpace(log.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want 3 (a healthy health check is not logged):\n%s", len(lines), log.String())
	}

	for i, want := range []struct{ path, status, user string }{
		{"/api/sync", "401", `""`},
		{"/api/sync", "200", "user-1"},
		{"/api/nope", "404", `""`},
	} {
		line := lines[i]
		if !strings.Contains(line, "method=GET path="+want.path+" status="+want.status+" ms=") {
			t.Errorf("line %d: %s", i, line)
		}
		if !strings.HasSuffix(line, "user="+want.user) {
			t.Errorf("line %d does not end with user=%s: %s", i, want.user, line)
		}
	}
	if strings.Contains(lines[2], "level=ERROR") {
		t.Errorf("a 404 was logged as an error: %s", lines[2])
	}
}
