package notification

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cloudflare-caching-purge/backend/internal/config"
)

type PurgeNotification struct {
	Status         string
	AppName        string
	Operator       string
	MentionUserIDs []string
	Domain         string
	RuleName       string
	RuleLabel      string
	Type           string
	ZoneID         string
	RequestID      string
	TriggeredAt    time.Time
	Payload        string
	CFResponse     string
	ErrorMessage   string
}

type Notifier interface {
	NotifyPurgeResult(ctx context.Context, event PurgeNotification) error
}

type LarkNotifier struct {
	cfg        config.LarkConfig
	httpClient *http.Client
}

func NewLarkNotifier(cfg config.LarkConfig) *LarkNotifier {
	if strings.TrimSpace(cfg.WebhookURL) == "" {
		return nil
	}
	if strings.TrimSpace(cfg.Title) == "" {
		cfg.Title = "Cloudflare Cache Purge Notification"
	}
	cfg.MentionUserIDs = normalizeUserIDs(cfg.MentionUserIDs)
	return &LarkNotifier{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

func (n *LarkNotifier) NotifyPurgeResult(ctx context.Context, event PurgeNotification) error {
	if n == nil {
		return nil
	}

	if event.TriggeredAt.IsZero() {
		event.TriggeredAt = time.Now()
	}

	payload := map[string]any{
		"msg_type": "interactive",
		"card": map[string]any{
			"config": map[string]any{
				"wide_screen_mode": true,
				"enable_forward":   true,
			},
			"header": map[string]any{
				"template": headerTemplate(event.Status),
				"title": map[string]any{
					"tag":     "plain_text",
					"content": n.cfg.Title,
				},
			},
			"elements": n.buildCardElements(event),
		},
	}

	if n.cfg.Secret != "" {
		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		sign, err := larkSign(timestamp, n.cfg.Secret)
		if err != nil {
			return fmt.Errorf("生成 Lark 签名失败: %w", err)
		}
		payload["timestamp"] = timestamp
		payload["sign"] = sign
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("编码 Lark 请求失败: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.cfg.WebhookURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("创建 Lark 请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("发送 Lark 请求失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取 Lark 响应失败: %w", err)
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("Lark webhook 返回异常状态: %s", resp.Status)
	}

	var webhookResp struct {
		Code          int    `json:"code"`
		Msg           string `json:"msg"`
		StatusCode    int    `json:"StatusCode"`
		StatusMessage string `json:"StatusMessage"`
	}
	if len(respBody) > 0 && json.Unmarshal(respBody, &webhookResp) == nil {
		if webhookResp.Code != 0 {
			return fmt.Errorf("Lark webhook code=%d msg=%s", webhookResp.Code, webhookResp.Msg)
		}
		if webhookResp.StatusCode != 0 {
			return fmt.Errorf("Lark webhook status_code=%d msg=%s", webhookResp.StatusCode, webhookResp.StatusMessage)
		}
	}

	return nil
}

func (n *LarkNotifier) buildCardElements(event PurgeNotification) []map[string]any {
	lines := []string{
		fmt.Sprintf("**状态：** %s", statusText(event.Status)),
		fmt.Sprintf("**应用：** %s", escapeCardText(defaultString(event.AppName, "cloudflare-caching-purge"))),
		fmt.Sprintf("**执行人：** %s", escapeCardText(defaultString(event.Operator, "unknown"))),
		fmt.Sprintf("**域名：** %s", escapeCardText(event.Domain)),
		fmt.Sprintf("**规则：** %s", escapeCardText(event.RuleName)),
		fmt.Sprintf("**规则标签：** %s", escapeCardText(defaultString(event.RuleLabel, "-"))),
		fmt.Sprintf("**清理类型：** %s", escapeCardText(event.Type)),
		fmt.Sprintf("**清理状态：** %s", escapeCardText(cloudflareStatusText(event))),
		fmt.Sprintf("**Zone ID：** %s", escapeCardText(event.ZoneID)),
		fmt.Sprintf("**触发时间：** %s", event.TriggeredAt.Format(time.RFC3339)),
	}
	if event.RequestID != "" {
		lines = append(lines, fmt.Sprintf("**请求 ID：** %s", escapeCardText(event.RequestID)))
	}
	if cfError := cloudflareErrorText(event); cfError != "" {
		lines = append(lines, fmt.Sprintf("**Cloudflare错误：** %s", escapeCardText(cfError)))
	}

	elements := make([]map[string]any, 0, 8)
	if mention := mentionMarkdown(notificationMentionUserIDs(event, n.cfg.MentionUserIDs)); mention != "" {
		elements = append(elements, map[string]any{
			"tag": "div",
			"text": map[string]any{
				"tag":     "lark_md",
				"content": mention,
			},
		})
	}

	elements = append(elements, map[string]any{
		"tag": "div",
		"text": map[string]any{
			"tag":     "lark_md",
			"content": strings.Join(lines, "\n"),
		},
	})

	if n.cfg.DashboardURL != "" {
		elements = append(elements, map[string]any{
			"tag": "action",
			"actions": []map[string]any{
				{
					"tag": "button",
					"text": map[string]any{
						"tag":     "plain_text",
						"content": "打开 Dashboard",
					},
					"type": "primary",
					"url":  n.cfg.DashboardURL,
				},
			},
		})
	}

	if event.ErrorMessage != "" {
		elements = append(elements, markdownBlock("错误信息", event.ErrorMessage))
	}

	return elements
}

func cloudflareStatusText(event PurgeNotification) string {
	if success, ok := parseCloudflareSuccess(event.CFResponse); ok {
		if success {
			return "成功"
		}
		return "失败"
	}
	if strings.EqualFold(event.Status, "success") {
		return "成功"
	}
	return "失败"
}

func parseCloudflareSuccess(raw string) (bool, bool) {
	if strings.TrimSpace(raw) == "" {
		return false, false
	}

	var payload struct {
		Success *bool `json:"success"`
	}
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return false, false
	}
	if payload.Success == nil {
		return false, false
	}
	return *payload.Success, true
}

func cloudflareErrorText(event PurgeNotification) string {
	if message, ok := parseCloudflareFirstError(event.CFResponse); ok {
		return message
	}
	if strings.EqualFold(event.Status, "success") {
		return ""
	}
	return strings.TrimSpace(event.ErrorMessage)
}

func parseCloudflareFirstError(raw string) (string, bool) {
	if strings.TrimSpace(raw) == "" {
		return "", false
	}

	var payload struct {
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return "", false
	}
	if len(payload.Errors) == 0 {
		return "", false
	}
	message := strings.TrimSpace(payload.Errors[0].Message)
	if message == "" {
		return "", false
	}
	return message, true
}

func markdownBlock(title, content string) map[string]any {
	return map[string]any{
		"tag": "div",
		"text": map[string]any{
			"tag":     "lark_md",
			"content": fmt.Sprintf("**%s**\n`%s`", title, escapeCardText(content)),
		},
	}
}

func headerTemplate(status string) string {
	if strings.EqualFold(status, "success") {
		return "green"
	}
	return "red"
}

func statusText(status string) string {
	if strings.EqualFold(status, "success") {
		return "缓存清理成功"
	}
	return "缓存清理失败"
}

func larkSign(timestamp, secret string) (string, error) {
	stringToSign := timestamp + "\n" + secret
	mac := hmac.New(sha256.New, []byte(stringToSign))
	if _, err := mac.Write([]byte("")); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(mac.Sum(nil)), nil
}

func mentionMarkdown(userIDs []string) string {
	parts := make([]string, 0, len(userIDs))
	for _, userID := range userIDs {
		if userID == "" {
			continue
		}
		parts = append(parts, fmt.Sprintf("<at id=%s></at>", userID))
	}
	return strings.Join(parts, " ")
}

func notificationMentionUserIDs(event PurgeNotification, fallback []string) []string {
	if len(event.MentionUserIDs) > 0 {
		return normalizeUserIDs(event.MentionUserIDs)
	}
	return normalizeUserIDs(fallback)
}

func normalizeUserIDs(userIDs []string) []string {
	normalized := make([]string, 0, len(userIDs))
	for _, userID := range userIDs {
		trimmed := strings.TrimSpace(userID)
		if trimmed == "" {
			continue
		}
		normalized = append(normalized, trimmed)
	}
	return normalized
}

func escapeCardText(s string) string {
	replacer := strings.NewReplacer("\\", "\\\\", "`", "'", "\n", " ")
	return replacer.Replace(strings.TrimSpace(s))
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
