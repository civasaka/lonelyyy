package auth_service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
	"example.com/authservice/auth-service/internal/model"
	"example.com/authservice/auth-service/internal/repository"
	"example.com/authservice/auth-service/internal/sender"
	"example.com/authservice/auth-service/internal/token"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo *repository.UserRepository
}

func NewAuthService(repo *repository.UserRepository) *AuthService {
	return &AuthService{repo: repo}
}

func (s *AuthService) Register(ctx context.Context, email, name, password string) (*model.User, error) {
	taken, err := s.repo.IsEmailTaken(ctx, email)
	if err != nil {
		return nil, err
	}
	if taken {
		return nil, errors.New("email already registered")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Email:    email,
		Name:     name,
		Password: string(hashedPassword),
	}

	userId, err := s.repo.CreateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	token, err := GenerateToken(16)
	if err != nil {
		return nil, err
	}

	err = s.repo.SaveVerificationToken(ctx, userId, token)
	if err != nil {
		return nil, err
	}

	err = sender.SendVerificationEmail(email, token)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *AuthService) ConfirmEmail(ctx context.Context, token string) error {
	userID, err := s.repo.FindUserIDByToken(ctx, token)
	if err != nil {
		return err
	}

	err = s.repo.MarkUserVerified(ctx, userID)
	if err != nil {
		return err
	}

	err = s.repo.DeleteVerificationToken(ctx, token)
	return err
}

func (s *AuthService) Login(ctx context.Context, email, password string) (accessToken, refreshToken string, err error) {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		return "", "", fmt.Errorf("user not found")
	}

	if !user.IsVerified {
		return "", "", fmt.Errorf("email not verified")
	}
	
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", "", fmt.Errorf("invalid password")
	}

	accessToken, err = token.GenerateAccessToken(user.ID)
	if err != nil {
		return "", "", err
	}

	refreshToken, err = GenerateToken(32)
	if err != nil {
		return "", "", err
	}

	err = s.repo.SaveRefreshToken(ctx, user.ID, refreshToken, time.Now().Add(30*24*time.Hour)) 
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (s *AuthService) ValidateRefreshToken(ctx context.Context, userId int, refreshToken string) (newAccessToken, newRefreshToken string, err error) {
	storedToken, err := s.repo.GetRefreshToken(ctx, userId)
	if err != nil {
		return "", "", fmt.Errorf("refresh token not found")
	}

	// Проверка совпадения
	if storedToken.Token != refreshToken {
		return "", "", fmt.Errorf("invalid refresh token")
	}

	// Проверка срока действия
	if time.Now().After(storedToken.ExpiresAt) {
		return "", "", fmt.Errorf("refresh token expired")
	}

	// Генерируем новый access токен
	newAccessToken, err = token.GenerateAccessToken(userId)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate access token: %w", err)
	}

	// Генерируем новый refresh токен
	newRefreshToken, err = GenerateToken(32)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Обновить refresh токен в БД
	err = s.repo.SaveRefreshToken(ctx, userId, newRefreshToken, time.Now().Add(30*24*time.Hour))
	if err != nil {
		return "", "", fmt.Errorf("failed to save new refresh token: %w", err)
	}

	return newAccessToken, newRefreshToken, nil
}

func GenerateToken(n int) (string, error) {
	b := make([]byte, n)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
