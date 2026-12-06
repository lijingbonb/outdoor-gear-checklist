package api

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"gear-checklist-api/internal/auth"
	"gear-checklist-api/internal/jscompat"
	"gear-checklist-api/internal/store"
)

type Store interface {
	CreateUser(ctx context.Context, email, passwordHash string) (store.User, error)
	FindUserByEmail(ctx context.Context, email string) (*store.User, error)
	Pull(ctx context.Context, userID string) (store.SyncData, error)
	Push(ctx context.Context, userID string, in *store.PushInput) error
	SoftDelete(ctx context.Context, userID string, in *store.DeleteInput) error
}

type API struct {
	store  Store
	tokens *auth.Tokens
	log    *slog.Logger
	now    func() time.Time
}

func New(st Store, tokens *auth.Tokens, log *slog.Logger) *API {
	return &API{store: st, tokens: tokens, log: log, now: time.Now}
}

const maxBody = 5 << 20

func (a *API) Routes() http.Handler {
	routes := map[string]http.Handler{
		"GET /api/health":         http.HandlerFunc(a.health),
		"POST /api/auth/register": http.HandlerFunc(a.register),
		"POST /api/auth/login":    http.HandlerFunc(a.login),
		"GET /api/sync":           a.requireAuth(a.pull),
		"POST /api/sync":          a.requireAuth(a.push),
		"POST /api/sync/delete":   a.requireAuth(a.softDelete),
	}
	route := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		if handler := routes[routeKey(r)]; handler != nil {
			handler.ServeHTTP(w, r)
			return
		}
		a.notFound(w, r)
	})

	return a.accessLog(a.recoverPanics(cors(limitBody(route))))
}

func routeKey(r *http.Request) string {
	method, path := r.Method, strings.ToLower(r.URL.Path)
	if method == http.MethodHead {
		method = http.MethodGet
	}
	if len(path) > 1 && path[len(path)-1] == '/' {
		path = path[:len(path)-1]
	}
	return method + " " + path
}

const (
	msgEmailFormat    = "邮箱格式不正确"
	msgPasswordShort  = "密码至少 6 位"
	msgEmailTaken     = "该邮箱已注册"
	msgLoginFormat    = "邮箱或密码格式不正确"
	msgBadCredentials = "邮箱或密码错误"
	msgNoToken        = "未登录"
	msgBadToken       = "登录已失效,请重新登录"
	msgInternal       = "服务器内部错误"
	msgNotFound       = "接口不存在"
	msgBadJSON        = "请求体不是合法的 JSON"
	msgBodyTooLarge   = "请求体过大（上限 5 MB）"
)

type apiError struct {
	status  int
	message string
}

func (e *apiError) Error() string { return e.message }

func clientError(status int, message string) error {
	return &apiError{status: status, message: message}
}

var (
	errBadJSON      = clientError(http.StatusBadRequest, msgBadJSON)
	errBodyTooLarge = clientError(http.StatusRequestEntityTooLarge, msgBodyTooLarge)
	errNoToken      = clientError(http.StatusUnauthorized, msgNoToken)
	errBadToken     = clientError(http.StatusUnauthorized, msgBadToken)
	errInternal     = clientError(http.StatusInternalServerError, msgInternal)
)

type errorBody struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, r *http.Request, status int, v any) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(v); err != nil {
		loggerFrom(r).Error("序列化响应失败", "err", err)
		writeJSON(w, r, http.StatusInternalServerError, errorBody{msgInternal})
		return
	}
	body := bytes.TrimRight(buf.Bytes(), "\n")
	header := w.Header()
	etag := expressETag(body)
	header.Set("ETag", etag)
	if fresh(r, status, etag) {

		w.WriteHeader(http.StatusNotModified)
		return
	}
	header.Set("Content-Type", "application/json; charset=utf-8")
	header.Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	w.Write(body)
}

func expressETag(body []byte) string {
	if len(body) == 0 {
		return `W/"0-2jmj7l5rSw0yVb/vlWAYkK/YBwk"`
	}
	sum := sha1.Sum(body)
	return fmt.Sprintf(`W/"%x-%s"`, len(body), base64.StdEncoding.EncodeToString(sum[:])[:27])
}

func fresh(r *http.Request, status int, etag string) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead || status < 200 || status > 299 {
		return false
	}
	ifNoneMatch, ifModifiedSince := r.Header.Get("If-None-Match"), r.Header.Get("If-Modified-Since")
	if ifNoneMatch == "" && ifModifiedSince == "" {
		return false
	}

	for _, directive := range strings.Split(r.Header.Get("Cache-Control"), ",") {
		if strings.TrimSpace(directive) == "no-cache" {
			return false
		}
	}
	if ifNoneMatch != "*" {
		presented := false
		for _, match := range strings.Split(ifNoneMatch, ",") {
			if match = strings.TrimPrefix(strings.TrimSpace(match), "W/"); match == strings.TrimPrefix(etag, "W/") {
				presented = true
				break
			}
		}
		if !presented {
			return false
		}
	}

	return ifModifiedSince == ""
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	var clientErr *apiError
	if errors.As(err, &clientErr) {
		writeJSON(w, r, clientErr.status, errorBody{clientErr.message})
		return
	}
	loggerFrom(r).Error("请求处理失败", "method", r.Method, "path", r.URL.Path, "err", err)
	writeJSON(w, r, http.StatusInternalServerError, errorBody{msgInternal})
}

type loggerKey struct{}

func loggerFrom(r *http.Request) *slog.Logger {
	if log, ok := r.Context().Value(loggerKey{}).(*slog.Logger); ok && log != nil {
		return log
	}
	return slog.Default()
}

type bodyKind int

const (
	bodyIgnored bodyKind = iota

	bodyUnsupportedCharset
	bodyJSON
)

func kindOfBody(r *http.Request) bodyKind {
	mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))

	if err != nil || mediaType != "application/json" {
		return bodyIgnored
	}
	if charset := params["charset"]; charset != "" && !strings.HasPrefix(strings.ToLower(charset), "utf-") {
		return bodyUnsupportedCharset
	}
	return bodyJSON
}

func readBody(r *http.Request) ([]byte, error) {
	if r.Body == nil {
		return nil, nil
	}
	switch kindOfBody(r) {
	case bodyIgnored:
		return nil, nil
	case bodyUnsupportedCharset:
		return nil, errInternal
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, errBodyTooLarge
		}
		return nil, errBadJSON
	}

	if json.Valid(body) {
		body = jscompat.MarkUnpairedSurrogates(body)
	}
	return body, nil
}

func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		}
		next.ServeHTTP(w, r)
	})
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("Access-Control-Allow-Origin", "*")
		if r.Method == http.MethodOptions {
			header.Set("Access-Control-Allow-Methods", "GET,HEAD,PUT,PATCH,POST,DELETE")
			header.Set("Vary", "Access-Control-Request-Headers")
			if requested := r.Header.Get("Access-Control-Request-Headers"); requested != "" {
				header.Set("Access-Control-Allow-Headers", requested)
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status     int
	sentHeader bool
}

func (w *statusWriter) WriteHeader(status int) {
	if !w.sentHeader {
		w.status = status
		w.sentHeader = true
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	w.sentHeader = true
	return w.ResponseWriter.Write(b)
}

func (a *API) accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusWriter{ResponseWriter: w, status: http.StatusOK}

		who := &requestUser{}
		r = r.WithContext(context.WithValue(r.Context(), requestUserKey{}, who))
		r = r.WithContext(context.WithValue(r.Context(), loggerKey{}, a.log))
		next.ServeHTTP(rec, r)

		if r.URL.Path == "/api/health" && rec.status < 300 {
			return
		}
		level := slog.LevelInfo
		if rec.status >= 500 {
			level = slog.LevelError
		}
		a.log.Log(r.Context(), level, "请求",
			"method", r.Method, "path", r.URL.Path, "status", rec.status,
			"ms", time.Since(start).Milliseconds(), "user", who.id)
	})
}

type requestUser struct {
	id string
}

type requestUserKey struct{}

func noteUser(r *http.Request, userID string) {
	if who, ok := r.Context().Value(requestUserKey{}).(*requestUser); ok {
		who.id = userID
	}
}

func (a *API) recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				loggerFrom(r).Error("处理请求时发生 panic",
					"method", r.Method, "path", r.URL.Path, "panic", v, "stack", string(debug.Stack()))
				if rec, ok := w.(*statusWriter); ok && !rec.sentHeader {
					writeError(w, r, errInternal)
				}
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func userIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(userIDKey{}).(string)
	return id
}

type userIDKey struct{}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, r, http.StatusOK, struct {
		OK bool `json:"ok"`
	}{true})
}

func (a *API) notFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, r, clientError(http.StatusNotFound, msgNotFound))
}
