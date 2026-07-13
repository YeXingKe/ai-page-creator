package service

import (
	"time"

	"github.com/ai-page-creator/server/internal/dto"
	"github.com/ai-page-creator/server/internal/models"
	"github.com/ai-page-creator/server/internal/response"

	"gorm.io/gorm"
)

// chatTimeLayout 游标时间解析格式，对齐前端 dayjs 输出。
const chatTimeLayout = "2006-01-02 15:04:05"

// ChatHistoryService 对话历史业务逻辑。
type ChatHistoryService struct {
	db *gorm.DB
}

// NewChatHistoryService 构造对话历史服务。
func NewChatHistoryService(db *gorm.DB) *ChatHistoryService {
	return &ChatHistoryService{db: db}
}

// AddMessage 新增一条对话消息。messageType 为 user/ai。
func (s *ChatHistoryService) AddMessage(appID int64, message, messageType string, userID int64) error {
	record := &models.ChatHistory{
		Message:     message,
		MessageType: messageType,
		AppID:       appID,
		UserID:      userID,
	}
	if err := s.db.Create(record).Error; err != nil {
		return response.NewError(response.OperationError)
	}
	return nil
}

// DeleteByAppID 删除某应用的全部对话历史。
func (s *ChatHistoryService) DeleteByAppID(appID int64) error {
	return s.db.Where("appId = ?", appID).Delete(&models.ChatHistory{}).Error
}

// ListByAppCursor 游标分页查询某应用的对话历史。
// lastCreateTime 为空时取最新一页，否则取早于该时间的记录。
func (s *ChatHistoryService) ListByAppCursor(appID int64, pageSize int, lastCreateTime string) (dto.Page[models.ChatHistory], error) {
	if pageSize <= 0 || pageSize > 50 {
		pageSize = 10
	}
	query := s.db.Model(&models.ChatHistory{}).Where("appId = ?", appID)
	if lastCreateTime != "" {
		if t, err := time.ParseInLocation(chatTimeLayout, lastCreateTime, time.Local); err == nil {
			query = query.Where("createTime < ?", t)
		}
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return dto.Page[models.ChatHistory]{}, err
	}

	var records []models.ChatHistory
	if err := query.Order("createTime DESC").Limit(pageSize).Find(&records).Error; err != nil {
		return dto.Page[models.ChatHistory]{}, err
	}
	return dto.NewPage(records, 1, pageSize, total), nil
}

// ListByPageAdmin 管理员分页查询所有对话历史。
func (s *ChatHistoryService) ListByPageAdmin(req dto.ChatHistoryQueryRequest) (dto.Page[models.ChatHistory], error) {
	query := s.db.Model(&models.ChatHistory{})
	if req.ID != 0 {
		query = query.Where("id = ?", req.ID)
	}
	if req.AppID != 0 {
		query = query.Where("appId = ?", req.AppID)
	}
	if req.UserID != 0 {
		query = query.Where("userId = ?", req.UserID)
	}
	if req.MessageType != "" {
		query = query.Where("messageType = ?", req.MessageType)
	}
	if req.Message != "" {
		query = query.Where("message LIKE ?", "%"+req.Message+"%")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return dto.Page[models.ChatHistory]{}, err
	}

	pageNum, pageSize := normalizePage(req.PageNum, req.PageSize)
	var records []models.ChatHistory
	if err := query.Order("createTime DESC").Offset((pageNum - 1) * pageSize).Limit(pageSize).Find(&records).Error; err != nil {
		return dto.Page[models.ChatHistory]{}, err
	}
	return dto.NewPage(records, pageNum, pageSize, total), nil
}
