package cloudflare

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type PurgeRequest struct {
	ZoneID    string
	Type      string
	Hostnames []string
	Prefixes  []string
}

type PurgeResponse struct {
	Success    bool            `json:"success"`
	Message    string          `json:"message"`
	Result     json.RawMessage `json:"result,omitempty"`
	Errors     []CFError       `json:"errors,omitempty"`
	RawBody    string          `json:"rawBody"`
	StatusCode int             `json:"statusCode"`
}

type CFError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type Client interface {
	Purge(ctx context.Context, req PurgeRequest) (PurgeResponse, error)
}

type HTTPClient struct {
	baseURL    string
	apiToken   string
	httpClient *http.Client
}

func NewHTTPClient(baseURL, apiToken string, timeout time.Duration) *HTTPClient {
	return &HTTPClient{
		baseURL:  strings.TrimRight(baseURL, "/"),
		apiToken: apiToken,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *HTTPClient) Purge(ctx context.Context, req PurgeRequest) (PurgeResponse, error) {
	payload, err := buildPayload(req)
	if err != nil {
		return PurgeResponse{}, err
	}

	url := fmt.Sprintf("%s/zones/%s/purge_cache", c.baseURL, req.ZoneID)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return PurgeResponse{}, fmt.Errorf("创建 Cloudflare 请求失败: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.apiToken)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return PurgeResponse{}, fmt.Errorf("调用 Cloudflare API 失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return PurgeResponse{}, fmt.Errorf("读取 Cloudflare 响应失败: %w", err)
	}

	result := PurgeResponse{
		RawBody:    string(body),
		StatusCode: resp.StatusCode,
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return PurgeResponse{}, fmt.Errorf("解析 Cloudflare 响应失败: %w", err)
	}
	if resp.StatusCode >= 400 || !result.Success {
		return result, fmt.Errorf("Cloudflare purge 失败: %s", firstError(result))
	}
	if result.Message == "" {
		result.Message = "purge success"
	}
	return result, nil
}

type MockClient struct {
	forceError bool
}

func NewMockClient(forceError bool) *MockClient {
	return &MockClient{forceError: forceError}
}

func (c *MockClient) Purge(_ context.Context, req PurgeRequest) (PurgeResponse, error) {
	payload, err := buildPayload(req)
	if err != nil {
		return PurgeResponse{}, err
	}
	if c.forceError {
		resp := PurgeResponse{
			Success:    false,
			Message:    "mock purge failed",
			StatusCode: http.StatusBadGateway,
			Errors: []CFError{
				{Code: 1000, Message: "mock cloudflare error"},
			},
			RawBody: `{"success":false,"errors":[{"code":1000,"message":"mock cloudflare error"}]}`,
		}
		return resp, fmt.Errorf("Cloudflare purge 失败: %s", firstError(resp))
	}

	respBody := map[string]any{
		"success": true,
		"errors":  []any{},
		"result": map[string]any{
			"id":         fmt.Sprintf("mock-%d", time.Now().UnixNano()),
			"payload":    json.RawMessage(payload),
			"purge_type": req.Type,
		},
	}
	body, _ := json.Marshal(respBody)
	return PurgeResponse{
		Success:    true,
		Message:    "purge success",
		StatusCode: http.StatusOK,
		RawBody:    string(body),
		Result:     json.RawMessage(body),
	}, nil
}

func buildPayload(req PurgeRequest) ([]byte, error) {
	switch req.Type {
	case "hostname":
		return json.Marshal(map[string]any{
			"hosts": req.Hostnames,
		})
	case "prefix":
		return json.Marshal(map[string]any{
			"prefixes": req.Prefixes,
		})
	default:
		return nil, fmt.Errorf("不支持的 purge 类型: %s", req.Type)
	}
}

func firstError(resp PurgeResponse) string {
	if len(resp.Errors) > 0 && resp.Errors[0].Message != "" {
		return resp.Errors[0].Message
	}
	if resp.Message != "" {
		return resp.Message
	}
	return "unknown error"
}
