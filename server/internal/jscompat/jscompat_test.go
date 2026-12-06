package jscompat

import (
	"encoding/json"
	"math"
	"testing"
	"time"
)

func TestString(t *testing.T) {

	tenth, fifth := 0.1, 0.2
	cases := []struct {
		in   any
		want string
	}{
		{nil, "null"},
		{true, "true"},
		{false, "false"},
		{"abc", "abc"},
		{"", ""},
		{0.0, "0"},
		{math.Copysign(0, -1), "0"},
		{123.0, "123"},
		{100.0, "100"},
		{1.5, "1.5"},
		{1e6, "1000000"},
		{1234567.0, "1234567"},
		{1e20, "100000000000000000000"},
		{1e21, "1e+21"},
		{1.23456789e21, "1.23456789e+21"},
		{123456789012345680000.0, "123456789012345680000"},
		{1e-6, "0.000001"},
		{1e-7, "1e-7"},
		{1.5e-7, "1.5e-7"},
		{tenth + fifth, "0.30000000000000004"},
		{1.23e2, "123"},
		{0.5, "0.5"},
		{0.001, "0.001"},
		{math.Inf(1), "Infinity"},
		{math.Inf(-1), "-Infinity"},
		{math.NaN(), "NaN"},
		{[]any{}, ""},
		{[]any{1.0, 2.0}, "1,2"},
		{[]any{nil, 2.0}, ",2"},
		{[]any{nil}, ""},
		{[]any{true}, "true"},
		{[]any{[]any{1.0, 2.0}, 3.0}, "1,2,3"},
		{map[string]any{}, "[object Object]"},
		{map[string]any{"a": 1.0}, "[object Object]"},
		{[]any{map[string]any{"a": 1.0}}, "[object Object]"},
	}
	for _, c := range cases {
		if got := String(c.in); got != c.want {
			t.Errorf("String(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNumber(t *testing.T) {
	cases := []struct {
		in    any
		want  float64
		valid bool
	}{
		{nil, 0, true},
		{true, 1, true},
		{false, 0, true},
		{2.5, 2.5, true},
		{"1.5", 1.5, true},
		{"  12  ", 12, true},
		{"", 0, true},
		{"   ", 0, true},
		{"\u00a0", 0, true},
		{"\u30001", 1, true},
		{"abc", 0, false},
		{"12abc", 0, false},
		{"1e3", 1000, true},
		{"1e", 0, false},
		{"0x10", 16, true},
		{"0b101", 5, true},
		{"0o17", 15, true},
		{"0x20000000000001", 9007199254740992, true},
		{"+0x10", 0, false},
		{"-0x10", 0, false},
		{"+5", 5, true},
		{"-5", -5, true},
		{"1,2", 0, false},
		{".5", 0.5, true},
		{"1.", 1, true},
		{".", 0, false},
		{"Infinity", math.Inf(1), true},
		{"-Infinity", math.Inf(-1), true},
		{"+Infinity", math.Inf(1), true},
		{"1e400", math.Inf(1), true},
		{"-1e400", math.Inf(-1), true},
		{"1e-400", 0, true},
		{[]any{}, 0, true},
		{[]any{5.0}, 5, true},
		{[]any{1.0, 2.0}, 0, false},
		{[]any{nil}, 0, true},
		{[]any{true}, 0, false},
		{[]any{"1.5"}, 1.5, true},
		{map[string]any{}, 0, false},
	}
	for _, c := range cases {
		got, valid := Number(c.in)
		if valid != c.valid {
			t.Errorf("Number(%#v) valid = %v, want %v", c.in, valid, c.valid)
			continue
		}
		if valid && math.Float64bits(got) != math.Float64bits(c.want) {
			t.Errorf("Number(%#v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestIsValidEmail(t *testing.T) {
	cases := []struct {
		in   any
		want bool
	}{
		{"a@b.com", true},
		{"a+b@c.d.com", true},
		{"a@b", false},
		{"a b@c.com", false},

		{"a\u00a0b@c.com", false},
		{"a\u3000b@c.com", false},
		{"a@b.c om", false},
		{"@b.com", false},
		{"a@.com", false},
		{"a@b.", false},
		{"a@@b.com", false},
		{"a@b.com\n", false},
		{"", false},
		{nil, false},
		{123.0, false},
		{true, false},
	}
	for _, c := range cases {
		if got := IsValidEmail(c.in); got != c.want {
			t.Errorf("IsValidEmail(%#v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestStringLength(t *testing.T) {
	for in, want := range map[string]int{"abc": 3, "密码密码密": 5, "😀😀😀": 6, "": 0} {
		if got := StringLength(in); got != want {
			t.Errorf("StringLength(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestToDateFromISOStrings(t *testing.T) {
	cases := map[string]string{
		"2026-07-07T12:00:00.000Z": "2026-07-07T12:00:00.000Z",
		"2026-07-07T12:00:00Z":     "2026-07-07T12:00:00.000Z",
		"2026-07-07T12:00:00.5Z":   "2026-07-07T12:00:00.500Z",

		"2026-07-07T12:00:00.1234Z": "2026-07-07T12:00:00.123Z",
		"2026-07-07T12:00:00.1235Z": "2026-07-07T12:00:00.123Z",
		"2026-07-07T12:00:00.9999Z": "2026-07-07T12:00:00.999Z",
		"2026-07-07T12:00:00+08:00": "2026-07-07T04:00:00.000Z",
		"2026-07-07T12:00:00+0800":  "2026-07-07T04:00:00.000Z",
		"2026-07-07T12:00:00-05:30": "2026-07-07T17:30:00.000Z",

		"2026-07-07": "2026-07-07T00:00:00.000Z",
		"2026-07":    "2026-07-01T00:00:00.000Z",

		"2026-02-30":           "2026-03-02T00:00:00.000Z",
		"2026-07-07T24:00:00Z": "2026-07-08T00:00:00.000Z",
	}
	for in, want := range cases {
		if got := ToDate(in, time.Unix(0, 0)); !got.Equal(mustTime(want)) {
			t.Errorf("ToDate(%q) = %s, want %s", in, got.Format(TimeLayout), want)
		}
	}
}

func TestToDateWithoutOffsetUsesLocalTime(t *testing.T) {
	base := time.Date(2026, 7, 7, 12, 0, 0, 0, time.Local)
	cases := map[string]time.Time{
		"2026-07-07T12:00":        base,
		"2026-07-07 12:00":        base,
		"2026-07-07T12:00:00.250": base.Add(250 * time.Millisecond),
		"2026-07-07 12:00:00.250": base.Add(250 * time.Millisecond),
		"2026/07/07":              time.Date(2026, 7, 7, 0, 0, 0, 0, time.Local),
		"2026/07/07 12:00:00":     base,
		"July 7, 2026":            time.Date(2026, 7, 7, 0, 0, 0, 0, time.Local),

		"Tue, 07 Jul 2026 12:00:00 GMT": time.Date(2026, 7, 7, 12, 0, 0, 0, time.UTC),
	}
	for in, want := range cases {
		if got := ToDate(in, time.Unix(0, 0)); !got.Equal(want) {
			t.Errorf("ToDate(%q) = %s, want %s", in, got.Format(TimeLayout), want.UTC().Format(TimeLayout))
		}
	}
}

func TestToDateFromNumbersAndBooleans(t *testing.T) {
	cases := []struct {
		in   any
		want time.Time
	}{
		{1.0, time.UnixMilli(1)},
		{-1.0, time.UnixMilli(-1)},

		{1700000000123.9, time.UnixMilli(1700000000123)},
		{8.64e15, time.UnixMilli(8640000000000000)},
		{true, time.UnixMilli(1)},
	}
	for _, c := range cases {
		if got := ToDate(c.in, time.Unix(0, 0)); !got.Equal(c.want) || got.Location() != time.UTC {
			t.Errorf("ToDate(%v) = %s, want %s", c.in, got.Format(TimeLayout), c.want.Format(TimeLayout))
		}
	}
}

func TestToDateFallsBackToNow(t *testing.T) {
	now := mustTime("2026-12-05T10:20:30.987Z")
	fallbacks := []any{
		nil, false, 0.0, "", "not a date", "2026-13-01", "2026-07-32", "2026-07-07T25:00:00Z",
		"2026-07-07T12:00:00.250Zjunk", "2026-07-07T12:00:00.", "2026-7-7", "0", "1",
		8.64e15 + 1, math.Inf(1), []any{}, map[string]any{},
	}
	for _, in := range fallbacks {
		if got := ToDate(in, now); !got.Equal(now) {
			t.Errorf("ToDate(%#v) = %s, want the fallback %s", in, got.Format(TimeLayout), now.Format(TimeLayout))
		}
	}
}

func TestToDateFromArray(t *testing.T) {
	now := mustTime("2026-12-05T10:20:30.987Z")
	cases := []struct {
		in   any
		want time.Time
	}{
		{[]any{2026.0}, mustTime("2026-01-01T00:00:00.000Z")},
		{[]any{"2026-07-07T12:00:00.250Z"}, mustTime("2026-07-07T12:00:00.250Z")},
		{[]any{"not a date"}, now},
		{[]any{1700000000000.0}, now},
		{[]any{}, now},
	}
	for _, c := range cases {
		if got := ToDate(c.in, now); !got.Equal(c.want) {
			t.Errorf("ToDate(%v) = %s, want %s", c.in, got.Format(TimeLayout), c.want.Format(TimeLayout))
		}
	}
}

func TestMarkUnpairedSurrogates(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{`{"a":"😀 é \u2028"}`, `{"a":"😀 é \u2028"}`},
		{`{"a":"\ud83d\ude00"}`, `{"a":"\ud83d\ude00"}`},
		{`{"a":"x\ud800y"}`, "{\"a\":\"x\uE000\\ud800y\"}"},
		{`{"a":"x\udC00y"}`, "{\"a\":\"x\uE000\\udC00y\"}"},
		{`{"a":"\ud800\ud800\udc00"}`, "{\"a\":\"\uE000\\ud800\\ud800\\udc00\"}"},
		{`{"a":"\ud83d x \ude00"}`, "{\"a\":\"\uE000\\ud83d x \uE000\\ude00\"}"},
		{`{"a":"\\ud800"}`, `{"a":"\\ud800"}`},
		{`{"a":"x\\","b":"\ud800"}`, "{\"a\":\"x\\\\\",\"b\":\"\uE000\\ud800\"}"},
		{`{"\ud800":1}`, "{\"\uE000\\ud800\":1}"},
		{`[1,"\ud800",{"b":["\udfff"]}]`, "[1,\"\uE000\\ud800\",{\"b\":[\"\uE000\\udfff\"]}]"},
	} {
		got := MarkUnpairedSurrogates([]byte(c.in))
		if string(got) != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.in, got, c.want)
		}

		var original, marked any
		if err := json.Unmarshal([]byte(c.in), &original); err != nil {
			t.Fatalf("%s: %v", c.in, err)
		}
		if err := json.Unmarshal(got, &marked); err != nil {
			t.Errorf("%s: marked body does not decode: %v", c.in, err)
			continue
		}
		if c.in != c.want && !anyStringWith(marked, HasUnpairedSurrogate) {
			t.Errorf("%s: nothing is flagged after decoding: %v", c.in, marked)
		}
		if c.in == c.want && anyStringWith(marked, HasUnpairedSurrogate) {
			t.Errorf("%s: something is flagged that should not be", c.in)
		}
	}

	for _, in := range []string{`{"a":"\ue000","b":"\ud800"}`, "{\"a\":\"\uE000\",\"b\":\"\\ud800\"}"} {
		if got := string(MarkUnpairedSurrogates([]byte(in))); got != in {
			t.Errorf("%s: changed to %s", in, got)
		}
	}
}

func anyStringWith(v any, test func(string) bool) bool {
	switch x := v.(type) {
	case string:
		return test(x)
	case []any:
		for _, item := range x {
			if anyStringWith(item, test) {
				return true
			}
		}
	case map[string]any:
		for key, item := range x {
			if test(key) || anyStringWith(item, test) {
				return true
			}
		}
	}
	return false
}

func TestTruncate(t *testing.T) {
	in := time.Date(2026, 12, 5, 10, 20, 30, 987654321, time.FixedZone("x", 3600))
	want := time.Date(2026, 12, 5, 9, 20, 30, 987000000, time.UTC)
	if got := Truncate(in); !got.Equal(want) {
		t.Errorf("Truncate = %s, want %s", got, want)
	}
}

func mustTime(iso string) time.Time {
	t, err := time.Parse("2006-01-02T15:04:05.000Z", iso)
	if err != nil {
		panic(err)
	}
	return t
}
