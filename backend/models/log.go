package models

import (
	"time"

	"gorm.io/gorm"
)

// OperationLog 操作日志模型
type OperationLog struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	UserID      uint           `gorm:"index" json:"user_id"`
	Username    string         `gorm:"size:50" json:"username"`
	Module      string         `gorm:"size:50" json:"module"`         // 操作模块
	Operation   string         `gorm:"size:50" json:"operation"`      // 操作类型
	Method      string         `gorm:"size:10" json:"method"`         // 请求方法
	Path        string         `gorm:"size:200" json:"path"`          // 请求路径
	IP          string         `gorm:"size:50" json:"ip"`             // IP地址
	UserAgent   string         `gorm:"size:500" json:"user_agent"`    // 用户代理
	Status      int            `json:"status"`                        // 状态码
	RequestBody string         `gorm:"type:text" json:"request_body"` // 请求参数
	Response    string         `gorm:"type:text" json:"response"`     // 响应结果
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 设置表名
func (OperationLog) TableName() string {
	return "operation_logs"
}
