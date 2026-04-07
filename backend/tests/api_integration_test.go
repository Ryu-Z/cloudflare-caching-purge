package tests

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"cloudflare-caching-purge/backend/internal/api/handler"
	"cloudflare-caching-purge/backend/internal/api/middleware"
	"cloudflare-caching-purge/backend/internal/api/router"
	"cloudflare-caching-purge/backend/internal/cloudflare"
	"cloudflare-caching-purge/backend/internal/config"
	"cloudflare-caching-purge/backend/internal/model"
	"cloudflare-caching-purge/backend/internal/repository"
	"cloudflare-caching-purge/backend/internal/service"
)

func TestAPIFlow(t *testing.T) {
	ctx := context.Background()
	db := setupDB(t, ctx)
	appHandler := setupHandler(t, db)

	loginResp := postJSON(t, appHandler, "/api/v1/auth/login", map[string]string{
		"username": "admin",
		"password": "admin123",
	}, "")
	if !loginResp.Success {
		t.Fatalf("login failed: %+v", loginResp)
	}
	token := loginResp.Data["token"].(string)

	failedLogin := postJSON(t, appHandler, "/api/v1/auth/login", map[string]string{
		"username": "admin",
		"password": "bad-password",
	}, "")
	if failedLogin.Success {
		t.Fatal("expected login failure")
	}

	operatorLogin := postJSON(t, appHandler, "/api/v1/auth/login", map[string]string{
		"username": "operator",
		"password": "operator123",
	}, "")
	if !operatorLogin.Success {
		t.Fatalf("operator login failed: %+v", operatorLogin)
	}
	operatorToken := operatorLogin.Data["token"].(string)

	domainsResp := getJSON(t, appHandler, "/api/v1/domains", token)
	if !domainsResp.Success {
		t.Fatalf("domains failed: %+v", domainsResp)
	}
	items := domainsResp.Data["items"].([]any)
	if len(items) < 2 {
		t.Fatalf("expected at least 2 config items, got %d", len(items))
	}

	purgeHostnameResp := postJSON(t, appHandler, "/api/v1/purge", map[string]string{
		"domain":   "www.example.com",
		"ruleName": "purge-all",
	}, token)
	if !purgeHostnameResp.Success {
		t.Fatalf("hostname purge failed: %+v", purgeHostnameResp)
	}

	purgePrefixResp := postJSON(t, appHandler, "/api/v1/purge", map[string]string{
		"domain":   "assets.example.com",
		"ruleName": "purge-i18n-all",
	}, token)
	if !purgePrefixResp.Success {
		t.Fatalf("prefix purge failed: %+v", purgePrefixResp)
	}

	operatorPurgeResp := postJSON(t, appHandler, "/api/v1/purge", map[string]string{
		"domain":   "www.example.com",
		"ruleName": "purge-all",
	}, operatorToken)
	if !operatorPurgeResp.Success {
		t.Fatalf("operator purge failed: %+v", operatorPurgeResp)
	}

	logsResp := getJSON(t, appHandler, "/api/v1/logs?page=1&pageSize=10", token)
	if !logsResp.Success {
		t.Fatalf("logs failed: %+v", logsResp)
	}
	logItems := logsResp.Data["items"].([]any)
	if len(logItems) < 2 {
		t.Fatalf("expected at least 2 log items, got %d", len(logItems))
	}
	firstItem := logItems[0].(map[string]any)
	if firstItem["ruleLabel"] == "" {
		t.Fatal("expected ruleLabel in logs response")
	}

	operatorLogsResp := getJSON(t, appHandler, "/api/v1/logs?page=1&pageSize=10", operatorToken)
	if !operatorLogsResp.Success {
		t.Fatalf("operator logs failed: %+v", operatorLogsResp)
	}
	operatorLogItems := operatorLogsResp.Data["items"].([]any)
	if len(operatorLogItems) != 1 {
		t.Fatalf("expected operator to see only one log item, got %d", len(operatorLogItems))
	}
	operatorFirstItem := operatorLogItems[0].(map[string]any)
	if operatorFirstItem["operator"] != "operator" {
		t.Fatalf("expected operator log owner to be operator, got %+v", operatorFirstItem)
	}
}

func setupDB(t *testing.T, ctx context.Context) *sql.DB {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "app.db")
	db, err := repository.NewSQLite(ctx, dbPath)
	if err != nil {
		t.Fatalf("setup db failed: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func setupHandler(t *testing.T, db *sql.DB) http.Handler {
	t.Helper()

	cfg := config.Config{
		AppPort:       "8080",
		JWTSecret:     "secret",
		AdminUsername: "admin",
		AdminPassword: "admin123",
		App:           config.AppConfig{Name: "cloudflare-caching-purge"},
		Zones: []config.Zone{
			{
				Domain: "www.example.com",
				ZoneID: "zone-1",
				Rules: []config.Rule{
					{
						Name:      "purge-all",
						Label:     "全站清理",
						Type:      config.RuleTypeHostname,
						Hostnames: []string{"www.example.com"},
					},
				},
			},
			{
				Domain: "assets.example.com",
				ZoneID: "zone-2",
				Rules: []config.Rule{
					{
						Name:  "purge-i18n-all",
						Label: "清理多语言目录缓存",
						Type:  config.RuleTypePrefix,
						Prefixes: []string{
							"assets.example.com/v3/_i18n",
							"assets.example.com/i18n/release",
						},
					},
				},
			},
		},
	}

	userRepo := repository.NewUserRepository(db)
	if err := userRepo.EnsureAdmin(context.Background(), cfg.AdminUsername, cfg.AdminPassword); err != nil {
		t.Fatalf("ensure admin failed: %v", err)
	}
	if _, err := userRepo.Save(context.Background(), model.User{
		Username: "operator",
		Password: "operator123",
		Role:     model.RoleUser,
	}); err != nil {
		t.Fatalf("save operator failed: %v", err)
	}
	configRepo := repository.NewPurgeConfigRepository(db)
	if err := configRepo.Seed(context.Background(), cfg.Zones); err != nil {
		t.Fatalf("seed configs failed: %v", err)
	}
	if _, err := configRepo.Save(context.Background(), model.PurgeConfig{
		ID:           1,
		Domain:       "www.example.com",
		ZoneID:       "zone-1",
		RuleName:     "purge-all",
		RuleLabel:    "全站清理",
		PurgeType:    config.RuleTypeHostname,
		Hostnames:    []string{"www.example.com"},
		AllowedUsers: []string{"operator"},
	}); err != nil {
		t.Fatalf("grant permission failed: %v", err)
	}

	authService := service.NewAuthService(cfg.JWTSecret, userRepo)
	repo := repository.NewPurgeLogRepository(db)
	appRouter := router.New(
		authService,
		router.Handlers{
			Auth:   handler.NewAuthHandler(authService),
			Domain: handler.NewDomainHandler(service.NewDomainService(cfg.App.Name, configRepo)),
			Purge:  handler.NewPurgeHandler(service.NewPurgeService(cfg.App.Name, configRepo, userRepo, cloudflare.NewMockClient(false), repo, nil, slog.Default())),
			Log:    handler.NewLogHandler(service.NewLogService(repo, configRepo)),
			Config: handler.NewConfigHandler(service.NewConfigService(configRepo, userRepo)),
			User:   handler.NewUserHandler(service.NewConfigService(configRepo, userRepo)),
		},
		middleware.CORS,
		middleware.RequestID,
		middleware.Recover(slog.Default()),
		middleware.AccessLog(slog.New(slog.NewTextHandler(io.Discard, nil))),
	)
	return appRouter
}

type apiResponse struct {
	Success bool           `json:"success"`
	Message string         `json:"message"`
	Error   string         `json:"error"`
	Data    map[string]any `json:"data"`
}

func postJSON(t *testing.T, appHandler http.Handler, path string, body any, token string) apiResponse {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, path, bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("new request failed: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return doRequest(t, appHandler, req)
}

func getJSON(t *testing.T, appHandler http.Handler, path, token string) apiResponse {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, path, nil)
	if err != nil {
		t.Fatalf("new request failed: %v", err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return doRequest(t, appHandler, req)
}

func doRequest(t *testing.T, appHandler http.Handler, req *http.Request) apiResponse {
	t.Helper()
	recorder := httptest.NewRecorder()
	appHandler.ServeHTTP(recorder, req)

	body, err := io.ReadAll(recorder.Result().Body)
	if err != nil {
		t.Fatalf("read body failed: %v", err)
	}

	var parsed apiResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		t.Fatalf("unmarshal response failed: %v body=%s", err, string(body))
	}
	return parsed
}

func TestMain(m *testing.M) {
	code := m.Run()
	os.Exit(code)
}
