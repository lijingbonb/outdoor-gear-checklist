package auth

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	testSecret = "unit-test-secret-please-ignore"

	tokenFromJsonwebtoken = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VySWQiOiJ1c2VyLWFiYy0xMjMiLCJpYXQiOjE3OTY0NjE5MDQsImV4cCI6NDk1MjIyMTkwNH0.zBErhDRUqvm05ZdSB89Z5GUxFzQHw9z5ArZWbSnIAnY"

	expiredTokenFromJsonwebtoken = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VySWQiOiJ1c2VyLWFiYy0xMjMiLCJpYXQiOjE3OTY0NjE5MDQsImV4cCI6MTc5NjQ2MTkwM30.6YzOWfpjs6B4IFkrd99vwHqbG7-lNv7xHpemVncZpJE"

	hashFromBcryptjs = "$2a$10$lRbkwwG5IysBhaLlrSVBw.tfs/BfMfzlKo9zVnvp9ZEjKhy93rmsm"

	hashOf72Ascii = "$2a$10$9NqeVx.UG1gUAmEbvSrhHusnamK37KT4jSqhLSMvuEttzuq4./6n2"

	hashOf72BytesCJK = "$2a$10$2XKyQAniV2XxsTz9mhXrpuQ.WrLzcFyyhIB6FDTg6RhXhnbXZNIpG"

	hashCutInsideCharacter = "$2a$10$NaX928Fw3rIeqyo90knVduHzFRB2lhv//ObELIK/S1qXLDA3rCDD2"
)

func TestSignProducesJsonwebtokenShapedToken(t *testing.T) {
	before := time.Now().Unix()
	token, err := NewTokens(testSecret).Sign("user-abc-123")
	if err != nil {
		t.Fatal(err)
	}
	after := time.Now().Unix()

	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("token has %d parts", len(parts))
	}
	header := decodePart(t, parts[0])
	claims := decodePart(t, parts[1])
	if header["alg"] != "HS256" || header["typ"] != "JWT" || len(header) != 2 {
		t.Errorf("header = %v", header)
	}
	iat, exp := claims["iat"].(float64), claims["exp"].(float64)
	if claims["userId"] != "user-abc-123" || len(claims) != 3 {
		t.Errorf("claims = %v", claims)
	}
	if iat < float64(before) || iat > float64(after) || exp-iat != TokenTTL.Seconds() {
		t.Errorf("iat=%v exp=%v, want iat≈now and exp-iat=%v", iat, exp, TokenTTL.Seconds())
	}
}

func TestVerify(t *testing.T) {
	tokens := NewTokens(testSecret)

	t.Run("round trip", func(t *testing.T) {
		token, err := tokens.Sign("u1")
		if err != nil {
			t.Fatal(err)
		}
		if id, err := tokens.Verify(token); err != nil || id != "u1" {
			t.Fatalf("Verify = %q, %v", id, err)
		}
	})

	t.Run("token issued by jsonwebtoken", func(t *testing.T) {
		if id, err := tokens.Verify(tokenFromJsonwebtoken); err != nil || id != "user-abc-123" {
			t.Fatalf("Verify = %q, %v", id, err)
		}
	})

	t.Run("rejections", func(t *testing.T) {
		claims := jwt.MapClaims{"userId": "u1", "iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix()}
		unsigned, _ := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
		sha512, _ := jwt.NewWithClaims(jwt.SigningMethodHS512, claims).SignedString([]byte(testSecret))
		valid, _ := tokens.Sign("u1")
		emptyUser, _ := tokens.Sign("")
		for name, token := range map[string]string{
			"empty":                      "",
			"garbage":                    "not.a.token",
			"expired (by jsonwebtoken)":  expiredTokenFromJsonwebtoken,
			"signed with another secret": mustSign(t, "other-secret", claims),
			"unsigned, alg none":         unsigned,
			"HS512":                      sha512,
			"userId claim empty":         emptyUser,
			"token with junk appended":   valid + "x",
			"random bytes":               strings.Repeat("A", 120),
		} {
			if id, err := tokens.Verify(token); !errors.Is(err, ErrInvalidToken) || id != "" {
				t.Errorf("%s: Verify = %q, %v; want ErrInvalidToken", name, id, err)
			}
		}
	})
}

func mustSign(t *testing.T, secret string, claims jwt.MapClaims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func decodePart(t *testing.T, part string) map[string]any {
	t.Helper()
	raw, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestHashPasswordThenVerify(t *testing.T) {
	hash, err := HashPassword("密码 password 🔑")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$2a$10$") || len(hash) != 60 {
		t.Fatalf("hash = %q", hash)
	}
	if !VerifyPassword(hash, "密码 password 🔑") {
		t.Error("the password it was hashed from does not verify")
	}
	if VerifyPassword(hash, "密码 password ") {
		t.Error("a different password verifies")
	}
	if again, _ := HashPassword("x"); again == hash {
		t.Error("two hashes of the same password are identical: no salt")
	}
}

func TestVerifyPasswordWithBcryptjsHashes(t *testing.T) {

	sameTwoBytes := strings.Repeat("a", 70) + "寗"
	cases := []struct {
		name, hash, password string
		want                 bool
	}{
		{"right password", hashFromBcryptjs, "correct horse battery staple", true},
		{"wrong password", hashFromBcryptjs, "correct horse battery stapler", false},
		{"empty password against a real hash", hashFromBcryptjs, "", false},

		{"80 bytes verify against the hash of their first 72", hashOf72Ascii, strings.Repeat("a", 80), true},
		{"71 of those bytes do not", hashOf72Ascii, strings.Repeat("a", 71), false},
		{"24 CJK characters are 72 bytes", hashOf72BytesCJK, strings.Repeat("密", 24), true},
		{"a 120-byte password with the same first 72 bytes", hashOf72BytesCJK, strings.Repeat("密", 40), true},
		{"22 CJK characters (66 bytes) differ", hashOf72BytesCJK, strings.Repeat("密", 22), false},

		{"cut inside a character: a char sharing the first two bytes is the same key", hashCutInsideCharacter, sameTwoBytes, true},
		{"cut inside a character: dropping the partial bytes changes the key", hashCutInsideCharacter, strings.Repeat("a", 70), false},
	}
	for _, c := range cases {
		if got := VerifyPassword(c.hash, c.password); got != c.want {
			t.Errorf("%s: VerifyPassword = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestHashPasswordTruncatesLikeBcryptjs(t *testing.T) {

	hash, err := HashPassword(strings.Repeat("密", 40))
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword(hash, strings.Repeat("密", 24)) {
		t.Error("the first 72 bytes do not verify against the hash of a longer password")
	}
	if VerifyPassword(hash, strings.Repeat("密", 23)) {
		t.Error("66 bytes verify against a 72-byte key")
	}
}

func TestBurnHashTimeIsComparableToARealCheck(t *testing.T) {
	hash, _ := HashPassword("anything")
	start := time.Now()
	VerifyPassword(hash, "anything")
	real := time.Since(start)
	start = time.Now()
	BurnHashTime("anything")
	burned := time.Since(start)
	if burned < real/2 || burned > real*2 {
		t.Errorf("BurnHashTime took %v, a real verification takes %v", burned, real)
	}
}
