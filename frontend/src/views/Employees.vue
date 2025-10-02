<template>
  <div class="employees-container">
    <el-card class="box-card">
      <template #header>
        <div class="card-header">
          <span>员工管理</span>
          <div class="action-buttons">
            <el-button type="primary" @click="handleAddEmployee" v-if="hasPermission('employee:create')">添加员工</el-button>
          </div>
        </div>
      </template>
      
      <!-- 搜索区域 -->
      <div class="search-area">
        <el-input v-model="searchName" placeholder="姓名" clearable />
        <el-input v-model="searchEmail" placeholder="邮箱" clearable />
        <el-select v-model="searchDepartment" placeholder="部门" clearable>
          <el-option v-for="dept in departments" :key="dept.id" :label="dept.name" :value="dept.id" />
        </el-select>
        <el-button type="primary" @click="fetchEmployees">搜索</el-button>
        <el-button @click="resetSearch">重置</el-button>
      </div>
      
      <!-- 员工列表 -->
      <el-table :data="employees" style="width: 100%" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" label="姓名" width="120" />
        <el-table-column prop="email" label="邮箱" width="180" />
        <el-table-column prop="phone" label="电话" width="140" />
        <el-table-column prop="position" label="职位" width="120" />
        <el-table-column prop="department.name" label="部门" width="120" />
        <el-table-column prop="created_at" label="入职时间" width="180" />
        <el-table-column label="操作" width="200">
          <template #default="scope">
            <el-button size="small" @click="handleViewEmployee(scope.row)" v-if="hasPermission('employee:view')">查看</el-button>
            <el-button size="small" type="primary" @click="handleEditEmployee(scope.row)" v-if="hasPermission('employee:edit')">编辑</el-button>
            <el-button size="small" type="danger" @click="handleDeleteEmployee(scope.row.id)" v-if="hasPermission('employee:delete')">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      
      <!-- 分页 -->
      <div class="pagination">
        <el-pagination
          background
          layout="prev, pager, next, total"
          :total="total"
          :page-size="pageSize"
          :current-page="currentPage"
          @current-change="handlePageChange"
        />
      </div>
    </el-card>
    
    <!-- 员工表单对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogType === 'add' ? '添加员工' : dialogType === 'edit' ? '编辑员工' : '员工详情'"
      width="600px"
    >
      <el-form 
        :model="employeeForm" 
        :rules="formRules" 
        ref="employeeFormRef"
        label-width="100px"
        :disabled="dialogType === 'view'"
      >
        <el-form-item label="姓名" prop="name">
          <el-input v-model="employeeForm.name" />
        </el-form-item>
        <el-form-item label="员工ID" prop="employee_id">
          <el-input v-model="employeeForm.employee_id" placeholder="请输入唯一的员工编号" />
        </el-form-item>
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="employeeForm.email" />
        </el-form-item>
        <el-form-item label="电话" prop="phone">
          <el-input v-model="employeeForm.phone" />
        </el-form-item>
        <el-form-item label="职位" prop="position">
          <el-input v-model="employeeForm.position" />
        </el-form-item>
        <el-form-item label="部门" prop="department_id">
          <el-select v-model="employeeForm.department_id" placeholder="请选择部门">
            <el-option v-for="dept in departments" :key="dept.id" :label="dept.name" :value="dept.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="入职日期" prop="hire_date">
          <el-date-picker 
            v-model="employeeForm.hire_date" 
            type="date" 
            placeholder="选择入职日期"
            format="YYYY-MM-DD"
            value-format="YYYY-MM-DD"
          />
        </el-form-item>
        <el-form-item label="地址" prop="address">
          <el-input v-model="employeeForm.address" type="textarea" />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitForm" v-if="dialogType !== 'view'">确定</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useUserStore } from '../store/user'
import axios from 'axios'
import { eventBus, EVENTS } from '../utils/eventBus'

// 用户权限
const userStore = useUserStore()
const hasPermission = (permission) => userStore.hasPermission(permission)

// 员工API
const employeeApi = {
  getEmployees: (params) => {
    return axios.get('/api/employees', { params })
  },
  getEmployeeById: (id) => {
    return axios.get(`/api/employees/${id}`)
  },
  createEmployee: (data) => {
    return axios.post('/api/employees', data)
  },
  updateEmployee: (id, data) => {
    return axios.put(`/api/employees/${id}`, data)
  },
  deleteEmployee: (id) => {
    return axios.delete(`/api/employees/${id}`)
  }
}

// 部门API
const departmentApi = {
  getDepartments: () => {
    return axios.get('/api/departments')
  }
}

// 员工列表数据
const employees = ref([])
const departments = ref([])
const loading = ref(false)
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

// 搜索条件
const searchName = ref('')
const searchEmail = ref('')
const searchDepartment = ref('')

// 对话框控制
const dialogVisible = ref(false)
const dialogType = ref('add') // add, edit, view
const employeeFormRef = ref(null)

// 员工表单
const employeeForm = reactive({
  name: '',
  employee_id: '',
  email: '',
  phone: '',
  position: '',
  department_id: null,
  hire_date: new Date().toISOString(), // 使用完整的ISO格式，包含时间部分
  address: ''
})

// 表单验证规则
const formRules = {
  name: [
    { required: true, message: '请输入员工姓名', trigger: 'blur' },
    { min: 2, max: 50, message: '长度在 2 到 50 个字符', trigger: 'blur' }
  ],
  employee_id: [
    { required: true, message: '请输入员工ID', trigger: 'blur' },
    { min: 2, max: 50, message: '长度在 2 到 50 个字符', trigger: 'blur' }
  ],
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }
  ],
  department_id: [
    { required: true, message: '请选择部门', trigger: 'change' }
  ]
}

// 获取员工列表
const fetchEmployees = async () => {
  loading.value = true
  try {
    const params = {
      page: currentPage.value,
      pageSize: pageSize.value,
      name: searchName.value,
      email: searchEmail.value,
      department_id: searchDepartment.value || undefined
    }
    
    const response = await employeeApi.getEmployees(params)
    employees.value = response.data.employees
    total.value = response.data.total
  } catch (error) {
    console.error('Failed to fetch employees:', error)
    ElMessage.error('获取员工列表失败')
  } finally {
    loading.value = false
  }
}

// 获取部门列表
const fetchDepartments = async () => {
  try {
    const response = await departmentApi.getDepartments()
    departments.value = response.data.departments
  } catch (error) {
    console.error('Failed to fetch departments:', error)
    ElMessage.error('获取部门列表失败')
  }
}

// 分页变化
const handlePageChange = (page) => {
  currentPage.value = page
  fetchEmployees()
}

// 重置搜索
const resetSearch = () => {
  searchName.value = ''
  searchEmail.value = ''
  searchDepartment.value = ''
  currentPage.value = 1
  fetchEmployees()
}

// 添加员工
const handleAddEmployee = () => {
  dialogType.value = 'add'
  resetForm()
  dialogVisible.value = true
}

// 查看员工
const handleViewEmployee = (row) => {
  dialogType.value = 'view'
  
  // 克隆行数据，避免直接修改原始数据
  const rowData = { ...row }
  
  // 如果有日期字段，确保格式正确
  if (rowData.hire_date) {
    // 如果是ISO格式，转换为YYYY-MM-DD
    if (rowData.hire_date.includes('T')) {
      const date = new Date(rowData.hire_date)
      const year = date.getFullYear()
      const month = String(date.getMonth() + 1).padStart(2, '0')
      const day = String(date.getDate()).padStart(2, '0')
      rowData.hire_date = `${year}-${month}-${day}`
    }
  }
  
  Object.assign(employeeForm, rowData)
  employeeForm.department_id = row.department ? row.department.id : null
  dialogVisible.value = true
}

// 编辑员工
const handleEditEmployee = (row) => {
  dialogType.value = 'edit'
  
  // 克隆行数据，避免直接修改原始数据
  const rowData = { ...row }
  
  // 如果有日期字段，确保格式正确
  if (rowData.hire_date) {
    // 如果是ISO格式，转换为YYYY-MM-DD
    if (rowData.hire_date.includes('T')) {
      const date = new Date(rowData.hire_date)
      const year = date.getFullYear()
      const month = String(date.getMonth() + 1).padStart(2, '0')
      const day = String(date.getDate()).padStart(2, '0')
      rowData.hire_date = `${year}-${month}-${day}`
    }
  }
  
  Object.assign(employeeForm, rowData)
  employeeForm.department_id = row.department ? row.department.id : null
  dialogVisible.value = true
}

// 删除员工
const handleDeleteEmployee = (id) => {
  ElMessageBox.confirm('确定要删除该员工吗？此操作不可撤销', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(async () => {
    try {
      await employeeApi.deleteEmployee(id)
      ElMessage.success('删除员工成功')
      fetchEmployees()
      
      // 触发刷新事件
      eventBus.emit(EVENTS.REFRESH_ACTIVITIES);
      eventBus.emit(EVENTS.REFRESH_DASHBOARD);
    } catch (error) {
      console.error('Failed to delete employee:', error)
      ElMessage.error('删除员工失败')
    }
  }).catch(() => {})
}

// 重置表单
const resetForm = () => {
  if (employeeFormRef.value) {
    employeeFormRef.value.resetFields()
  }
  
  // 获取当前日期并格式化为YYYY-MM-DD
  const today = new Date()
  const year = today.getFullYear()
  const month = String(today.getMonth() + 1).padStart(2, '0')
  const day = String(today.getDate()).padStart(2, '0')
  const formattedDate = `${year}-${month}-${day}`
  
  Object.assign(employeeForm, {
    name: '',
    employee_id: '',
    email: '',
    phone: '',
    position: '',
    department_id: null,
    hire_date: formattedDate,
    address: ''
  })
}

// 提交表单
const submitForm = async () => {
  if (!employeeFormRef.value) return
  
  try {
    await employeeFormRef.value.validate()
    
    if (dialogType.value === 'add') {
      await employeeApi.createEmployee(employeeForm)
      ElMessage.success('添加员工成功')
    } else if (dialogType.value === 'edit') {
      await employeeApi.updateEmployee(employeeForm.id, employeeForm)
      ElMessage.success('更新员工成功')
    }
    
    dialogVisible.value = false
    fetchEmployees()
    
    // 触发刷新事件
    eventBus.emit(EVENTS.REFRESH_ACTIVITIES);
    eventBus.emit(EVENTS.REFRESH_DASHBOARD);
  } catch (error) {
    console.error('Form validation failed:', error)
  }
}

// 初始化
onMounted(async () => {
  await fetchEmployees()
  
  // 获取部门列表
  try {
    const response = await departmentApi.getDepartments()
    departments.value = response.data.departments
  } catch (error) {
    console.error('Failed to fetch departments:', error)
    ElMessage.error('获取部门列表失败')
  }
  
  // 检查是否有来自Dashboard的动作
  const dashboardAction = sessionStorage.getItem('dashboard_action')
  if (dashboardAction === 'add_employee') {
    // 清除action，避免刷新页面时重复触发
    sessionStorage.removeItem('dashboard_action')
    // 如果有权限，自动打开添加员工对话框
    if (hasPermission('employee:create')) {
      handleAddEmployee()
    } else {
      ElMessage.warning('您没有添加员工的权限')
    }
  }
})
</script>

<style scoped>
.employees-container {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.action-buttons {
  display: flex;
  gap: 10px;
}

.search-area {
  display: flex;
  margin-bottom: 20px;
  gap: 10px;
}

.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style> 