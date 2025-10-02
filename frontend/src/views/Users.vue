<template>
  <div class="users-container">
    <el-card class="box-card">
      <template #header>
        <div class="card-header">
          <span>用户管理</span>
          <div class="action-buttons">
            <el-button type="success" @click="handleExportUsers" v-if="hasPermission('user:export')">导出用户</el-button>
            <el-button type="warning" @click="handleImportUsers" v-if="hasPermission('user:import')">导入用户</el-button>
            <el-button type="primary" @click="handleAddUser" v-if="hasPermission('user:create')">添加用户</el-button>
          </div>
        </div>
      </template>
      
      <!-- 搜索区域 -->
      <div class="search-area">
        <el-input v-model="searchUsername" placeholder="用户名" clearable />
        <el-select v-model="searchRoleId" placeholder="角色" clearable>
          <el-option v-for="role in roles" :key="role.id" :label="role.name" :value="role.id" />
        </el-select>
        <el-button type="primary" @click="fetchUsers">搜索</el-button>
        <el-button @click="resetSearch">重置</el-button>
      </div>
      
      <!-- 用户表格 -->
      <el-table :data="users" style="width: 100%" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="username" label="用户名" />
        <el-table-column prop="email" label="邮箱" />
        <el-table-column prop="phone" label="电话" />
        <el-table-column prop="role.name" label="角色" />
        <el-table-column label="操作" width="250">
          <template #default="scope">
            <el-button size="small" @click="handleViewUser(scope.row)" v-if="hasPermission('user:view')">查看</el-button>
            <el-button size="small" type="primary" @click="handleEditUser(scope.row)" v-if="hasPermission('user:edit')">编辑</el-button>
            <el-button size="small" type="danger" @click="handleDeleteUser(scope.row)" v-if="hasPermission('user:delete')">删除</el-button>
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
    
    <!-- 用户对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogType === 'add' ? '添加用户' : (dialogType === 'edit' ? '编辑用户' : '查看用户')"
      width="500px"
    >
      <el-form :model="userForm" :rules="userRules" ref="userFormRef" label-width="100px">
        <el-form-item label="用户名" prop="username">
          <el-input v-model="userForm.username" :disabled="dialogType === 'view'" />
        </el-form-item>
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="userForm.email" :disabled="dialogType === 'view'" />
        </el-form-item>
        <el-form-item label="电话" prop="phone">
          <el-input v-model="userForm.phone" :disabled="dialogType === 'view'" />
        </el-form-item>
        <el-form-item label="角色" prop="role_id">
          <el-select v-model="userForm.role_id" placeholder="请选择角色" :disabled="dialogType === 'view'">
            <el-option v-for="role in roles" :key="role.id" :label="role.name" :value="role.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="密码" prop="password" v-if="dialogType === 'add'">
          <el-input v-model="userForm.password" type="password" />
        </el-form-item>
        <el-form-item label="确认密码" prop="confirmPassword" v-if="dialogType === 'add'">
          <el-input v-model="userForm.confirmPassword" type="password" />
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

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import { ElMessage, ElMessageBox } from 'element-plus'
import { userApi, roleApi } from '../api'
import { useUserStore } from '../store/user'

// Define interfaces for our data structures
interface User {
  id?: number;
  username: string;
  email: string;
  phone: string;
  role_id?: number;
  password?: string;
  confirmPassword?: string;
  roleName?: string;
  createdAt?: string;
}

interface Role {
  id: number;
  name: string;
  [key: string]: any; // For other properties
}

// 用户权限
const userStore = useUserStore()
const hasPermission = (permission: string) => userStore.hasPermission(permission)

// 用户列表数据
const users = ref<User[]>([])
const roles = ref<Role[]>([])
const loading = ref(false)
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

// 搜索条件
const searchUsername = ref('')
const searchRoleId = ref('')

// 对话框控制
const dialogVisible = ref(false)
const dialogType = ref('add') // add, edit, view
const userFormRef = ref<FormInstance>()

// 用户表单
const userForm = reactive({
  id: undefined as number | undefined,
  username: '',
  email: '',
  phone: '',
  role_id: undefined as number | undefined,
  password: '',
  confirmPassword: ''
})

// 表单验证规则
const userRules = reactive<FormRules>({
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 50, message: '长度在 3 到 50 个字符', trigger: 'blur' }
  ],
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱地址', trigger: 'blur' }
  ],
  role_id: [
    { required: true, message: '请选择角色', trigger: 'change' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur', validator: (rule: any, value: string, callback: any) => {
      if (dialogType.value === 'add' && !value) {
        callback(new Error('请输入密码'))
      } else {
        callback()
      }
    }},
    { min: 6, message: '密码长度不能小于6个字符', trigger: 'blur' }
  ],
  confirmPassword: [
    { required: true, message: '请确认密码', trigger: 'blur', validator: (rule: any, value: string, callback: any) => {
      if (dialogType.value === 'add' && !value) {
        callback(new Error('请确认密码'))
      } else if (value !== userForm.password) {
        callback(new Error('两次输入密码不一致'))
      } else {
        callback()
      }
    }}
  ]
})

// 获取用户列表
const fetchUsers = async () => {
  loading.value = true
  try {
    const params = {
      page: currentPage.value,
      pageSize: pageSize.value,
      username: searchUsername.value || undefined,
      role_id: searchRoleId.value || undefined
    }
    const response = await userApi.getUsers(params)
    users.value = response.data.users
    total.value = response.data.total
  } catch (error) {
    console.error('Failed to fetch users:', error)
    ElMessage.error('获取用户列表失败')
  } finally {
    loading.value = false
  }
}

// 获取角色列表
const fetchRoles = async () => {
  try {
    const response = await roleApi.getRoles({ pageSize: 100 })
    roles.value = response.data.roles
  } catch (error) {
    console.error('Failed to fetch roles:', error)
    ElMessage.error('获取角色列表失败')
  }
}

// 分页变化
const handlePageChange = (page: number) => {
  currentPage.value = page
  fetchUsers()
}

// 重置搜索
const resetSearch = () => {
  searchUsername.value = ''
  searchRoleId.value = ''
  currentPage.value = 1
  fetchUsers()
}

// 添加用户
const handleAddUser = () => {
  dialogType.value = 'add'
  resetForm()
  dialogVisible.value = true
}

// 查看用户
const handleViewUser = (row: User) => {
  if (row.id) {
    userForm.id = row.id;
    userForm.username = row.username;
    userForm.email = row.email;
    userForm.phone = row.phone;
    userForm.role_id = row.role_id;
    dialogVisible.value = true;
    dialogType.value = 'view';
  }
};

// 编辑用户
const handleEditUser = (row: User) => {
  if (row.id) {
    userForm.id = row.id;
    userForm.username = row.username;
    userForm.email = row.email;
    userForm.phone = row.phone;
    userForm.role_id = row.role_id;
    dialogVisible.value = true;
    dialogType.value = 'edit';
  }
};

// 删除用户
const handleDeleteUser = (row: User) => {
  if (!row.id) return;
  
  ElMessageBox.confirm('确定要删除该用户吗？', '警告', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  })
    .then(async () => {
      try {
        await userApi.deleteUser(row.id as number)
        ElMessage.success('删除成功')
        fetchUsers()
      } catch (error) {
        console.error('删除用户失败:', error)
        ElMessage.error('删除失败')
      }
    })
    .catch(() => {
      ElMessage.info('已取消删除')
    })
}

// 重置表单
const resetForm = () => {
  if (userFormRef.value) {
    userFormRef.value.resetFields()
  }
  userForm.id = undefined
  userForm.username = ''
  userForm.email = ''
  userForm.phone = ''
  userForm.role_id = undefined
  userForm.password = ''
  userForm.confirmPassword = ''
}

// 提交表单
const submitForm = async () => {
  if (!userFormRef.value) return
  
  await userFormRef.value.validate(async (valid) => {
    if (valid) {
      try {
        loading.value = true
        const userData = { ...userForm } as Partial<User>
        
        // Remove confirmPassword before submitting
        if (userData.confirmPassword !== undefined) {
          delete userData.confirmPassword
        }
        
        if (dialogType.value === 'edit') {
          if (!userData.password) {
            // If editing and password is empty, don't send it
            if (userData.password !== undefined) {
              delete userData.password
            }
          }
          if (userData.id) {
            await userApi.updateUser(userData.id, userData)
            ElMessage.success('更新成功')
          }
        } else {
          await userApi.register(userData)
          ElMessage.success('创建成功')
        }
        dialogVisible.value = false
        fetchUsers()
      } catch (error) {
        console.error(dialogType.value === 'edit' ? '更新用户失败:' : '创建用户失败:', error)
        ElMessage.error(dialogType.value === 'edit' ? '更新失败' : '创建失败')
      } finally {
        loading.value = false
      }
    }
  })
}

// 导出用户
const handleExportUsers = async () => {
  try {
    const response = await userApi.exportUsers()
    const url = window.URL.createObjectURL(new Blob([response.data]))
    const link = document.createElement('a')
    link.href = url
    link.setAttribute('download', '用户列表.xlsx')
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
  } catch (error) {
    console.error('Export failed:', error)
    ElMessage.error('导出用户失败')
  }
}

// 导入用户
const handleImportUsers = () => {
  const input = document.createElement('input')
  input.type = 'file'
  input.accept = '.xlsx, .xls'
  input.onchange = async (event) => {
    const target = event.target as HTMLInputElement
    if (target.files && target.files.length > 0) {
      const file = target.files[0]
      try {
        loading.value = true
        await userApi.importUsers(file)
        ElMessage.success('导入用户成功')
        fetchUsers()
      } catch (error) {
        console.error('Import failed:', error)
        ElMessage.error('导入用户失败')
      } finally {
        loading.value = false
      }
    }
  }
  input.click()
}

// 初始化
onMounted(() => {
  fetchUsers()
  fetchRoles()
  
  // 检查是否有来自Dashboard的动作
  const dashboardAction = sessionStorage.getItem('dashboard_action')
  if (dashboardAction === 'add_user') {
    // 清除action，避免刷新页面时重复触发
    sessionStorage.removeItem('dashboard_action')
    // 如果有权限，自动打开添加用户对话框
    if (hasPermission('user:create')) {
      handleAddUser()
    } else {
      ElMessage.warning('您没有添加用户的权限')
    }
  }
})
</script>

<style scoped>
.users-container {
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