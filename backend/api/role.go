package api

import (
	"net/http"
	"strconv"
	"strings"

	"backend/dao"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// RoleController 角色控制器
type RoleController struct{}

// NewRoleController 创建角色控制器
func NewRoleController() *RoleController {
	return &RoleController{}
}

// CreateRoleRequest 创建角色请求
type CreateRoleRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Permissions []uint `json:"permissions"`
}

// UpdateRoleRequest 更新角色请求
type UpdateRoleRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Permissions []uint `json:"permissions"`
}

// CreateRole 创建角色
func (rc *RoleController) CreateRole(c *gin.Context) {
	var req CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查角色名称是否已存在
	var count int64
	dao.DB.Model(&models.Role{}).Where("name = ?", req.Name).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "角色名称已存在"})
		return
	}

	// 创建角色
	role := models.Role{
		Name:        req.Name,
		Description: req.Description,
	}

	// 开启事务
	tx := dao.DB.Begin()

	if err := tx.Create(&role).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建角色失败"})
		return
	}

	// 如果有权限，添加权限关联
	if len(req.Permissions) > 0 {
		var permissions []models.Permission
		if err := tx.Where("id IN ?", req.Permissions).Find(&permissions).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "查询权限失败"})
			return
		}

		if err := tx.Model(&role).Association("Permissions").Append(&permissions); err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "添加角色权限失败"})
			return
		}
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "提交事务失败"})
		return
	}

	// 记录活动
	userID, exists := c.Get("userID")
	if !exists {
		userID = nil
	}

	uid, ok := userID.(uint)
	var uidPtr *uint
	if ok {
		uidPtr = &uid
	} else {
		uidPtr = nil
	}

	LogActivity(models.ActivityTypeUser, "创建角色: "+role.Name, uidPtr)

	c.JSON(http.StatusCreated, gin.H{
		"message": "角色创建成功",
		"role":    role,
	})
}

// GetRoleList 获取角色列表
func (rc *RoleController) GetRoleList(c *gin.Context) {
	// 分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	offset := (page - 1) * pageSize

	var roles []models.Role
	var total int64

	// 查询总数
	dao.DB.Model(&models.Role{}).Count(&total)

	// 查询角色列表
	result := dao.DB.Preload("Permissions").Offset(offset).Limit(pageSize).Find(&roles)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取角色列表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total": total,
		"page":  page,
		"roles": roles,
	})
}

// GetRoleByID 根据ID获取角色
func (rc *RoleController) GetRoleByID(c *gin.Context) {
	id := c.Param("id")

	var role models.Role
	result := dao.DB.Preload("Permissions").First(&role, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "角色不存在"})
		return
	}

	c.JSON(http.StatusOK, role)
}

// UpdateRole 更新角色信息
func (rc *RoleController) UpdateRole(c *gin.Context) {
	id := c.Param("id")
	var req UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 查找角色
	var role models.Role
	result := dao.DB.First(&role, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "角色不存在"})
		return
	}

	// 备份原始名称，用于活动记录
	oldName := role.Name

	// 开启事务
	tx := dao.DB.Begin()

	// 更新角色信息
	updates := make(map[string]interface{})
	if req.Name != "" {
		// 检查角色名称是否已存在
		var count int64
		dao.DB.Model(&models.Role{}).Where("name = ? AND id != ?", req.Name, id).Count(&count)
		if count > 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "角色名称已存在"})
			return
		}
		updates["name"] = req.Name
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}

	if err := tx.Model(&role).Updates(updates).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新角色失败"})
		return
	}

	// 如果有权限更新
	if req.Permissions != nil {
		// 清除现有权限关联
		if err := tx.Model(&role).Association("Permissions").Clear(); err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "清除角色权限失败"})
			return
		}

		// 添加新的权限关联
		if len(req.Permissions) > 0 {
			var permissions []models.Permission
			if err := tx.Where("id IN ?", req.Permissions).Find(&permissions).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "查询权限失败"})
				return
			}

			if err := tx.Model(&role).Association("Permissions").Append(&permissions); err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "添加角色权限失败"})
				return
			}
		}
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "提交事务失败"})
		return
	}

	// 记录活动
	userID, exists := c.Get("userID")
	if !exists {
		userID = nil
	}

	uid, ok := userID.(uint)
	var uidPtr *uint
	if ok {
		uidPtr = &uid
	} else {
		uidPtr = nil
	}

	// 创建活动记录
	activityContent := "更新角色信息: " + oldName
	if oldName != req.Name && req.Name != "" {
		activityContent += " → " + req.Name
	}
	LogActivity(models.ActivityTypeUser, activityContent, uidPtr)

	c.JSON(http.StatusOK, gin.H{"message": "角色更新成功"})
}

// DeleteRole 删除角色
func (rc *RoleController) DeleteRole(c *gin.Context) {
	id := c.Param("id")

	// 检查角色是否有关联用户
	var userCount int64
	dao.DB.Model(&models.User{}).Where("role_id = ?", id).Count(&userCount)
	if userCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能删除有关联用户的角色"})
		return
	}

	// 获取角色名称用于活动记录
	var role models.Role
	if err := dao.DB.First(&role, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "角色不存在"})
		return
	}
	roleName := role.Name

	// 开启事务
	tx := dao.DB.Begin()

	// 清除权限关联
	if err := tx.Model(&role).Association("Permissions").Clear(); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "清除角色权限失败"})
		return
	}

	// 删除角色
	if err := tx.Delete(&role).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除角色失败"})
		return
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "提交事务失败"})
		return
	}

	// 记录活动
	userID, exists := c.Get("userID")
	if !exists {
		userID = nil
	}

	uid, ok := userID.(uint)
	var uidPtr *uint
	if ok {
		uidPtr = &uid
	} else {
		uidPtr = nil
	}

	LogActivity(models.ActivityTypeUser, "删除角色: "+roleName, uidPtr)

	c.JSON(http.StatusOK, gin.H{"message": "角色删除成功"})
}

// GetAllPermissions 获取所有权限
func (rc *RoleController) GetAllPermissions(c *gin.Context) {
	var permissions []models.Permission
	if err := dao.DB.Find(&permissions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取权限列表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"permissions": permissions,
	})
}

// PermissionTreeNode 权限树节点
type PermissionTreeNode struct {
	ID          uint                 `json:"id"`
	Name        string               `json:"name"`
	Code        string               `json:"code"`
	Description string               `json:"description"`
	Children    []PermissionTreeNode `json:"children,omitempty"`
}

// GetPermissionsTree 获取权限树结构
func (rc *RoleController) GetPermissionsTree(c *gin.Context) {
	var permissions []models.Permission
	if err := dao.DB.Find(&permissions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取权限列表失败"})
		return
	}

	// 简单实现，根据权限code的前缀来构建树结构
	// 实际应用中可能需要更复杂的逻辑，例如从数据库中获取树结构
	moduleMap := make(map[string][]models.Permission)

	for _, perm := range permissions {
		// 假设code格式为: module:action
		parts := strings.Split(perm.Code, ":")
		if len(parts) > 0 {
			moduleMap[parts[0]] = append(moduleMap[parts[0]], perm)
		}
	}

	var tree []PermissionTreeNode

	// 构建树结构
	for module, perms := range moduleMap {
		node := PermissionTreeNode{
			ID:   0, // 模块节点ID可以设置为0或其他特殊值
			Name: module,
			Code: module,
		}

		for _, perm := range perms {
			node.Children = append(node.Children, PermissionTreeNode{
				ID:          perm.ID,
				Name:        perm.Name,
				Code:        perm.Code,
				Description: perm.Description,
			})
		}

		tree = append(tree, node)
	}

	c.JSON(http.StatusOK, tree)
}

// GetRolePermissions 获取角色拥有的权限
func (rc *RoleController) GetRolePermissions(c *gin.Context) {
	id := c.Param("id")

	var role models.Role
	if err := dao.DB.Preload("Permissions").First(&role, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "角色不存在"})
		return
	}

	c.JSON(http.StatusOK, role.Permissions)
}

// AssignPermissionsRequest 分配权限请求
type AssignPermissionsRequest struct {
	PermissionIds []uint `json:"permissionIds" binding:"required"`
}

// AssignPermissions 为角色分配权限
func (rc *RoleController) AssignPermissions(c *gin.Context) {
	id := c.Param("id")

	var req AssignPermissionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查角色是否存在
	var role models.Role
	if err := dao.DB.First(&role, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "角色不存在"})
		return
	}

	// 开启事务
	tx := dao.DB.Begin()

	// 清除现有权限关联
	if err := tx.Model(&role).Association("Permissions").Clear(); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "清除角色权限失败"})
		return
	}

	if len(req.PermissionIds) > 0 {
		// 获取权限
		var permissions []models.Permission
		if err := tx.Where("id IN ?", req.PermissionIds).Find(&permissions).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "查询权限失败"})
			return
		}

		// 添加权限
		if err := tx.Model(&role).Association("Permissions").Append(&permissions); err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "添加角色权限失败"})
			return
		}
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "提交事务失败"})
		return
	}

	// 记录活动
	userID, exists := c.Get("userID")
	if !exists {
		userID = nil
	}

	uid, ok := userID.(uint)
	var uidPtr *uint
	if ok {
		uidPtr = &uid
	} else {
		uidPtr = nil
	}

	// 构建活动内容
	var permissionCountText string
	if len(req.PermissionIds) == 0 {
		permissionCountText = "清除所有权限"
	} else {
		permissionCountText = "分配 " + strconv.Itoa(len(req.PermissionIds)) + " 个权限"
	}

	LogActivity(models.ActivityTypeUser, "更新角色 '"+role.Name+"' 的权限: "+permissionCountText, uidPtr)

	c.JSON(http.StatusOK, gin.H{"message": "角色权限分配成功"})
}

// CreatePermissionRequest 创建权限请求
type CreatePermissionRequest struct {
	Name        string `json:"name" binding:"required"`
	Code        string `json:"code" binding:"required"`
	Description string `json:"description"`
}

// UpdatePermissionRequest 更新权限请求
type UpdatePermissionRequest struct {
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
}

// CreatePermission 创建权限
func (rc *RoleController) CreatePermission(c *gin.Context) {
	var req CreatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查权限代码是否已存在
	var count int64
	dao.DB.Model(&models.Permission{}).Where("code = ?", req.Code).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "权限代码已存在"})
		return
	}

	// 创建权限
	permission := models.Permission{
		Name:        req.Name,
		Code:        req.Code,
		Description: req.Description,
	}

	if err := dao.DB.Create(&permission).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建权限失败"})
		return
	}

	// 记录活动
	userID, exists := c.Get("userID")
	if !exists {
		userID = nil
	}

	uid, ok := userID.(uint)
	var uidPtr *uint
	if ok {
		uidPtr = &uid
	} else {
		uidPtr = nil
	}

	LogActivity(models.ActivityTypeSystem, "创建权限: "+permission.Name+" ("+permission.Code+")", uidPtr)

	c.JSON(http.StatusCreated, gin.H{
		"message":    "权限创建成功",
		"permission": permission,
	})
}

// UpdatePermission 更新权限
func (rc *RoleController) UpdatePermission(c *gin.Context) {
	id := c.Param("id")
	var req UpdatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 查找权限
	var permission models.Permission
	result := dao.DB.First(&permission, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "权限不存在"})
		return
	}

	// 备份原始信息，用于活动记录
	oldName := permission.Name
	oldCode := permission.Code

	// 如果更新code，检查是否已存在
	if req.Code != "" && req.Code != permission.Code {
		var count int64
		dao.DB.Model(&models.Permission{}).Where("code = ? AND id != ?", req.Code, id).Count(&count)
		if count > 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "权限代码已存在"})
			return
		}
	}

	// 更新权限信息
	updates := make(map[string]interface{})
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Code != "" {
		updates["code"] = req.Code
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}

	if err := dao.DB.Model(&permission).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新权限失败"})
		return
	}

	// 记录活动
	userID, exists := c.Get("userID")
	if !exists {
		userID = nil
	}

	uid, ok := userID.(uint)
	var uidPtr *uint
	if ok {
		uidPtr = &uid
	} else {
		uidPtr = nil
	}

	activityContent := "更新权限: " + oldName + " (" + oldCode + ")"
	if (req.Name != "" && req.Name != oldName) || (req.Code != "" && req.Code != oldCode) {
		var newName string
		if req.Name != "" {
			newName = req.Name
		} else {
			newName = oldName
		}

		var newCode string
		if req.Code != "" {
			newCode = req.Code
		} else {
			newCode = oldCode
		}

		activityContent += " → " + newName + " (" + newCode + ")"
	}
	LogActivity(models.ActivityTypeSystem, activityContent, uidPtr)

	c.JSON(http.StatusOK, gin.H{"message": "权限更新成功"})
}

// DeletePermission 删除权限
func (rc *RoleController) DeletePermission(c *gin.Context) {
	id := c.Param("id")

	// 检查权限是否存在
	var permission models.Permission
	if err := dao.DB.First(&permission, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "权限不存在"})
		return
	}

	// 检查是否有角色关联了此权限
	var count int64
	dao.DB.Table("role_permissions").Where("permission_id = ?", id).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能删除已被角色使用的权限"})
		return
	}

	// 保存权限信息用于活动记录
	permName := permission.Name
	permCode := permission.Code

	// 删除权限
	if err := dao.DB.Delete(&permission).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除权限失败"})
		return
	}

	// 记录活动
	userID, exists := c.Get("userID")
	if !exists {
		userID = nil
	}

	uid, ok := userID.(uint)
	var uidPtr *uint
	if ok {
		uidPtr = &uid
	} else {
		uidPtr = nil
	}

	LogActivity(models.ActivityTypeSystem, "删除权限: "+permName+" ("+permCode+")", uidPtr)

	c.JSON(http.StatusOK, gin.H{"message": "权限删除成功"})
}

// GetPermissionList 获取权限列表
func (rc *RoleController) GetPermissionList(c *gin.Context) {
	// 分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	offset := (page - 1) * pageSize

	var permissions []models.Permission
	var total int64

	// 查询总数
	dao.DB.Model(&models.Permission{}).Count(&total)

	// 查询权限列表
	result := dao.DB.Offset(offset).Limit(pageSize).Find(&permissions)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取权限列表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total":       total,
		"page":        page,
		"permissions": permissions,
	})
}

// GetPermissionByID 根据ID获取权限
func (rc *RoleController) GetPermissionByID(c *gin.Context) {
	id := c.Param("id")

	var permission models.Permission
	result := dao.DB.First(&permission, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "权限不存在"})
		return
	}

	c.JSON(http.StatusOK, permission)
}
