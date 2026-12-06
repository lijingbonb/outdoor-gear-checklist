package store

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"
)

var testNow = time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)

func TestDecodePushFollowsMergeJS(t *testing.T) {
	body := []byte(`{
	  "projects": [
	    {"id": "p1", "name": "乌孙古道", "userId": "someone-else",
	     "createdAt": "2026-07-01T00:00:00.000Z", "updatedAt": "2026-07-02T03:04:05.678Z"},
	    {"id": 123, "name": null, "updatedAt": "not a date"},
	    {"id": "p3", "name": 42, "createdAt": "", "updatedAt": 0},
	    {"id": "p4", "name": ""}
	  ],
	  "categories": [
	    {"id": "c1", "projectId": "p1", "parentId": null, "name": "睡眠", "updatedAt": "2026-07-01T00:00:00Z"},
	    {"id": "c2", "projectId": 2.5, "parentId": "c1", "name": true, "unexpected": 1},
	    {"id": "c3", "projectId": "p3"}
	  ],
	  "equipment": [
	    {"id": "e1", "projectId": "p1", "categoryId": "c1", "name": "帐篷", "weight": "1.25", "price": "",
	     "notes": 123, "updatedAt": "2026-07-01T00:00:00Z"},
	    {"id": "e2", "projectId": "p1", "categoryId": 5, "name": false, "weight": true, "price": null, "notes": null},
	    {"id": "e3", "projectId": "p3", "price": [], "notes": ""}
	  ],
	  "library": [
	    {"id": "l1", "userId": "someone-else", "name": "炉头", "weight": "2", "price": 199, "notes": "x", "updatedAt": "2026-07-01T00:00:00Z"}
	  ],
	  "rules": "not an array, ignored",
	  "somethingElse": {"ignored": true}
	}`)
	in, err := DecodePush(body, "user-A", testNow)
	if err != nil {
		t.Fatal(err)
	}

	given := time.Date(2026, 7, 2, 3, 4, 5, 678000000, time.UTC)
	wantProjects := []ProjectInput{
		{"p1", "user-A", "乌孙古道", time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), given},
		{"123", "user-A", "未命名项目", testNow, testNow},
		{"p3", "user-A", "42", testNow, testNow},
		{"p4", "user-A", "", testNow, testNow},
	}
	if !reflect.DeepEqual(in.Projects, wantProjects) {
		t.Errorf("projects:\n got %+v\nwant %+v", in.Projects, wantProjects)
	}

	july1 := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	parent := "c1"
	wantCategories := []CategoryInput{
		{"c1", "p1", nil, "睡眠", july1},
		{"c2", "2.5", &parent, "true", testNow},
		{"c3", "p3", nil, "未命名分类", testNow},
	}
	if !reflect.DeepEqual(in.Categories, wantCategories) {
		t.Errorf("categories:\n got %+v\nwant %+v", in.Categories, wantCategories)
	}

	f := func(v float64) *float64 { return &v }
	s := func(v string) *string { return &v }
	cat1, cat5, emptyNotes := "c1", "5", ""
	wantEquipment := []EquipmentInput{
		{"e1", "p1", &cat1, "帐篷", f(1.25), f(0), s("123"), july1},
		{"e2", "p1", &cat5, "false", f(1), nil, nil, testNow},
		{"e3", "p3", nil, "未命名装备", nil, f(0), &emptyNotes, testNow},
	}
	if !reflect.DeepEqual(in.Equipment, wantEquipment) {
		t.Errorf("equipment:\n got %+v\nwant %+v", in.Equipment, wantEquipment)
	}

	wantLibrary := []LibraryItemInput{
		{"l1", "user-A", "炉头", f(2), f(199), s("x"), july1},
	}
	if !reflect.DeepEqual(in.Library, wantLibrary) {
		t.Errorf("library:\n got %+v\nwant %+v", in.Library, wantLibrary)
	}
}

func TestDecodePushCoercesInsteadOfRefusing(t *testing.T) {
	in, err := DecodePush([]byte(`{
	  "projects": [
	    {"name": "没有 id，一个"},
	    {"name": "没有 id，两个"},
	    {"id": "", "name": "空 id"},
	    {"id": null, "name": "null id"},
	    {"id": {"a": 1}, "name": {"k": 1}},
	    {"id": "p-arr", "name": ["a", "b"], "updatedAt": ["2026-07-07T12:00:00.250Z"]},
	    {"id": "p-true", "name": true, "createdAt": 1700000000000, "updatedAt": {}}
	  ],
	  "categories": [
	    {"name": "没有 id 也没有项目"},
	    {"id": "c-1", "projectId": "p-arr", "parentId": [], "name": 5},
	    {"id": "c-2", "projectId": "[object Object]", "parentId": {"x": 1}, "name": false}
	  ],
	  "equipment": [
	    {"id": "e-1", "projectId": "p-arr", "categoryId": [], "notes": [1, 2], "weight": [5], "price": [1, 2], "updatedAt": ["2026"]},
	    {"name": "没有 id 的装备", "projectId": "p-arr"}
	  ],
	  "library": [
	    {"name": "收藏没有 id", "weight": "abc"},
	    {"id": "l-3", "name": "ok", "notes": false, "price": "1e3", "updatedAt": [2026]}
	  ]
	}`), "user-A", testNow)
	if err != nil {
		t.Fatal(err)
	}

	if got := in.Projects; len(got) != 7 ||
		got[0].ID != "undefined" || got[0].Name != "没有 id，一个" || !got[0].CreatedAt.Equal(testNow) ||
		got[1].ID != "undefined" || got[1].Name != "没有 id，两个" ||
		got[2].ID != "" || got[2].Name != "空 id" ||
		got[3].ID != "null" ||
		got[4].ID != "[object Object]" || got[4].Name != "[object Object]" ||
		got[5].Name != "a,b" || !got[5].UpdatedAt.Equal(time.Date(2026, 7, 7, 12, 0, 0, 250000000, time.UTC)) ||
		got[6].Name != "true" || !got[6].CreatedAt.Equal(time.UnixMilli(1700000000000)) || !got[6].UpdatedAt.Equal(testNow) {
		t.Errorf("projects:\n got %+v", got)
	}

	empty, object := "", "[object Object]"
	wantCategories := []CategoryInput{
		{"undefined", "undefined", nil, "没有 id 也没有项目", testNow},
		{"c-1", "p-arr", &empty, "5", testNow},
		{"c-2", object, &object, "false", testNow},
	}
	if !reflect.DeepEqual(in.Categories, wantCategories) {
		t.Errorf("categories:\n got %+v\nwant %+v", in.Categories, wantCategories)
	}

	newYear := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	f, s := func(v float64) *float64 { return &v }, func(v string) *string { return &v }
	wantEquipment := []EquipmentInput{
		{"e-1", "p-arr", &empty, "未命名装备", f(5), nil, s("1,2"), newYear},
		{"undefined", "p-arr", nil, "没有 id 的装备", nil, nil, nil, testNow},
	}
	if !reflect.DeepEqual(in.Equipment, wantEquipment) {
		t.Errorf("equipment:\n got %+v\nwant %+v", in.Equipment, wantEquipment)
	}

	wantLibrary := []LibraryItemInput{
		{"undefined", "user-A", "收藏没有 id", nil, nil, nil, testNow},
		{"l-3", "user-A", "ok", nil, f(1000), s("false"), newYear},
	}
	if !reflect.DeepEqual(in.Library, wantLibrary) {
		t.Errorf("library:\n got %+v\nwant %+v", in.Library, wantLibrary)
	}
}

func TestNumbersThatAreNotFiniteAreNull(t *testing.T) {
	zero, one, five := 0.0, 1.0, 5.0
	for _, c := range []struct {
		value string
		want  *float64
	}{
		{`"abc"`, nil}, {`"Infinity"`, nil}, {`"-Infinity"`, nil}, {`"1e999"`, nil},
		{`"undefined"`, nil}, {`"NaN"`, nil}, {`{"a": 1}`, nil}, {`[1, 2]`, nil},
		{`null`, nil},
		{`-0`, &zero}, {`"-0"`, &zero}, {`"-1e-999"`, &zero},
		{`"   "`, &zero}, {`[]`, &zero}, {`false`, &zero},
		{`true`, &one},
		{`[5]`, &five},
	} {
		in, err := DecodePush([]byte(`{"library":[{"id":"l","weight":`+c.value+`}]}`), "u", testNow)
		if err != nil {
			t.Fatalf("%s: %v", c.value, err)
		}
		got := in.Library[0].Weight
		switch {
		case c.want == nil && got != nil:
			t.Errorf("weight %s: stored %v, want NULL", c.value, *got)
		case c.want != nil && (got == nil || *got != *c.want || math.Signbit(*got)):
			t.Errorf("weight %s: stored %v, want %v", c.value, got, *c.want)
		}
	}

	in, err := DecodePush([]byte(`{"library":[{"id":"l"}]}`), "u", testNow)
	if err != nil || in.Library[0].Weight != nil {
		t.Errorf("an absent weight: %v, %v", in.Library[0].Weight, err)
	}
}

func TestUnpairedSurrogatesAreSeenOnTheStoredStrings(t *testing.T) {
	in, err := DecodePush([]byte(`{
	  "projects": [{"id": "p-ok", "name": "好的"}, {"id": "p-bad", "name": "x\uE000\ud800y"}],
	  "categories": [{"id": "c-id", "projectId": "p-ok", "name": "\uE000\udc00"},
	                 {"id": "c-parent", "projectId": "p-ok", "parentId": "\uE000\udfff", "name": "好的"},
	                 {"id": "c-project", "projectId": "\uE000\ud800", "name": "好的"},
	                 {"id": "c-ok", "projectId": "p-ok", "name": "😀 \u0000"}],
	  "equipment": [{"id": "e-notes", "projectId": "p-ok", "notes": "\uE000\ud800"},
	                {"id": "e-weight", "projectId": "p-ok", "weight": "1\uE000\ud800", "notes": "好的"}],
	  "library": [{"id": "l-name", "name": "\uE000\ud800"}, {"id": "l-ok", "name": "好的"}]
	}`), "u", testNow)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		what string
		got  bool
		want bool
	}{
		{"project p-ok", in.Projects[0].unpairedSurrogate(), false},
		{"project p-bad", in.Projects[1].unpairedSurrogate(), true},
		{"category c-id", in.Categories[0].unpairedSurrogate(), true},
		{"category c-parent", in.Categories[1].unpairedSurrogate(), true},
		{"category c-project", in.Categories[2].unpairedSurrogate(), true},
		{"category c-ok", in.Categories[3].unpairedSurrogate(), false},
		{"equipment e-notes", in.Equipment[0].unpairedSurrogate(), true},

		{"equipment e-weight", in.Equipment[1].unpairedSurrogate(), false},
		{"library l-name", in.Library[0].unpairedSurrogate(), true},
		{"library l-ok", in.Library[1].unpairedSurrogate(), false},
	} {
		if c.got != c.want {
			t.Errorf("%s: unpairedSurrogate = %v, want %v", c.what, c.got, c.want)
		}
	}
	if in.Equipment[1].Weight != nil {
		t.Errorf("a weight of \"1<unpaired surrogate>\" was read as %v", *in.Equipment[1].Weight)
	}
}

func TestDecodePushEmptyShapes(t *testing.T) {
	for name, body := range map[string]string{
		"no body":                    "",
		"whitespace only":            "  \n\t",
		"empty object":               "{}",
		"array":                      "[]",
		"all null":                   `{"projects": null, "categories": null, "equipment": null, "library": null}`,
		"empty arrays":               `{"projects": [], "categories": [], "equipment": [], "library": []}`,
		"values that are not arrays": `{"projects": "x", "categories": 1, "equipment": {}, "library": true}`,
	} {
		in, err := DecodePush([]byte(body), "u", testNow)
		if err != nil || len(in.Projects)+len(in.Categories)+len(in.Equipment)+len(in.Library) != 0 {
			t.Errorf("%s: in=%+v err=%v", name, in, err)
		}
	}
}

func TestDecodePushRejectsUnreadableBodies(t *testing.T) {
	cases := map[string]string{
		`{"projects": [1]}`:                                          "projects[0] 必须是一个对象",
		`{"projects": [null]}`:                                       "projects[0] 必须是一个对象",
		`{"projects": [[]]}`:                                         "projects[0] 必须是一个对象",
		`{"projects": ["p"]}`:                                        "projects[0] 必须是一个对象",
		`{"projects": [true]}`:                                       "projects[0] 必须是一个对象",
		`{"equipment": [{"id": "e1"}], "categories": [5]}`:           "categories[0] 必须是一个对象",
		`{"projects": [{"id": "ok"}, 7], "library": "not an array"}`: "projects[1] 必须是一个对象",
		`{"projects": [`:                                             "请求体不是合法的 JSON",
		`5`:                                                          "请求体必须是一个 JSON 对象",
		`null`:                                                       "请求体必须是一个 JSON 对象",
		`"text"`:                                                     "请求体必须是一个 JSON 对象",
		`true`:                                                       "请求体必须是一个 JSON 对象",
	}
	for body, want := range cases {
		in, err := DecodePush([]byte(body), "u", testNow)
		assertInputError(t, body, err, want)
		if in != nil {
			t.Errorf("%q: returned a push along with the error", body)
		}
	}
}

func TestTooManyProjectsInOnePush(t *testing.T) {
	projects := func(n int) []byte {
		var b strings.Builder
		b.WriteString(`{"projects":[`)
		for i := range n {
			if i > 0 {
				b.WriteByte(',')
			}
			fmt.Fprintf(&b, `{"id":"p%d"}`, i)
		}
		b.WriteString(`]}`)
		return []byte(b.String())
	}
	if _, err := DecodePush(projects(maxProjectsPerPush), "u", testNow); err != nil {
		t.Errorf("%d projects: %v", maxProjectsPerPush, err)
	}
	_, err := DecodePush(projects(maxProjectsPerPush+1), "u", testNow)
	assertInputError(t, "one project too many", err, fmt.Sprintf("projects 一次最多推送 %d 个", maxProjectsPerPush))
}

func TestDecodeDelete(t *testing.T) {
	in, err := DecodeDelete([]byte(`{
	  "projects": ["p1", "p1", 3, null],
	  "equipment": "not an array",
	  "library": ["a", 1.5, true, {"a": 1}, ["x", "y"], null]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	want := &DeleteInput{
		Projects:  []string{"p1", "3", "null"},
		Equipment: nil,
		Library:   []string{"a", "1.5", "true", "[object Object]", "x,y", "null"},
	}
	if !reflect.DeepEqual(in, want) {
		t.Errorf("\n got %+v\nwant %+v", in, want)
	}

	for name, body := range map[string]string{"no body": "", "array": "[]", "empty": "{}"} {
		in, err := DecodeDelete([]byte(body))
		if err != nil || !reflect.DeepEqual(in, &DeleteInput{}) {
			t.Errorf("%s: in=%+v err=%v", name, in, err)
		}
	}
	for _, body := range []string{`{"projects": `, `5`, `null`, `"text"`, `true`} {
		if _, err := DecodeDelete([]byte(body)); err == nil {
			t.Errorf("%q was accepted", body)
		}
	}
}

func TestChildUpsertPutsUpdatedAtLast(t *testing.T) {
	query := childUpsert("Category",
		[]string{"id", "projectId", "parentId", "name", "updatedAt"},
		[]string{"projectId", "parentId", "name", "updatedAt"}, 2)

	want := "INSERT INTO Category (id, projectId, parentId, name, updatedAt) VALUES (?, ?, ?, ?, ?) AS incoming " +
		"ON DUPLICATE KEY UPDATE " +
		"projectId = IF(Category.projectId IN (?, ?) AND incoming.updatedAt >= Category.updatedAt, incoming.projectId, Category.projectId), " +
		"parentId = IF(Category.projectId IN (?, ?) AND incoming.updatedAt >= Category.updatedAt, incoming.parentId, Category.parentId), " +
		"name = IF(Category.projectId IN (?, ?) AND incoming.updatedAt >= Category.updatedAt, incoming.name, Category.name), " +
		"updatedAt = IF(Category.projectId IN (?, ?) AND incoming.updatedAt >= Category.updatedAt, incoming.updatedAt, Category.updatedAt)"
	if query != want {
		t.Errorf("query =\n%s\nwant\n%s", query, want)
	}
}

func TestUpsertsQualifyTheStoredRow(t *testing.T) {

	for table, query := range map[string]string{
		"Project":     upsertProject,
		"LibraryItem": upsertLibraryItem,
	} {
		if !strings.Contains(query, "AS incoming") || !strings.Contains(query, table+".userId") ||
			!strings.Contains(query, table+".updatedAt") || !strings.Contains(query, ", "+table+".updatedAt)") {
			t.Errorf("%s upsert does not qualify the stored row:\n%s", table, query)
		}

		if !strings.HasSuffix(strings.TrimSpace(query), ", "+table+".updatedAt)") {
			t.Errorf("%s upsert does not end with updatedAt:\n%s", table, query)
		}
	}
}

func TestNewID(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 1000; i++ {
		id, err := newID()
		if err != nil {
			t.Fatal(err)
		}

		if len(id) != 36 || id[14] != '4' || !strings.ContainsRune("89ab", rune(id[19])) {
			t.Fatalf("not a UUID v4: %q", id)
		}
		if seen[id] {
			t.Fatalf("duplicate id %q", id)
		}
		seen[id] = true
	}
}

func assertInputError(t *testing.T, body string, err error, want string) {
	t.Helper()
	var inputErr *InputError
	if !errors.As(err, &inputErr) {
		t.Errorf("%q: error = %v, want an InputError", body, err)
		return
	}
	if inputErr.Error() != want {
		t.Errorf("%q: error = %q, want %q", body, inputErr.Error(), want)
	}
}
