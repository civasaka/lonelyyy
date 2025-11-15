package repository

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

type FriendRepository struct {
	db *pgxpool.Pool
}

func NewFriendRepository(db *pgxpool.Pool) *FriendRepository {
	return &FriendRepository{db: db}
}

// Добавить друга (pending)
func (r *FriendRepository) AddFriend(ctx context.Context, userID, friendID int64) error {
	query := `INSERT INTO friends (user_id, friend_id, status) VALUES ($1, $2, 'pending')
			  ON CONFLICT (user_id, friend_id) DO NOTHING`
	_, err := r.db.Exec(ctx, query, userID, friendID)
	return err
}

// Принять заявку
func (r *FriendRepository) AcceptFriend(ctx context.Context, userID, friendID int64) error {
	query := `UPDATE friends SET status='accepted' WHERE user_id=$1 AND friend_id=$2`
	_, err := r.db.Exec(ctx, query, userID, friendID)
	return err
}