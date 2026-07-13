package models

import (
	"time"

	"gorm.io/plugin/soft_delete"
)

// App 应用实体，对齐 Java App 与 SQL app 表（camelCase 列名）。
type App struct {
	ID           int64                 `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	AppName      string                `gorm:"column:appName" json:"appName"`
	Cover        string                `gorm:"column:cover" json:"cover"`
	InitPrompt   string                `gorm:"column:initPrompt;type:text" json:"initPrompt"`
	CodeGenType  string                `gorm:"column:codeGenType" json:"codeGenType"`
	DeployKey    string                `gorm:"column:deployKey" json:"deployKey"`
	DeployedTime *time.Time            `gorm:"column:deployedTime" json:"deployedTime"`
	Priority     int                   `gorm:"column:priority;not null;default:0" json:"priority"`
	UserID       int64                 `gorm:"column:userId;not null" json:"userId"`
	EditTime     time.Time             `gorm:"column:editTime;autoCreateTime" json:"editTime"`
	CreateTime   time.Time             `gorm:"column:createTime;autoCreateTime" json:"createTime"`
	UpdateTime   time.Time             `gorm:"column:updateTime;autoCreateTime;autoUpdateTime" json:"updateTime"`
	IsDelete     soft_delete.DeletedAt `gorm:"column:isDelete;softDelete:flag" json:"isDelete"`
}

// TableName 指定表名。
func (App) TableName() string {
	return "app"
}
