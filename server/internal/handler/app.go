package handler

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/ai-page-creator/server/internal/dto"
	"github.com/ai-page-creator/server/internal/middleware"
	"github.com/ai-page-creator/server/internal/response"
	"github.com/ai-page-creator/server/internal/service"
	"github.com/gin-gonic/gin"
)

// AppHandler 应用接口。
type AppHandler struct {
	appService *service.AppService
}

// NewAppHandler 构造应用 handler。
func NewAppHandler(appService *service.AppService) *AppHandler {
	return &AppHandler{appService: appService}
}

// Add POST /app/add
func (h *AppHandler) Add(c *gin.Context) {
	user, _ := middleware.CurrentUser(c)
	var req dto.AppAddRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.ParamsError)
		return
	}
	id, err := h.appService.Create(req, user)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Ok(c, id)
}

// Update POST /app/update
func (h *AppHandler) Update(c *gin.Context) {
	user, _ := middleware.CurrentUser(c)
	var req dto.AppUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		response.Fail(c, response.ParamsError)
		return
	}
	if err := h.appService.UpdateByUser(req, user); err != nil {
		response.HandleError(c, err)
		return
	}
	response.Ok(c, true)
}

// Delete POST /app/delete
func (h *AppHandler) Delete(c *gin.Context) {
	user, _ := middleware.CurrentUser(c)
	var req dto.DeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID <= 0 {
		response.Fail(c, response.ParamsError)
		return
	}
	ok, err := h.appService.Delete(req.ID, user)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Ok(c, ok)
}

// GetVOByID GET /app/get/vo?id=
func (h *AppHandler) GetVOByID(c *gin.Context) {
	id := parseInt64Query(c, "id")
	if id <= 0 {
		response.Fail(c, response.ParamsError)
		return
	}
	app, err := h.appService.GetByID(id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Ok(c, h.appService.GetVO(app))
}

// ListMyByPage POST /app/my/list/page/vo
func (h *AppHandler) ListMyByPage(c *gin.Context) {
	user, _ := middleware.CurrentUser(c)
	var req dto.AppQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.ParamsError)
		return
	}
	if req.PageSize > 20 {
		response.FailWith(c, response.ParamsError, "每页最多查询 20 个应用")
		return
	}
	page, err := h.appService.ListMyByPage(req, user)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Ok(c, page)
}

// ListGoodByPage POST /app/good/list/page/vo
func (h *AppHandler) ListGoodByPage(c *gin.Context) {
	var req dto.AppQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.ParamsError)
		return
	}
	if req.PageSize > 20 {
		response.FailWith(c, response.ParamsError, "每页最多查询 20 个应用")
		return
	}
	page, err := h.appService.ListGoodByPage(req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Ok(c, page)
}

// Deploy POST /app/deploy
func (h *AppHandler) Deploy(c *gin.Context) {
	user, _ := middleware.CurrentUser(c)
	var req dto.AppDeployRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.AppID <= 0 {
		response.Fail(c, response.ParamsError)
		return
	}
	url, err := h.appService.Deploy(req.AppID, user)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Ok(c, url)
}

// DownloadCode GET /app/download/:appId
func (h *AppHandler) DownloadCode(c *gin.Context) {
	user, _ := middleware.CurrentUser(c)
	appID, _ := strconv.ParseInt(c.Param("appId"), 10, 64)
	if appID <= 0 {
		response.Fail(c, response.ParamsError)
		return
	}
	app, err := h.appService.GetByID(appID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	if app.UserID != user.ID {
		response.FailWith(c, response.NoAuthError, "无权限下载该应用代码")
		return
	}
	srcDir := h.appService.SourceDir(app)
	if info, err := os.Stat(srcDir); err != nil || !info.IsDir() {
		response.FailWith(c, response.NotFoundError, "应用代码不存在，请先生成代码")
		return
	}

	// 打包目录为 zip 流式返回。
	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%d.zip", appID))
	if err := zipDir(c.Writer, srcDir); err != nil {
		// 头已写出，无法再改状态码，仅记录。
		fmt.Printf("zip dir failed: %v\n", err)
	}
}

// ChatToGenCode GET /app/chat/gen/code?appId=&message= (SSE)
func (h *AppHandler) ChatToGenCode(c *gin.Context) {
	user, _ := middleware.CurrentUser(c)
	appID := parseInt64Query(c, "appId")
	message := c.Query("message")
	if appID <= 0 {
		response.FailWith(c, response.ParamsError, "应用 id 错误")
		return
	}
	if message == "" {
		response.FailWith(c, response.ParamsError, "提示词不能为空")
		return
	}

	stream, err := h.appService.ChatToGenCode(appID, message, user)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	// SSE 响应头。
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		response.Fail(c, response.SystemError)
		return
	}

	// 每帧 data: {"d":"<chunk>"}，结束发 event: done，对齐前端 EventSource 消费。
	for chunk := range stream {
		payload, _ := json.Marshal(map[string]string{"d": chunk})
		fmt.Fprintf(c.Writer, "data: %s\n\n", payload)
		flusher.Flush()
	}
	fmt.Fprint(c.Writer, "event: done\ndata: \n\n")
	flusher.Flush()
}

// AdminDelete POST /app/admin/delete
func (h *AppHandler) AdminDelete(c *gin.Context) {
	var req dto.DeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID <= 0 {
		response.Fail(c, response.ParamsError)
		return
	}
	ok, err := h.appService.DeleteByAdmin(req.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Ok(c, ok)
}

// AdminUpdate POST /app/admin/update
func (h *AppHandler) AdminUpdate(c *gin.Context) {
	var req dto.AppAdminUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		response.Fail(c, response.ParamsError)
		return
	}
	if err := h.appService.UpdateByAdmin(req); err != nil {
		response.HandleError(c, err)
		return
	}
	response.Ok(c, true)
}

// AdminListByPage POST /app/admin/list/page/vo
func (h *AppHandler) AdminListByPage(c *gin.Context) {
	var req dto.AppQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.ParamsError)
		return
	}
	page, err := h.appService.ListByPageAdmin(req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Ok(c, page)
}

// AdminGetVOByID GET /app/admin/get/vo?id=
func (h *AppHandler) AdminGetVOByID(c *gin.Context) {
	id := parseInt64Query(c, "id")
	if id <= 0 {
		response.Fail(c, response.ParamsError)
		return
	}
	app, err := h.appService.GetByID(id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Ok(c, h.appService.GetVO(app))
}

// zipDir 将目录打包为 zip 写入 w。
func zipDir(w interface{ Write([]byte) (int, error) }, dir string) error {
	zw := zip.NewWriter(w)
	defer zw.Close()
	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		f, err := zw.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		_, err = f.Write(data)
		return err
	})
}
