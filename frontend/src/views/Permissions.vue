<template>
  <div class="permissions-container">
    <el-card class="box-card">
      <template #header>
        <div class="card-header">
          <span>权限管理</span>
          <div class="action-buttons">
            <el-button type="primary" @click="handleAddPermission" v-if="hasPermission('permission:create')">添加权限</el-button>
          </div>
        </div>
      </template>
      
      <!-- 搜索区域 -->
      <div class="search-area">
        <el-input v-model="searchName" placeholder="权限名称" clearable />
        <el-input v-model="searchCode" placeholder="权限代码" clearable />
        <el-button type="primary" @click="fetchPermissions">搜索</el-button>
        <el-button @click="resetSearch">重置</el-button>
      </div>
      
      <!-- 权限列表 -->
      <el-table :data="permissions" style="width: 100%" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" label="权限名称" width="150" />
        <el-table-column prop="code" label="权限代码" width="150" />
        <el-table-column prop="description" label="描述" />
        <el-table-column prop="created_at" label="创建时间" width="180" />
        <el-table-column label="操作" width="180">
          <template #default="scope">
            <el-button size="small" type="primary" @click="handleEditPermission(scope.row)" v-if="hasPermission('permission:edit')">编辑</el-button>
            <el-button size="small" type="danger" @click="handleDeletePermission(scope.row.id)" v-if="hasPermission('permission:delete')">删除</el-button>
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
    
    <!-- 权限表单对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogType === 'add' ? '添加权限' : '编辑权限'"
      width="500px"
    >
      <el-form 
        :model="permissionForm" 
        :rules="formRules" 
        ref="permissionFormRef"
        label-width="100px"
      >
        <el-form-item label="权限名称" prop="name">
          <el-input v-model="permissionForm.name" />
        </el-form-item>
        <el-form-item label="权限代码" prop="code">
          <el-input v-model="permissionForm.code" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="permissionForm.description" type="textarea" />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitForm">确定</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useUserStore } from '../store/user'
import axios from 'axios'

// 用户权限
const userStore = useUserStore()
const hasPermission = (permission) => userStore.hasPermission(permission)

// 权限API
const permissionApi = {
  getPermissions: (params) => {
    return axios.get('/api/permissions', { params })
  },
  createPermission: (data) => {
    return axios.post('/api/permissions', data)
  },
  updatePermission: (id, data) => {
    return axios.put(`/api/permissions/${id}`, data)
  },
  deletePermission: (id) => {
    return axios.delete(`/api/permissions/${id}`)
  }
}

// 权限列表数据
const permissions = ref([])
const loading = ref(false)
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

// 搜索条件
const searchName = ref('')
const searchCode = ref('')

// 对话框控制
const dialogVisible = ref(false)
const dialogType = ref('add') // add, edit
const permissionFormRef = ref(null)

// 权限表单
const permissionForm = reactive({
  id: undefined,
  name: '',
  code: '',
  description: ''
})

// 表单验证规则
const formRules = {
  name: [
    { required: true, message: '请输入权限名称', trigger: 'blur' },
    { min: 2, max: 50, message: '长度在 2 到 50 个字符', trigger: 'blur' }
  ],
  code: [
    { required: true, message: '请输入权限代码', trigger: 'blur' },
    { pattern: /^[a-z]+:[a-z]+$/, message: '格式为：模块:操作，例如：user:create', trigger: 'blur' }
  ]
}

// 获取权限列表
const fetchPermissions = async () => {
  loading.value = true
  try {
    const params = {
      page: currentPage.value,
      pageSize: pageSize.value,
      name: searchName.value,
      code: searchCode.value
    }
    
    const response = await permissionApi.getPermissions(params)
    permissions.value = response.data.permissions || []
    total.value = response.data.total || 0
  } catch (error) {
    console.error('Failed to fetch permissions:', error)
    ElMessage.error('获取权限列表失败')
  } finally {
    loading.value = false
  }
}

// 分页变化
const handlePageChange = (page) => {
  currentPage.value = page
  fetchPermissions()
}

// 重置搜索
const resetSearch = () => {
  searchName.value = ''
  searchCode.value = ''
  currentPage.value = 1
  fetchPermissions()
}

// 添加权限
const handleAddPermission = () => {
  dialogType.value = 'add'
  resetForm()
  dialogVisible.value = true
}

// 编辑权限
const handleEditPermission = (row) => {
  dialogType.value = 'edit'
  Object.assign(permissionForm, row)
  dialogVisible.value = true
}

// 删除权限
const handleDeletePermission = (id) => {
  ElMessageBox.confirm('确定要删除该权限吗？此操作不可撤销', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(async () => {
    try {
      await permissionApi.deletePermission(id)
      ElMessage.success('删除权限成功')
      fetchPermissions()
    } catch (error) {
      console.error('Failed to delete permission:', error)
      if (error.response && error.response.data && error.response.data.error) {
        ElMessage.error(error.response.data.error)
      } else {
        ElMessage.error('删除权限失败')
      }
    }
  }).catch(() => {})
}

// 重置表单
const resetForm = () => {
  if (permissionFormRef.value) {
    permissionFormRef.value.resetFields()
  }
  Object.assign(permissionForm, {
    id: undefined,
    name: '',
    code: '',
    description: ''
  })
}

// 提交表单
const submitForm = async () => {
  if (!permissionFormRef.value) return
  
  try {
    await permissionFormRef.value.validate()
    
    if (dialogType.value === 'add') {
      await permissionApi.createPermission(permissionForm)
      ElMessage.success('添加权限成功')
    } else if (dialogType.value === 'edit' && permissionForm.id !== undefined) {
      await permissionApi.updatePermission(permissionForm.id, permissionForm)
      ElMessage.success('更新权限成功')
    }
    
    dialogVisible.value = false
    fetchPermissions()
  } catch (error) {
    console.error('Form validation failed:', error)
  }
}

// 初始化
onMounted(() => {
  fetchPermissions()
})
</script>

<style scoped>
.permissions-container {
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