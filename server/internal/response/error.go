package response

import "github.com/gin-gonic/gin"

// BusinessError 业务异常，携带 ErrorCode，对齐 Java BusinessException。
// service 层返回它，handler 统一翻译为响应。
type BusinessError struct {
	Code    ErrorCode
	Message string
}

func (e *BusinessError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Code.Message
}

// NewError 用给定错误码构造业务异常（沿用错误码默认消息）。
func NewError(code ErrorCode) *BusinessError {
	return &BusinessError{Code: code, Message: code.Message}
}

// NewErrorWith 用给定错误码和自定义消息构造业务异常。
func NewErrorWith(code ErrorCode, message string) *BusinessError {
	return &BusinessError{Code: code, Message: message}
}

// HandleError 将 error 翻译为响应。BusinessError 用其错误码，
// 其他 error 归为系统异常。
func HandleError(c *gin.Context, err error) {
	if be, ok := err.(*BusinessError); ok {
		FailWith(c, be.Code, be.Message)
		return
	}
	FailWith(c, SystemError, err.Error())
}
