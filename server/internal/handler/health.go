package handler

import (
	"github.com/ai-page-creator/server/internal/response"
	"github.com/gin-gonic/gin"
)

// HealthHandler 健康检查接口。
type HealthHandler struct{}

// NewHealthHandler 构造健康检查 handler。
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// Check GET /health/
func (h *HealthHandler) Check(c *gin.Context) {
	response.Ok(c, "ok")
}
