package auth

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

const BcryptCost = 10

const bcryptMaxBytes = 72

var dummyHash = []byte("$2a$10$lRbkwwG5IysBhaLlrSVBw.tfs/BfMfzlKo9zVnvp9ZEjKhy93rmsm")

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword(bcryptKey(password), BcryptCost)
	if err != nil {
		return "", fmt.Errorf("计算密码哈希失败: %w", err)
	}
	return string(hash), nil
}

func VerifyPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), bcryptKey(password)) == nil
}

func BurnHashTime(password string) {
	_ = bcrypt.CompareHashAndPassword(dummyHash, bcryptKey(password))
}

func bcryptKey(password string) []byte {
	if len(password) > bcryptMaxBytes {
		return []byte(password[:bcryptMaxBytes])
	}
	return []byte(password)
}
