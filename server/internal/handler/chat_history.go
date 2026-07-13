package handler

import (
	"github.com/ai-page-creator/server/internal/dto"
	"github.com/ai-page-creator/server/internal/response"
	"github.com/ai-page-creator/server/internal/service"
	"github.com/gin-gonic/gin"
)

// ChatHistoryHandler 对话历史接口。
type ChatHistoryHandler struct {
	chatService *service.ChatHistoryService
}

// NewChatHistoryHandler 构造对话历史 handler。
func NewChatHistoryHandler(chatService *service.ChatHistoryService) *ChatHistoryHandler {
	return &ChatHistoryHandler{chatService: chatService}
}

// ListByApp GET /chatHistory/app/:appId?pageSize=&lastCreateTime=
// 游标分页查询某应用的对话历史。
func (h *ChatHistoryHandler) ListByApp(c *gin.Context) {
	appID := parseInt64Param(c, "appId")
	if appID <= 0 {
		response.Fail(c, response.ParamsError)
		return
	}
	pageSize := parseIntQueryDefault(c, "pageSize", 10)
	lastCreateTime := c.Query("lastCreateTime")

	page, err := h.chatService.ListByAppCursor(appID, pageSize, lastCreateTime)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Ok(c, page)
}

// AdminListByPage POST /chatHistory/admin/list/page/vo (admin)
func (h *ChatHistoryHandler) AdminListByPage(c *gin.Context) {
	var req dto.ChatHistoryQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.ParamsError)
		return
	}
	page, err := h.chatService.ListByPageAdmin(req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Ok(c, page)
}
