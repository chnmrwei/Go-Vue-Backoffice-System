<template>
  <div class="roles-container">
    <el-card class="box-card">
      <template #header>
        <div class="card-header">
          <span>角色管理</span>
          <el-button type="primary" @click="handleAddRole" v-if="hasPermission('role:create')">添加角色</el-button>
        </div>
      </template>
      
      <!-- 搜索区域 -->
      <div class="search-area">
        <el-input v-model="searchName" placeholder="角色名称" clearable />
        <el-button type="primary" @click="fetchRoles">搜索</el-button>
        <el-button @click="resetSearch">重置</el-button>
      </div>
      
      <!-- 角色表格 -->
      <el-table :data="roles" style="width: 100%" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" label="角色名称" />
        <el-table-column prop="description" label="描述" />
        <el-table-column label="操作" width="300">
          <template #default="scope">
            <el-button size="small" @click="handleViewRole(scope.row)" v-if="hasPermission('role:view')">查看</el-button>
            <el-button size="small" type="primary" @click="handleEditRole(scope.row)" v-if="hasPermission('role:edit')">编辑</el-button>
            <el-button size="small" type="success" @click="handleManagePermissions(scope.row)" v-if="hasPermission('role:assignperm')">权限分配</el-button>
            <el-button size="small" type="danger" @click="handleDeleteRole(scope.row)" v-if="hasPermission('role:delete')">删除</el-button>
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
    
    <!-- 角色对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogType === 'add' ? '添加角色' : (dialogType === 'edit' ? '编辑角色' : '查看角色')"
      width="500px"
    >
      <el-form :model="roleForm" :rules="roleRules" ref="roleFormRef" label-width="100px">
        <el-form-item label="角色名称" prop="name">
          <el-input v-model="roleForm.name" :disabled="dialogType === 'view'" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="roleForm.description" type="textarea" :rows="3" :disabled="dialogType === 'view'" />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitForm" v-if="dialogType !== 'view'">确定</el-button>
        </span>
      </template>
    </el-dialog>
    
    <!-- 权限分配对话框 -->
    <el-dialog
      v-model="permissionDialogVisible"
      title="权限分配"
      width="600px"
    >
      <div v-loading="permissionsLoading">
        <el-tree
          ref="permTreeRef"
          :data="permissionsTree"
          show-checkbox
          node-key="id"
          :default-checked-keys="selectedPermissions"
          :props="{ label: 'name', children: 'children' }"
        />
      </div>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="permissionDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="savePermissions">保存</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { roleApi, permissionApi } from '../api'
import { useUserStore } from '../store/user'
import { eventBus, EVENTS } from '../utils/eventBus'
import axios from 'axios'

// 用户权限
const userStore = useUserStore()
const hasPermission = (permission: string) => userStore.hasPermission(permission)

// 角色列表数据
const roles = ref<any[]>([])
const loading = ref(false)
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

// 搜索条件
const searchName = ref('')

// 角色对话框控制
const dialogVisible = ref(false)
const dialogType = ref('add') // add, edit, view
const roleFormRef = ref()

// 权限对话框控制
const permissionDialogVisible = ref(false)
const permissionsLoading = ref(false)
const permissionsTree = ref<any[]>([])
const selectedPermissions = ref<number[]>([])
const currentRoleId = ref<number | null>(null)
const permTreeRef = ref(null)

// 角色表单
const roleForm = reactive({
  id: undefined as number | undefined,
  name: '',
  description: ''
})

// 表单验证规则
const roleRules = {
  name: [
    { required: true, message: '请输入角色名称', trigger: 'blur' },
    { min: 2, max: 50, message: '长度在 2 到 50 个字符', trigger: 'blur' }
  ],
  description: [
    { required: true, message: '请输入描述', trigger: 'blur' }
  ]
}

// 获取角色列表
const fetchRoles = async () => {
  loading.value = true
  try {
    const params = {
      page: currentPage.value,
      pageSize: pageSize.value,
      name: searchName.value || undefined
    }
    const response = await roleApi.getRoles(params)
    roles.value = response.data.roles
    total.value = response.data.total
  } catch (error) {
    console.error('Failed to fetch roles:', error)
    ElMessage.error('获取角色列表失败')
  } finally {
    loading.value = false
  }
}

// 获取权限树
const fetchPermissionsTree = async () => {
  permissionsLoading.value = true
  try {
    const response = await permissionApi.getPermissionsTree()
    permissionsTree.value = response.data
  } catch (error) {
    console.error('Failed to fetch permissions tree:', error)
    ElMessage.error('获取权限列表失败')
  } finally {
    permissionsLoading.value = false
  }
}

// 获取角色权限
const fetchRolePermissions = async (roleId: number) => {
  permissionsLoading.value = true
  try {
    const response = await roleApi.getRolePermissions(roleId)
    selectedPermissions.value = response.data.map((item: any) => item.id)
  } catch (error) {
    console.error('Failed to fetch role permissions:', error)
    ElMessage.error('获取角色权限失败')
  } finally {
    permissionsLoading.value = false
  }
}

// 分页变化
const handlePageChange = (page: number) => {
  currentPage.value = page
  fetchRoles()
}

// 重置搜索
const resetSearch = () => {
  searchName.value = ''
  currentPage.value = 1
  fetchRoles()
}

// 添加角色
const handleAddRole = () => {
  dialogType.value = 'add'
  resetRoleForm()
  dialogVisible.value = true
}

// 查看角色
const handleViewRole = (row: any) => {
  dialogType.value = 'view'
  Object.assign(roleForm, row)
  dialogVisible.value = true
}

// 编辑角色
const handleEditRole = (row: any) => {
  dialogType.value = 'edit'
  Object.assign(roleForm, row)
  dialogVisible.value = true
}

// 管理权限
const handleManagePermissions = async (row: any) => {
  currentRoleId.value = row.id
  
  try {
    // 首先获取权限树
    permissionsLoading.value = true
    
    // 打印API请求信息以调试
    console.log('Requesting permissions tree...')
    // 使用公共API路径
    const treeResponse = await axios.get('/api/permissions-tree')
    console.log('Permissions tree response:', treeResponse)
    
    permissionsTree.value = treeResponse.data || []
    
    // 获取当前角色的权限
    console.log(`Requesting role permissions for role ID: ${row.id}`)
    const permsResponse = await axios.get(`/api/roles/${row.id}/permissions`)
    console.log('Role permissions response:', permsResponse)
    
    // 更新选中的权限
    selectedPermissions.value = permsResponse.data.map((item: any) => item.id) || []
    
    // 打开对话框
    permissionDialogVisible.value = true
  } catch (error) {
    console.error('Failed to load permissions:', error)
    ElMessage.error('加载权限数据失败')
  } finally {
    permissionsLoading.value = false
  }
}

// 删除角色
const handleDeleteRole = (row: any) => {
  ElMessageBox.confirm('确定要删除该角色吗？', '警告', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(async () => {
    try {
      await roleApi.deleteRole(row.id)
      ElMessage.success('删除成功')
      fetchRoles()
      
      // 触发刷新事件
      eventBus.emit(EVENTS.REFRESH_ACTIVITIES)
      eventBus.emit(EVENTS.REFRESH_DASHBOARD)
    } catch (error) {
      console.error('Failed to delete role:', error)
      ElMessage.error('删除角色失败')
    }
  }).catch(() => {})
}

// 重置表单
const resetRoleForm = () => {
  roleForm.id = undefined
  roleForm.name = ''
  roleForm.description = ''
  if (roleFormRef.value) {
    roleFormRef.value.resetFields()
  }
}

// 提交表单
const submitForm = async () => {
  if (!roleFormRef.value) return
  
  roleFormRef.value.validate(async (valid: boolean) => {
    if (valid) {
      try {
        if (dialogType.value === 'add') {
          await roleApi.createRole(roleForm)
          ElMessage.success('添加成功')
        } else if (dialogType.value === 'edit') {
          await roleApi.updateRole(roleForm.id, roleForm)
          ElMessage.success('更新成功')
        }
        
        dialogVisible.value = false
        fetchRoles()
        
        // 触发刷新事件
        eventBus.emit(EVENTS.REFRESH_ACTIVITIES)
        eventBus.emit(EVENTS.REFRESH_DASHBOARD)
      } catch (error) {
        console.error('Form submission failed:', error)
        ElMessage.error('操作失败')
      }
    }
  })
}

// 保存权限
const savePermissions = async () => {
  if (currentRoleId.value === null) {
    ElMessage.warning('无法获取角色信息，请重试')
    return
  }
  
  try {
    // 从DOM中获取权限树，使用更可靠的querySelector和class选择器
    const treeContainer = document.querySelector('.el-dialog__body .el-tree') 
    if (!treeContainer) {
      console.error('Could not find tree element')
      ElMessage.warning('无法获取权限树组件，请重试')
      return
    }
    
    // 收集所有选中的节点（通过查找class为 is-checked 的节点）
    const checkedNodes = treeContainer.querySelectorAll('.el-checkbox.is-checked, .el-checkbox.is-indeterminate')
    const permissionIds: number[] = []
    
    // 遍历选中的节点，提取ID
    checkedNodes.forEach(node => {
      // 从节点的data-key属性或节点内的内容尝试获取ID
      const idNode = node.closest('.el-tree-node')
      if (idNode) {
        const id = idNode.getAttribute('data-key')
        if (id && !isNaN(Number(id)) && Number(id) > 0) {
          permissionIds.push(Number(id))
        }
      }
    })
    
    // 如果没有找到有效的权限ID，回退到使用已选中的权限列表
    if (permissionIds.length === 0) {
      console.warn('Could not extract permission IDs from DOM, using stored selected permissions')
      
      // 使用selectedPermissions中已保存的ID列表
      await roleApi.assignPermissions(currentRoleId.value, { 
        permissionIds: selectedPermissions.value 
      })
    } else {
      // 使用从DOM提取的ID列表
      await roleApi.assignPermissions(currentRoleId.value, { 
        permissionIds: permissionIds 
      })
    }
    
    ElMessage.success('权限分配成功')
    permissionDialogVisible.value = false
    
    // 触发刷新事件
    eventBus.emit(EVENTS.REFRESH_ACTIVITIES)
    eventBus.emit(EVENTS.REFRESH_DASHBOARD)
  } catch (error) {
    console.error('Failed to save permissions:', error)
    ElMessage.error('权限分配失败')
  }
}

// 初始化
onMounted(async () => {
  await fetchRoles()
  
  // 检查是否有来自Dashboard的动作
  const dashboardAction = sessionStorage.getItem('dashboard_action')
  if (dashboardAction === 'view_roles') {
    // 清除action，避免刷新页面时重复触发
    sessionStorage.removeItem('dashboard_action')
    // 角色列表已经加载，无需特殊操作
  }
})
</script>

<style scoped>
.roles-container {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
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