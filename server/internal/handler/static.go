package handler

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

// StaticHandler 部署产物静态资源访问，对齐 Java StaticResourceController。
type StaticHandler struct {
	deployDir string
}

// NewStaticHandler 构造静态资源 handler，deployDir 为部署根目录。
func NewStaticHandler(deployDir string) *StaticHandler {
	return &StaticHandler{deployDir: deployDir}
}

// Serve GET /static/:deployKey/*filepath
// 访问格式：/api/static/{deployKey}[/{file}]；目录访问补斜杠，默认返回 index.html。
func (h *StaticHandler) Serve(c *gin.Context) {
	deployKey := c.Param("deployKey")
	rest := c.Param("filepath") // 形如 "" 或 "/" 或 "/assets/x.js"

	// 目录访问不带斜杠时重定向到带斜杠 URL（保证相对路径正确解析）。
	if rest == "" {
		c.Redirect(http.StatusMovedPermanently, c.Request.URL.Path+"/")
		return
	}
	if rest == "/" {
		rest = "/index.html"
	}

	// 防目录穿越：清理后确保仍在 deployKey 目录下。
	cleaned := filepath.Clean(rest)
	if strings.Contains(cleaned, "..") {
		c.Status(http.StatusForbidden)
		return
	}

	fullPath := filepath.Join(h.deployDir, deployKey, cleaned)
	c.File(fullPath)
}
