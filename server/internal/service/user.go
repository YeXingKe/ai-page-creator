package service

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"strings"

	"github.com/ai-page-creator/server/internal/dto"
	"github.com/ai-page-creator/server/internal/models"
	"github.com/ai-page-creator/server/internal/response"

	"gorm.io/gorm"
)

// passwordSalt 密码盐值，与 Java UserServiceImpl 保持一致，保证已有账号可迁移。
const passwordSalt = "mason"

// UserService 用户业务逻辑。
type UserService struct {
	db *gorm.DB
}

// NewUserService 构造用户服务。
func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

// EncryptPassword MD5(password + 盐)，对齐 Java 加密方式。
func (s *UserService) EncryptPassword(password string) string {
	sum := md5.Sum([]byte(password + passwordSalt))
	return hex.EncodeToString(sum[:])
}

// Register 用户注册，返回新用户 ID。
func (s *UserService) Register(userAccount, userPassword, checkPassword string) (int64, error) {
	if strings.TrimSpace(userAccount) == "" || strings.TrimSpace(userPassword) == "" || strings.TrimSpace(checkPassword) == "" {
		return 0, response.NewErrorWith(response.ParamsError, "参数为空")
	}
	if len(userAccount) < 4 {
		return 0, response.NewErrorWith(response.ParamsError, "账号长度过短")
	}
	if len(userPassword) < 8 || len(checkPassword) < 8 {
		return 0, response.NewErrorWith(response.ParamsError, "密码长度过短")
	}
	if userPassword != checkPassword {
		return 0, response.NewErrorWith(response.ParamsError, "两次输入的密码不一致")
	}

	var count int64
	if err := s.db.Model(&models.User{}).Where("userAccount = ?", userAccount).Count(&count).Error; err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, response.NewErrorWith(response.ParamsError, "账号重复")
	}

	user := &models.User{
		UserAccount:  userAccount,
		UserPassword: s.EncryptPassword(userPassword),
		UserName:     "无名",
		UserRole:     "user",
	}
	if err := s.db.Create(user).Error; err != nil {
		return 0, response.NewErrorWith(response.OperationError, "注册失败，数据库错误")
	}
	return user.ID, nil
}

// Login 校验账号密码并返回用户实体（成功后由 handler 写会话）。
func (s *UserService) Login(userAccount, userPassword string) (*models.User, error) {
	if strings.TrimSpace(userAccount) == "" || strings.TrimSpace(userPassword) == "" {
		return nil, response.NewErrorWith(response.ParamsError, "参数为空")
	}
	if len(userAccount) < 4 {
		return nil, response.NewErrorWith(response.ParamsError, "账号长度过短")
	}
	if len(userPassword) < 8 {
		return nil, response.NewErrorWith(response.ParamsError, "密码长度过短")
	}

	var user models.User
	err := s.db.Where("userAccount = ? AND userPassword = ?", userAccount, s.EncryptPassword(userPassword)).First(&user).Error
	if err != nil {
		return nil, response.NewErrorWith(response.ParamsError, "用户不存在或密码错误")
	}
	return &user, nil
}

// GetByID 根据 ID 查询用户。
func (s *UserService) GetByID(id int64) (*models.User, error) {
	var user models.User
	if err := s.db.First(&user, id).Error; err != nil {
		return nil, response.NewError(response.NotFoundError)
	}
	return &user, nil
}

// RefreshLoginUser 会话中仅存 ID，请求时回查最新用户信息，对齐 Java getLoginUser。
func (s *UserService) RefreshLoginUser(ctx context.Context, id int64) (*models.User, error) {
	var user models.User
	if err := s.db.WithContext(ctx).First(&user, id).Error; err != nil {
		return nil, response.NewError(response.NotLoginError)
	}
	return &user, nil
}

// Add 管理员创建用户，默认密码 12345678。
func (s *UserService) Add(req dto.UserAddRequest) (int64, error) {
	user := &models.User{
		UserName:    req.UserName,
		UserAccount: req.UserAccount,
		UserAvatar:  req.UserAvatar,
		UserProfile: req.UserProfile,
		UserRole:    req.UserRole,
	}
	if user.UserRole == "" {
		user.UserRole = "user"
	}
	user.UserPassword = s.EncryptPassword("12345678")
	if err := s.db.Create(user).Error; err != nil {
		return 0, response.NewError(response.OperationError)
	}
	return user.ID, nil
}

// Update 管理员更新用户。
func (s *UserService) Update(req dto.UserUpdateRequest) error {
	updates := map[string]any{}
	if req.UserName != "" {
		updates["userName"] = req.UserName
	}
	if req.UserAvatar != "" {
		updates["userAvatar"] = req.UserAvatar
	}
	if req.UserProfile != "" {
		updates["userProfile"] = req.UserProfile
	}
	if req.UserRole != "" {
		updates["userRole"] = req.UserRole
	}
	if len(updates) == 0 {
		return nil
	}
	res := s.db.Model(&models.User{}).Where("id = ?", req.ID).Updates(updates)
	if res.Error != nil {
		return response.NewError(response.OperationError)
	}
	return nil
}

// Delete 管理员删除用户（软删除）。
func (s *UserService) Delete(id int64) (bool, error) {
	if err := s.db.Delete(&models.User{}, id).Error; err != nil {
		return false, response.NewError(response.OperationError)
	}
	return true, nil
}

// ListByPage 管理员分页查询用户。
func (s *UserService) ListByPage(req dto.UserQueryRequest) (dto.Page[dto.UserVO], error) {
	query := s.db.Model(&models.User{})
	if req.ID != 0 {
		query = query.Where("id = ?", req.ID)
	}
	if req.UserRole != "" {
		query = query.Where("userRole = ?", req.UserRole)
	}
	if req.UserAccount != "" {
		query = query.Where("userAccount LIKE ?", "%"+req.UserAccount+"%")
	}
	if req.UserName != "" {
		query = query.Where("userName LIKE ?", "%"+req.UserName+"%")
	}
	if req.UserProfile != "" {
		query = query.Where("userProfile LIKE ?", "%"+req.UserProfile+"%")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return dto.Page[dto.UserVO]{}, err
	}

	pageNum, pageSize := normalizePage(req.PageNum, req.PageSize)
	var users []models.User
	if err := query.Offset((pageNum - 1) * pageSize).Limit(pageSize).Find(&users).Error; err != nil {
		return dto.Page[dto.UserVO]{}, err
	}

	records := make([]dto.UserVO, 0, len(users))
	for i := range users {
		records = append(records, ToUserVO(&users[i]))
	}
	return dto.NewPage(records, pageNum, pageSize, total), nil
}

// ListByIDs 批量查询用户，用于组装 AppVO 避免 N+1。
func (s *UserService) ListByIDs(ids []int64) (map[int64]dto.UserVO, error) {
	result := map[int64]dto.UserVO{}
	if len(ids) == 0 {
		return result, nil
	}
	var users []models.User
	if err := s.db.Where("id IN ?", ids).Find(&users).Error; err != nil {
		return nil, err
	}
	for i := range users {
		result[users[i].ID] = ToUserVO(&users[i])
	}
	return result, nil
}

// ToLoginUserVO 转脱敏登录用户信息。
func ToLoginUserVO(u *models.User) dto.LoginUserVO {
	return dto.LoginUserVO{
		ID:          u.ID,
		UserAccount: u.UserAccount,
		UserName:    u.UserName,
		UserAvatar:  u.UserAvatar,
		UserProfile: u.UserProfile,
		UserRole:    u.UserRole,
		CreateTime:  response.JSONTime(u.CreateTime),
		UpdateTime:  response.JSONTime(u.UpdateTime),
	}
}

// ToUserVO 转脱敏用户信息。
func ToUserVO(u *models.User) dto.UserVO {
	return dto.UserVO{
		ID:          u.ID,
		UserAccount: u.UserAccount,
		UserName:    u.UserName,
		UserAvatar:  u.UserAvatar,
		UserProfile: u.UserProfile,
		UserRole:    u.UserRole,
		CreateTime:  response.JSONTime(u.CreateTime),
	}
}

// normalizePage 归一化分页参数，提供默认值。
func normalizePage(pageNum, pageSize int) (int, int) {
	if pageNum <= 0 {
		pageNum = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	return pageNum, pageSize
}
