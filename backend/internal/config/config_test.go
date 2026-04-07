package config

import "testing"

func TestApplyNotificationEnvOverridesAllowsClearingOptionalFields(t *testing.T) {
	t.Setenv("LARK_DASHBOARD_URL", "")
	t.Setenv("LARK_MENTION_USER_IDS", "")

	cfg := &Config{
		Notification: NotificationConfig{
			Lark: LarkConfig{
				DashboardURL:   "https://grafana.example.com",
				MentionUserIDs: []string{"user-a", "user-b"},
			},
		},
	}

	applyNotificationEnvOverrides(cfg)

	if cfg.Notification.Lark.DashboardURL != "" {
		t.Fatalf("expected dashboard url to be cleared, got %q", cfg.Notification.Lark.DashboardURL)
	}
	if len(cfg.Notification.Lark.MentionUserIDs) != 0 {
		t.Fatalf("expected mention user ids to be cleared, got %#v", cfg.Notification.Lark.MentionUserIDs)
	}
}
