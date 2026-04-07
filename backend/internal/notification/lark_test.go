package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"cloudflare-caching-purge/backend/internal/config"
)

type roundTripFunc func(req *http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestLarkNotifierNotifyPurgeResult(t *testing.T) {
	var payload map[string]any
	notifier := NewLarkNotifier(config.LarkConfig{
		WebhookURL:     "https://open.feishu.cn/open-apis/bot/v2/hook/test",
		Title:          "测试通知",
		MentionUserIDs: []string{"ou_test"},
	})
	notifier.httpClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Fatalf("expected json content type, got %s", got)
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode payload failed: %v", err)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewBufferString(`{"code":0,"msg":"ok"}`)),
			Header:     make(http.Header),
		}, nil
	})}
	err := notifier.NotifyPurgeResult(context.Background(), PurgeNotification{
		Status:         "success",
		AppName:        "cloudflare-caching-purge",
		Operator:       "admin",
		MentionUserIDs: []string{"ou_operator"},
		Domain:         "www.example.com",
		RuleName:       "purge-all",
		RuleLabel:      "全站清理",
		Type:           "hostname",
		ZoneID:         "zone-a",
		RequestID:      "req-001",
		TriggeredAt:    time.Unix(1710000000, 0),
		Payload:        `{"hosts":["www.example.com"]}`,
		CFResponse:     `{"success":true}`,
		ErrorMessage:   "",
	})
	if err != nil {
		t.Fatalf("expected notify success, got %v", err)
	}
	if payload["msg_type"] != "interactive" {
		t.Fatalf("expected interactive message, got %+v", payload)
	}

	card, ok := payload["card"].(map[string]any)
	if !ok {
		t.Fatalf("expected card payload, got %+v", payload)
	}
	elements, ok := card["elements"].([]any)
	if !ok {
		t.Fatalf("expected card elements, got %+v", card)
	}
	bodyText := collectLarkMarkdown(elements)
	if !strings.Contains(bodyText, "<at id=ou_operator></at>") {
		t.Fatalf("expected operator-specific mention to be rendered, got %s", bodyText)
	}
	if strings.Contains(bodyText, "清理请求") {
		t.Fatalf("expected purge payload block omitted, got %s", bodyText)
	}
	if strings.Contains(bodyText, "Cloudflare 响应") {
		t.Fatalf("expected cloudflare response block omitted, got %s", bodyText)
	}
	if !strings.Contains(bodyText, "**清理状态：** 成功") {
		t.Fatalf("expected cloudflare success status rendered, got %s", bodyText)
	}
}

func TestLarkNotifierBuildCardElementsOmitsDashboardActionWhenURLIsEmpty(t *testing.T) {
	notifier := NewLarkNotifier(config.LarkConfig{
		WebhookURL:   "https://open.feishu.cn/open-apis/bot/v2/hook/test",
		Title:        "测试通知",
		DashboardURL: "",
	})

	elements := notifier.buildCardElements(PurgeNotification{
		Status:      "success",
		AppName:     "cloudflare-caching-purge",
		Operator:    "admin",
		Domain:      "www.example.com",
		RuleName:    "purge-all",
		RuleLabel:   "全站清理",
		Type:        "hostname",
		ZoneID:      "zone-a",
		TriggeredAt: time.Unix(1710000000, 0),
	})

	for _, element := range elements {
		if tag, ok := element["tag"].(string); ok && tag == "action" {
			t.Fatalf("expected no action button when dashboard url is empty, got %#v", element)
		}
	}
}

func TestCloudflareStatusText(t *testing.T) {
	tests := []struct {
		name  string
		event PurgeNotification
		want  string
	}{
		{
			name: "response success true",
			event: PurgeNotification{
				Status:     "failed",
				CFResponse: `{"success":true,"errors":[]}`,
			},
			want: "成功",
		},
		{
			name: "response success false",
			event: PurgeNotification{
				Status:     "success",
				CFResponse: `{"success":false,"errors":[{"code":1003,"message":"bad request"}]}`,
			},
			want: "失败",
		},
		{
			name: "fallback to event status",
			event: PurgeNotification{
				Status:     "failed",
				CFResponse: "",
			},
			want: "失败",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cloudflareStatusText(tt.event); got != tt.want {
				t.Fatalf("expected %s, got %s", tt.want, got)
			}
		})
	}
}

func TestCloudflareErrorText(t *testing.T) {
	tests := []struct {
		name  string
		event PurgeNotification
		want  string
	}{
		{
			name: "prefer cloudflare errors first message",
			event: PurgeNotification{
				Status:       "failed",
				CFResponse:   `{"success":false,"errors":[{"code":1003,"message":"invalid zone id"}]}`,
				ErrorMessage: "Cloudflare purge 失败: invalid zone id",
			},
			want: "invalid zone id",
		},
		{
			name: "fallback to local error message",
			event: PurgeNotification{
				Status:       "failed",
				CFResponse:   `{"success":false,"errors":[]}`,
				ErrorMessage: "调用 Cloudflare API 失败: timeout",
			},
			want: "调用 Cloudflare API 失败: timeout",
		},
		{
			name: "success should not show error",
			event: PurgeNotification{
				Status:     "success",
				CFResponse: `{"success":true,"errors":[]}`,
			},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cloudflareErrorText(tt.event); got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func collectLarkMarkdown(elements []any) string {
	var parts []string
	for _, item := range elements {
		element, ok := item.(map[string]any)
		if !ok {
			continue
		}
		text, ok := element["text"].(map[string]any)
		if !ok {
			continue
		}
		content, ok := text["content"].(string)
		if !ok {
			continue
		}
		parts = append(parts, content)
	}
	return strings.Join(parts, "\n")
}
