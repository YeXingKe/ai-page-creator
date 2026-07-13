package middleware

import (
	"net/http"

	"github.com/ai-page-creator/server/internal/constant"
	"github.com/ai-page-creator/server/internal/models"
	"github.com/ai-page-creator/server/internal/response"
	"github.com/ai-page-creator/server/internal/session"
	"github.com/gin-gonic/gin"
)

// ctxUserKey gin.Context 中保存登录用户的键。
const ctxUserKey = "loginUser"

// CORS 允许前端携带凭证跨域访问。前端 withCredentials=true 要求
// Access-Control-Allow-Origin 回显具体 Origin，不能用 *。
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// Session 解析会话 Cookie 并将登录用户放入 context（不强制登录）。
func Session(store *session.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		sid, err := c.Cookie(session.CookieName)
		if err == nil && sid != "" {
			if user, err := store.Get(c.Request.Context(), sid); err == nil && user != nil {
				c.Set(ctxUserKey, user)
			}
		}
		c.Next()
	}
}

// RequireLogin 强制登录，未登录返回 40100。
func RequireLogin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := CurrentUser(c); !ok {
			response.Fail(c, response.NotLoginError)
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireRole 要求登录用户具备指定角色，对齐 Java @AuthCheck。
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := CurrentUser(c)
		if !ok {
			response.Fail(c, response.NotLoginError)
			c.Abort()
			return
		}
		if user.UserRole != role {
			response.Fail(c, response.NoAuthError)
			c.Abort()
			return
		}
		c.Next()
	}
}

// CurrentUser 从 context 取登录用户。
func CurrentUser(c *gin.Context) (*models.User, bool) {
	v, exists := c.Get(ctxUserKey)
	if !exists {
		return nil, false
	}
	user, ok := v.(*models.User)
	if !ok || user == nil || user.ID == 0 {
		return nil, false
	}
	return user, true
}

// MustAdmin 判断角色是否为管理员。
func IsAdmin(user *models.User) bool {
	return user != nil && user.UserRole == constant.AdminRole
}
