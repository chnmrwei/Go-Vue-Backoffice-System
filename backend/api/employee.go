package api

import (
	"net/http"
	"strconv"
	"time"

	"backend/dao"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// EmployeeController 员工控制器
type EmployeeController struct{}

// NewEmployeeController 创建员工控制器
func NewEmployeeController() *EmployeeController {
	return &EmployeeController{}
}

// CreateEmployeeRequest 创建员工请求
type CreateEmployeeRequest struct {
	Name         string  `json:"name" binding:"required"`
	EmployeeID   string  `json:"employee_id" binding:"required"`
	Gender       string  `json:"gender"`
	Email        string  `json:"email" binding:"required,email"`
	Phone        string  `json:"phone"`
	Address      string  `json:"address"`
	Position     string  `json:"position"`
	Salary       float64 `json:"salary"`
	HireDate     string  `json:"hire_date"`
	DepartmentID uint    `json:"department_id" binding:"required"`
	UserID       *uint   `json:"user_id"`
}

// UpdateEmployeeRequest 更新员工请求
type UpdateEmployeeRequest struct {
	Name         string  `json:"name"`
	Gender       string  `json:"gender"`
	Email        string  `json:"email"`
	Phone        string  `json:"phone"`
	Address      string  `json:"address"`
	Position     string  `json:"position"`
	Salary       float64 `json:"salary"`
	HireDate     string  `json:"hire_date"`
	DepartmentID uint    `json:"department_id"`
	UserID       *uint   `json:"user_id"`
}

// CreateEmployee 创建员工
func (ec *EmployeeController) CreateEmployee(c *gin.Context) {
	var req CreateEmployeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查员工ID是否已存在
	var count int64
	dao.DB.Model(&models.Employee{}).Where("employee_id = ?", req.EmployeeID).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "员工ID已存在"})
		return
	}

	// 检查邮箱是否已存在
	dao.DB.Model(&models.Employee{}).Where("email = ?", req.Email).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "邮箱已存在"})
		return
	}

	// 解析日期字符串
	var hireDate time.Time
	if req.HireDate != "" {
		// 尝试使用多种格式解析日期
		formats := []string{"2006-01-02T15:04:05Z", "2006-01-02"}
		var parseErr error

		for _, format := range formats {
			hireDate, parseErr = time.Parse(format, req.HireDate)
			if parseErr == nil {
				// 成功解析
				break
			}
		}

		// 如果所有格式都解析失败
		if parseErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":    "日期格式不正确，支持的格式：YYYY-MM-DD 或 YYYY-MM-DDT00:00:00Z",
				"detail":   parseErr.Error(),
				"received": req.HireDate,
			})
			return
		}
	}

	// 创建员工
	employee := models.Employee{
		Name:         req.Name,
		EmployeeID:   req.EmployeeID,
		Gender:       req.Gender,
		Email:        req.Email,
		Phone:        req.Phone,
		Address:      req.Address,
		Position:     req.Position,
		Salary:       req.Salary,
		HireDate:     hireDate,
		DepartmentID: req.DepartmentID,
		UserID:       req.UserID,
	}

	result := dao.DB.Create(&employee)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建员工失败"})
		return
	}

	// 获取部门名称，用于记录活动
	var department models.Department
	if dao.DB.First(&department, employee.DepartmentID).Error == nil {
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

		activityContent := "新增员工: " + employee.Name + " (" + employee.Position + ") 到 " + department.Name + " 部门"
		LogActivity(models.ActivityTypeUser, activityContent, uidPtr)
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "员工创建成功",
		"employee": employee,
	})
}

// GetEmployeeList 获取员工列表
func (ec *EmployeeController) GetEmployeeList(c *gin.Context) {
	// 分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	offset := (page - 1) * pageSize

	// 可选过滤条件
	departmentID := c.Query("department_id")
	name := c.Query("name")
	position := c.Query("position")

	var employees []models.Employee
	var total int64
	query := dao.DB.Model(&models.Employee{})

	// 应用过滤条件
	if departmentID != "" {
		query = query.Where("department_id = ?", departmentID)
	}
	if name != "" {
		query = query.Where("name LIKE ?", "%"+name+"%")
	}
	if position != "" {
		query = query.Where("position LIKE ?", "%"+position+"%")
	}

	// 查询总数
	query.Count(&total)

	// 查询员工列表
	result := query.Preload("Department").Preload("User").Offset(offset).Limit(pageSize).Find(&employees)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取员工列表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total":     total,
		"page":      page,
		"employees": employees,
	})
}

// GetEmployeeByID 根据ID获取员工
func (ec *EmployeeController) GetEmployeeByID(c *gin.Context) {
	id := c.Param("id")

	var employee models.Employee
	result := dao.DB.Preload("Department").Preload("User").First(&employee, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "员工不存在"})
		return
	}

	c.JSON(http.StatusOK, employee)
}

// UpdateEmployee 更新员工信息
func (ec *EmployeeController) UpdateEmployee(c *gin.Context) {
	id := c.Param("id")
	var req UpdateEmployeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 查找员工
	var employee models.Employee
	result := dao.DB.Preload("Department").First(&employee, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "员工不存在"})
		return
	}

	// 备份原始员工信息，用于活动记录
	oldName := employee.Name
	oldPosition := employee.Position
	oldDepartmentID := employee.DepartmentID
	var oldDepartmentName string
	if employee.Department.ID > 0 {
		oldDepartmentName = employee.Department.Name
	}

	// 更新员工信息
	updates := make(map[string]interface{})
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Gender != "" {
		updates["gender"] = req.Gender
	}
	if req.Email != "" {
		// 检查邮箱是否已存在
		var count int64
		dao.DB.Model(&models.Employee{}).Where("email = ? AND id != ?", req.Email, id).Count(&count)
		if count > 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "邮箱已存在"})
			return
		}
		updates["email"] = req.Email
	}
	if req.Phone != "" {
		updates["phone"] = req.Phone
	}
	if req.Address != "" {
		updates["address"] = req.Address
	}
	if req.Position != "" {
		updates["position"] = req.Position
	}
	if req.Salary != 0 {
		updates["salary"] = req.Salary
	}
	if req.HireDate != "" {
		// 尝试使用多种格式解析日期
		formats := []string{"2006-01-02T15:04:05Z", "2006-01-02"}
		var hireDate time.Time
		var parseErr error

		for _, format := range formats {
			hireDate, parseErr = time.Parse(format, req.HireDate)
			if parseErr == nil {
				// 成功解析
				updates["hire_date"] = hireDate
				break
			}
		}

		// 如果所有格式都解析失败
		if parseErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":    "日期格式不正确，支持的格式：YYYY-MM-DD 或 YYYY-MM-DDT00:00:00Z",
				"detail":   parseErr.Error(),
				"received": req.HireDate,
			})
			return
		}
	}
	if req.DepartmentID != 0 {
		updates["department_id"] = req.DepartmentID
	}
	updates["user_id"] = req.UserID

	result = dao.DB.Model(&employee).Updates(updates)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新员工失败"})
		return
	}

	// 获取更新后的员工信息
	dao.DB.Preload("Department").First(&employee, id)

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
	activityContent := "更新员工信息: " + oldName

	// 如果姓名有变化
	if oldName != employee.Name {
		activityContent += " → " + employee.Name
	}

	// 如果职位有变化
	if oldPosition != employee.Position && employee.Position != "" {
		activityContent += ", 职位: " + employee.Position
	}

	// 如果部门有变化
	if oldDepartmentID != employee.DepartmentID && employee.Department.ID > 0 {
		activityContent += ", 部门: " + oldDepartmentName + " → " + employee.Department.Name
	}

	LogActivity(models.ActivityTypeUser, activityContent, uidPtr)

	c.JSON(http.StatusOK, gin.H{"message": "员工更新成功"})
}

// DeleteEmployee 删除员工
func (ec *EmployeeController) DeleteEmployee(c *gin.Context) {
	id := c.Param("id")

	// 获取员工信息用于记录活动
	var employee models.Employee
	findResult := dao.DB.Preload("Department").First(&employee, id)
	if findResult.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "员工不存在"})
		return
	}

	// 检查员工是否是部门管理者
	var count int64
	dao.DB.Model(&models.Department{}).Where("manager_id = ?", id).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能删除正在担任部门管理者的员工"})
		return
	}

	result := dao.DB.Delete(&models.Employee{}, id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除员工失败"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "员工不存在"})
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

	departmentInfo := ""
	if employee.Department.ID > 0 {
		departmentInfo = " (" + employee.Department.Name + "部门)"
	}

	activityContent := "删除员工: " + employee.Name
	if employee.Position != "" {
		activityContent += " - " + employee.Position
	}
	activityContent += departmentInfo

	LogActivity(models.ActivityTypeUser, activityContent, uidPtr)

	c.JSON(http.StatusOK, gin.H{"message": "员工删除成功"})
}
