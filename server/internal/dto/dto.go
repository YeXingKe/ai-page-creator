package dto

import "github.com/ai-page-creator/server/internal/response"

// ============ 通用 ============

// DeleteRequest 通用删除请求。
type DeleteRequest struct {
	ID int64 `json:"id"`
}

// PageRequest 分页请求公共字段。
type PageRequest struct {
	PageNum   int    `json:"pageNum"`
	PageSize  int    `json:"pageSize"`
	SortField string `json:"sortField"`
	SortOrder string `json:"sortOrder"`
}

// Page 对齐 MyBatis-Flex 分页对象。
type Page[T any] struct {
	Records            []T   `json:"records"`
	PageNumber         int   `json:"pageNumber"`
	PageSize           int   `json:"pageSize"`
	TotalPage          int64 `json:"totalPage"`
	TotalRow           int64 `json:"totalRow"`
	OptimizeCountQuery bool  `json:"optimizeCountQuery"`
}

// NewPage 构造分页结果，自动计算总页数。
func NewPage[T any](records []T, pageNum, pageSize int, totalRow int64) Page[T] {
	if records == nil {
		records = []T{}
	}
	var totalPage int64
	if pageSize > 0 {
		totalPage = (totalRow + int64(pageSize) - 1) / int64(pageSize)
	}
	return Page[T]{
		Records:            records,
		PageNumber:         pageNum,
		PageSize:           pageSize,
		TotalPage:          totalPage,
		TotalRow:           totalRow,
		OptimizeCountQuery: true,
	}
}

// ============ User ============

type UserRegisterRequest struct {
	UserAccount   string `json:"userAccount"`
	UserPassword  string `json:"userPassword"`
	CheckPassword string `json:"checkPassword"`
}

type UserLoginRequest struct {
	UserAccount  string `json:"userAccount"`
	UserPassword string `json:"userPassword"`
}

type UserAddRequest struct {
	UserName    string `json:"userName"`
	UserAccount string `json:"userAccount"`
	UserAvatar  string `json:"userAvatar"`
	UserProfile string `json:"userProfile"`
	UserRole    string `json:"userRole"`
}

type UserUpdateRequest struct {
	ID          int64  `json:"id"`
	UserName    string `json:"userName"`
	UserAvatar  string `json:"userAvatar"`
	UserProfile string `json:"userProfile"`
	UserRole    string `json:"userRole"`
}

type UserQueryRequest struct {
	PageRequest
	ID          int64  `json:"id"`
	UserName    string `json:"userName"`
	UserAccount string `json:"userAccount"`
	UserProfile string `json:"userProfile"`
	UserRole    string `json:"userRole"`
}

// LoginUserVO 脱敏后的登录用户信息。
type LoginUserVO struct {
	ID          int64             `json:"id"`
	UserAccount string            `json:"userAccount"`
	UserName    string            `json:"userName"`
	UserAvatar  string            `json:"userAvatar"`
	UserProfile string            `json:"userProfile"`
	UserRole    string            `json:"userRole"`
	CreateTime  response.JSONTime `json:"createTime"`
	UpdateTime  response.JSONTime `json:"updateTime"`
}

// UserVO 脱敏后的用户信息。
type UserVO struct {
	ID          int64             `json:"id"`
	UserAccount string            `json:"userAccount"`
	UserName    string            `json:"userName"`
	UserAvatar  string            `json:"userAvatar"`
	UserProfile string            `json:"userProfile"`
	UserRole    string            `json:"userRole"`
	CreateTime  response.JSONTime `json:"createTime"`
}

// ============ App ============

type AppAddRequest struct {
	InitPrompt string `json:"initPrompt"`
}

type AppUpdateRequest struct {
	ID      int64  `json:"id"`
	AppName string `json:"appName"`
}

type AppAdminUpdateRequest struct {
	ID       int64  `json:"id"`
	AppName  string `json:"appName"`
	Cover    string `json:"cover"`
	Priority int    `json:"priority"`
}

type AppDeployRequest struct {
	AppID int64 `json:"appId"`
}

type AppQueryRequest struct {
	PageRequest
	ID          int64  `json:"id"`
	AppName     string `json:"appName"`
	Cover       string `json:"cover"`
	InitPrompt  string `json:"initPrompt"`
	CodeGenType string `json:"codeGenType"`
	DeployKey   string `json:"deployKey"`
	Priority    *int   `json:"priority"`
	UserID      int64  `json:"userId"`
}

// AppVO 应用封装类，含创建者信息。
type AppVO struct {
	ID           int64              `json:"id"`
	AppName      string             `json:"appName"`
	Cover        string             `json:"cover"`
	InitPrompt   string             `json:"initPrompt"`
	CodeGenType  string             `json:"codeGenType"`
	DeployKey    string             `json:"deployKey"`
	DeployedTime *response.JSONTime `json:"deployedTime"`
	Priority     int                `json:"priority"`
	UserID       int64              `json:"userId"`
	CreateTime   response.JSONTime  `json:"createTime"`
	UpdateTime   response.JSONTime  `json:"updateTime"`
	User         *UserVO            `json:"user"`
}

// ============ ChatHistory ============

type ChatHistoryQueryRequest struct {
	PageRequest
	ID             int64  `json:"id"`
	Message        string `json:"message"`
	MessageType    string `json:"messageType"`
	AppID          int64  `json:"appId"`
	UserID         int64  `json:"userId"`
	LastCreateTime string `json:"lastCreateTime"`
}
