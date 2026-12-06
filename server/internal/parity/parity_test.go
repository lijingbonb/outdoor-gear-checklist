//go:build parity

package parity

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"gear-checklist-api/internal/auth"
)

const password = "password123"

type outcome struct {
	status int
	header http.Header
	body   any
}

type env struct {
	name    string
	baseURL string
	tokens  map[string]string
	ids     map[string]string
}

func (e *env) call(method, path, role, body string) outcome {
	token := ""
	if role != "" {
		token = e.tokens[role]
	}
	return e.withToken(method, path, token, body)
}

func (e *env) withToken(method, path, token, body string) outcome {
	return e.send(method, path, token, "application/json", body)
}

func (e *env) declared(role, contentType, body string) outcome {
	return e.send("POST", "/api/sync", e.tokens[role], contentType, body)
}

func (e *env) send(method, path, token, contentType, body string, header ...string) outcome {
	req, err := http.NewRequest(method, e.baseURL+path, strings.NewReader(body))
	if err != nil {
		panic(err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	} else {
		req.Header["Content-Type"] = []string{contentType}
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(fmt.Sprintf("%s: %v", e.name, err))
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		panic(err)
	}
	o := outcome{status: res.StatusCode, header: res.Header}
	if json.Unmarshal(raw, &o.body) != nil {
		o.body = string(raw)
	}
	return o
}

func (e *env) remember(role string, o outcome) outcome {
	if m, ok := o.body.(map[string]any); ok {
		if token, ok := m["token"].(string); ok && role != "" {
			e.tokens[role] = token
			if user, ok := m["user"].(map[string]any); ok {
				e.ids[role], _ = user["id"].(string)
			}
		}
	}
	return o
}

type scenario struct {
	prefix    string
	numID     int
	prevEmail string
}

type step struct {
	name string
	run  func(e *env) outcome

	want       map[string]int
	wantBody   map[string]string
	ignoreBody bool
}

func (s scenario) json(template string) string {
	return strings.NewReplacer("{P}", s.prefix, "{N}", strconv.Itoa(s.numID)).Replace(template)
}

func (s scenario) email(role string) string {
	return "parity-" + s.prefix + strings.ToLower(role) + "@example.com"
}

const (
	bulkRows    = 24
	bulkLibrary = 12
)

func (s scenario) build() []step {
	const A, B = "A", "B"
	var steps []step
	given := func(st step) { steps = append(steps, st) }
	push := func(role, template string) func(e *env) outcome {
		return func(e *env) outcome { return e.call("POST", "/api/sync", role, s.json(template)) }
	}
	del := func(role, template string) func(e *env) outcome {
		return func(e *env) outcome { return e.call("POST", "/api/sync/delete", role, s.json(template)) }
	}
	pull := func(role string) func(e *env) outcome {
		return func(e *env) outcome { return e.call("GET", "/api/sync", role, "") }
	}
	credentials := func(email, pw string) string {
		return fmt.Sprintf(`{"email":%q,"password":%q}`, email, pw)
	}
	register := func(role, email, pw string) func(e *env) outcome {
		return func(e *env) outcome {
			return e.remember(role, e.call("POST", "/api/auth/register", "", credentials(email, pw)))
		}
	}
	login := func(role, email, pw string) func(e *env) outcome {
		return func(e *env) outcome {
			return e.remember(role, e.call("POST", "/api/auth/login", "", credentials(email, pw)))
		}
	}
	ok := map[string]int{"node": 200, "go": 200}
	created := map[string]int{"node": 201, "go": 201}

	if s.prevEmail != "" {
		given(step{"sign in as the previous run's user", login("prev", s.prevEmail, password), ok, nil, false})
		given(step{"read the data the previous run left", pull("prev"), ok, nil, false})
	}

	given(step{"health", func(e *env) outcome { return e.call("GET", "/api/health", "", "") }, ok, nil, false})

	given(step{"health with a trailing slash", func(e *env) outcome { return e.send("GET", "/api/health/", "", "", "") }, ok, nil, false})
	given(step{"health in upper case", func(e *env) outcome { return e.send("GET", "/API/HEALTH", "", "", "") }, ok, nil, false})
	given(step{"health asked with HEAD", func(e *env) outcome { return e.send("HEAD", "/api/health", "", "", "") }, ok, nil, false})
	given(step{"a path with two slashes matches nothing", func(e *env) outcome { return e.send("GET", "/api/health//", "", "", "") },
		map[string]int{"node": 404, "go": 404}, nil, true})

	given(step{"register: malformed email", func(e *env) outcome {
		return e.call("POST", "/api/auth/register", "", credentials("not-an-email", password))
	}, nil, nil, false})
	given(step{"register: short password", func(e *env) outcome {
		return e.call("POST", "/api/auth/register", "", credentials(s.email(A), "12345"))
	}, nil, nil, false})
	given(step{"register: numeric password", func(e *env) outcome {
		return e.call("POST", "/api/auth/register", "", `{"email":"`+s.email(A)+`","password":123456}`)
	}, nil, nil, false})
	given(step{"register: non-breaking space inside the address", func(e *env) outcome {
		return e.call("POST", "/api/auth/register", "", "{\"email\":\"a\\u00a0b@c.com\",\"password\":\""+password+"\"}")
	}, nil, nil, false})
	given(step{"register: an array as the body", func(e *env) outcome {
		return e.call("POST", "/api/auth/register", "", `[]`)
	}, nil, nil, false})
	given(step{"register: no body", func(e *env) outcome {
		return e.call("POST", "/api/auth/register", "", "")
	}, nil, nil, false})
	given(step{"register A", register(A, s.email(A), password), created, nil, false})
	given(step{"register A again", register(A, s.email(A), password), map[string]int{"node": 409, "go": 409}, nil, false})
	given(step{"register B", register(B, s.email(B), password), created, nil, false})
	given(step{"register: three emoji are six units long", register("emoji", s.email("emoji"), "😀😀😀"), created, nil, false})
	longPassword := strings.Repeat("x", 80)
	given(step{"register: a password longer than 72 bytes", register("long", s.email("long"), longPassword), created, nil, false})

	given(step{"login with the long password", login("long", s.email("long"), longPassword), ok, nil, false})
	given(step{"login with the emoji password", login("emoji", s.email("emoji"), "😀😀😀"), ok, nil, false})
	given(step{"login: wrong password", login("", s.email(A), "wrong-password"), nil, nil, false})
	given(step{"login: unknown address", login("", "nobody@example.com", password), nil, nil, false})
	given(step{"login: malformed address", login("", "nope", password), nil, nil, false})
	given(step{"login: numeric password", func(e *env) outcome {
		return e.call("POST", "/api/auth/login", "", `{"email":"`+s.email(A)+`","password":123456}`)
	}, nil, nil, false})
	given(step{"login: an array as the body", func(e *env) outcome {
		return e.call("POST", "/api/auth/login", "", `[]`)
	}, nil, nil, false})
	given(step{"login: no body", func(e *env) outcome {
		return e.call("POST", "/api/auth/login", "", "")
	}, nil, nil, false})

	serverError := map[string]int{"node": 500, "go": 500}
	unauthorized := map[string]int{"node": 401, "go": 401}
	given(step{"register: an unpaired surrogate in a field nobody reads", func(e *env) outcome {
		return e.remember("lone-a", e.call("POST", "/api/auth/register", "", `{"email":"`+s.email("lone-a")+`","password":"`+password+`","note":"\ud800"}`))
	}, created, nil, false})
	given(step{"register: an unpaired surrogate in the address", func(e *env) outcome {
		return e.call("POST", "/api/auth/register", "", `{"email":"x\ud800@example.com","password":"`+password+`"}`)
	}, serverError, nil, false})
	given(step{"register: a malformed address that also holds one", func(e *env) outcome {
		return e.call("POST", "/api/auth/register", "", `{"email":"nope\ud800","password":"`+password+`"}`)
	}, nil, nil, false})
	given(step{"register: an unpaired surrogate in the password", func(e *env) outcome {
		return e.call("POST", "/api/auth/register", "", `{"email":"`+s.email("lone-c")+`","password":"pass\ud800word123"}`)
	}, serverError, nil, false})
	given(step{"register that address again: nothing was created", register("lone", s.email("lone-c"), password), created, nil, false})
	given(step{"login: an unpaired surrogate in the password", func(e *env) outcome {
		return e.call("POST", "/api/auth/login", "", `{"email":"`+s.email(A)+`","password":"pass\ud800word123"}`)
	}, serverError, nil, false})
	given(step{"login: one in the password of an account that does not exist", func(e *env) outcome {
		return e.call("POST", "/api/auth/login", "", `{"email":"nobody@example.com","password":"pass\ud800word123"}`)
	}, unauthorized, nil, false})
	given(step{"login: one in an address nobody has", func(e *env) outcome {
		return e.call("POST", "/api/auth/login", "", `{"email":"nobody\ud800@example.com","password":"`+password+`"}`)
	}, serverError, nil, false})
	given(step{"login: an emoji in the password, which is a proper pair", login("", s.email(A), "wrong😀password"), unauthorized, nil, false})
	given(step{"login A", login(A, s.email(A), password), ok, nil, false})
	given(step{"login B", login(B, s.email(B), password), ok, nil, false})

	given(step{"sync without a token", func(e *env) outcome { return e.call("GET", "/api/sync", "", "") }, nil, nil, false})
	given(step{"push without a token", func(e *env) outcome { return e.call("POST", "/api/sync", "", "{}") }, nil, nil, false})
	given(step{"delete without a token", func(e *env) outcome { return e.call("POST", "/api/sync/delete", "", "{}") }, nil, nil, false})
	given(step{"sync with a garbage token", func(e *env) outcome {
		return e.withToken("GET", "/api/sync", "not.a.jwt", "")
	}, nil, nil, false})
	given(step{"sync with a token signed by another secret", func(e *env) outcome {
		token, err := auth.NewTokens("wrong-secret").Sign("someone")
		if err != nil {
			panic(err)
		}
		return e.withToken("GET", "/api/sync", token, "")
	}, nil, nil, false})
	if secret := os.Getenv("PARITY_JWT_SECRET"); secret != "" {
		given(step{"sync with a token that has expired", func(e *env) outcome {
			claims := jwt.MapClaims{"userId": e.ids[A], "exp": time.Now().Add(-time.Hour).Unix()}
			token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
			if err != nil {
				panic(err)
			}
			return e.withToken("GET", "/api/sync", token, "")
		}, map[string]int{"node": 401, "go": 401}, nil, false})
	}

	given(step{"A: empty pull", pull(A), ok, nil, false})
	given(step{"A: first push", push(A, `{
	  "projects":  [{"id":"{P}p1","name":"乌孙古道","createdAt":"2026-01-01T00:00:00.000Z","updatedAt":"2026-01-01T00:00:00.000Z"},
	                {"id":"{P}p2","name":"五台山","createdAt":"2026-01-02T00:00:00.000Z","updatedAt":"2026-01-02T00:00:00.000Z"}],
	  "categories":[{"id":"{P}c1","projectId":"{P}p1","name":"睡眠","updatedAt":"2026-01-01T00:00:00.000Z"},
	                {"id":"{P}c2","projectId":"{P}p1","parentId":"{P}c1","name":"帐篷","updatedAt":"2026-01-01T00:00:00.000Z"},
	                {"id":"{P}c3","projectId":"{P}p2","name":"炊事","updatedAt":"2026-01-02T00:00:00.000Z"}],
	  "equipment":[{"id":"{P}e1","projectId":"{P}p1","categoryId":"{P}c1","name":"睡袋","weight":0.85,"price":1299,"notes":"<b>蓬松度</b> 800 & 鹅绒","updatedAt":"2026-01-01T00:00:00.000Z"},
	               {"id":"{P}e2","projectId":"{P}p1","categoryId":"{P}c2","name":"帐篷","weight":null,"price":null,"notes":null,"updatedAt":"2026-01-01T00:00:00.000Z"},
	               {"id":"{P}e3","projectId":"{P}p2","categoryId":null,"name":"炉头","weight":0,"price":0,"notes":"","updatedAt":"2026-01-02T00:00:00.000Z"}],
	  "library":  [{"id":"{P}l1","name":"头灯","weight":0.03,"price":89,"notes":"常用","updatedAt":"2026-01-01T00:00:00.000Z"},
	               {"id":"{P}l2","name":"充电宝","updatedAt":"2026-01-03T00:00:00.000Z"}]}`), ok, nil, false})
	given(step{"A: pull", pull(A), ok, nil, false})
	given(step{"A: pull through the upper-case path with a trailing slash", func(e *env) outcome {
		return e.send("GET", "/API/SYNC/", e.tokens[A], "", "")
	}, ok, nil, false})
	given(step{"A: one millisecond older changes nothing", push(A, `{
	  "projects":  [{"id":"{P}p1","name":"OLDER","updatedAt":"2025-12-31T23:59:59.999Z"}],
	  "categories":[{"id":"{P}c1","projectId":"{P}p1","name":"OLDER","updatedAt":"2025-12-31T23:59:59.999Z"}],
	  "equipment":[{"id":"{P}e1","projectId":"{P}p1","name":"OLDER","weight":99,"updatedAt":"2025-12-31T23:59:59.999Z"}],
	  "library":  [{"id":"{P}l1","name":"OLDER","updatedAt":"2025-12-31T23:59:59.999Z"}]}`), ok, nil, false})
	given(step{"A: pull, unchanged", pull(A), ok, nil, false})
	given(step{"A: the same timestamp does count", push(A, `{
	  "projects":  [{"id":"{P}p1","name":"同时","updatedAt":"2026-01-01T00:00:00.000Z"}],
	  "equipment":[{"id":"{P}e1","projectId":"{P}p1","name":"同时","updatedAt":"2026-01-01T00:00:00.000Z"}]}`), ok, nil, false})
	given(step{"A: pull", pull(A), ok, nil, false})
	given(step{"A: a newer push replaces the columns", push(A, `{
	  "projects":  [{"id":"{P}p1","name":"乌孙古道（修订）","createdAt":"2099-01-01T00:00:00.000Z","updatedAt":"2026-02-01T00:00:00.000Z"}],
	  "categories":[{"id":"{P}c1","projectId":"{P}p1","parentId":"{P}none","name":"睡眠系统","updatedAt":"2026-02-01T00:00:00.000Z"}],
	  "equipment":[{"id":"{P}e1","projectId":"{P}p1","categoryId":null,"name":"睡袋","weight":"2.5","price":null,"notes":null,"updatedAt":"2026-02-01T00:00:00.000Z"}],
	  "library":  [{"id":"{P}l1","name":"头灯","weight":300,"updatedAt":"2026-02-01T00:00:00.000Z"}]}`), ok, nil, false})
	given(step{"A: pull", pull(A), ok, nil, false})
	given(step{"B: own rows, plus attempts on A's", push(B, `{
	  "projects":  [{"id":"{P}bp1","name":"B 的项目","updatedAt":"2026-09-01T00:00:00.000Z"},
	                {"id":"{P}p1","name":"改名","updatedAt":"2026-09-01T00:00:00.000Z"}],
	  "categories":[{"id":"{P}bc1","projectId":"{P}bp1","name":"B 的分类","updatedAt":"2026-09-01T00:00:00.000Z"},
	                {"id":"{P}c1","projectId":"{P}bp1","name":"搬走","updatedAt":"2026-09-01T00:00:00.000Z"},
	                {"id":"{P}bc2","projectId":"{P}p1","name":"塞进 A 的项目","updatedAt":"2026-09-01T00:00:00.000Z"}],
	  "equipment":[{"id":"{P}be1","projectId":"{P}bp1","name":"B 的装备","updatedAt":"2026-09-01T00:00:00.000Z"},
	                {"id":"{P}e1","projectId":"{P}bp1","name":"搬走","updatedAt":"2026-09-01T00:00:00.000Z"}],
	  "library":  [{"id":"{P}bl1","name":"B 的收藏","updatedAt":"2026-09-01T00:00:00.000Z"},
	                {"id":"{P}l1","name":"改名","updatedAt":"2026-09-01T00:00:00.000Z"}]}`), ok, nil, false})
	given(step{"A: pull, unchanged by B", pull(A), ok, nil, false})
	given(step{"B: pull, only B's own rows", pull(B), ok, nil, false})
	given(step{"B: delete A's rows", del(B, `{"projects":["{P}p1"],"categories":["{P}c1"],"equipment":["{P}e1"],"library":["{P}l1"]}`), ok, nil, false})
	given(step{"A: pull, unchanged by B's delete", pull(A), ok, nil, false})
	given(step{"B: pull, own rows still there", pull(B), ok, nil, false})
	given(step{"A: delete a category subtree and a library item", del(A, `{"categories":["{P}c2","{P}c1","{P}c1"],"equipment":["{P}e2","{P}e1"],"library":["{P}l2"]}`), ok, nil, false})
	given(step{"A: pull", pull(A), ok, nil, false})
	given(step{"A: re-push the deleted rows, newer", push(A, `{
	  "projects":  [{"id":"{P}p1","updatedAt":"2000-01-01T00:00:00.000Z"}],
	  "categories":[{"id":"{P}c1","projectId":"{P}p1","name":"复活","updatedAt":"2026-12-01T00:00:00.000Z"}],
	  "equipment":[{"id":"{P}e1","projectId":"{P}p1","categoryId":"{P}c1","name":"复活","updatedAt":"2026-12-01T00:00:00.000Z"}],
	  "library":  [{"id":"{P}l2","name":"复活","updatedAt":"2026-12-01T00:00:00.000Z"}]}`), ok, nil, false})
	given(step{"A: pull, nothing came back", pull(A), ok, nil, false})
	given(step{"A: delete a project with everything in it", del(A, `{"projects":["{P}p2"],"categories":["{P}c3"],"equipment":["{P}e3"]}`), ok, nil, false})
	given(step{"A: pull", pull(A), ok, nil, false})
	given(step{"A: re-push the deleted project", push(A, `{"projects":[{"id":"{P}p2","name":"复活","updatedAt":"2026-12-01T00:00:00.000Z"}]}`), ok, nil, false})
	given(step{"A: pull", pull(A), ok, nil, false})

	given(step{"A: coercions and odd shapes", push(A, `{
	  "rules": "not an array, ignored",
	  "categories": null,
	  "extra": {"ignored": true},
	  "projects": [
	    {"id": {N}, "name": 42, "createdAt": 1700000000000},
	    {"id": "{P}p-null-name", "name": null, "updatedAt": "not a date"},
	    {"id": "{P}p-space", "name": "", "updatedAt": "2026-03-01 12:00:00.250"},
	    {"id": "{P}p-dup", "name": "first", "updatedAt": "2026-03-01T00:00:00.000Z"},
	    {"id": "{P}p-dup", "name": "second, same timestamp", "updatedAt": "2026-03-01T00:00:00.000Z"},
	    {"id": "{P}p-dup", "name": "third, same timestamp", "updatedAt": "2026-03-01T00:00:00.000Z"}
	  ],
	  "equipment": [
	    {"id": "{P}e-str", "projectId": "{P}p1", "name": "字符串数字", "weight": " 1.5 ", "price": "", "notes": 123, "updatedAt": "2026-03-01T00:00:00.000Z"},
	    {"id": "{P}e-zero", "projectId": "{P}p1", "name": "布尔值", "weight": true, "price": [], "updatedAt": "2026-03-01T00:00:00.000Z"},
	    {"id": "{P}e-frac", "projectId": "{P}p1", "name": "多余的小数位", "updatedAt": "2026-03-01T00:00:00.123456Z"},
	    {"id": "{P}e-num", "projectId": "{P}p1", "name": "负零与小数", "weight": -0, "price": "1e-7", "notes": "x", "updatedAt": "2026-03-01T00:00:00.000Z"},
	    {"id": "{P}e-hex", "projectId": "{P}p1", "name": "十六进制", "weight": "0x10", "price": "1e3", "updatedAt": "2026-03-01T00:00:00.000Z"},
	    {"id": "{P}e-true", "projectId": "{P}p1", "name": "true", "notes": false, "updatedAt": "2026-03-01T00:00:00.000Z"}
	  ],
	  "library": [
	    {"id": "{P}l-noname", "name": null, "updatedAt": "2026-03-01T00:00:00.000Z"},
	    {"id": "{P}l-big", "name": "大数", "weight": 1e21, "price": -0, "notes": "", "updatedAt": "2026-03-01T00:00:00.000Z"}
	  ]}`), ok, nil, false})
	given(step{"A: pull", pull(A), ok, nil, false})
	given(step{"A: a category for an owned project that is not in the push", push(A, `{
	  "categories":[{"id":"{P}c-orphan","projectId":"{P}p1","name":"不会入库","updatedAt":"2026-03-01T00:00:00.000Z"}]}`), ok, nil, false})
	given(step{"A: push the project again, the category is still absent", push(A, `{"projects":[{"id":"{P}p1","updatedAt":"2026-02-01T00:00:00.000Z"}]}`), ok, nil, false})
	given(step{"A: an empty push", push(A, `{}`), ok, nil, false})
	given(step{"A: an array as the body does nothing", func(e *env) outcome { return e.call("POST", "/api/sync", A, "[]") }, ok, nil, false})

	given(step{"A: a push declared as text/plain does nothing", func(e *env) outcome {
		return e.declared(A, "text/plain", `{"projects":[{"id":"{P}p-plain","name":"不会入库"}]}`)
	}, ok, nil, false})
	given(step{"A: a push with no Content-Type at all does nothing", func(e *env) outcome {
		return e.declared(A, "", `{"projects":[{"id":"{P}p-none","name":"不会入库"}]}`)
	}, ok, nil, false})
	given(step{"A: a push declared as vnd.api+json does nothing", func(e *env) outcome {
		return e.declared(A, "application/vnd.api+json", `{"projects":[{"id":"{P}p-vnd","name":"不会入库"}]}`)
	}, ok, nil, false})
	given(step{"A: a push with a charset the parser does not know", func(e *env) outcome {
		return e.declared(A, "application/json; charset=gbk", `{"projects":[{"id":"{P}p-gbk","name":"不会入库"}]}`)
	}, map[string]int{"node": 500, "go": 500}, nil, false})
	given(step{"A: a push declared with a UTF-8 charset goes through", func(e *env) outcome {
		return e.declared(A, "Application/JSON; Charset=UTF-8", `{"projects":[{"id":"{P}p-utf8","name":"入库","updatedAt":"2026-03-01T00:00:00.000Z"}]}`)
	}, ok, nil, false})
	given(step{"register declared as text/plain", func(e *env) outcome {
		return e.send("POST", "/api/auth/register", "", "text/plain", `{"email":"`+s.email("plain")+`","password":"`+password+`"}`)
	}, nil, nil, false})
	given(step{"A: pull", pull(A), ok, nil, false})

	given(step{"A: numbers that are not numbers become null", push(A, `{
	  "equipment":[{"id":"{P}e-nan","projectId":"{P}p1","name":"不是数字","weight":"abc","price":"x","updatedAt":"2026-06-01T00:00:00.000Z"},
	               {"id":"{P}e-inf","projectId":"{P}p1","name":"无穷","weight":"-Infinity","price":"1e999","notes":"x","updatedAt":"2026-06-01T00:00:00.000Z"},
	               {"id":"{P}e-obj","projectId":"{P}p1","name":"对象","weight":{"a":1},"price":[1,2],"updatedAt":"2026-06-01T00:00:00.000Z"},
	               {"id":"{P}e-und","projectId":"{P}p1","name":"undefined 与空白","weight":"undefined","price":"   ","notes":"x","updatedAt":"2026-06-01T00:00:00.000Z"},
	               {"id":"{P}e-false","projectId":"{P}p1","name":"false 与单个元素的数组","weight":false,"price":[5],"notes":"x","updatedAt":"2026-06-01T00:00:00.000Z"}],
	  "library":  [{"id":"{P}l-nan","name":"不是数字","weight":"abc","price":"Infinity","notes":"x"}]}`), ok, nil, false})
	given(step{"A: a newer push puts real numbers back", push(A, `{
	  "equipment":[{"id":"{P}e-nan","projectId":"{P}p1","weight":1.25,"price":0,"updatedAt":"2027-06-02T00:00:00.000Z"}],
	  "library":  [{"id":"{P}l-nan","name":"数字","weight":2,"price":3,"updatedAt":"2027-06-02T00:00:00.000Z"}]}`), ok, nil, false})
	given(step{"A: pull", pull(A), ok, nil, false})
	given(step{"A: strings out of anything", push(A, `{
	  "projects": [{"name":"没有 id，一个"},
	                {"name":"没有 id，两个"},
	                {"id":"","name":"空 id"},
	                {"id":null,"name":"null id"},
	                {"id":{"a":1},"name":{"k":1}},
	                {"id":"{P}p-arr","name":["a","b"],"updatedAt":["2026-07-07T12:00:00.250Z"]},
	                {"id":"{P}p-true","name":true,"createdAt":1700000000000,"updatedAt":{}}],
	  "categories":[{"id":"{P}c-5","projectId":"{P}p-arr","parentId":[],"name":5,"updatedAt":"2026-07-01T00:00:00.000Z"},
	                {"id":"{P}c-obj","projectId":"[object Object]","parentId":{"x":1},"name":false,"updatedAt":"2026-07-01T00:00:00.000Z"}],
	  "equipment":[{"id":"{P}e-str-arr","projectId":"{P}p-arr","categoryId":[],"notes":[1,2],"updatedAt":["2026"]},
	               {"name":"没有 id 的装备","projectId":"{P}p-arr"}],
	  "library":  [{"name":"收藏没有 id，一","weight":"abc"},{"name":"收藏没有 id，二","price":"1e3","notes":false}]}`), ok, nil, false})
	given(step{"A: pull", pull(A), ok, nil, false})
	given(step{"A: the row without an id is pushed again, newer", push(A, `{"projects":[{"name":"没有 id，三","updatedAt":"2027-01-01T00:00:00.000Z"}]}`), ok, nil, false})
	given(step{"A: delete rows whose ids are odd", del(A, `{"projects":["","null","[object Object]","undefined"],"equipment":["undefined"]}`), ok, nil, false})
	given(step{"A: pull", pull(A), ok, nil, false})

	given(step{"A: NUL, U+2028, an emoji and an escape pair", push(A, `{
	  "library":  [{"id":"{P}l-nul","name":"a\u0000b","updatedAt":"2026-07-01T00:00:00.000Z"},
	               {"id":"{P}l-2028","name":"a\u2028b","notes":"x","updatedAt":"2026-07-01T00:00:00.000Z"},
	               {"id":"{P}l-pair","name":"c\ud83d\ude00d","updatedAt":"2026-07-01T00:00:00.000Z"}]}`), ok, nil, false})
	given(step{"A: a push with a good row before an unpaired surrogate", push(A, `{
	  "library":  [{"id":"{P}l-before","name":"只在 Node 里写进去"},{"id":"{P}l-lone","name":"\ud800"}]}`), serverError, nil, false})
	given(step{"A: remove the row only the Node.js backend wrote", del(A, `{"library":["{P}l-before"]}`), ok, nil, false})
	given(step{"A: pull", pull(A), ok, nil, false})
	given(step{"A: an unpaired surrogate in a row that is skipped", push(A, `{
	  "categories":[{"id":"{P}c-lone\ud800","projectId":"not-owned","name":"\ud800"}]}`), ok, nil, false})
	given(step{"A: a low surrogate on its own, in notes", push(A, `{
	  "projects":  [{"id":"{P}p1","updatedAt":"2000-01-01T00:00:00.000Z"}],
	  "equipment":[{"id":"{P}e-lone","projectId":"{P}p1","name":"好的","notes":"x\udc00y"}]}`), serverError, nil, false})
	given(step{"A: delete with an unpaired surrogate in an id", del(A, `{"library":["\ud800"]}`), serverError, nil, false})
	given(step{"A: pull", pull(A), ok, nil, false})

	given(step{"A: delete with ids of every shape", del(A, `{"projects":["{P}p-space",3,null],"equipment":"not an array","library":["{P}l-noname","{P}l-noname"]}`), ok, nil, false})
	given(step{"A: delete with an empty body", func(e *env) outcome { return e.call("POST", "/api/sync/delete", A, "") }, ok, nil, false})
	given(step{"A: pull", pull(A), ok, nil, false})
	given(step{"B: pull", pull(B), ok, nil, false})

	var bulkCategoryIDs, bulkLibraryIDs []string
	for i := range bulkRows {
		bulkCategoryIDs = append(bulkCategoryIDs, fmt.Sprintf(`"%sk-%04d"`, s.prefix, i))
	}
	for i := range bulkLibrary {
		bulkLibraryIDs = append(bulkLibraryIDs, fmt.Sprintf(`"%skl-%04d"`, s.prefix, i))
	}
	given(step{"A: a push of many rows", func(e *env) outcome {
		var projects, categories, equipment, library []string
		for _, name := range []string{"kb-a", "kb-b"} {
			projects = append(projects, fmt.Sprintf(`{"id":"%s%s","name":"批量 %s","updatedAt":"2026-04-01T00:00:00.000Z"}`, s.prefix, name, name))
		}
		for i := range bulkRows {
			project, stamp := s.prefix+"kb-a", fmt.Sprintf("2026-04-01T00:00:00.%03dZ", i)
			if i%2 == 1 {
				project = s.prefix + "kb-b"
			}
			categories = append(categories, fmt.Sprintf(`{"id":"%sk-%04d","projectId":"%s","name":"分类 %d","updatedAt":"%s"}`, s.prefix, i, project, i, stamp))
			equipment = append(equipment, fmt.Sprintf(`{"id":"%ske-%04d","projectId":"%s","categoryId":"%sk-%04d","name":"装备 %d","weight":%d.5,"updatedAt":"%s"}`, s.prefix, i, project, s.prefix, i, i, i, stamp))
			if i < bulkLibrary {
				library = append(library, fmt.Sprintf(`{"id":"%skl-%04d","name":"收藏 %d","updatedAt":"%s"}`, s.prefix, i, i, stamp))
			}
		}
		body := fmt.Sprintf(`{"projects":[%s],"categories":[%s],"equipment":[%s],"library":[%s]}`,
			strings.Join(projects, ","), strings.Join(categories, ","), strings.Join(equipment, ","), strings.Join(library, ","))
		return e.call("POST", "/api/sync", A, body)
	}, ok, nil, false})
	given(step{"A: pull, many rows", pull(A), ok, nil, false})
	given(step{"A: delete many rows at once", func(e *env) outcome {
		body := fmt.Sprintf(`{"categories":[%s],"library":[%s]}`, strings.Join(bulkCategoryIDs, ","), strings.Join(bulkLibraryIDs, ","))
		return e.call("POST", "/api/sync/delete", A, body)
	}, ok, nil, false})
	given(step{"A: pull, the many rows are gone", pull(A), ok, nil, false})
	given(step{"B: pull, untouched", pull(B), ok, nil, false})

	given(step{"login with a number as the body", func(e *env) outcome {
		return e.call("POST", "/api/auth/login", "", `5`)
	}, map[string]int{"node": 500, "go": 400}, nil, true})
	given(step{"push with broken JSON", func(e *env) outcome { return e.call("POST", "/api/sync", A, `{"projects":[`) },
		map[string]int{"node": 500, "go": 400}, nil, true})
	given(step{"push with a number as the body", func(e *env) outcome { return e.call("POST", "/api/sync", A, `5`) },
		map[string]int{"node": 500, "go": 400}, nil, true})
	given(step{"push whose list holds null", push(A, `{"categories":[null]}`), map[string]int{"node": 500, "go": 400}, nil, true})
	given(step{"push whose list holds a number", push(A, `{"categories":[1]}`), map[string]int{"node": 200, "go": 400}, nil, true})
	given(step{"push above the 5 MB limit", func(e *env) outcome {
		return e.call("POST", "/api/sync", A, `{"x":"`+strings.Repeat("A", 5<<20)+`"}`)
	}, map[string]int{"node": 500, "go": 413}, nil, true})
	given(step{"unknown path", func(e *env) outcome { return e.call("GET", "/api/nope", A, "") },
		map[string]int{"node": 404, "go": 404}, nil, true})
	given(step{"unknown method", func(e *env) outcome { return e.call("PUT", "/api/sync", A, "{}") },
		map[string]int{"node": 404, "go": 404}, nil, true})
	given(step{"A: pull, the rejected pushes wrote nothing", pull(A), ok, nil, false})

	return steps
}

var instant = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z$`)

func normalize(v any, e *env) any {
	switch x := v.(type) {
	case map[string]any:
		for key, value := range x {
			x[key] = normalize(value, e)
		}
	case []any:
		for i, value := range x {
			x[i] = normalize(value, e)
		}
	case string:
		for role, token := range e.tokens {
			if x == token {
				return "<token:" + role + ">"
			}
		}
		for role, id := range e.ids {
			if x == id {
				return "<userId:" + role + ">"
			}
		}

		if instant.MatchString(x) {
			if when, err := time.Parse("2006-01-02T15:04:05.000Z", x); err == nil {
				if d := time.Since(when); d > -time.Minute && d < 30*time.Minute {
					return "<now>"
				}
			}
		}
	}
	return v
}

func canonical(v any) string {
	out, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	return string(out)
}

func brief(s string) string {
	if len(s) > 1500 {
		return s[:1500] + "…"
	}
	return s
}

func backends(t *testing.T) (*env, *env) {
	t.Helper()
	nodeURL, goURL := os.Getenv("PARITY_NODE_URL"), os.Getenv("PARITY_GO_URL")
	if nodeURL == "" || goURL == "" {
		t.Fatal("PARITY_NODE_URL and PARITY_GO_URL are required when running with -tags=parity")
	}
	return &env{name: "node", baseURL: nodeURL, tokens: map[string]string{}, ids: map[string]string{}},
		&env{name: "go", baseURL: goURL, tokens: map[string]string{}, ids: map[string]string{}}
}

func replay(t *testing.T, node, target *env, steps []step) {
	t.Helper()
	matched, documentedDifferences := 0, 0
	for _, st := range steps {
		a, b := st.run(node), st.run(target)
		for _, side := range []struct {
			name string
			o    outcome
		}{{"node", a}, {"go", b}} {
			if want := st.want[side.name]; want != 0 && side.o.status != want {
				t.Fatalf("step %q: %s answered %d %s, want %d", st.name, side.name, side.o.status, brief(canonical(side.o.body)), want)
			}
			if want := st.wantBody[side.name]; want != "" && canonical(side.o.body) != want {
				t.Fatalf("step %q: %s answered %d %s, want %s", st.name, side.name, side.o.status, brief(canonical(side.o.body)), want)
			}
		}
		if st.ignoreBody {
			documentedDifferences++
			t.Logf("step %q may differ: node %d %s | go %d %s", st.name, a.status, brief(canonical(a.body)), b.status, brief(canonical(b.body)))
			continue
		}
		na, nb := normalize(a.body, node), normalize(b.body, target)
		if a.status != b.status || canonical(na) != canonical(nb) {
			t.Fatalf("step %q:\n  node %d %s\n  go   %d %s", st.name, a.status, brief(canonical(na)), b.status, brief(canonical(nb)))
		}
		matched++
	}
	t.Logf("%d steps matched; %d documented differences checked", matched, documentedDifferences)
}

func TestGoBackendAnswersLikeTheNodeBackend(t *testing.T) {
	node, target := backends(t)
	sc := scenario{
		prefix:    os.Getenv("PARITY_RUN"),
		numID:     91001,
		prevEmail: os.Getenv("PARITY_PREV_EMAIL"),
	}
	if sc.prefix == "" {
		sc.prefix = "r1-"
	}
	if !strings.HasSuffix(sc.prefix, "-") {
		sc.prefix += "-"
	}
	if n, err := strconv.Atoi(os.Getenv("PARITY_NUM")); err == nil {
		sc.numID = n
	}
	replay(t, node, target, sc.build())

	for _, role := range []string{"A", "B", "long", "emoji", "prev"} {
		for _, e := range []*env{node, target} {
			if e.tokens[role] == "" {
				continue
			}
			c, err := readToken(e.tokens[role])
			if err != nil || c.alg != "HS256" || c.lifetime != int64((7*24*time.Hour)/time.Second) || c.userID != e.ids[role] {
				t.Errorf("%s %s: token says %+v, %v; its user is %q", e.name, role, c, err, e.ids[role])
			}
		}
	}

	for _, cross := range []struct {
		from, to *env
	}{{node, target}, {target, node}} {
		o := cross.to.withToken("GET", "/api/sync", cross.from.tokens["A"], "")
		if o.status != http.StatusOK {
			t.Errorf("a token issued by the %s backend is rejected by the %s backend: %d %s",
				cross.from.name, cross.to.name, o.status, brief(canonical(o.body)))
		}
	}

	optionsHeaders := func(e *env, path string, preflight bool) (int, http.Header) {
		req, _ := http.NewRequest(http.MethodOptions, e.baseURL+path, nil)
		if preflight {
			req.Header.Set("Origin", "https://example.com")
			req.Header.Set("Access-Control-Request-Method", "POST")
			req.Header.Set("Access-Control-Request-Headers", "authorization,content-type")
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s: OPTIONS %s: %v", e.name, path, err)
		}
		res.Body.Close()
		return res.StatusCode, res.Header
	}
	for _, c := range []struct {
		path      string
		preflight bool
	}{
		{"/api/sync", true}, {"/api/sync", false}, {"/api/nope", false},
	} {
		aStatus, aHeader := optionsHeaders(node, c.path, c.preflight)
		bStatus, bHeader := optionsHeaders(target, c.path, c.preflight)
		if aStatus != bStatus || aStatus != http.StatusNoContent {
			t.Errorf("OPTIONS %s (preflight %v): node %d, go %d; want 204", c.path, c.preflight, aStatus, bStatus)
		}
		for _, name := range []string{"Access-Control-Allow-Origin", "Access-Control-Allow-Methods", "Access-Control-Allow-Headers", "Vary"} {
			if a, b := aHeader.Get(name), bHeader.Get(name); a != b || a == "" && name != "Access-Control-Allow-Headers" {
				t.Errorf("OPTIONS %s (preflight %v): %s is %q on node and %q on go", c.path, c.preflight, name, a, b)
			}
		}
	}

	for _, e := range []*env{node, target} {
		res, err := http.Get(e.baseURL + "/api/health")
		if err != nil {
			t.Fatalf("%s: health: %v", e.name, err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusOK || res.Header.Get("Access-Control-Allow-Origin") != "*" {
			t.Errorf("%s: health answered %d with %v", e.name, res.StatusCode, res.Header)
		}
	}

	var healthTags [2]string
	for i, e := range []*env{node, target} {
		for _, path := range []string{"/api/health", "/api/sync"} {
			token := e.tokens["A"]
			answer := e.send("GET", path, token, "", "")
			tag := answer.header.Get("ETag")
			again := e.send("GET", path, token, "", "", "If-None-Match", tag)
			stale := e.send("GET", path, token, "", "", "If-None-Match", `W/"0-nothing"`)
			reload := e.send("GET", path, token, "", "", "If-None-Match", tag, "Cache-Control", "no-cache")
			if answer.status != http.StatusOK || !strings.HasPrefix(tag, `W/"`) {
				t.Errorf("%s: GET %s = %d with ETag %q", e.name, path, answer.status, tag)
			}
			if again.status != http.StatusNotModified || again.body != "" || again.header.Get("Content-Type") != "" {
				t.Errorf("%s: GET %s with its own ETag = %d %v", e.name, path, again.status, again.header)
			}
			if stale.status != http.StatusOK || reload.status != http.StatusOK {
				t.Errorf("%s: GET %s: stale tag answered %d, a reload %d", e.name, path, stale.status, reload.status)
			}
			if path == "/api/health" {
				healthTags[i] = tag
			}
		}
	}
	if healthTags[0] == "" || healthTags[0] != healthTags[1] {
		t.Errorf("the health check's ETag is %q on node and %q on go", healthTags[0], healthTags[1])
	}
}

type tokenClaims struct {
	alg      string
	userID   string
	lifetime int64
}

func readToken(token string) (tokenClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return tokenClaims{}, fmt.Errorf("not a JWT")
	}
	decode := func(part string) (map[string]any, error) {
		raw, err := base64.RawURLEncoding.DecodeString(part)
		var out map[string]any
		if err != nil {
			return nil, err
		}
		err = json.Unmarshal(raw, &out)
		return out, err
	}
	header, err := decode(parts[0])
	if err != nil {
		return tokenClaims{}, err
	}
	payload, err := decode(parts[1])
	if err != nil {
		return tokenClaims{}, err
	}
	iat, _ := payload["iat"].(float64)
	exp, _ := payload["exp"].(float64)
	c := tokenClaims{lifetime: int64(exp) - int64(iat)}
	c.alg, _ = header["alg"].(string)
	c.userID, _ = payload["userId"].(string)
	return c, nil
}
