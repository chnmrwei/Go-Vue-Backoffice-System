package api

import (
	"net/http"

	"backend/dao"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// DashboardController 仪表盘控制器
type DashboardController struct{}

// NewDashboardController 创建仪表盘控制器
func NewDashboardController() *DashboardController {
	return &DashboardController{}
}

// StatisticsResponse 统计数据响应
type StatisticsResponse struct {
	Users       int64 `json:"users"`
	Employees   int64 `json:"employees"`
	Departments int64 `json:"departments"`
	Roles       int64 `json:"roles"`
}

// GetStatistics 获取统计数据
func (dc *DashboardController) GetStatistics(c *gin.Context) {
	var statistics StatisticsResponse
	var err error

	// 获取用户数量
	if err = dao.DB.Model(&models.User{}).Count(&statistics.Users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户数量失败"})
		return
	}

	// 获取员工数量
	if err = dao.DB.Model(&models.Employee{}).Count(&statistics.Employees).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取员工数量失败"})
		return
	}

	// 获取部门数量
	if err = dao.DB.Model(&models.Department{}).Count(&statistics.Departments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取部门数量失败"})
		return
	}

	// 获取角色数量
	if err = dao.DB.Model(&models.Role{}).Count(&statistics.Roles).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取角色数量失败"})
		return
	}

	c.JSON(http.StatusOK, statistics)
}
