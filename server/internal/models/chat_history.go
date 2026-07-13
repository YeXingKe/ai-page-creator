package models

import (
	"time"

	"gorm.io/plugin/soft_delete"
)

// ChatHistory 对话历史实体，对齐 Java ChatHistory 与 SQL chat_history 表。
type ChatHistory struct {
	ID          int64                 `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Message     string                `gorm:"column:message;type:text;not null" json:"message"`
	MessageType string                `gorm:"column:messageType;not null" json:"messageType"`
	AppID       int64                 `gorm:"column:appId;not null;index" json:"appId"`
	UserID      int64                 `gorm:"column:userId;not null" json:"userId"`
	CreateTime  time.Time             `gorm:"column:createTime;autoCreateTime;index" json:"createTime"`
	UpdateTime  time.Time             `gorm:"column:updateTime;autoCreateTime;autoUpdateTime" json:"updateTime"`
	IsDelete    soft_delete.DeletedAt `gorm:"column:isDelete;softDelete:flag" json:"isDelete"`
}

// TableName 指定表名。
func (ChatHistory) TableName() string {
	return "chat_history"
}
