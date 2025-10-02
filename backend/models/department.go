package models

import (
	"time"

	"gorm.io/gorm"
)

// Department 部门模型
type Department struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	Name        string         `gorm:"size:50;not null;unique" json:"name"`
	Description string         `gorm:"size:200" json:"description"`
	ManagerID   *uint          `json:"manager_id"`
	Manager     *Employee      `gorm:"foreignKey:ManagerID" json:"manager"`
	ParentID    *uint          `json:"parent_id"`
	Parent      *Department    `gorm:"foreignKey:ParentID" json:"parent"`
	Employees   []Employee     `gorm:"foreignKey:DepartmentID" json:"employees,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 设置表名
func (Department) TableName() string {
	return "departments"
}
