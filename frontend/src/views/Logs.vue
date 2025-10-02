<template>
  <div class="logs-container">
    <el-card class="box-card">
      <template #header>
        <div class="card-header">
          <span>操作日志</span>
        </div>
      </template>
      
      <!-- 搜索区域 -->
      <div class="search-area">
        <el-date-picker
          v-model="dateRange"
          type="daterange"
          range-separator="至"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
          value-format="YYYY-MM-DD"
          :shortcuts="dateShortcuts"
        />
        <el-input v-model="searchUsername" placeholder="用户名" clearable />
        <el-select v-model="searchModule" placeholder="模块" clearable>
          <el-option label="用户管理" value="用户管理" />
          <el-option label="角色管理" value="角色管理" />
          <el-option label="权限管理" value="权限管理" />
          <el-option label="部门管理" value="部门管理" />
          <el-option label="员工管理" value="员工管理" />
        </el-select>
        <el-select v-model="searchOperation" placeholder="操作类型" clearable>
          <el-option label="查询列表" value="查询列表" />
          <el-option label="查询详情" value="查询详情" />
          <el-option label="创建" value="创建" />
          <el-option label="更新" value="更新" />
          <el-option label="删除" value="删除" />
        </el-select>
        <el-button type="primary" @click="fetchLogs">搜索</el-button>
        <el-button @click="resetSearch">重置</el-button>
      </div>
      
      <!-- 日志表格 -->
      <el-table :data="logs" style="width: 100%" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="username" label="用户名" width="120" />
        <el-table-column prop="module" label="模块" width="120" />
        <el-table-column prop="operation" label="操作类型" width="120" />
        <el-table-column prop="method" label="请求方法" width="100" />
        <el-table-column prop="path" label="请求路径" show-overflow-tooltip />
        <el-table-column prop="ip" label="IP地址" width="140" />
        <el-table-column prop="status" label="状态码" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.status >= 200 && scope.row.status < 300 ? 'success' : 'danger'">
              {{ scope.row.status }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="操作时间" width="180" />
        <el-table-column label="操作" width="100">
          <template #default="scope">
            <el-button size="small" @click="handleViewDetail(scope.row)" v-if="hasPermission('log:view')">详情</el-button>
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
    
    <!-- 日志详情对话框 -->
    <el-dialog
      v-model="dialogVisible"
      title="操作日志详情"
      width="800px"
    >
      <el-descriptions :column="2" border>
        <el-descriptions-item label="ID">{{ currentLog.id }}</el-descriptions-item>
        <el-descriptions-item label="用户名">{{ currentLog.username }}</el-descriptions-item>
        <el-descriptions-item label="模块">{{ currentLog.module }}</el-descriptions-item>
        <el-descriptions-item label="操作类型">{{ currentLog.operation }}</el-descriptions-item>
        <el-descriptions-item label="请求方法">{{ currentLog.method }}</el-descriptions-item>
        <el-descriptions-item label="请求路径">{{ currentLog.path }}</el-descriptions-item>
        <el-descriptions-item label="状态码">{{ currentLog.status }}</el-descriptions-item>
        <el-descriptions-item label="IP地址">{{ currentLog.ip }}</el-descriptions-item>
        <el-descriptions-item label="操作时间">{{ currentLog.created_at }}</el-descriptions-item>
        <el-descriptions-item label="用户代理" :span="2">{{ currentLog.user_agent }}</el-descriptions-item>
        <el-descriptions-item label="请求参数" :span="2">
          <pre>{{ formatJson(currentLog.request_body) }}</pre>
        </el-descriptions-item>
        <el-descriptions-item label="响应结果" :span="2">
          <pre>{{ formatJson(currentLog.response) }}</pre>
        </el-descriptions-item>
      </el-descriptions>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { useUserStore } from '../store/user'
import axios from 'axios'

// 用户权限
const userStore = useUserStore()
const hasPermission = (permission: string) => userStore.hasPermission(permission)

// 操作日志API
const logApi = {
  getLogs: (params?: any) => {
    return axios.get('/api/logs', { params })
  }
}

// 日志列表数据
const logs = ref<any[]>([])
const loading = ref(false)
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

// 搜索条件
const searchUsername = ref('')
const searchModule = ref('')
const searchOperation = ref('')
const dateRange = ref<string[]>([])

// 日期快捷选项
const dateShortcuts = [
  {
    text: '最近一周',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setTime(start.getTime() - 3600 * 1000 * 24 * 7)
      return [start, end]
    },
  },
  {
    text: '最近一个月',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setTime(start.getTime() - 3600 * 1000 * 24 * 30)
      return [start, end]
    },
  },
  {
    text: '最近三个月',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setTime(start.getTime() - 3600 * 1000 * 24 * 90)
      return [start, end]
    },
  },
]

// 对话框控制
const dialogVisible = ref(false)
const currentLog = ref<any>({})

// 获取日志列表
const fetchLogs = async () => {
  loading.value = true
  try {
    const params: any = {
      page: currentPage.value,
      pageSize: pageSize.value,
    }
    
    if (searchUsername.value) {
      params.username = searchUsername.value
    }
    
    if (searchModule.value) {
      params.module = searchModule.value
    }
    
    if (searchOperation.value) {
      params.operation = searchOperation.value
    }
    
    if (dateRange.value && dateRange.value.length === 2) {
      params.startDate = dateRange.value[0]
      params.endDate = dateRange.value[1]
    }
    
    const response = await logApi.getLogs(params)
    logs.value = response.data.logs
    total.value = response.data.total
  } catch (error) {
    console.error('Failed to fetch logs:', error)
    ElMessage.error('获取操作日志失败')
  } finally {
    loading.value = false
  }
}

// 分页变化
const handlePageChange = (page: number) => {
  currentPage.value = page
  fetchLogs()
}

// 重置搜索
const resetSearch = () => {
  searchUsername.value = ''
  searchModule.value = ''
  searchOperation.value = ''
  dateRange.value = []
  currentPage.value = 1
  fetchLogs()
}

// 查看日志详情
const handleViewDetail = (row: any) => {
  currentLog.value = row
  dialogVisible.value = true
}

// 格式化JSON
const formatJson = (json: string) => {
  try {
    if (!json) return ''
    const parsed = JSON.parse(json)
    return JSON.stringify(parsed, null, 2)
  } catch (e) {
    return json
  }
}

// 初始化
onMounted(() => {
  fetchLogs()
})
</script>

<style scoped>
.logs-container {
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
  flex-wrap: wrap;
}

.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

pre {
  background-color: #f8f8f8;
  padding: 10px;
  border-radius: 4px;
  overflow: auto;
  max-height: 200px;
  font-family: monospace;
  margin: 0;
}
</style> 