package cloudflare

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestHTTPClientPurgeSuccess(t *testing.T) {
	client := NewHTTPClient("https://api.example.com", "token", 3*time.Second)
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.Header.Get("Authorization") != "Bearer token" {
				t.Fatalf("unexpected auth header: %s", r.Header.Get("Authorization"))
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header: http.Header{
					"Content-Type": []string{"application/json"},
				},
				Body: io.NopCloser(strings.NewReader(`{"success":true,"result":{"id":"ok"}}`)),
			}, nil
		}),
	}
	resp, err := client.Purge(context.Background(), PurgeRequest{
		ZoneID:    "zone-1",
		Type:      "hostname",
		Hostnames: []string{"www.example.com"},
	})
	if err != nil {
		t.Fatalf("expected success, got error: %v", err)
	}
	if !resp.Success {
		t.Fatalf("expected success response, got %+v", resp)
	}
}

func TestHTTPClientPurgeFailure(t *testing.T) {
	client := NewHTTPClient("https://api.example.com", "token", 3*time.Second)
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusBadRequest,
				Header: http.Header{
					"Content-Type": []string{"application/json"},
				},
				Body: io.NopCloser(strings.NewReader(`{"success":false,"errors":[{"code":1001,"message":"bad request"}]}`)),
			}, nil
		}),
	}
	if _, err := client.Purge(context.Background(), PurgeRequest{
		ZoneID:   "zone-1",
		Type:     "prefix",
		Prefixes: []string{"assets.example.com/v3/_i18n"},
	}); err == nil {
		t.Fatal("expected error")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}
