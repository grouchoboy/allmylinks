package storage

import (
	"database/sql"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("users: invalid credentials")

type UserStorage struct {
	db *sql.DB
}

func NewUserStorage(db *sql.DB) *UserStorage {
	return &UserStorage{
		db: db,
	}
}

func (s *UserStorage) CheckPassword(email, password string) (int, error) {
	var passwordHash string
	var userId int
	err := s.db.QueryRow("select id, hashed_password from users where email=$1", email).Scan(&userId, &passwordHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrInvalidCredentials
		}
		return 0, fmt.Errorf("storage: unable to fetch user %s: %w", email, err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return 0, ErrInvalidCredentials
		}
		return 0, fmt.Errorf("storage: invalid password for %s: %w", email, err)
	}

	return userId, nil
}

func (s *UserStorage) Exists(userID int) (bool, error) {
	var exists bool
	err := s.db.QueryRow("select exists(select true from users where id=$1)", userID).Scan(&exists)
	return exists, err
}
