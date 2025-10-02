package middleware

import (
	"bytes"
	"io/ioutil"
	"strings"
	"time"

	"backend/dao"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// 自定义响应体写入器，用于捕获响应内容
type responseBodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

// 重写Write方法，捕获响应内容
func (r responseBodyWriter) Write(b []byte) (int, error) {
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}

// Logger 操作日志中间件
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取请求信息
		path := c.Request.URL.Path
		method := c.Request.Method

		// 排除一些不需要记录的路径
		if strings.HasPrefix(path, "/api/login") || strings.HasPrefix(path, "/api/register") {
			c.Next()
			return
		}

		// 获取请求体
		var requestBody []byte
		if c.Request.Body != nil {
			requestBody, _ = ioutil.ReadAll(c.Request.Body)
			c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(requestBody)) // 重置请求体，以便后续处理
		}

		// 捕获响应体
		writer := &responseBodyWriter{
			ResponseWriter: c.Writer,
			body:           &bytes.Buffer{},
		}
		c.Writer = writer

		// 获取用户信息
		userID, exists := c.Get("userID")
		if !exists {
			userID = uint(0)
		}

		username, exists := c.Get("username")
		if !exists {
			username = ""
		}

		// 继续处理请求
		c.Next()

		// 响应时间
		endTime := time.Now()

		// 请求状态
		status := c.Writer.Status()

		// 获取模块和操作类型
		module := "未知模块"
		operation := "未知操作"

		if strings.HasPrefix(path, "/api/users") {
			module = "用户管理"
			switch {
			case method == "GET" && !strings.Contains(path, "/"):
				operation = "查询用户列表"
			case method == "GET" && strings.Contains(path, "/"):
				operation = "查询用户详情"
			case method == "POST":
				operation = "创建用户"
			case method == "PUT":
				operation = "更新用户"
			case method == "DELETE":
				operation = "删除用户"
			}
		} else if strings.HasPrefix(path, "/api/roles") {
			module = "角色管理"
			switch {
			case method == "GET" && !strings.Contains(path, "/"):
				operation = "查询角色列表"
			case method == "GET" && strings.Contains(path, "/"):
				operation = "查询角色详情"
			case method == "POST":
				operation = "创建角色"
			case method == "PUT":
				operation = "更新角色"
			case method == "DELETE":
				operation = "删除角色"
			}
		} else if strings.HasPrefix(path, "/api/permissions") {
			module = "权限管理"
			switch {
			case method == "GET":
				operation = "查询权限列表"
			case method == "POST":
				operation = "创建权限"
			case method == "PUT":
				operation = "更新权限"
			case method == "DELETE":
				operation = "删除权限"
			}
		} else if strings.HasPrefix(path, "/api/departments") {
			module = "部门管理"
			switch {
			case method == "GET" && !strings.Contains(path, "/"):
				operation = "查询部门列表"
			case method == "GET" && strings.Contains(path, "/"):
				operation = "查询部门详情"
			case method == "POST":
				operation = "创建部门"
			case method == "PUT":
				operation = "更新部门"
			case method == "DELETE":
				operation = "删除部门"
			}
		} else if strings.HasPrefix(path, "/api/employees") {
			module = "员工管理"
			switch {
			case method == "GET" && !strings.Contains(path, "/"):
				operation = "查询员工列表"
			case method == "GET" && strings.Contains(path, "/"):
				operation = "查询员工详情"
			case method == "POST":
				operation = "创建员工"
			case method == "PUT":
				operation = "更新员工"
			case method == "DELETE":
				operation = "删除员工"
			}
		}

		// 记录日志
		log := models.OperationLog{
			UserID:      userID.(uint),
			Username:    username.(string),
			Module:      module,
			Operation:   operation,
			Method:      method,
			Path:        path,
			IP:          c.ClientIP(),
			UserAgent:   c.Request.UserAgent(),
			Status:      status,
			RequestBody: string(requestBody),
			Response:    writer.body.String(),
			CreatedAt:   endTime,
		}

		// 异步保存日志
		go func(log models.OperationLog) {
			dao.DB.Create(&log)
		}(log)
	}
}
