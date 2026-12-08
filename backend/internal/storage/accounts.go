package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrEmailTaken se devuelve al registrar un correo que ya tiene cuenta.
var ErrEmailTaken = errors.New("correo ya registrado")

// ErrNotFound se devuelve cuando no existe el registro buscado.
var ErrNotFound = errors.New("no encontrado")

type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

const accountsSchema = `
CREATE TABLE IF NOT EXISTS users (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  email TEXT NOT NULL UNIQUE COLLATE NOCASE,
  password_hash TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS favorites (
  user_key TEXT NOT NULL,
  asset_id TEXT NOT NULL,
  created_at TEXT NOT NULL,
  PRIMARY KEY (user_key, asset_id)
);
`

// CreateUser guarda una cuenta nueva. El correo se normaliza en minúsculas.
func (s *Store) CreateUser(ctx context.Context, email, passwordHash string) (User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	now := time.Now().UTC()
	result, err := s.db.ExecContext(ctx,
		`INSERT INTO users(email, password_hash, created_at) VALUES(?, ?, ?)`,
		email, passwordHash, now.Format(time.RFC3339Nano))
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return User{}, ErrEmailTaken
		}
		return User{}, fmt.Errorf("crear usuario: %w", err)
	}
	id, _ := result.LastInsertId()
	return User{ID: id, Email: email, PasswordHash: passwordHash, CreatedAt: now}, nil
}

// UserByEmail busca una cuenta por correo, sin distinguir mayúsculas.
func (s *Store) UserByEmail(ctx context.Context, email string) (User, error) {
	var user User
	var createdAt string
	err := s.db.QueryRowContext(ctx,
		`SELECT id, email, password_hash, created_at FROM users WHERE email = ?`,
		strings.TrimSpace(email)).Scan(&user.ID, &user.Email, &user.PasswordHash, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, err
	}
	user.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAt)
	return user, nil
}

// FavoriteIDs devuelve los activos marcados por un usuario, del más reciente al más viejo.
func (s *Store) FavoriteIDs(ctx context.Context, userKey string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT asset_id FROM favorites WHERE user_key = ? ORDER BY created_at DESC`, userKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// AddFavorite marca un activo existente. Devuelve ErrNotFound si el activo no existe.
func (s *Store) AddFavorite(ctx context.Context, userKey, assetID string) error {
	var exists int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM assets WHERE id = ?`, assetID).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		return ErrNotFound
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO favorites(user_key, asset_id, created_at) VALUES(?, ?, ?)`,
		userKey, assetID, time.Now().UTC().Format(time.RFC3339Nano))
	return err
}

func (s *Store) RemoveFavorite(ctx context.Context, userKey, assetID string) error {
	_, err := s.db.ExecContext(ctx,
		`DELETE FROM favorites WHERE user_key = ? AND asset_id = ?`, userKey, assetID)
	return err
}
