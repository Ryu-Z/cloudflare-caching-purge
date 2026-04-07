package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type contextKey string

const UserContextKey contextKey = "user"

type SessionUser struct {
	Username string `json:"username"`
	Role     string `json:"role"`
}

type claims struct {
	Sub string `json:"sub"`
	Exp int64  `json:"exp"`
	Iat int64  `json:"iat"`
}

type TokenManager struct {
	secret []byte
	ttl    time.Duration
}

func NewTokenManager(secret string, ttl time.Duration) *TokenManager {
	return &TokenManager{
		secret: []byte(secret),
		ttl:    ttl,
	}
}

func (m *TokenManager) Generate(username string) (string, error) {
	headerBytes, err := json.Marshal(map[string]string{
		"alg": "HS256",
		"typ": "JWT",
	})
	if err != nil {
		return "", err
	}
	now := time.Now()
	payloadBytes, err := json.Marshal(claims{
		Sub: username,
		Iat: now.Unix(),
		Exp: now.Add(m.ttl).Unix(),
	})
	if err != nil {
		return "", err
	}

	header := base64.RawURLEncoding.EncodeToString(headerBytes)
	payload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	unsigned := header + "." + payload
	signature := sign(unsigned, m.secret)

	return unsigned + "." + signature, nil
}

func (m *TokenManager) Parse(token string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", errors.New("token 格式非法")
	}

	unsigned := parts[0] + "." + parts[1]
	expected := sign(unsigned, m.secret)
	if !hmac.Equal([]byte(expected), []byte(parts[2])) {
		return "", errors.New("token 签名校验失败")
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", errors.New("token payload 非法")
	}

	var c claims
	if err := json.Unmarshal(payloadBytes, &c); err != nil {
		return "", errors.New("token payload 解析失败")
	}
	if c.Sub == "" {
		return "", errors.New("token 用户为空")
	}
	if time.Now().Unix() > c.Exp {
		return "", errors.New("token 已过期")
	}
	return c.Sub, nil
}

func WithUser(ctx context.Context, user SessionUser) context.Context {
	return context.WithValue(ctx, UserContextKey, user)
}

func UserFromContext(ctx context.Context) (string, bool) {
	user, ok := SessionUserFromContext(ctx)
	return user.Username, ok
}

func SessionUserFromContext(ctx context.Context) (SessionUser, bool) {
	value, ok := ctx.Value(UserContextKey).(SessionUser)
	return value, ok
}

func sign(payload string, secret []byte) string {
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
