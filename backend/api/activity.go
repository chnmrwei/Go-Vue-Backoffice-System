package api

import (
	"net/http"
	"strconv"
	"time"

	"backend/dao"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// ActivityController 活动控制器
type ActivityController struct{}

// NewActivityController 创建活动控制器
func NewActivityController() *ActivityController {
	return &ActivityController{}
}

// CreateActivityRequest 创建活动请求
type CreateActivityRequest struct {
	Type    string `json:"type" binding:"required"`
	Content string `json:"content" binding:"required"`
	UserID  *uint  `json:"user_id"`
}

// ActivityResponse 活动响应
type ActivityResponse struct {
	ID        uint      `json:"id"`
	Type      string    `json:"type"`
	Content   string    `json:"content"`
	UserID    *uint     `json:"user_id,omitempty"`
	UserName  string    `json:"user_name,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	Time      string    `json:"time"`
}

// GetRecentActivities 获取最近活动列表
func (ac *ActivityController) GetRecentActivities(c *gin.Context) {
	// 分页参数，默认返回最近10条
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	var activities []models.Activity
	result := dao.DB.Order("created_at DESC").Limit(limit).Preload("User").Find(&activities)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取活动列表失败"})
		return
	}

	// 转换为前端所需格式
	var response []ActivityResponse
	for _, activity := range activities {
		activityResp := ActivityResponse{
			ID:        activity.ID,
			Type:      string(activity.Type),
			Content:   activity.Content,
			UserID:    activity.UserID,
			CreatedAt: activity.CreatedAt,
			Time:      activity.CreatedAt.Format("2006-01-02 15:04"),
		}

		// 如果有关联用户，添加用户名
		if activity.User != nil {
			activityResp.UserName = activity.User.Username
		}

		response = append(response, activityResp)
	}

	c.JSON(http.StatusOK, gin.H{
		"activities": response,
	})
}

// CreateActivity 创建活动
func (ac *ActivityController) CreateActivity(c *gin.Context) {
	var req CreateActivityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 创建活动
	activity := models.Activity{
		Type:    models.ActivityType(req.Type),
		Content: req.Content,
		UserID:  req.UserID,
	}

	result := dao.DB.Create(&activity)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建活动记录失败"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "活动记录创建成功",
		"activity": activity,
	})
}

// LogActivity 记录系统活动的辅助函数
func LogActivity(activityType models.ActivityType, content string, userID *uint) error {
	activity := models.Activity{
		Type:    activityType,
		Content: content,
		UserID:  userID,
	}

	result := dao.DB.Create(&activity)
	return result.Error
}
