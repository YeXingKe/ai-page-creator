package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// parseInt64Query 解析 int64 查询参数，失败返回 0。
func parseInt64Query(c *gin.Context, name string) int64 {
	v, err := strconv.ParseInt(c.Query(name), 10, 64)
	if err != nil {
		return 0
	}
	return v
}

// parseInt64Param 解析 int64 路径参数，失败返回 0。
func parseInt64Param(c *gin.Context, name string) int64 {
	v, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil {
		return 0
	}
	return v
}

// parseIntQueryDefault 解析 int 查询参数，缺失或非法时返回默认值。
func parseIntQueryDefault(c *gin.Context, name string, def int) int {
	v, err := strconv.Atoi(c.Query(name))
	if err != nil {
		return def
	}
	return v
}
