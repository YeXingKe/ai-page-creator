package session

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"github.com/ai-page-creator/server/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// CookieName 会话 Cookie 名，对齐常见 Spring Session 习惯（前端只需 withCredentials）。
const CookieName = "SESSION"

const keyPrefix = "session:"

// Store 基于 Redis 的会话存储，保存已登录用户信息。
type Store struct {
	rdb *redis.Client
	ttl time.Duration
}

// NewStore 构造会话存储，ttl 为登录态过期时间。
func NewStore(rdb *redis.Client, ttlSeconds int) *Store {
	return &Store{rdb: rdb, ttl: time.Duration(ttlSeconds) * time.Second}
}

// Save 写入登录用户，返回新的 session id（用于下发 Cookie）。
func (s *Store) Save(ctx context.Context, user *models.User) (string, error) {
	sid, err := newID()
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(user)
	if err != nil {
		return "", err
	}
	if err := s.rdb.Set(ctx, keyPrefix+sid, data, s.ttl).Err(); err != nil {
		return "", err
	}
	return sid, nil
}

// Get 依据 session id 读取登录用户，未命中返回 (nil, nil)。
func (s *Store) Get(ctx context.Context, sid string) (*models.User, error) {
	if sid == "" {
		return nil, nil
	}
	data, err := s.rdb.Get(ctx, keyPrefix+sid).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var user models.User
	if err := json.Unmarshal(data, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

// Delete 删除会话（登出）。
func (s *Store) Delete(ctx context.Context, sid string) error {
	if sid == "" {
		return nil
	}
	return s.rdb.Del(ctx, keyPrefix+sid).Err()
}

// TTLSeconds 返回过期秒数，用于设置 Cookie MaxAge。
func (s *Store) TTLSeconds() int {
	return int(s.ttl.Seconds())
}

// SetCookie 下发会话 Cookie。HttpOnly 防 XSS 读取；
// 未启用 HTTPS，Secure 置 false，SameSite=Lax 兼顾开发跨端口联调。
func SetCookie(c *gin.Context, sid string, ttlSeconds int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(CookieName, sid, ttlSeconds, "/", "", false, true)
}

// ClearCookie 清除会话 Cookie（登出）。
func ClearCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(CookieName, "", -1, "/", "", false, true)
}

func newID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
