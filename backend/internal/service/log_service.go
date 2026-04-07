package service

import (
	"context"

	"cloudflare-caching-purge/backend/internal/auth"
	"cloudflare-caching-purge/backend/internal/model"
	"cloudflare-caching-purge/backend/internal/repository"
)

type LogService struct {
	repo    repository.PurgeLogRepository
	configs repository.PurgeConfigRepository
}

type LogsResponse struct {
	Items    []model.PurgeLog `json:"items"`
	Page     int              `json:"page"`
	PageSize int              `json:"pageSize"`
	Total    int              `json:"total"`
}

func NewLogService(repo repository.PurgeLogRepository, configs repository.PurgeConfigRepository) *LogService {
	return &LogService{repo: repo, configs: configs}
}

func (s *LogService) List(ctx context.Context, user auth.SessionUser, page, pageSize int) (LogsResponse, error) {
	var (
		items []model.PurgeLog
		total int
		err   error
	)
	if user.Role == model.RoleAdmin {
		items, total, err = s.repo.List(ctx, page, pageSize)
	} else {
		items, total, err = s.repo.ListByOperator(ctx, user.Username, page, pageSize)
	}
	if err != nil {
		return LogsResponse{}, err
	}
	for i := range items {
		if items[i].RuleLabel == "" {
			items[i].RuleLabel = lookupRuleLabel(ctx, s.configs, items[i].Domain, items[i].RuleName)
		}
	}
	return LogsResponse{
		Items:    items,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, nil
}

func lookupRuleLabel(ctx context.Context, configs repository.PurgeConfigRepository, domain, ruleName string) string {
	if label, ok := legacyRuleLabels[ruleName]; ok {
		return label
	}
	label, err := configs.GetRuleLabel(ctx, domain, ruleName)
	if err == nil && label != "" {
		return label
	}
	return ruleName
}

var legacyRuleLabels = map[string]string{
	"purge-i18n-v3":      "清理多语言目录缓存",
	"purge-i18n-release": "清理多语言目录缓存",
}
