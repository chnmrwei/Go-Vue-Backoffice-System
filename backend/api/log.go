package api

import (
	"net/http"
	"strconv"
	"time"

	"backend/dao"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// LogController 日志控制器
type LogController struct{}

// NewLogController 创建日志控制器
func NewLogController() *LogController {
	return &LogController{}
}

// GetLogList 获取操作日志列表
func (lc *LogController) GetLogList(c *gin.Context) {
	// 获取查询参数
	username := c.Query("username")
	module := c.Query("module")
	operation := c.Query("operation")
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")

	// 分页参数
	page, pageSize := getPagination(c)
	offset := (page - 1) * pageSize

	// 构建查询条件
	query := dao.DB.Model(&models.OperationLog{})

	if username != "" {
		query = query.Where("username LIKE ?", "%"+username+"%")
	}

	if module != "" {
		query = query.Where("module = ?", module)
	}

	if operation != "" {
		query = query.Where("operation = ?", operation)
	}

	if startDate != "" && endDate != "" {
		startTime, err := time.Parse("2006-01-02", startDate)
		if err == nil {
			endTime, err := time.Parse("2006-01-02", endDate)
			if err == nil {
				endTime = endTime.Add(24 * time.Hour) // 包含结束日期当天
				query = query.Where("created_at BETWEEN ? AND ?", startTime, endTime)
			}
		}
	}

	// 获取总数
	var total int64
	query.Count(&total)

	// 获取日志列表
	var logs []models.OperationLog
	query.Order("id DESC").Offset(offset).Limit(pageSize).Find(&logs)

	c.JSON(http.StatusOK, gin.H{
		"total": total,
		"page":  page,
		"logs":  logs,
	})
}

// GetLogByID 根据ID获取日志详情
func (lc *LogController) GetLogByID(c *gin.Context) {
	id := c.Param("id")

	var log models.OperationLog
	result := dao.DB.First(&log, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "日志不存在"})
		return
	}

	c.JSON(http.StatusOK, log)
}

// 获取分页参数
func getPagination(c *gin.Context) (int, int) {
	page := 1
	pageSize := 10

	pageStr := c.Query("page")
	if pageStr != "" {
		var err error
		page, err = strconv.Atoi(pageStr)
		if err != nil || page <= 0 {
			page = 1
		}
	}

	pageSizeStr := c.Query("pageSize")
	if pageSizeStr != "" {
		var err error
		pageSize, err = strconv.Atoi(pageSizeStr)
		if err != nil || pageSize <= 0 || pageSize > 100 {
			pageSize = 10
		}
	}

	return page, pageSize
}
