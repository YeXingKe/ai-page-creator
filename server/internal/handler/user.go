package handler

import (
	"github.com/ai-page-creator/server/internal/dto"
	"github.com/ai-page-creator/server/internal/middleware"
	"github.com/ai-page-creator/server/internal/response"
	"github.com/ai-page-creator/server/internal/service"
	"github.com/ai-page-creator/server/internal/session"
	"github.com/gin-gonic/gin"
)

// UserHandler 用户接口。
type UserHandler struct {
	userService *service.UserService
	store       *session.Store
}

// NewUserHandler 构造用户 handler。
func NewUserHandler(userService *service.UserService, store *session.Store) *UserHandler {
	return &UserHandler{userService: userService, store: store}
}

// Register POST /user/register
func (h *UserHandler) Register(c *gin.Context) {
	var req dto.UserRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.ParamsError)
		return
	}
	id, err := h.userService.Register(req.UserAccount, req.UserPassword, req.CheckPassword)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Ok(c, id)
}

// Login POST /user/login
func (h *UserHandler) Login(c *gin.Context) {
	var req dto.UserLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.ParamsError)
		return
	}
	user, err := h.userService.Login(req.UserAccount, req.UserPassword)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	// 写会话：Redis 存登录用户，Cookie 下发 sessionId。
	sid, err := h.store.Save(c.Request.Context(), user)
	if err != nil {
		response.Fail(c, response.SystemError)
		return
	}
	session.SetCookie(c, sid, h.store.TTLSeconds())
	response.Ok(c, service.ToLoginUserVO(user))
}

// GetLoginUser GET /user/get/login
func (h *UserHandler) GetLoginUser(c *gin.Context) {
	user, ok := middleware.CurrentUser(c)
	if !ok {
		response.Fail(c, response.NotLoginError)
		return
	}
	response.Ok(c, service.ToLoginUserVO(user))
}

// Logout POST /user/logout
func (h *UserHandler) Logout(c *gin.Context) {
	if sid, err := c.Cookie(session.CookieName); err == nil && sid != "" {
		_ = h.store.Delete(c.Request.Context(), sid)
		session.ClearCookie(c)
	}
	response.Ok(c, true)
}

// Add POST /user/add (admin)
func (h *UserHandler) Add(c *gin.Context) {
	var req dto.UserAddRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.ParamsError)
		return
	}
	id, err := h.userService.Add(req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Ok(c, id)
}

// GetByID GET /user/get?id= (admin)
func (h *UserHandler) GetByID(c *gin.Context) {
	id := parseInt64Query(c, "id")
	if id <= 0 {
		response.Fail(c, response.ParamsError)
		return
	}
	user, err := h.userService.GetByID(id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Ok(c, user)
}

// GetVOByID GET /user/get/vo?id=
func (h *UserHandler) GetVOByID(c *gin.Context) {
	id := parseInt64Query(c, "id")
	if id <= 0 {
		response.Fail(c, response.ParamsError)
		return
	}
	user, err := h.userService.GetByID(id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Ok(c, service.ToUserVO(user))
}

// Delete POST /user/delete (admin)
func (h *UserHandler) Delete(c *gin.Context) {
	var req dto.DeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID <= 0 {
		response.Fail(c, response.ParamsError)
		return
	}
	ok, err := h.userService.Delete(req.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Ok(c, ok)
}

// Update POST /user/update (admin)
func (h *UserHandler) Update(c *gin.Context) {
	var req dto.UserUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		response.Fail(c, response.ParamsError)
		return
	}
	if err := h.userService.Update(req); err != nil {
		response.HandleError(c, err)
		return
	}
	response.Ok(c, true)
}

// ListByPage POST /user/list/page/vo (admin)
func (h *UserHandler) ListByPage(c *gin.Context) {
	var req dto.UserQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.ParamsError)
		return
	}
	page, err := h.userService.ListByPage(req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Ok(c, page)
}
