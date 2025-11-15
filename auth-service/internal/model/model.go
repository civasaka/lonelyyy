package model

import "time"

type User struct {
	ID        int
	Name      string
	Email     string
	Password  string
	CreatedAt time.Time
	IsVerified bool
}

type Token struct {
	Token     string
	UserID    int
	ExpiresAt time.Time
}
