package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"cloudflare-caching-purge/backend/internal/auth"
	"cloudflare-caching-purge/backend/internal/cloudflare"
	"cloudflare-caching-purge/backend/internal/model"
	"cloudflare-caching-purge/backend/internal/notification"
	"cloudflare-caching-purge/backend/internal/repository"
)

type PurgeService struct {
	appName  string
	configs  repository.PurgeConfigRepository
	users    repository.UserRepository
	client   cloudflare.Client
	repo     repository.PurgeLogRepository
	notifier notification.Notifier
	logger   *slog.Logger
}

type PurgeResult struct {
	Domain   string `json:"domain"`
	RuleName string `json:"ruleName"`
	Type     string `json:"type"`
}

func NewPurgeService(appName string, configs repository.PurgeConfigRepository, users repository.UserRepository, client cloudflare.Client, repo repository.PurgeLogRepository, notifier notification.Notifier, logger *slog.Logger) *PurgeService {
	return &PurgeService{
		appName:  appName,
		configs:  configs,
		users:    users,
		client:   client,
		repo:     repo,
		notifier: notifier,
		logger:   logger,
	}
}

func (s *PurgeService) Execute(ctx context.Context, user auth.SessionUser, domain, ruleName string) (PurgeResult, error) {
	cfg, err := s.configs.GetByDomainRule(ctx, domain, ruleName)
	if err != nil {
		return PurgeResult{}, err
	}
	if user.Role != model.RoleAdmin && !containsUser(cfg.AllowedUsers, user.Username) {
		return PurgeResult{}, errors.New("当前账号没有该缓存清理权限")
	}

	req := cloudflare.PurgeRequest{
		ZoneID:    cfg.ZoneID,
		Type:      cfg.PurgeType,
		Hostnames: cfg.Hostnames,
		Prefixes:  cfg.Prefixes,
	}
	payloadBytes, _ := json.Marshal(reqPayload(cfg))
	triggeredAt := time.Now()

	resp, purgeErr := s.client.Purge(ctx, req)
	logEntry := model.PurgeLog{
		Operator:   user.Username,
		Domain:     domain,
		RuleName:   ruleName,
		RuleLabel:  cfg.RuleLabel,
		PurgeType:  cfg.PurgeType,
		Payload:    string(payloadBytes),
		CFResponse: resp.RawBody,
		Status:     "success",
	}
	if purgeErr != nil {
		logEntry.Status = "failed"
		logEntry.ErrorMsg = purgeErr.Error()
	}
	if err := s.repo.Create(ctx, logEntry); err != nil {
		return PurgeResult{}, err
	}

	s.notifyPurgeResult(ctx, notification.PurgeNotification{
		Status:         logEntry.Status,
		AppName:        s.appName,
		Operator:       user.Username,
		MentionUserIDs: s.notificationMentionUserIDs(ctx, user.Username),
		Domain:         domain,
		RuleName:       ruleName,
		RuleLabel:      cfg.RuleLabel,
		Type:           cfg.PurgeType,
		ZoneID:         cfg.ZoneID,
		TriggeredAt:    triggeredAt,
		Payload:        logEntry.Payload,
		CFResponse:     logEntry.CFResponse,
		ErrorMessage:   logEntry.ErrorMsg,
		RequestID:      requestIDFromContext(ctx),
	})

	if purgeErr != nil {
		s.logger.Error("cloudflare purge failed", "domain", domain, "rule", ruleName, "error", purgeErr)
		return PurgeResult{}, purgeErr
	}
	s.logger.Info("cloudflare purge success", "domain", domain, "rule", ruleName, "type", cfg.PurgeType)

	return PurgeResult{
		Domain:   domain,
		RuleName: ruleName,
		Type:     cfg.PurgeType,
	}, nil
}

func (s *PurgeService) notificationMentionUserIDs(ctx context.Context, username string) []string {
	if s.users == nil {
		return nil
	}
	user, err := s.users.GetByUsername(ctx, username)
	if err != nil {
		return nil
	}
	if user.LarkUserID == "" {
		return nil
	}
	return []string{user.LarkUserID}
}

func (s *PurgeService) notifyPurgeResult(ctx context.Context, event notification.PurgeNotification) {
	if s.notifier == nil {
		return
	}
	if err := s.notifier.NotifyPurgeResult(ctx, event); err != nil {
		s.logger.Error("send purge notification failed", "domain", event.Domain, "rule", event.RuleName, "status", event.Status, "error", err)
	}
}

func reqPayload(cfg model.PurgeConfig) map[string]any {
	if cfg.PurgeType == "hostname" {
		return map[string]any{"hosts": cfg.Hostnames}
	}
	return map[string]any{"prefixes": cfg.Prefixes}
}

func requestIDFromContext(ctx context.Context) string {
	for _, key := range []any{"request_id"} {
		if value, ok := ctx.Value(key).(string); ok {
			return value
		}
	}
	return ""
}

func containsUser(users []string, username string) bool {
	for _, item := range users {
		if item == username {
			return true
		}
	}
	return false
}
