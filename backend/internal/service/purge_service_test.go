package service

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"cloudflare-caching-purge/backend/internal/auth"
	"cloudflare-caching-purge/backend/internal/cloudflare"
	"cloudflare-caching-purge/backend/internal/config"
	"cloudflare-caching-purge/backend/internal/model"
	"cloudflare-caching-purge/backend/internal/notification"
	"cloudflare-caching-purge/backend/internal/repository"
)

type memoryLogRepo struct {
	items []model.PurgeLog
}

type mockNotifier struct {
	events []notification.PurgeNotification
	err    error
}

type memoryUserRepo struct {
	items map[string]model.User
}

type memoryConfigRepo struct {
	items []model.PurgeConfig
}

func (m *mockNotifier) NotifyPurgeResult(_ context.Context, event notification.PurgeNotification) error {
	m.events = append(m.events, event)
	return m.err
}

func (m *memoryUserRepo) EnsureAdmin(_ context.Context, _, _ string) error {
	return nil
}

func (m *memoryUserRepo) GetByUsername(_ context.Context, username string) (model.User, error) {
	user, ok := m.items[username]
	if !ok {
		return model.User{}, repository.ErrUserNotFound
	}
	return user, nil
}

func (m *memoryUserRepo) List(_ context.Context) ([]model.User, error) {
	var users []model.User
	for _, user := range m.items {
		users = append(users, user)
	}
	return users, nil
}

func (m *memoryUserRepo) Save(_ context.Context, user model.User) (model.User, error) {
	if m.items == nil {
		m.items = map[string]model.User{}
	}
	m.items[user.Username] = user
	return user, nil
}

func (m *memoryUserRepo) Delete(_ context.Context, _ int64) error {
	return nil
}

func (m *memoryUserRepo) CountByRole(_ context.Context, _ string) (int, error) {
	return 0, nil
}

func (m *memoryLogRepo) Create(_ context.Context, log model.PurgeLog) error {
	m.items = append(m.items, log)
	return nil
}

func (m *memoryLogRepo) List(_ context.Context, _, _ int) ([]model.PurgeLog, int, error) {
	return m.items, len(m.items), nil
}

func (m *memoryLogRepo) ListByOperator(_ context.Context, operator string, _, _ int) ([]model.PurgeLog, int, error) {
	var items []model.PurgeLog
	for _, item := range m.items {
		if item.Operator == operator {
			items = append(items, item)
		}
	}
	return items, len(items), nil
}

func (m *memoryConfigRepo) Seed(_ context.Context, _ []config.Zone) error {
	return nil
}

func (m *memoryConfigRepo) ListAll(_ context.Context) ([]model.PurgeConfig, error) {
	return m.items, nil
}

func (m *memoryConfigRepo) ListByUsername(_ context.Context, username string) ([]model.PurgeConfig, error) {
	var result []model.PurgeConfig
	for _, item := range m.items {
		for _, user := range item.AllowedUsers {
			if user == username {
				result = append(result, item)
				break
			}
		}
	}
	return result, nil
}

func (m *memoryConfigRepo) GetByDomainRule(_ context.Context, domain, ruleName string) (model.PurgeConfig, error) {
	for _, item := range m.items {
		if item.Domain == domain && item.RuleName == ruleName {
			return item, nil
		}
	}
	return model.PurgeConfig{}, errors.New("not found")
}

func (m *memoryConfigRepo) GetRuleLabel(_ context.Context, domain, ruleName string) (string, error) {
	for _, item := range m.items {
		if item.Domain == domain && item.RuleName == ruleName {
			return item.RuleLabel, nil
		}
	}
	return "", errors.New("not found")
}

func (m *memoryConfigRepo) Save(_ context.Context, cfg model.PurgeConfig) (model.PurgeConfig, error) {
	return cfg, nil
}

func (m *memoryConfigRepo) Delete(_ context.Context, _ int64) error {
	return nil
}

func testConfigs() []model.PurgeConfig {
	return []model.PurgeConfig{
		{
			ID:           1,
			Domain:       "www.example.com",
			ZoneID:       "zone-a",
			RuleName:     "purge-all",
			RuleLabel:    "全站清理",
			PurgeType:    config.RuleTypeHostname,
			Hostnames:    []string{"www.example.com"},
			AllowedUsers: []string{"operator"},
		},
		{
			ID:           2,
			Domain:       "assets.example.com",
			ZoneID:       "zone-b",
			RuleName:     "purge-i18n-all",
			RuleLabel:    "多语言缓存清理",
			PurgeType:    config.RuleTypePrefix,
			Prefixes:     []string{"assets.example.com/v3/_i18n", "assets.example.com/i18n/release"},
			AllowedUsers: []string{"operator"},
		},
	}
}

func adminUser() auth.SessionUser {
	return auth.SessionUser{Username: "admin", Role: model.RoleAdmin}
}

func normalUser() auth.SessionUser {
	return auth.SessionUser{Username: "operator", Role: model.RoleUser}
}

func TestPurgeServiceHostnameSuccess(t *testing.T) {
	repo := &memoryLogRepo{}
	notifier := &mockNotifier{}
	users := &memoryUserRepo{items: map[string]model.User{"admin": {Username: "admin", Role: model.RoleAdmin, LarkUserID: "ou_admin"}}}
	svc := NewPurgeService("cloudflare-caching-purge", &memoryConfigRepo{items: testConfigs()}, users, cloudflare.NewMockClient(false), repo, notifier, slog.Default())

	result, err := svc.Execute(context.Background(), adminUser(), "www.example.com", "purge-all")
	if err != nil {
		t.Fatalf("expected hostname purge success, got error: %v", err)
	}
	if result.Type != config.RuleTypeHostname {
		t.Fatalf("expected type hostname, got %s", result.Type)
	}
	if len(repo.items) != 1 || repo.items[0].Status != "success" {
		t.Fatalf("expected success log, got %+v", repo.items)
	}
	if len(notifier.events) != 1 || notifier.events[0].Status != "success" {
		t.Fatalf("expected success notification, got %+v", notifier.events)
	}
	if len(notifier.events[0].MentionUserIDs) != 1 || notifier.events[0].MentionUserIDs[0] != "ou_admin" {
		t.Fatalf("expected operator lark mention, got %+v", notifier.events[0].MentionUserIDs)
	}
}

func TestPurgeServicePrefixSuccess(t *testing.T) {
	repo := &memoryLogRepo{}
	notifier := &mockNotifier{}
	users := &memoryUserRepo{items: map[string]model.User{"operator": {Username: "operator", Role: model.RoleUser}}}
	svc := NewPurgeService("cloudflare-caching-purge", &memoryConfigRepo{items: testConfigs()}, users, cloudflare.NewMockClient(false), repo, notifier, slog.Default())

	result, err := svc.Execute(context.Background(), normalUser(), "assets.example.com", "purge-i18n-all")
	if err != nil {
		t.Fatalf("expected prefix purge success, got error: %v", err)
	}
	if result.Type != config.RuleTypePrefix {
		t.Fatalf("expected type prefix, got %s", result.Type)
	}
	if len(repo.items) != 1 || repo.items[0].Status != "success" {
		t.Fatalf("expected success log, got %+v", repo.items)
	}
	if len(notifier.events) != 1 || notifier.events[0].Type != config.RuleTypePrefix {
		t.Fatalf("expected prefix notification, got %+v", notifier.events)
	}
	if len(notifier.events[0].MentionUserIDs) != 0 {
		t.Fatalf("expected fallback mention list to remain unset in event, got %+v", notifier.events[0].MentionUserIDs)
	}
}

func TestPurgeServiceRejectsUnauthorizedUser(t *testing.T) {
	repo := &memoryLogRepo{}
	notifier := &mockNotifier{}
	svc := NewPurgeService("cloudflare-caching-purge", &memoryConfigRepo{items: testConfigs()}, &memoryUserRepo{}, cloudflare.NewMockClient(false), repo, notifier, slog.Default())

	_, err := svc.Execute(context.Background(), auth.SessionUser{Username: "guest", Role: model.RoleUser}, "assets.example.com", "purge-i18n-all")
	if err == nil {
		t.Fatal("expected purge permission failure")
	}
	if len(repo.items) != 0 {
		t.Fatalf("expected no log to be written, got %+v", repo.items)
	}
}

func TestPurgeServiceCloudflareFailure(t *testing.T) {
	repo := &memoryLogRepo{}
	notifier := &mockNotifier{}
	svc := NewPurgeService("cloudflare-caching-purge", &memoryConfigRepo{items: testConfigs()}, &memoryUserRepo{}, cloudflare.NewMockClient(true), repo, notifier, slog.Default())

	if _, err := svc.Execute(context.Background(), adminUser(), "assets.example.com", "purge-i18n-all"); err == nil {
		t.Fatal("expected purge failure")
	}
	if len(repo.items) != 1 {
		t.Fatalf("expected one failure log, got %d", len(repo.items))
	}
	if repo.items[0].Status != "failed" {
		t.Fatalf("expected failed status, got %s", repo.items[0].Status)
	}
	if len(notifier.events) != 1 || notifier.events[0].Status != "failed" {
		t.Fatalf("expected failed notification, got %+v", notifier.events)
	}
}

func TestPurgeServiceNotificationFailureDoesNotBreakPurge(t *testing.T) {
	repo := &memoryLogRepo{}
	notifier := &mockNotifier{err: errors.New("notify failed")}
	svc := NewPurgeService("cloudflare-caching-purge", &memoryConfigRepo{items: testConfigs()}, &memoryUserRepo{}, cloudflare.NewMockClient(false), repo, notifier, slog.Default())

	if _, err := svc.Execute(context.Background(), adminUser(), "www.example.com", "purge-all"); err != nil {
		t.Fatalf("expected purge success even if notification fails, got %v", err)
	}
	if len(repo.items) != 1 || repo.items[0].Status != "success" {
		t.Fatalf("expected success log, got %+v", repo.items)
	}
	if len(notifier.events) != 1 {
		t.Fatalf("expected one notification attempt, got %+v", notifier.events)
	}
}
