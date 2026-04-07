package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"cloudflare-caching-purge/backend/internal/config"
	"cloudflare-caching-purge/backend/internal/model"
)

var ErrPurgeConfigNotFound = errors.New("缓存清理配置不存在")

type PurgeConfigRepository interface {
	Seed(ctx context.Context, zones []config.Zone) error
	ListAll(ctx context.Context) ([]model.PurgeConfig, error)
	ListByUsername(ctx context.Context, username string) ([]model.PurgeConfig, error)
	GetByDomainRule(ctx context.Context, domain, ruleName string) (model.PurgeConfig, error)
	GetRuleLabel(ctx context.Context, domain, ruleName string) (string, error)
	Save(ctx context.Context, cfg model.PurgeConfig) (model.PurgeConfig, error)
	Delete(ctx context.Context, id int64) error
}

type SQLitePurgeConfigRepository struct {
	db *sql.DB
}

func NewPurgeConfigRepository(db *sql.DB) *SQLitePurgeConfigRepository {
	return &SQLitePurgeConfigRepository{db: db}
}

func (r *SQLitePurgeConfigRepository) Seed(ctx context.Context, zones []config.Zone) error {
	var total int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(1) FROM purge_configs").Scan(&total); err != nil {
		return fmt.Errorf("统计 purge_configs 失败: %w", err)
	}
	if total > 0 || len(zones) == 0 {
		return nil
	}

	for _, zone := range zones {
		for _, rule := range zone.Rules {
			_, err := r.db.ExecContext(ctx, `
INSERT INTO purge_configs (domain, zone_id, rule_name, rule_label, purge_type, hostnames, prefixes, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
`, strings.TrimSpace(zone.Domain), strings.TrimSpace(zone.ZoneID), strings.TrimSpace(rule.Name), strings.TrimSpace(rule.Label), strings.TrimSpace(rule.Type), marshalList(rule.Hostnames), marshalList(rule.Prefixes))
			if err != nil {
				return fmt.Errorf("初始化缓存清理配置失败: %w", err)
			}
		}
	}
	return nil
}

func (r *SQLitePurgeConfigRepository) ListAll(ctx context.Context) ([]model.PurgeConfig, error) {
	return r.list(ctx, `
SELECT id, domain, zone_id, rule_name, rule_label, purge_type, hostnames, prefixes
FROM purge_configs
ORDER BY domain ASC, rule_name ASC
`)
}

func (r *SQLitePurgeConfigRepository) ListByUsername(ctx context.Context, username string) ([]model.PurgeConfig, error) {
	return r.list(ctx, `
SELECT DISTINCT c.id, c.domain, c.zone_id, c.rule_name, c.rule_label, c.purge_type, c.hostnames, c.prefixes
FROM purge_configs c
JOIN purge_config_permissions p ON p.config_id = c.id
WHERE p.username = ?
ORDER BY c.domain ASC, c.rule_name ASC
`, strings.TrimSpace(username))
}

func (r *SQLitePurgeConfigRepository) GetByDomainRule(ctx context.Context, domain, ruleName string) (model.PurgeConfig, error) {
	row := r.db.QueryRowContext(ctx, `
SELECT id, domain, zone_id, rule_name, rule_label, purge_type, hostnames, prefixes
FROM purge_configs
WHERE domain = ? AND rule_name = ?
`, strings.TrimSpace(domain), strings.TrimSpace(ruleName))
	cfg, err := scanPurgeConfig(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.PurgeConfig{}, ErrPurgeConfigNotFound
		}
		return model.PurgeConfig{}, err
	}
	cfg.AllowedUsers, err = r.listAllowedUsers(ctx, cfg.ID)
	if err != nil {
		return model.PurgeConfig{}, err
	}
	return cfg, nil
}

func (r *SQLitePurgeConfigRepository) GetRuleLabel(ctx context.Context, domain, ruleName string) (string, error) {
	row := r.db.QueryRowContext(ctx, `
SELECT rule_label
FROM purge_configs
WHERE domain = ? AND rule_name = ?
`, strings.TrimSpace(domain), strings.TrimSpace(ruleName))
	var label string
	if err := row.Scan(&label); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrPurgeConfigNotFound
		}
		return "", fmt.Errorf("查询规则标签失败: %w", err)
	}
	return label, nil
}

func (r *SQLitePurgeConfigRepository) Save(ctx context.Context, cfg model.PurgeConfig) (model.PurgeConfig, error) {
	if err := validatePurgeConfig(cfg); err != nil {
		return model.PurgeConfig{}, err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return model.PurgeConfig{}, fmt.Errorf("开启事务失败: %w", err)
	}
	defer tx.Rollback()

	if cfg.ID == 0 {
		result, err := tx.ExecContext(ctx, `
INSERT INTO purge_configs (domain, zone_id, rule_name, rule_label, purge_type, hostnames, prefixes, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
`, strings.TrimSpace(cfg.Domain), strings.TrimSpace(cfg.ZoneID), strings.TrimSpace(cfg.RuleName), strings.TrimSpace(cfg.RuleLabel), strings.TrimSpace(cfg.PurgeType), marshalList(cfg.Hostnames), marshalList(cfg.Prefixes))
		if err != nil {
			return model.PurgeConfig{}, fmt.Errorf("创建缓存清理配置失败: %w", err)
		}
		cfg.ID, err = result.LastInsertId()
		if err != nil {
			return model.PurgeConfig{}, fmt.Errorf("读取配置 ID 失败: %w", err)
		}
	} else {
		result, err := tx.ExecContext(ctx, `
UPDATE purge_configs
SET domain = ?, zone_id = ?, rule_name = ?, rule_label = ?, purge_type = ?, hostnames = ?, prefixes = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ?
`, strings.TrimSpace(cfg.Domain), strings.TrimSpace(cfg.ZoneID), strings.TrimSpace(cfg.RuleName), strings.TrimSpace(cfg.RuleLabel), strings.TrimSpace(cfg.PurgeType), marshalList(cfg.Hostnames), marshalList(cfg.Prefixes), cfg.ID)
		if err != nil {
			return model.PurgeConfig{}, fmt.Errorf("更新缓存清理配置失败: %w", err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return model.PurgeConfig{}, fmt.Errorf("读取配置更新结果失败: %w", err)
		}
		if affected == 0 {
			return model.PurgeConfig{}, ErrPurgeConfigNotFound
		}
	}

	if _, err := tx.ExecContext(ctx, "DELETE FROM purge_config_permissions WHERE config_id = ?", cfg.ID); err != nil {
		return model.PurgeConfig{}, fmt.Errorf("清理旧权限失败: %w", err)
	}
	for _, username := range normalizeUsers(cfg.AllowedUsers) {
		if _, err := tx.ExecContext(ctx, `
INSERT INTO purge_config_permissions (config_id, username)
VALUES (?, ?)
`, cfg.ID, username); err != nil {
			return model.PurgeConfig{}, fmt.Errorf("写入配置权限失败: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return model.PurgeConfig{}, fmt.Errorf("提交配置事务失败: %w", err)
	}
	return r.getByID(ctx, cfg.ID)
}

func (r *SQLitePurgeConfigRepository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM purge_configs WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("删除缓存清理配置失败: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("读取配置删除结果失败: %w", err)
	}
	if affected == 0 {
		return ErrPurgeConfigNotFound
	}
	return nil
}

func (r *SQLitePurgeConfigRepository) getByID(ctx context.Context, id int64) (model.PurgeConfig, error) {
	row := r.db.QueryRowContext(ctx, `
SELECT id, domain, zone_id, rule_name, rule_label, purge_type, hostnames, prefixes
FROM purge_configs
WHERE id = ?
`, id)
	cfg, err := scanPurgeConfig(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.PurgeConfig{}, ErrPurgeConfigNotFound
		}
		return model.PurgeConfig{}, err
	}
	cfg.AllowedUsers, err = r.listAllowedUsers(ctx, cfg.ID)
	if err != nil {
		return model.PurgeConfig{}, err
	}
	return cfg, nil
}

func (r *SQLitePurgeConfigRepository) list(ctx context.Context, query string, args ...any) ([]model.PurgeConfig, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("查询缓存清理配置失败: %w", err)
	}
	defer rows.Close()

	var items []model.PurgeConfig
	for rows.Next() {
		item, err := scanPurgeConfigRows(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历缓存清理配置失败: %w", err)
	}
	for i := range items {
		items[i].AllowedUsers, err = r.listAllowedUsers(ctx, items[i].ID)
		if err != nil {
			return nil, err
		}
	}
	return items, nil
}

func (r *SQLitePurgeConfigRepository) listAllowedUsers(ctx context.Context, configID int64) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT username
FROM purge_config_permissions
WHERE config_id = ?
ORDER BY username ASC
`, configID)
	if err != nil {
		return nil, fmt.Errorf("查询配置权限失败: %w", err)
	}
	defer rows.Close()

	var users []string
	for rows.Next() {
		var username string
		if err := rows.Scan(&username); err != nil {
			return nil, fmt.Errorf("读取配置权限失败: %w", err)
		}
		users = append(users, username)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历配置权限失败: %w", err)
	}
	return users, nil
}

func scanPurgeConfig(row *sql.Row) (model.PurgeConfig, error) {
	var (
		cfg         model.PurgeConfig
		hostnames   string
		prefixes    string
	)
	if err := row.Scan(&cfg.ID, &cfg.Domain, &cfg.ZoneID, &cfg.RuleName, &cfg.RuleLabel, &cfg.PurgeType, &hostnames, &prefixes); err != nil {
		return model.PurgeConfig{}, err
	}
	cfg.Hostnames = unmarshalList(hostnames)
	cfg.Prefixes = unmarshalList(prefixes)
	return cfg, nil
}

func scanPurgeConfigRows(rows *sql.Rows) (model.PurgeConfig, error) {
	var (
		cfg       model.PurgeConfig
		hostnames string
		prefixes  string
	)
	if err := rows.Scan(&cfg.ID, &cfg.Domain, &cfg.ZoneID, &cfg.RuleName, &cfg.RuleLabel, &cfg.PurgeType, &hostnames, &prefixes); err != nil {
		return model.PurgeConfig{}, fmt.Errorf("读取缓存清理配置失败: %w", err)
	}
	cfg.Hostnames = unmarshalList(hostnames)
	cfg.Prefixes = unmarshalList(prefixes)
	return cfg, nil
}

func validatePurgeConfig(cfg model.PurgeConfig) error {
	if strings.TrimSpace(cfg.Domain) == "" {
		return errors.New("domain 不能为空")
	}
	if strings.TrimSpace(cfg.ZoneID) == "" {
		return errors.New("zoneId 不能为空")
	}
	if strings.TrimSpace(cfg.RuleName) == "" {
		return errors.New("ruleName 不能为空")
	}
	if strings.TrimSpace(cfg.RuleLabel) == "" {
		return errors.New("ruleLabel 不能为空")
	}
	switch strings.TrimSpace(cfg.PurgeType) {
	case config.RuleTypeHostname:
		if len(normalizeList(cfg.Hostnames)) == 0 {
			return errors.New("hostname 类型至少需要一个 hostnames")
		}
	case config.RuleTypePrefix:
		if len(normalizeList(cfg.Prefixes)) == 0 {
			return errors.New("prefix 类型至少需要一个 prefixes")
		}
	default:
		return errors.New("purgeType 仅支持 hostname 或 prefix")
	}
	return nil
}

func marshalList(items []string) string {
	normalized := normalizeList(items)
	data, _ := json.Marshal(normalized)
	return string(data)
}

func unmarshalList(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	var items []string
	if err := json.Unmarshal([]byte(value), &items); err != nil {
		return nil
	}
	return normalizeList(items)
}

func normalizeUsers(items []string) []string {
	return normalizeList(items)
}

func normalizeList(items []string) []string {
	if len(items) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(items))
	var result []string
	for _, item := range items {
		value := strings.TrimSpace(item)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}
