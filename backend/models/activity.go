package models

import (
	"time"

	"gorm.io/gorm"
)

// ActivityType 活动类型
type ActivityType string

const (
	ActivityTypeSystem     ActivityType = "system"     // 系统相关
	ActivityTypeUser       ActivityType = "user"       // 用户相关
	ActivityTypeDepartment ActivityType = "department" // 部门相关
	ActivityTypeSecurity   ActivityType = "security"   // 安全相关
)

// Activity 系统活动记录
type Activity struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	Type      ActivityType   `gorm:"size:20;not null" json:"type"`
	Content   string         `gorm:"size:200;not null" json:"content"`
	UserID    *uint          `json:"user_id"`
	User      *User          `gorm:"foreignKey:UserID" json:"user,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 设置表名
func (Activity) TableName() string {
	return "activities"
}
