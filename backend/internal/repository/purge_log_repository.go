package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"cloudflare-caching-purge/backend/internal/model"
)

type PurgeLogRepository interface {
	Create(ctx context.Context, log model.PurgeLog) error
	List(ctx context.Context, page, pageSize int) ([]model.PurgeLog, int, error)
	ListByOperator(ctx context.Context, operator string, page, pageSize int) ([]model.PurgeLog, int, error)
}

type SQLitePurgeLogRepository struct {
	db *sql.DB
}

func NewPurgeLogRepository(db *sql.DB) *SQLitePurgeLogRepository {
	return &SQLitePurgeLogRepository{db: db}
}

func (r *SQLitePurgeLogRepository) Create(ctx context.Context, log model.PurgeLog) error {
	const query = `
INSERT INTO purge_logs (
	operator, domain, rule_name, rule_label, purge_type, payload, cf_response, status, error_message
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
`
	_, err := r.db.ExecContext(ctx, query,
		log.Operator,
		log.Domain,
		log.RuleName,
		log.RuleLabel,
		log.PurgeType,
		log.Payload,
		log.CFResponse,
		log.Status,
		log.ErrorMsg,
	)
	if err != nil {
		return fmt.Errorf("写入 purge 日志失败: %w", err)
	}
	return nil
}

func (r *SQLitePurgeLogRepository) List(ctx context.Context, page, pageSize int) ([]model.PurgeLog, int, error) {
	return r.list(ctx, "", page, pageSize)
}

func (r *SQLitePurgeLogRepository) ListByOperator(ctx context.Context, operator string, page, pageSize int) ([]model.PurgeLog, int, error) {
	return r.list(ctx, operator, page, pageSize)
}

func (r *SQLitePurgeLogRepository) list(ctx context.Context, operator string, page, pageSize int) ([]model.PurgeLog, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	var total int
	if strings.TrimSpace(operator) == "" {
		if err := r.db.QueryRowContext(ctx, "SELECT COUNT(1) FROM purge_logs").Scan(&total); err != nil {
			return nil, 0, fmt.Errorf("查询日志总数失败: %w", err)
		}
	} else {
		if err := r.db.QueryRowContext(ctx, "SELECT COUNT(1) FROM purge_logs WHERE operator = ?", strings.TrimSpace(operator)).Scan(&total); err != nil {
			return nil, 0, fmt.Errorf("查询用户日志总数失败: %w", err)
		}
	}

	offset := (page - 1) * pageSize
	query := `
SELECT id, operator, domain, rule_name, COALESCE(rule_label, ''), purge_type, payload, cf_response, status, error_message, created_at
FROM purge_logs
`
	args := []any{}
	if strings.TrimSpace(operator) != "" {
		query += "WHERE operator = ?\n"
		args = append(args, strings.TrimSpace(operator))
	}
	query += `
ORDER BY datetime(created_at) DESC, id DESC
LIMIT ? OFFSET ?
`
	args = append(args, pageSize, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("查询日志失败: %w", err)
	}
	defer rows.Close()

	logs := make([]model.PurgeLog, 0, pageSize)
	for rows.Next() {
		var entry model.PurgeLog
		var createdAt string
		if err := rows.Scan(
			&entry.ID,
			&entry.Operator,
			&entry.Domain,
			&entry.RuleName,
			&entry.RuleLabel,
			&entry.PurgeType,
			&entry.Payload,
			&entry.CFResponse,
			&entry.Status,
			&entry.ErrorMsg,
			&createdAt,
		); err != nil {
			return nil, 0, fmt.Errorf("读取日志失败: %w", err)
		}
		parsed, err := time.Parse("2006-01-02 15:04:05", createdAt)
		if err != nil {
			parsed = time.Now()
		}
		entry.CreatedAt = parsed
		logs = append(logs, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("遍历日志失败: %w", err)
	}

	return logs, total, nil
}
