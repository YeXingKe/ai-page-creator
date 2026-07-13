package models

import (
	"time"

	"gorm.io/plugin/soft_delete"
)

// User 用户实体，对齐 Java User 与 SQL user 表（camelCase 列名）。
type User struct {
	ID           int64                 `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserAccount  string                `gorm:"column:userAccount;not null" json:"userAccount"`
	UserPassword string                `gorm:"column:userPassword;not null" json:"userPassword"`
	UserName     string                `gorm:"column:userName" json:"userName"`
	UserAvatar   string                `gorm:"column:userAvatar" json:"userAvatar"`
	UserProfile  string                `gorm:"column:userProfile" json:"userProfile"`
	UserRole     string                `gorm:"column:userRole;not null;default:user" json:"userRole"`
	EditTime     time.Time             `gorm:"column:editTime;autoCreateTime" json:"editTime"`
	CreateTime   time.Time             `gorm:"column:createTime;autoCreateTime" json:"createTime"`
	UpdateTime   time.Time             `gorm:"column:updateTime;autoCreateTime;autoUpdateTime" json:"updateTime"`
	IsDelete     soft_delete.DeletedAt `gorm:"column:isDelete;softDelete:flag" json:"isDelete"`
}

// TableName 指定表名，避免 GORM 复数化。
func (User) TableName() string {
	return "user"
}
