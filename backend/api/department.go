package api

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"backend/dao"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// DepartmentController 部门控制器
type DepartmentController struct{}

// NewDepartmentController 创建部门控制器
func NewDepartmentController() *DepartmentController {
	return &DepartmentController{}
}

// CreateDepartmentRequest 创建部门请求
type CreateDepartmentRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	ManagerID   *uint  `json:"manager_id"`
	ParentID    *uint  `json:"parent_id"`
}

// UpdateDepartmentRequest 更新部门请求
type UpdateDepartmentRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	ManagerID   *uint  `json:"manager_id"`
	ParentID    *uint  `json:"parent_id"`
}

// CreateDepartment 创建部门
func (dc *DepartmentController) CreateDepartment(c *gin.Context) {
	// 记录请求体
	requestBody, _ := c.GetRawData()
	fmt.Printf("原始请求体: %s\n", string(requestBody))

	// 重新设置请求体，因为GetRawData会消耗请求体内容
	c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))

	var req CreateDepartmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fmt.Printf("请求绑定失败: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求格式错误: " + err.Error()})
		return
	}

	// 记录接收到的请求数据
	fmt.Printf("接收到部门创建请求: %+v\n", req)

	// 检查部门名称
	if req.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "部门名称不能为空"})
		return
	}

	// 检查部门名称长度
	if len(req.Name) < 2 || len(req.Name) > 50 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "部门名称长度必须在2-50个字符之间"})
		return
	}

	// 检查部门名称是否已存在
	var count int64
	err := dao.DB.Model(&models.Department{}).Where("name = ?", req.Name).Count(&count).Error
	if err != nil {
		fmt.Printf("检查部门名称时数据库错误: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "检查部门名称时数据库错误"})
		return
	}

	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "部门名称已存在"})
		return
	}

	// 创建部门
	department := models.Department{
		Name:        req.Name,
		Description: req.Description,
		ManagerID:   req.ManagerID,
		ParentID:    req.ParentID,
	}

	fmt.Printf("创建部门数据: %+v\n", department)

	// 执行创建操作
	result := dao.DB.Create(&department)
	if result.Error != nil {
		fmt.Printf("创建部门失败: %v\n", result.Error)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建部门失败: " + result.Error.Error()})
		return
	}

	fmt.Printf("部门创建成功: %+v\n", department)

	// 记录活动
	userID, exists := c.Get("userID")
	if !exists {
		userID = nil
		fmt.Println("无法获取当前用户ID，活动将以匿名方式记录")
	}

	uid, ok := userID.(uint)
	var uidPtr *uint
	if ok {
		uidPtr = &uid
		fmt.Printf("用户ID: %d\n", uid)
	} else {
		uidPtr = nil
		fmt.Println("用户ID转换失败，活动将以匿名方式记录")
	}

	// 记录活动
	if err := LogActivity(models.ActivityTypeDepartment, "新增部门: "+department.Name, uidPtr); err != nil {
		fmt.Printf("记录活动失败: %v\n", err)
	} else {
		fmt.Println("活动记录成功")
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":    "部门创建成功",
		"department": department,
	})
}

// GetDepartmentList 获取部门列表
func (dc *DepartmentController) GetDepartmentList(c *gin.Context) {
	// 分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	offset := (page - 1) * pageSize

	var departments []models.Department
	var total int64

	// 查询总数
	dao.DB.Model(&models.Department{}).Count(&total)

	// 查询部门列表
	result := dao.DB.Preload("Manager").Preload("Parent").Offset(offset).Limit(pageSize).Find(&departments)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取部门列表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total":       total,
		"page":        page,
		"departments": departments,
	})
}

// GetDepartmentByID 根据ID获取部门
func (dc *DepartmentController) GetDepartmentByID(c *gin.Context) {
	id := c.Param("id")

	var department models.Department
	result := dao.DB.Preload("Manager").Preload("Parent").Preload("Employees").First(&department, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "部门不存在"})
		return
	}

	c.JSON(http.StatusOK, department)
}

// UpdateDepartment 更新部门信息
func (dc *DepartmentController) UpdateDepartment(c *gin.Context) {
	id := c.Param("id")
	var req UpdateDepartmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 查找部门
	var department models.Department
	result := dao.DB.First(&department, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "部门不存在"})
		return
	}

	// 备份原始名称，用于活动记录
	oldName := department.Name

	// 更新部门信息
	updates := make(map[string]interface{})
	if req.Name != "" {
		// 检查部门名称是否已存在
		var count int64
		err := dao.DB.Model(&models.Department{}).Where("name = ? AND id != ?", req.Name, id).Count(&count).Error
		if err != nil {
			fmt.Printf("检查部门名称时数据库错误: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "检查部门名称时数据库错误"})
			return
		}
		if count > 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "部门名称已存在"})
			return
		}
		updates["name"] = req.Name
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	updates["manager_id"] = req.ManagerID
	updates["parent_id"] = req.ParentID

	result = dao.DB.Model(&department).Updates(updates)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新部门失败"})
		return
	}

	// 获取更新后的部门信息
	dao.DB.First(&department, id)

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

	// 记录活动
	activityContent := "更新部门信息: " + oldName
	if oldName != department.Name {
		activityContent += " → " + department.Name
	}
	if err := LogActivity(models.ActivityTypeDepartment, activityContent, uidPtr); err != nil {
		fmt.Printf("记录活动失败: %v\n", err)
	} else {
		fmt.Println("更新部门活动记录成功")
	}

	c.JSON(http.StatusOK, gin.H{"message": "部门更新成功"})
}

// DeleteDepartment 删除部门
func (dc *DepartmentController) DeleteDepartment(c *gin.Context) {
	id := c.Param("id")

	// 查找部门
	var department models.Department
	findResult := dao.DB.First(&department, id)
	if findResult.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "部门不存在"})
		return
	}

	// 检查部门是否有子部门
	var childCount int64
	dao.DB.Model(&models.Department{}).Where("parent_id = ?", id).Count(&childCount)
	if childCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能删除有子部门的部门"})
		return
	}

	// 检查部门是否有员工
	var employeeCount int64
	dao.DB.Model(&models.Employee{}).Where("department_id = ?", id).Count(&employeeCount)
	if employeeCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能删除有员工的部门"})
		return
	}

	// 保存部门名称用于记录活动
	departmentName := department.Name

	result := dao.DB.Delete(&models.Department{}, id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除部门失败"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "部门不存在"})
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

	// 记录活动
	if err := LogActivity(models.ActivityTypeDepartment, "删除部门: "+departmentName, uidPtr); err != nil {
		fmt.Printf("记录删除部门活动失败: %v\n", err)
	} else {
		fmt.Println("删除部门活动记录成功")
	}

	c.JSON(http.StatusOK, gin.H{"message": "部门删除成功"})
}

// GetDepartmentTree 获取部门树
func (dc *DepartmentController) GetDepartmentTree(c *gin.Context) {
	var departments []models.Department
	result := dao.DB.Find(&departments)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取部门树失败"})
		return
	}

	// 构建部门树
	departmentMap := make(map[uint]models.Department)
	var rootDepartments []models.Department

	// 首先将所有部门放入map
	for _, dept := range departments {
		departmentMap[dept.ID] = dept
	}

	// 找出根部门和构建子部门关系
	for _, dept := range departments {
		if dept.ParentID == nil {
			rootDepartments = append(rootDepartments, dept)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"departments": rootDepartments,
	})
}
