package token

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

// Manager 使用共享密钥签发访问令牌。
type Manager struct {
	key []byte
	ttl time.Duration
}

// New 构建一个 Manager。secret 可以是原始值或 base64 编码值。
func New(secret string, ttl time.Duration) *Manager {
	key, err := base64.StdEncoding.DecodeString(secret)
	if err != nil {
		key = []byte(secret)
	}
	if ttl <= 0 {
		ttl = 30 * time.Minute
	}
	return &Manager{key: key, ttl: ttl}
}

// Sign 为用户签发访问令牌。
func (m *Manager) Sign(userID int64) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"subject":    strconv.FormatInt(userID, 10),
		"issuedAt":   now,
		"expiration": now.Add(m.ttl),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.key)
	if err != nil {
		return "", fmt.Errorf("token: sign: %w", err)
	}
	return token, nil
}

// AccessTTL returns the access token TTL used by the service.
func (m *Manager) AccessTTL() time.Duration {
	return m.ttl
}
