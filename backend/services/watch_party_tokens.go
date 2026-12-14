package services

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

func SignWatchMediaToken(key, secret, identity, name string, grants map[string]any, now time.Time, ttl time.Duration) (string, error) {
	if strings.TrimSpace(key) == "" || len(secret) < 16 || ttl <= 0 || ttl > 5*time.Minute {
		return "", errors.New("invalid media credentials or TTL")
	}
	claims := map[string]any{"iss": key, "nbf": now.Add(-5 * time.Second).Unix(), "iat": now.Unix(), "exp": now.Add(ttl).Unix(), "video": grants}
	if identity != "" {
		claims["sub"] = identity
	}
	if name != "" {
		claims["name"] = name
	}
	data, e := json.Marshal(claims)
	if e != nil {
		return "", e
	}
	enc := base64.RawURLEncoding
	unsigned := enc.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." + enc.EncodeToString(data)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(unsigned))
	return unsigned + "." + enc.EncodeToString(mac.Sum(nil)), nil
}
