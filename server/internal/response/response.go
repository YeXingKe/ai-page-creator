package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorCode 对齐 Java ErrorCode 枚举。
type ErrorCode struct {
	Code    int
	Message string
}

var (
	Success        = ErrorCode{0, "ok"}
	ParamsError    = ErrorCode{40000, "请求参数错误"}
	NotLoginError  = ErrorCode{40100, "未登录"}
	NoAuthError    = ErrorCode{40101, "无权限"}
	TooManyRequest = ErrorCode{42900, "请求过于频繁"}
	NotFoundError  = ErrorCode{40400, "请求数据不存在"}
	ForbiddenError = ErrorCode{40300, "禁止访问"}
	SystemError    = ErrorCode{50000, "系统内部异常"}
	OperationError = ErrorCode{50001, "操作失败"}
)

// BaseResponse 统一响应信封，对齐前端 BaseResponse<T>。
type BaseResponse struct {
	Code    int    `json:"code"`
	Data    any    `json:"data"`
	Message string `json:"message"`
}

// Ok 返回成功响应（HTTP 200，业务 code=0）。
func Ok(c *gin.Context, data any) {
	c.JSON(http.StatusOK, BaseResponse{
		Code:    Success.Code,
		Data:    data,
		Message: Success.Message,
	})
}

// Fail 返回错误响应。HTTP 状态统一 200，靠业务 code 区分，
// 对齐前端拦截器（依据 data.code===40100 跳登录）。
func Fail(c *gin.Context, ec ErrorCode) {
	c.JSON(http.StatusOK, BaseResponse{
		Code:    ec.Code,
		Data:    nil,
		Message: ec.Message,
	})
}

// FailWith 返回带自定义消息的错误响应。
func FailWith(c *gin.Context, ec ErrorCode, message string) {
	c.JSON(http.StatusOK, BaseResponse{
		Code:    ec.Code,
		Data:    nil,
		Message: message,
	})
}
