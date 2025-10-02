package models

import (
	"time"

	"gorm.io/gorm"
)

// AutoMigrate 自动迁移数据库结构
func AutoMigrate(db *gorm.DB) error {
	// 禁用外键约束
	db.Exec("SET FOREIGN_KEY_CHECKS = 0")

	// 自动迁移数据库表结构
	err := db.AutoMigrate(
		&Permission{},
		&Role{},
		&User{},
		&Department{},
		&Employee{},
		&OperationLog{},
		&Activity{},
	)

	// 重新启用外键约束
	db.Exec("SET FOREIGN_KEY_CHECKS = 1")

	if err != nil {
		return err
	}

	return nil
}

// SeedData 填充初始数据
func SeedData(db *gorm.DB) error {
	// 如果没有权限数据，创建初始权限
	var permissionCount int64
	db.Model(&Permission{}).Count(&permissionCount)
	if permissionCount == 0 {
		permissions := []Permission{
			{Name: "查看用户", Code: "user:view", Description: "查看用户列表和详情"},
			{Name: "创建用户", Code: "user:create", Description: "创建新用户"},
			{Name: "编辑用户", Code: "user:edit", Description: "编辑用户信息"},
			{Name: "删除用户", Code: "user:delete", Description: "删除用户"},
			{Name: "导入用户", Code: "user:import", Description: "批量导入用户"},
			{Name: "导出用户", Code: "user:export", Description: "导出用户列表"},
			{Name: "查看角色", Code: "role:view", Description: "查看角色列表和详情"},
			{Name: "创建角色", Code: "role:create", Description: "创建新角色"},
			{Name: "编辑角色", Code: "role:edit", Description: "编辑角色信息"},
			{Name: "删除角色", Code: "role:delete", Description: "删除角色"},
			{Name: "分配权限", Code: "role:assignperm", Description: "为角色分配权限"},
			{Name: "查看权限", Code: "permission:view", Description: "查看权限列表"},
			{Name: "创建权限", Code: "permission:create", Description: "创建新权限"},
			{Name: "编辑权限", Code: "permission:edit", Description: "编辑权限信息"},
			{Name: "删除权限", Code: "permission:delete", Description: "删除权限"},
			{Name: "查看部门", Code: "department:view", Description: "查看部门列表和详情"},
			{Name: "创建部门", Code: "department:create", Description: "创建新部门"},
			{Name: "编辑部门", Code: "department:edit", Description: "编辑部门信息"},
			{Name: "删除部门", Code: "department:delete", Description: "删除部门"},
			{Name: "查看员工", Code: "employee:view", Description: "查看员工列表和详情"},
			{Name: "创建员工", Code: "employee:create", Description: "创建新员工"},
			{Name: "编辑员工", Code: "employee:edit", Description: "编辑员工信息"},
			{Name: "删除员工", Code: "employee:delete", Description: "删除员工"},
			{Name: "查看日志", Code: "log:view", Description: "查看操作日志"},
		}
		db.Create(&permissions)
	}

	// 如果没有角色数据，创建初始角色
	var roleCount int64
	db.Model(&Role{}).Count(&roleCount)
	if roleCount == 0 {
		// 创建超级管理员角色
		adminRole := Role{
			Name:        "超级管理员",
			Description: "系统超级管理员，拥有所有权限",
		}
		db.Create(&adminRole)

		// 获取所有权限
		var permissions []Permission
		db.Find(&permissions)

		// 为超级管理员分配所有权限
		db.Model(&adminRole).Association("Permissions").Append(&permissions)

		// 创建普通用户角色
		userRole := Role{
			Name:        "普通用户",
			Description: "系统普通用户，拥有基本权限",
		}
		db.Create(&userRole)

		// 给普通用户分配基本权限
		var basicPermissions []Permission
		db.Where("code IN ?", []string{"employee:view", "department:view"}).Find(&basicPermissions)
		db.Model(&userRole).Association("Permissions").Append(&basicPermissions)
	}

	// 填充初始活动记录
	var activityCount int64
	db.Model(&Activity{}).Count(&activityCount)
	if activityCount == 0 {
		activities := []Activity{
			{
				Type:      ActivityTypeSystem,
				Content:   "系统更新至 1.2.0版本",
				CreatedAt: time.Now().Add(-48 * time.Hour),
			},
			{
				Type:      ActivityTypeUser,
				Content:   "张三加入公司",
				CreatedAt: time.Now().Add(-72 * time.Hour),
			},
			{
				Type:      ActivityTypeDepartment,
				Content:   "新增开发部门",
				CreatedAt: time.Now().Add(-96 * time.Hour),
			},
			{
				Type:      ActivityTypeSecurity,
				Content:   "系统安全策略更新",
				CreatedAt: time.Now().Add(-120 * time.Hour),
			},
		}
		db.Create(&activities)
	}

	return nil
}
