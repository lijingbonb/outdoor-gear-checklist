package jscompat

import (
	"bytes"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
)

const TimeLayout = "2006-01-02T15:04:05.000Z"

const maxDateMillis = 8.64e15

const jsSpaceClass = `\t\n\x0B\f\r\p{Zs}\x{2028}\x{2029}\x{FEFF}`

var emailPattern = regexp.MustCompile(`^[^` + jsSpaceClass + `@]+@[^` + jsSpaceClass + `@]+\.[^` + jsSpaceClass + `@]+$`)

func String(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case bool:
		return strconv.FormatBool(x)
	case float64:
		return NumberToString(x)
	case string:
		return x
	case []any:

		var b strings.Builder
		for i, item := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			if item != nil {
				b.WriteString(String(item))
			}
		}
		return b.String()
	case map[string]any:
		return "[object Object]"
	default:
		return fmt.Sprint(x)
	}
}

func NumberToString(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	case f == 0:
		return "0"
	}
	negative := math.Signbit(f)
	if negative {
		f = -f
	}

	scientific := strconv.FormatFloat(f, 'e', -1, 64)
	e := strings.IndexByte(scientific, 'e')
	exponent, _ := strconv.Atoi(scientific[e+1:])
	digits := strings.Replace(scientific[:e], ".", "", 1)
	k := len(digits)
	n := exponent + 1

	var b strings.Builder
	if negative {
		b.WriteByte('-')
	}
	switch {
	case k <= n && n <= 21:
		b.WriteString(digits)
		b.WriteString(strings.Repeat("0", n-k))
	case 0 < n && n <= 21:
		b.WriteString(digits[:n])
		b.WriteByte('.')
		b.WriteString(digits[n:])
	case -6 < n && n <= 0:
		b.WriteString("0.")
		b.WriteString(strings.Repeat("0", -n))
		b.WriteString(digits)
	default:
		b.WriteByte(digits[0])
		if k > 1 {
			b.WriteByte('.')
			b.WriteString(digits[1:])
		}
		b.WriteString("e")
		if n-1 >= 0 {
			b.WriteByte('+')
			b.WriteString(strconv.Itoa(n - 1))
		} else {
			b.WriteByte('-')
			b.WriteString(strconv.Itoa(-(n - 1)))
		}
	}
	return b.String()
}

func Number(v any) (float64, bool) {
	switch x := v.(type) {
	case nil:
		return 0, true
	case bool:
		if x {
			return 1, true
		}
		return 0, true
	case float64:
		return x, true
	case string:
		return stringToNumber(x)
	case []any:

		return stringToNumber(String(x))
	default:
		return 0, false
	}
}

func stringToNumber(s string) (float64, bool) {
	s = strings.TrimFunc(s, isJSSpace)
	if s == "" {
		return 0, true
	}
	switch s {
	case "Infinity", "+Infinity":
		return math.Inf(1), true
	case "-Infinity":
		return math.Inf(-1), true
	}

	sign := 1.0
	if s[0] == '+' || s[0] == '-' {
		if s[0] == '-' {
			sign = -1
		}
		s = s[1:]
	} else if len(s) > 2 && s[0] == '0' {

		base := 0
		switch s[1] {
		case 'x', 'X':
			base = 16
		case 'o', 'O':
			base = 8
		case 'b', 'B':
			base = 2
		}
		if base != 0 {
			n, ok := new(big.Int).SetString(s[2:], base)
			if !ok {
				return 0, false
			}
			f, _ := new(big.Float).SetInt(n).Float64()
			return f, true
		}
	}
	if !isDecimalLiteral(s) {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {

		if numErr, ok := err.(*strconv.NumError); ok && numErr.Err == strconv.ErrRange {
			return sign * f, true
		}
		return 0, false
	}
	return sign * f, true
}

func isDecimalLiteral(s string) bool {
	i, digits := 0, 0
	for i < len(s) && isDigit(s[i]) {
		i, digits = i+1, digits+1
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && isDigit(s[i]) {
			i, digits = i+1, digits+1
		}
	}
	if digits == 0 {
		return false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		expDigits := 0
		for i < len(s) && isDigit(s[i]) {
			i, expDigits = i+1, expDigits+1
		}
		if expDigits == 0 {
			return false
		}
	}
	return i == len(s)
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isJSSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', 0x2028, 0x2029, 0xFEFF:
		return true
	}
	return unicode.Is(unicode.Zs, r)
}

const surrogateMarker = "\uE000"

func HasUnpairedSurrogate(s string) bool {
	return strings.Contains(s, surrogateMarker)
}

var (
	markerEscaped = regexp.MustCompile(`(?i)\\u[eE]000`)
	markerBytes   = []byte(surrogateMarker)
)

func MarkUnpairedSurrogates(body []byte) []byte {
	if bytes.Contains(body, markerBytes) || markerEscaped.Match(body) {
		return body
	}
	out := make([]byte, 0, len(body))
	inString := false
	for i := 0; i < len(body); {
		c := body[i]
		if !inString {
			inString = c == '"'
			out = append(out, c)
			i++
			continue
		}
		switch c {
		case '"':
			inString = false
			out = append(out, c)
			i++
		case '\\':
			if code, width, ok := unicodeEscape(body, i); ok {
				pair := 0
				if code >= 0xD800 && code <= 0xDBFF {

					if low, lowWidth, ok := unicodeEscape(body, i+width); ok && low >= 0xDC00 && low <= 0xDFFF {
						pair = lowWidth
					}
				}
				if pair == 0 && code >= 0xD800 && code <= 0xDFFF {
					out = append(out, markerBytes...)
				}
				out = append(out, body[i:i+width+pair]...)
				i += width + pair
				continue
			}
			out = append(out, body[i:i+2]...)
			i += 2
		default:
			out = append(out, c)
			i++
		}
	}
	return out
}

func unicodeEscape(body []byte, i int) (code uint64, width int, ok bool) {
	const escapeWidth = 6
	if i+escapeWidth > len(body) || body[i+1] != 'u' {
		return 0, 0, false
	}
	code, err := strconv.ParseUint(string(body[i+2:i+escapeWidth]), 16, 32)
	if err != nil {
		return 0, 0, false
	}
	return code, escapeWidth, true
}

func IsValidEmail(v any) bool {
	s, ok := v.(string)
	return ok && emailPattern.MatchString(s)
}

func StringLength(s string) int {
	return len(utf16.Encode([]rune(s)))
}

func Truncate(t time.Time) time.Time {
	return t.UTC().Truncate(time.Millisecond)
}

func ToDate(v any, now time.Time) time.Time {
	now = Truncate(now)
	var millis float64
	switch x := v.(type) {
	case nil:
		return now
	case bool:
		if !x {
			return now
		}
		millis = 1
	case float64:
		if x == 0 {
			return now
		}
		millis = x
	case string:
		if x == "" {
			return now
		}
		if t, ok := parseDate(x); ok {
			return t
		}
		return now
	case []any:

		return ToDate(String(x), now)
	default:
		return now
	}
	if math.IsNaN(millis) || math.IsInf(millis, 0) || math.Abs(millis) > maxDateMillis {
		return now
	}

	return time.UnixMilli(int64(millis)).UTC()
}

var legacyLayouts = []string{
	"2006/01/02 15:04:05",
	"2006/01/02 15:04",
	"2006/01/02",
	"2006/1/2 15:04:05",
	"2006/1/2 15:04",
	"2006/1/2",
	"January 2, 2006",
	"Jan 2, 2006",
	time.RFC1123,
	time.RFC1123Z,
	time.RFC822,
	time.RFC822Z,
	time.RFC850,
	time.ANSIC,
}

func parseDate(s string) (time.Time, bool) {
	if t, ok := parseISODate(s); ok {
		return t, true
	}
	for _, layout := range legacyLayouts {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

func parseISODate(s string) (time.Time, bool) {
	var zero time.Time
	i := 0
	year, ok := takeDigits(s, &i, 4)
	if !ok {
		return zero, false
	}
	month, day := 1, 1
	if i < len(s) && s[i] == '-' {
		i++
		if month, ok = takeDigits(s, &i, 2); !ok {
			return zero, false
		}
		if i < len(s) && s[i] == '-' {
			i++
			if day, ok = takeDigits(s, &i, 2); !ok {
				return zero, false
			}
		}
	}

	hasTime := false
	hour, minute, second, millis := 0, 0, 0, 0
	if i < len(s) && (s[i] == 'T' || s[i] == ' ') {
		i++
		hasTime = true
		if hour, ok = takeDigits(s, &i, 2); !ok || i >= len(s) || s[i] != ':' {
			return zero, false
		}
		i++
		if minute, ok = takeDigits(s, &i, 2); !ok {
			return zero, false
		}
		if i < len(s) && s[i] == ':' {
			i++
			if second, ok = takeDigits(s, &i, 2); !ok {
				return zero, false
			}
			if i < len(s) && s[i] == '.' {
				i++
				start := i
				for i < len(s) && isDigit(s[i]) {
					i++
				}
				if i == start {
					return zero, false
				}
				fraction := s[start:min(i, start+3)]
				fraction += strings.Repeat("0", 3-len(fraction))
				millis, _ = strconv.Atoi(fraction)
			}
		}
	}

	offsetSeconds, hasOffset := 0, false
	if i < len(s) {
		switch s[i] {
		case 'Z':
			i++
			hasOffset = true
		case '+', '-':
			sign := 1
			if s[i] == '-' {
				sign = -1
			}
			i++
			hours, ok := takeDigits(s, &i, 2)
			if !ok {
				return zero, false
			}
			minutes := 0
			if i < len(s) && s[i] == ':' {
				i++
			}
			if i < len(s) && isDigit(s[i]) {
				if minutes, ok = takeDigits(s, &i, 2); !ok {
					return zero, false
				}
			}
			offsetSeconds, hasOffset = sign*(hours*60+minutes)*60, true
		}
	}
	if i != len(s) {
		return zero, false
	}
	if month < 1 || month > 12 || day < 1 || day > 31 || hour > 24 || minute > 59 || second > 59 {
		return zero, false
	}
	location := time.UTC
	if hasTime && !hasOffset {
		location = time.Local
	}
	t := time.Date(year, time.Month(month), day, hour, minute, second, millis*int(time.Millisecond), location)
	if hasOffset {
		t = t.Add(-time.Duration(offsetSeconds) * time.Second)
	}
	return t.UTC(), true
}

func takeDigits(s string, i *int, n int) (int, bool) {
	if *i+n > len(s) {
		return 0, false
	}
	value := 0
	for j := *i; j < *i+n; j++ {
		c := s[j]
		if !isDigit(c) {
			return 0, false
		}
		value = value*10 + int(c-'0')
	}
	*i += n
	return value, true
}
