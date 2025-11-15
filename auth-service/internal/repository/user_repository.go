package repository

import (
	"context"
	"example.com/authservice/auth-service/internal/model"
	"fmt"
	"time"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) CreateUser(ctx context.Context, user *model.User) (int, error) {
	query := `
        INSERT INTO users (email, password, name)
        VALUES ($1, $2, $3)
        RETURNING id
    `
	var id int
	err := r.db.QueryRow(ctx, query, user.Email, user.Password, user.Name).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *UserRepository) IsEmailTaken(ctx context.Context, email string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS (SELECT 1 FROM users WHERE email = $1)`
	err := r.db.QueryRow(ctx, query, email).Scan(&exists)
	return exists, err
}

func (r *UserRepository) SaveVerificationToken(ctx context.Context, userID int, token string) error {
	query := `INSERT INTO email_verification_tokens (token, user_id) VALUES ($1, $2)`
	_, err := r.db.Exec(ctx, query, token, userID)
	return err
}

func (r *UserRepository) FindUserIDByToken(ctx context.Context, token string) (int, error) {
	var userID int
	query := `SELECT user_id FROM email_verification_tokens WHERE token = $1`
	err := r.db.QueryRow(ctx, query, token).Scan(&userID)
	if err == pgx.ErrNoRows {
		return 0, fmt.Errorf("invalid or expired token")
	}
	return userID, err
}

func (r *UserRepository) MarkUserVerified(ctx context.Context, userID int) error {
	query := `UPDATE users SET is_verified = true WHERE id = $1`
	_, err := r.db.Exec(ctx, query, userID)
	return err
}

func (r *UserRepository) DeleteVerificationToken(ctx context.Context, token string) error {
	query := `DELETE FROM email_verification_tokens WHERE token = $1`
	_, err := r.db.Exec(ctx, query, token)
	return err
}

func (r *UserRepository) SaveRefreshToken(ctx context.Context, userID int, token string, expires time.Time) error {
    _, err := r.db.Exec(ctx, `
        INSERT INTO refresh_tokens (token, user_id, expires_at)
        VALUES ($1, $2, $3)
    `, token, userID, expires)
    return err
}

func (r *UserRepository) GetRefreshToken(ctx context.Context, userId int) (*model.Token, error) {
    refreshToken := &model.Token{}
    err := r.db.QueryRow(ctx, `SELECT * FROM refresh_tokens WHERE userId = $1 AND expires_at > NOW() LIMIT 1`, userId).Scan(
		&refreshToken.Token,
		&refreshToken.UserID,
        &refreshToken.ExpiresAt,
	)
    return refreshToken, err
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
    user := &model.User{}
    err := r.db.QueryRow(ctx, `SELECT * FROM users WHERE email = $1 LIMIT 1`, email).Scan(
		&user.ID,
		&user.Name,
        &user.Email,
        &user.Password,
        &user.CreatedAt,
        &user.IsVerified,
	)
    return user, err
}

