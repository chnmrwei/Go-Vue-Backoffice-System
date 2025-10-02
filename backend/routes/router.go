package routes

import (
	"backend/api"
	"backend/config"
	"backend/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRouter 配置路由
func SetupRouter(cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// 使用中间件
	r.Use(middleware.CORS())

	// 创建控制器
	userController := api.NewUserController(cfg)
	departmentController := api.NewDepartmentController()
	employeeController := api.NewEmployeeController()
	roleController := api.NewRoleController()
	logController := api.NewLogController()
	healthController := api.NewHealthController()
	dashboardController := api.NewDashboardController()
	activityController := api.NewActivityController()

	// 公共路由
	public := r.Group("/api")
	{
		// 用户认证
		public.POST("/login", userController.Login)
		public.POST("/register", userController.Register)
		public.GET("/health", healthController.Check)
		public.GET("/roles", roleController.GetRoleList)

		// 活动相关API设为公共访问，不需要身份验证
		public.GET("/activities/recent", activityController.GetRecentActivities)
		public.POST("/activities", activityController.CreateActivity)

		// 权限树API设为公共访问
		public.GET("/permissions-tree", roleController.GetPermissionsTree)
	}

	// 认证路由
	authorized := r.Group("/api")
	authorized.Use(middleware.JWTAuth(cfg))
	authorized.Use(middleware.Logger())
	{
		// 用户管理
		authorized.GET("/me", userController.GetCurrentUser)
		authorized.GET("/users", userController.GetUserList)
		authorized.GET("/users/:id", userController.GetUserByID)
		authorized.PUT("/users/:id", userController.UpdateUser)
		authorized.DELETE("/users/:id", userController.DeleteUser)

		// 部门管理
		authorized.GET("/departments", departmentController.GetDepartmentList)
		authorized.GET("/departments/:id", departmentController.GetDepartmentByID)
		authorized.POST("/departments", departmentController.CreateDepartment)
		authorized.PUT("/departments/:id", departmentController.UpdateDepartment)
		authorized.DELETE("/departments/:id", departmentController.DeleteDepartment)
		authorized.GET("/department-tree", departmentController.GetDepartmentTree)

		// 员工管理
		authorized.GET("/employees", employeeController.GetEmployeeList)
		authorized.GET("/employees/:id", employeeController.GetEmployeeByID)
		authorized.POST("/employees", employeeController.CreateEmployee)
		authorized.PUT("/employees/:id", employeeController.UpdateEmployee)
		authorized.DELETE("/employees/:id", employeeController.DeleteEmployee)

		// 角色管理
		authorized.GET("/roles/:id", roleController.GetRoleByID)
		authorized.POST("/roles", roleController.CreateRole)
		authorized.PUT("/roles/:id", roleController.UpdateRole)
		authorized.DELETE("/roles/:id", roleController.DeleteRole)
		authorized.GET("/roles/:id/permissions", roleController.GetRolePermissions)
		authorized.POST("/roles/:id/permissions", roleController.AssignPermissions)

		// 权限管理
		authorized.GET("/permissions", roleController.GetPermissionList)
		authorized.GET("/permissions/:id", roleController.GetPermissionByID)
		authorized.POST("/permissions", roleController.CreatePermission)
		authorized.PUT("/permissions/:id", roleController.UpdatePermission)
		authorized.DELETE("/permissions/:id", roleController.DeletePermission)

		// 日志管理
		authorized.GET("/logs", logController.GetLogList)
		authorized.GET("/logs/:id", logController.GetLogByID)

		// 仪表盘
		authorized.GET("/statistics", dashboardController.GetStatistics)
	}

	return r
}
