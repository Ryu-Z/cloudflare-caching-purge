package service

import (
	"context"
	"path/filepath"
	"testing"

	"cloudflare-caching-purge/backend/internal/repository"
)

func TestAuthServiceLoginSuccess(t *testing.T) {
	ctx := context.Background()
	db, err := repository.NewSQLite(ctx, filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatalf("setup sqlite failed: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	userRepo := repository.NewUserRepository(db)
	if err := userRepo.EnsureAdmin(ctx, "admin", "admin123"); err != nil {
		t.Fatalf("ensure admin failed: %v", err)
	}

	svc := NewAuthService("secret", userRepo)

	result, err := svc.Login(ctx, "admin", "admin123")
	if err != nil {
		t.Fatalf("expected login success, got error: %v", err)
	}
	if result.Token == "" {
		t.Fatal("expected token")
	}
	if result.User.Username != "admin" || result.User.Role != "admin" {
		t.Fatalf("unexpected user info: %+v", result.User)
	}

	sessionUser, err := svc.ParseToken(ctx, result.Token)
	if err != nil {
		t.Fatalf("expected token parse success, got error: %v", err)
	}
	if sessionUser.Username != "admin" {
		t.Fatalf("expected username admin, got %s", sessionUser.Username)
	}
}

func TestAuthServiceLoginFailure(t *testing.T) {
	ctx := context.Background()
	db, err := repository.NewSQLite(ctx, filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatalf("setup sqlite failed: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	userRepo := repository.NewUserRepository(db)
	if err := userRepo.EnsureAdmin(ctx, "admin", "admin123"); err != nil {
		t.Fatalf("ensure admin failed: %v", err)
	}

	svc := NewAuthService("secret", userRepo)

	if _, err := svc.Login(ctx, "admin", "bad-password"); err == nil {
		t.Fatal("expected login failure")
	}
}
