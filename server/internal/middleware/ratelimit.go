package middleware

import (
	"strconv"
	"time"

	"github.com/ai-page-creator/server/internal/response"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// RateLimitType 限流维度，对齐 Java RateLimitType。
type RateLimitType int

const (
	// RateLimitUser 按登录用户限流。
	RateLimitUser RateLimitType = iota
	// RateLimitIP 按客户端 IP 限流。
	RateLimitIP
)

// RateLimit 基于 Redis 的固定窗口限流。rate 次 / window 秒。
// 用户维度未登录时回退到 IP 维度，避免匿名请求共用同一 key。
func RateLimit(rdb *redis.Client, limitType RateLimitType, rate int, window time.Duration, message string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := rateLimitKey(c, limitType)

		// 固定窗口：首次访问设置过期，计数超过 rate 则拒绝。
		ctx := c.Request.Context()
		count, err := rdb.Incr(ctx, key).Result()
		if err != nil {
			// Redis 异常时放行，避免限流组件拖垮主流程。
			c.Next()
			return
		}
		if count == 1 {
			rdb.Expire(ctx, key, window)
		}
		if count > int64(rate) {
			response.FailWith(c, response.TooManyRequest, message)
			c.Abort()
			return
		}
		c.Next()
	}
}

// rateLimitKey 构造限流计数 key。
func rateLimitKey(c *gin.Context, limitType RateLimitType) string {
	switch limitType {
	case RateLimitUser:
		if user, ok := CurrentUser(c); ok {
			return "rate_limit:user:" + strconv.FormatInt(user.ID, 10) + ":" + c.FullPath()
		}
		return "rate_limit:ip:" + c.ClientIP() + ":" + c.FullPath()
	case RateLimitIP:
		return "rate_limit:ip:" + c.ClientIP() + ":" + c.FullPath()
	default:
		return "rate_limit:global:" + c.FullPath()
	}
}
