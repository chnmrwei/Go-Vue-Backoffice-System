<template>
  <div class="departments-container">
    <el-card class="box-card">
      <template #header>
        <div class="card-header">
          <span>部门管理</span>
          <div class="action-buttons">
            <el-button type="primary" @click="handleAddDepartment" v-if="hasPermission('department:create')">添加部门</el-button>
          </div>
        </div>
      </template>
      
      <!-- 搜索区域 -->
      <div class="search-area">
        <el-input v-model="searchName" placeholder="部门名称" clearable />
        <el-button type="primary" @click="fetchDepartments">搜索</el-button>
        <el-button @click="resetSearch">重置</el-button>
      </div>
      
      <!-- 部门表格 -->
      <el-table
        :data="departments"
        style="width: 100%"
        v-loading="loading"
        row-key="id"
        default-expand-all
        :tree-props="{ children: 'children', hasChildren: 'hasChildren' }"
      >
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" label="部门名称" width="220" />
        <el-table-column prop="level" label="层级" width="80" />
        <el-table-column prop="sort_order" label="排序" width="80" />
        <el-table-column prop="description" label="描述" />
        <el-table-column prop="created_at" label="创建时间" width="180" />
        <el-table-column label="操作" width="200">
          <template #default="scope">
            <el-button size="small" @click="handleAddSubDepartment(scope.row)" v-if="hasPermission('department:create')">添加子部门</el-button>
            <el-button size="small" type="primary" @click="handleEditDepartment(scope.row)" v-if="hasPermission('department:edit')">编辑</el-button>
            <el-button size="small" type="danger" @click="handleDeleteDepartment(scope.row.id)" v-if="hasPermission('department:delete')">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
    
    <!-- 部门表单对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogTitle"
      width="500px"
      @close="handleDialogClose"
      :close-on-click-modal="false"
      :destroy-on-close="true"
    >
      <el-form 
        :model="departmentForm" 
        :rules="formRules"
        ref="departmentFormRef"
        label-width="100px"
      >
        <el-form-item label="名称" prop="name">
          <el-input v-model="departmentForm.name" />
        </el-form-item>
        <el-form-item label="上级部门" prop="parent_id" v-if="dialogType !== 'edit-root'">
          <el-select v-model="departmentForm.parent_id" placeholder="请选择上级部门" filterable>
            <el-option label="无" :value="0" />
            <el-option
              v-for="item in departmentOptions"
              :key="item.id"
              :label="item.name"
              :value="item.id"
              :disabled="dialogType === 'add-sub' || (dialogType === 'edit' && item.id === departmentForm.id)"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="排序" prop="sort_order">
          <el-input-number v-model="departmentForm.sort_order" :min="1" :max="999" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="departmentForm.description" type="textarea" />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="handleDialogClose">取消</el-button>
          <el-button type="primary" @click="submitForm">确定</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useUserStore } from '../store/user'
import { departmentApi } from '../api'
import { eventBus, EVENTS } from '../utils/eventBus'
import axios from 'axios'

// 用户权限
const userStore = useUserStore()
const hasPermission = (permission) => userStore.hasPermission(permission)

// 部门列表数据
const departments = ref([])
const departmentOptions = ref([])
const loading = ref(false)

// 搜索条件
const searchName = ref('')

// 对话框控制
const dialogVisible = ref(false)
const dialogType = ref('add') // add, add-sub, edit, edit-root
const departmentFormRef = ref(null)

// 对话框标题
const dialogTitle = computed(() => {
  switch (dialogType.value) {
    case 'add':
      return '添加部门'
    case 'add-sub':
      return '添加子部门'
    case 'edit':
    case 'edit-root':
      return '编辑部门'
    default:
      return '部门信息'
  }
})

// 部门表单
const departmentForm = reactive({
  id: undefined,
  name: '',
  parent_id: 0,
  sort_order: 1,
  description: ''
})

// 表单验证规则
const formRules = {
  name: [
    { required: true, message: '请输入部门名称', trigger: 'blur' },
    { min: 2, max: 50, message: '长度在 2 到 50 个字符', trigger: 'blur' },
    { 
      validator: (rule, value, callback) => {
        if (value && (value.includes('666') || /^\d+$/.test(value))) {
          callback(new Error('部门名称不能仅包含数字或特殊数字组合'));
        } else {
          callback();
        }
      }, 
      trigger: 'blur' 
    }
  ],
  sort_order: [
    { required: true, message: '请输入排序号', trigger: 'blur' }
  ],
  description: [
    { max: 200, message: '描述不能超过200个字符', trigger: 'blur' }
  ]
}

// 获取部门列表
const fetchDepartments = async () => {
  loading.value = true
  try {
    const params = {
      name: searchName.value
    }
    
    console.log('Fetching department tree...')
    const response = await departmentApi.getDepartmentTree()
    console.log('Department tree response:', response.data)
    departments.value = response.data.departments || []
    
    // 获取扁平化的部门列表用于选项
    console.log('Fetching departments flat list...')
    const flattenDepartments = await departmentApi.getDepartments()
    console.log('Department flat list response:', flattenDepartments.data)
    departmentOptions.value = flattenDepartments.data.departments || []
  } catch (error) {
    console.error('Failed to fetch departments:', error)
    ElMessage.error('获取部门列表失败')
  } finally {
    loading.value = false
  }
}

// 重置搜索
const resetSearch = () => {
  searchName.value = ''
  fetchDepartments()
}

// 添加部门
const handleAddDepartment = () => {
  dialogType.value = 'add'
  resetForm()
  // 明确设置parentId为0（表示根部门）
  departmentForm.parent_id = 0
  dialogVisible.value = true
  console.log('打开新增部门对话框，当前表单：', JSON.stringify(departmentForm))
}

// 添加子部门
const handleAddSubDepartment = (row) => {
  dialogType.value = 'add-sub'
  resetForm()
  departmentForm.parent_id = row.id
  dialogVisible.value = true
}

// 编辑部门
const handleEditDepartment = (row) => {
  dialogType.value = row.parent_id === 0 ? 'edit-root' : 'edit'
  resetForm()
  Object.assign(departmentForm, row)
  dialogVisible.value = true
}

// 删除部门
const handleDeleteDepartment = (id) => {
  ElMessageBox.confirm('确定要删除该部门吗？此操作不可撤销，子部门也将被删除', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(async () => {
    try {
      await departmentApi.deleteDepartment(id)
      ElMessage.success('删除部门成功')
      fetchDepartments()
      
      // 触发刷新事件
      eventBus.emit(EVENTS.REFRESH_ACTIVITIES);
      eventBus.emit(EVENTS.REFRESH_DASHBOARD);
    } catch (error) {
      console.error('Failed to delete department:', error)
      if (error.response && error.response.data && error.response.data.error) {
        ElMessage.error(error.response.data.error)
      } else {
        ElMessage.error('删除部门失败')
      }
    }
  }).catch(() => {})
}

// 重置表单
const resetForm = () => {
  if (departmentFormRef.value) {
    departmentFormRef.value.resetFields()
  }
  Object.assign(departmentForm, {
    id: undefined,
    name: '',
    parent_id: 0,
    sort_order: 1,
    description: ''
  })
}

// 提交表单
const submitForm = async () => {
  if (!departmentFormRef.value) return
  
  try {
    // 验证表单
    await departmentFormRef.value.validate()
    
    // 创建简单的请求对象
    const requestData = {
      name: departmentForm.name.trim(),
      description: departmentForm.description.trim(),
      // 如果是根部门，传null
      parent_id: departmentForm.parent_id === 0 ? null : departmentForm.parent_id
    }
    
    console.log('准备提交部门数据:', JSON.stringify(requestData))
    
    try {
      // 添加部门
      if (dialogType.value.startsWith('add')) {
        console.log('发送创建部门请求...')
        
        // 获取认证token
        const token = localStorage.getItem('token')
        
        // 发送请求
        const response = await fetch('/api/departments', {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
            'Authorization': token ? `Bearer ${token}` : ''
          },
          body: JSON.stringify(requestData)
        })
        
        // 检查响应状态
        if (!response.ok) {
          const errorData = await response.json()
          throw new Error(errorData.error || `服务器错误: ${response.status}`)
        }
        
        const data = await response.json()
        console.log('创建部门响应:', data)
        
        ElMessage.success('添加部门成功')
        dialogVisible.value = false
        
        // 刷新数据
        await fetchDepartments()
        
        // 触发刷新事件
        eventBus.emit(EVENTS.REFRESH_ACTIVITIES)
        eventBus.emit(EVENTS.REFRESH_DASHBOARD)
      } 
      // 编辑部门
      else if (dialogType.value.startsWith('edit')) {
        // 确保有ID
        if (!departmentForm.id) {
          throw new Error('更新部门时缺少ID')
        }
        
        console.log('发送更新部门请求...')
        
        // 获取认证token
        const token = localStorage.getItem('token')
        
        // 发送请求
        const response = await fetch(`/api/departments/${departmentForm.id}`, {
          method: 'PUT',
          headers: {
            'Content-Type': 'application/json',
            'Authorization': token ? `Bearer ${token}` : ''
          },
          body: JSON.stringify(requestData)
        })
        
        // 检查响应状态
        if (!response.ok) {
          const errorData = await response.json()
          throw new Error(errorData.error || `服务器错误: ${response.status}`)
        }
        
        const data = await response.json()
        console.log('更新部门响应:', data)
        
        ElMessage.success('更新部门成功')
        dialogVisible.value = false
        
        // 刷新数据
        await fetchDepartments()
        
        // 触发刷新事件
        eventBus.emit(EVENTS.REFRESH_ACTIVITIES)
        eventBus.emit(EVENTS.REFRESH_DASHBOARD)
      }
    } catch (error) {
      console.error('操作失败:', error)
      ElMessage.error(error.message || '操作失败，请重试')
    }
  } catch (error) {
    console.error('表单验证失败:', error)
    ElMessage.error('表单验证失败，请检查填写的数据')
  }
}

// 修改对话框关闭事件处理
const handleDialogClose = () => {
  console.log('Dialog close triggered')
  dialogVisible.value = false
  resetForm()
}

// 初始化
onMounted(async () => {
  await fetchDepartments()
  
  // 检查是否有来自Dashboard的动作
  const dashboardAction = sessionStorage.getItem('dashboard_action')
  if (dashboardAction === 'add_department') {
    // 清除action，避免刷新页面时重复触发
    sessionStorage.removeItem('dashboard_action')
    // 如果有权限，自动打开添加部门对话框
    if (hasPermission('department:create')) {
      handleAddDepartment()
    } else {
      ElMessage.warning('您没有添加部门的权限')
    }
  }
})
</script>

<style scoped>
.departments-container {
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
</style> 