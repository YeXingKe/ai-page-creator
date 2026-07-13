package service

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ai-page-creator/server/internal/ai"
	"github.com/ai-page-creator/server/internal/constant"
	"github.com/ai-page-creator/server/internal/dto"
	"github.com/ai-page-creator/server/internal/models"
	"github.com/ai-page-creator/server/internal/response"

	"gorm.io/gorm"
)

// AppService 应用业务逻辑。
type AppService struct {
	db          *gorm.DB
	userService *UserService
	chatService *ChatHistoryService
	aiService   ai.Service
	router      ai.CodeGenTypeRouter
	outputDir   string
	deployDir   string
	deployHost  string
}

// NewAppService 构造应用服务。
func NewAppService(
	db *gorm.DB,
	userService *UserService,
	chatService *ChatHistoryService,
	aiService ai.Service,
	router ai.CodeGenTypeRouter,
	outputDir, deployDir, deployHost string,
) *AppService {
	return &AppService{
		db:          db,
		userService: userService,
		chatService: chatService,
		aiService:   aiService,
		router:      router,
		outputDir:   outputDir,
		deployDir:   deployDir,
		deployHost:  deployHost,
	}
}

// GetByID 根据 ID 查询应用。
func (s *AppService) GetByID(id int64) (*models.App, error) {
	var app models.App
	if err := s.db.First(&app, id).Error; err != nil {
		return nil, response.NewErrorWith(response.NotFoundError, "应用不存在")
	}
	return &app, nil
}

// Create 创建应用，用 AI 路由（桩）选择生成类型。
func (s *AppService) Create(req dto.AppAddRequest, loginUser *models.User) (int64, error) {
	initPrompt := strings.TrimSpace(req.InitPrompt)
	if initPrompt == "" {
		return 0, response.NewErrorWith(response.ParamsError, "初始化 prompt 不能为空")
	}

	appName := initPrompt
	if len([]rune(appName)) > 12 {
		appName = string([]rune(appName)[:12])
	}

	codeGenType := s.router.Route(initPrompt)

	app := &models.App{
		AppName:     appName,
		InitPrompt:  initPrompt,
		CodeGenType: codeGenType,
		UserID:      loginUser.ID,
		Priority:    constant.DefaultAppPriority,
	}
	if err := s.db.Create(app).Error; err != nil {
		return 0, response.NewError(response.OperationError)
	}
	return app.ID, nil
}

// UpdateByUser 用户仅能更新自己应用的名称。
func (s *AppService) UpdateByUser(req dto.AppUpdateRequest, loginUser *models.User) error {
	if req.ID == 0 {
		return response.NewError(response.ParamsError)
	}
	app, err := s.GetByID(req.ID)
	if err != nil {
		return err
	}
	if app.UserID != loginUser.ID {
		return response.NewError(response.NoAuthError)
	}
	res := s.db.Model(&models.App{}).Where("id = ?", req.ID).Updates(map[string]any{
		"appName":  req.AppName,
		"editTime": time.Now(),
	})
	if res.Error != nil {
		return response.NewError(response.OperationError)
	}
	return nil
}

// UpdateByAdmin 管理员更新应用。
func (s *AppService) UpdateByAdmin(req dto.AppAdminUpdateRequest) error {
	if req.ID == 0 {
		return response.NewError(response.ParamsError)
	}
	if _, err := s.GetByID(req.ID); err != nil {
		return err
	}
	res := s.db.Model(&models.App{}).Where("id = ?", req.ID).Updates(map[string]any{
		"appName":  req.AppName,
		"cover":    req.Cover,
		"priority": req.Priority,
		"editTime": time.Now(),
	})
	if res.Error != nil {
		return response.NewError(response.OperationError)
	}
	return nil
}

// Delete 删除应用。非管理员仅能删自己的。
func (s *AppService) Delete(id int64, loginUser *models.User) (bool, error) {
	app, err := s.GetByID(id)
	if err != nil {
		return false, err
	}
	if app.UserID != loginUser.ID && loginUser.UserRole != constant.AdminRole {
		return false, response.NewError(response.NoAuthError)
	}
	if err := s.db.Delete(&models.App{}, id).Error; err != nil {
		return false, response.NewError(response.OperationError)
	}
	return true, nil
}

// DeleteByAdmin 管理员删除应用。
func (s *AppService) DeleteByAdmin(id int64) (bool, error) {
	if _, err := s.GetByID(id); err != nil {
		return false, err
	}
	if err := s.db.Delete(&models.App{}, id).Error; err != nil {
		return false, response.NewError(response.OperationError)
	}
	return true, nil
}

// GetVO 组装单个应用视图对象（含创建者）。
func (s *AppService) GetVO(app *models.App) dto.AppVO {
	vo := toAppVO(app)
	if app.UserID != 0 {
		if user, err := s.userService.GetByID(app.UserID); err == nil {
			uvo := ToUserVO(user)
			vo.User = &uvo
		}
	}
	return vo
}

// ListMyByPage 分页查询当前用户的应用。
func (s *AppService) ListMyByPage(req dto.AppQueryRequest, loginUser *models.User) (dto.Page[dto.AppVO], error) {
	req.UserID = loginUser.ID
	return s.listByPage(req)
}

// ListGoodByPage 分页查询精选应用。
func (s *AppService) ListGoodByPage(req dto.AppQueryRequest) (dto.Page[dto.AppVO], error) {
	priority := constant.GoodAppPriority
	req.Priority = &priority
	return s.listByPage(req)
}

// ListByPageAdmin 管理员分页查询所有应用。
func (s *AppService) ListByPageAdmin(req dto.AppQueryRequest) (dto.Page[dto.AppVO], error) {
	return s.listByPage(req)
}

// listByPage 应用分页查询公共实现，批量取用户避免 N+1。
func (s *AppService) listByPage(req dto.AppQueryRequest) (dto.Page[dto.AppVO], error) {
	query := s.db.Model(&models.App{})
	if req.ID != 0 {
		query = query.Where("id = ?", req.ID)
	}
	if req.AppName != "" {
		query = query.Where("appName LIKE ?", "%"+req.AppName+"%")
	}
	if req.CodeGenType != "" {
		query = query.Where("codeGenType = ?", req.CodeGenType)
	}
	if req.DeployKey != "" {
		query = query.Where("deployKey = ?", req.DeployKey)
	}
	if req.Priority != nil {
		query = query.Where("priority = ?", *req.Priority)
	}
	if req.UserID != 0 {
		query = query.Where("userId = ?", req.UserID)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return dto.Page[dto.AppVO]{}, err
	}

	pageNum, pageSize := normalizePage(req.PageNum, req.PageSize)
	var apps []models.App
	if err := query.Order("createTime DESC").Offset((pageNum - 1) * pageSize).Limit(pageSize).Find(&apps).Error; err != nil {
		return dto.Page[dto.AppVO]{}, err
	}

	// 收集去重 userId，批量查询。
	idSet := map[int64]struct{}{}
	for i := range apps {
		idSet[apps[i].UserID] = struct{}{}
	}
	ids := make([]int64, 0, len(idSet))
	for id := range idSet {
		ids = append(ids, id)
	}
	userMap, err := s.userService.ListByIDs(ids)
	if err != nil {
		return dto.Page[dto.AppVO]{}, err
	}

	records := make([]dto.AppVO, 0, len(apps))
	for i := range apps {
		vo := toAppVO(&apps[i])
		if uvo, ok := userMap[apps[i].UserID]; ok {
			u := uvo
			vo.User = &u
		}
		records = append(records, vo)
	}
	return dto.NewPage(records, pageNum, pageSize, total), nil
}

// Deploy 部署应用，复制生成产物到部署目录并返回访问 URL。
func (s *AppService) Deploy(appID int64, loginUser *models.User) (string, error) {
	if appID <= 0 {
		return "", response.NewErrorWith(response.ParamsError, "应用 ID 错误")
	}
	app, err := s.GetByID(appID)
	if err != nil {
		return "", err
	}
	if app.UserID != loginUser.ID {
		return "", response.NewErrorWith(response.NoAuthError, "无权限部署该应用")
	}

	deployKey := app.DeployKey
	if strings.TrimSpace(deployKey) == "" {
		deployKey = randomString(6)
	}

	sourceDirName := fmt.Sprintf("%s_%d", app.CodeGenType, appID)
	sourceDirPath := filepath.Join(s.outputDir, sourceDirName)
	info, err := os.Stat(sourceDirPath)
	if err != nil || !info.IsDir() {
		return "", response.NewErrorWith(response.SystemError, "应用代码路径不存在，请先生成应用")
	}

	// TODO: Vue 工程模式需先执行 npm run build 并部署 dist 目录（本轮桩实现未覆盖）。

	deployDirPath := filepath.Join(s.deployDir, deployKey)
	if err := copyDir(sourceDirPath, deployDirPath); err != nil {
		return "", response.NewErrorWith(response.SystemError, "应用部署失败："+err.Error())
	}

	now := time.Now()
	res := s.db.Model(&models.App{}).Where("id = ?", appID).Updates(map[string]any{
		"deployKey":    deployKey,
		"deployedTime": now,
	})
	if res.Error != nil {
		return "", response.NewErrorWith(response.OperationError, "更新应用部署信息失败")
	}

	// TODO: 异步生成应用截图（Selenium），更新 cover 字段。
	return fmt.Sprintf("%s/%s/", s.deployHost, deployKey), nil
}

// SourceDir 返回应用生成产物目录，供下载使用。
func (s *AppService) SourceDir(app *models.App) string {
	return filepath.Join(s.outputDir, fmt.Sprintf("%s_%d", app.CodeGenType, app.ID))
}

// ChatToGenCode AI 对话生成代码（核心）。
// 先落用户消息，再流式产出 AI 回复；返回的 channel 关闭表示流结束。
// 完整回复在流结束时落库并解析写盘（异步，不阻塞推送）。
func (s *AppService) ChatToGenCode(appID int64, message string, loginUser *models.User) (<-chan string, error) {
	if appID <= 0 {
		return nil, response.NewErrorWith(response.ParamsError, "应用 ID 错误")
	}
	if strings.TrimSpace(message) == "" {
		return nil, response.NewErrorWith(response.ParamsError, "提示词不能为空")
	}
	app, err := s.GetByID(appID)
	if err != nil {
		return nil, err
	}
	if app.UserID != loginUser.ID {
		return nil, response.NewErrorWith(response.NoAuthError, "无权限访问该应用")
	}
	codeGenType := app.CodeGenType
	if codeGenType != constant.CodeGenHTML && codeGenType != constant.CodeGenMultiFile && codeGenType != constant.CodeGenVueProject {
		return nil, response.NewErrorWith(response.ParamsError, "应用代码生成类型错误")
	}

	// 调用 AI 前先保存用户消息，确保对话记录完整。
	if err := s.chatService.AddMessage(appID, message, constant.ChatMessageTypeUser, loginUser.ID); err != nil {
		return nil, err
	}

	src := s.aiService.GenerateCodeStream(codeGenType, message, appID)
	out := make(chan string)
	go func() {
		defer close(out)
		var builder strings.Builder
		for chunk := range src {
			builder.WriteString(chunk)
			out <- chunk
		}
		full := builder.String()
		// 落 AI 回复。
		if err := s.chatService.AddMessage(appID, full, constant.ChatMessageTypeAI, loginUser.ID); err != nil {
			// 落库失败不影响已推送内容，仅记录。
			fmt.Printf("save ai chat history failed: %v\n", err)
		}
		// 解析并写盘生成产物。
		if err := ai.SaveCode(s.outputDir, codeGenType, appID, full); err != nil {
			fmt.Printf("save generated code failed: %v\n", err)
		}
	}()
	return out, nil
}

// toAppVO 应用实体转视图对象（不含用户）。
func toAppVO(app *models.App) dto.AppVO {
	vo := dto.AppVO{
		ID:          app.ID,
		AppName:     app.AppName,
		Cover:       app.Cover,
		InitPrompt:  app.InitPrompt,
		CodeGenType: app.CodeGenType,
		DeployKey:   app.DeployKey,
		Priority:    app.Priority,
		UserID:      app.UserID,
		CreateTime:  response.JSONTime(app.CreateTime),
		UpdateTime:  response.JSONTime(app.UpdateTime),
	}
	if app.DeployedTime != nil {
		t := response.JSONTime(*app.DeployedTime)
		vo.DeployedTime = &t
	}
	return vo
}

// randomString 生成指定长度的随机字母数字串，用作 deployKey。
func randomString(n int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

// copyDir 递归复制目录内容。
func copyDir(src, dst string) error {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())
		if entry.IsDir() {
			if err := copyDir(srcPath, dstPath); err != nil {
				return err
			}
			continue
		}
		data, err := os.ReadFile(srcPath)
		if err != nil {
			return err
		}
		if err := os.WriteFile(dstPath, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
