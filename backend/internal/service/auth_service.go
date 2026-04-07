package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"cloudflare-caching-purge/backend/internal/auth"
	"cloudflare-caching-purge/backend/internal/model"
	"cloudflare-caching-purge/backend/internal/repository"
)

type AuthService struct {
	users        repository.UserRepository
	tokenManager *auth.TokenManager
}

type LoginResult struct {
	Token string      `json:"token"`
	User  model.User  `json:"user"`
}

func NewAuthService(jwtSecret string, users repository.UserRepository) *AuthService {
	return &AuthService{
		users:        users,
		tokenManager: auth.NewTokenManager(jwtSecret, 12*time.Hour),
	}
}

func (s *AuthService) Login(ctx context.Context, username, password string) (LoginResult, error) {
	user, err := s.users.GetByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return LoginResult{}, errors.New("用户名或密码错误")
		}
		return LoginResult{}, err
	}
	if !repository.CheckPassword(user, password) {
		return LoginResult{}, errors.New("用户名或密码错误")
	}
	token, err := s.tokenManager.Generate(user.Username)
	if err != nil {
		return LoginResult{}, err
	}
	user.Password = ""
	return LoginResult{
		Token: token,
		User:  user,
	}, nil
}

func (s *AuthService) ParseToken(ctx context.Context, token string) (auth.SessionUser, error) {
	username, err := s.tokenManager.Parse(token)
	if err != nil {
		return auth.SessionUser{}, err
	}
	user, err := s.users.GetByUsername(ctx, username)
	if err != nil {
		return auth.SessionUser{}, err
	}
	return auth.SessionUser{
		Username: user.Username,
		Role:     user.Role,
	}, nil
}

func (s *AuthService) CurrentUser(ctx context.Context, username string) (model.User, error) {
	user, err := s.users.GetByUsername(ctx, username)
	if err != nil {
		return model.User{}, err
	}
	user.Password = ""
	return user, nil
}
