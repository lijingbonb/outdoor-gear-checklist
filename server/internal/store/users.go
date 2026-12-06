package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type User struct {
	ID           string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}

var ErrEmailTaken = errors.New("该邮箱已注册")

func (s *Store) CreateUser(ctx context.Context, email, passwordHash string) (User, error) {
	id, err := newID()
	if err != nil {
		return User{}, fmt.Errorf("生成用户 id 失败: %w", err)
	}
	user := User{ID: id, Email: email, PasswordHash: passwordHash, CreatedAt: now()}
	_, err = s.db.ExecContext(ctx,
		"INSERT INTO `User` (`id`, `email`, `password`, `createdAt`) VALUES (?, ?, ?, ?)",
		user.ID, user.Email, user.PasswordHash, user.CreatedAt)
	if isDuplicateKey(err) {
		return User{}, ErrEmailTaken
	}
	if err != nil {
		return User{}, fmt.Errorf("写入用户失败: %w", err)
	}
	return user, nil
}

func (s *Store) FindUserByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	err := s.db.QueryRowContext(ctx,
		"SELECT `id`, `email`, `password`, `createdAt` FROM `User` WHERE `email` = ? LIMIT 1", email).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}
	return &user, nil
}
