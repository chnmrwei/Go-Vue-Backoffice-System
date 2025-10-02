package models

import (
	"time"

	"gorm.io/gorm"
)

// Employee 员工模型
type Employee struct {
	ID           uint           `gorm:"primarykey" json:"id"`
	Name         string         `gorm:"size:50;not null" json:"name"`
	EmployeeID   string         `gorm:"size:50;not null;unique" json:"employee_id"`
	Gender       string         `gorm:"size:10" json:"gender"`
	Email        string         `gorm:"size:100;not null;unique" json:"email"`
	Phone        string         `gorm:"size:20" json:"phone"`
	Address      string         `gorm:"size:200" json:"address"`
	Position     string         `gorm:"size:50" json:"position"`
	Salary       float64        `json:"salary"`
	HireDate     time.Time      `gorm:"type:date" json:"hire_date"`
	DepartmentID uint           `json:"department_id"`
	Department   Department     `gorm:"foreignKey:DepartmentID" json:"department"`
	UserID       *uint          `json:"user_id"`
	User         *User          `gorm:"foreignKey:UserID" json:"user,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 设置表名
func (Employee) TableName() string {
	return "employees"
}
