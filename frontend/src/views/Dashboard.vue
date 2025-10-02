<template>
  <div class="dashboard-container">
    <el-row :gutter="20">
      <!-- 统计卡片 -->
      <el-col :span="6" v-for="(card, index) in statisticsCards" :key="index">
        <el-card class="statistics-card" :body-style="{ padding: '20px' }">
          <div class="card-content">
            <div class="card-icon" :style="{ backgroundColor: card.color }">
              <el-icon><component :is="card.icon" /></el-icon>
            </div>
            <div class="card-info">
              <div class="card-title">{{ card.title }}</div>
              <div class="card-value">{{ card.value }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px">
      <!-- 欢迎卡片 -->
      <el-col :span="8">
        <el-card>
          <template #header>
            <div class="welcome-header">
              <span>欢迎回来</span>
            </div>
          </template>
          <div class="welcome-content">
            <div class="user-avatar">
              <el-avatar :size="80" src="https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png"></el-avatar>
            </div>
            <div class="user-info">
              <h3>{{ userStore.user?.username || '用户' }}</h3>
              <p>{{ userStore.user?.role?.name || '普通用户' }}</p>
              <p>上次登录: {{ formatDate(new Date()) }}</p>
            </div>
          </div>
        </el-card>
      </el-col>
      
      <!-- 系统公告 -->
      <el-col :span="16">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>系统公告</span>
            </div>
          </template>
          <div class="announcement-list">
            <div v-for="(item, index) in announcements" :key="index" class="announcement-item">
              <div class="announcement-title">{{ item.title }}</div>
              <div class="announcement-time">{{ item.time }}</div>
              <div class="announcement-content">{{ item.content }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px">
      <!-- 最近活动 -->
      <el-col :span="12">
        <RecentActivity />
      </el-col>
      
      <!-- 快速操作 -->
      <el-col :span="12">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>快速操作</span>
            </div>
          </template>
          <div class="quick-actions">
            <el-button v-for="(action, index) in quickActions" :key="index" type="primary" plain @click="handleQuickAction(action)">
              {{ action.name }}
            </el-button>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script>
import { ref, onMounted, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from '../store/user'
import { userApi, employeeApi, departmentApi, dashboardApi } from '../api'
import { ElMessage } from 'element-plus'
import RecentActivity from '../components/RecentActivity.vue'

export default {
  components: {
    RecentActivity
  },
  setup() {
    const userStore = useUserStore()
    const router = useRouter()

    // 统计数据
    const statisticsData = ref({
      users: 0,
      employees: 0,
      departments: 0,
      roles: 0
    })

    // 统计卡片
    const statisticsCards = ref([
      { title: '用户数量', value: 0, icon: 'el-icon-user', color: '#409EFF' },
      { title: '员工数量', value: 0, icon: 'el-icon-user-filled', color: '#67C23A' },
      { title: '部门数量', value: 0, icon: 'el-icon-office-building', color: '#E6A23C' },
      { title: '角色数量', value: 0, icon: 'el-icon-key', color: '#F56C6C' }
    ])

    // 系统公告
    const announcements = ref([
      { 
        title: '系统更新通知', 
        time: '2023-11-15', 
        content: '系统将于本周日凌晨2点至4点进行升级维护，请提前做好准备工作。' 
      },
      { 
        title: '新功能发布', 
        time: '2023-11-10', 
        content: '员工管理模块新增了批量导入功能，欢迎体验使用。' 
      }
    ])

    // 最近活动
    const recentActivities = ref([
      { content: '系统更新至1.2.0版本', time: '2023-11-15 10:00', type: 'primary' },
      { content: '张三加入公司', time: '2023-11-14 14:30', type: 'success' },
      { content: '新增开发部门', time: '2023-11-13 09:15', type: 'warning' },
      { content: '系统安全策略更新', time: '2023-11-12 16:45', type: 'danger' }
    ])

    // 快速操作
    const quickActions = ref([
      { 
        name: '添加用户', 
        path: '/users', 
        permission: 'user:view',  // 改为view权限，确保可以访问页面 
        action: 'add_user'
      },
      { 
        name: '添加员工', 
        path: '/employees', 
        permission: 'employee:view',  // 改为view权限，确保可以访问页面
        action: 'add_employee'
      },
      { 
        name: '添加部门', 
        path: '/departments', 
        permission: 'department:view',  // 改为view权限，确保可以访问页面
        action: 'add_department'
      },
      { 
        name: '查看角色', 
        path: '/roles', 
        permission: 'role:view',
        action: 'view_roles'
      }
    ])

    // 格式化日期
    const formatDate = (date) => {
      return date.toLocaleDateString() + ' ' + date.toLocaleTimeString()
    }

    // 快速操作处理
    const handleQuickAction = (action) => {
      console.log('点击了快速操作按钮:', action.name, '路径:', action.path, '权限:', action.permission);
      
      // 首先检查用户权限
      const hasPermission = userStore.hasPermission(action.permission);
      console.log('用户是否有权限访问页面:', hasPermission);
      
      if (hasPermission) {
        try {
          console.log('尝试导航到:', action.path);
          
          // 存储动作到sessionStorage，以便目标页面可以读取
          sessionStorage.setItem('dashboard_action', action.action);
          
          // 导航到目标页面
          router.push(action.path);
        } catch (error) {
          console.error('导航失败:', error);
          ElMessage.error('页面导航失败，请重试');
        }
      } else {
        console.warn('用户没有权限访问此页面:', action.permission);
        ElMessage.warning('您没有权限访问此页面');
      }
    }

    // 获取统计数据
    const fetchStatisticsData = async () => {
      try {
        // 调用API获取真实数据
        const response = await dashboardApi.getStatistics()
        
        if (response.data) {
          statisticsData.value = response.data
          
          // 更新卡片数据
          statisticsCards.value[0].value = statisticsData.value.users
          statisticsCards.value[1].value = statisticsData.value.employees
          statisticsCards.value[2].value = statisticsData.value.departments
          statisticsCards.value[3].value = statisticsData.value.roles
        }
      } catch (error) {
        console.error('获取统计数据失败:', error)
        ElMessage.error('获取统计数据失败，请刷新页面重试')
      }
    }

    // 初始化页面数据
    const initDashboard = async () => {
      try {
        // 确保用户数据已加载
        if (!userStore.user || !userStore.user.role) {
          await userStore.fetchCurrentUser()
        }
        
        // 获取统计数据
        await fetchStatisticsData()
      } catch (error) {
        console.error('初始化仪表盘失败:', error)
      }
    }

    onMounted(() => {
      initDashboard()
    })

    return {
      statisticsCards,
      announcements,
      recentActivities,
      quickActions,
      formatDate,
      handleQuickAction,
      userStore
    }
  }
}
</script>

<style scoped>
.dashboard-container {
  padding: 20px;
}

.statistics-card {
  margin-bottom: 20px;
}

.card-content {
  display: flex;
  align-items: center;
}

.card-icon {
  width: 60px;
  height: 60px;
  border-radius: 8px;
  display: flex;
  justify-content: center;
  align-items: center;
  margin-right: 15px;
  color: #fff;
  font-size: 24px;
}

.card-info {
  flex: 1;
}

.card-title {
  font-size: 14px;
  color: #909399;
  margin-bottom: 5px;
}

.card-value {
  font-size: 24px;
  font-weight: bold;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.welcome-content {
  display: flex;
  align-items: center;
}

.user-avatar {
  margin-right: 20px;
}

.user-info h3 {
  margin: 0 0 10px 0;
}

.user-info p {
  margin: 5px 0;
  color: #606266;
}

.announcement-item {
  padding: 10px 0;
  border-bottom: 1px solid #ebeef5;
}

.announcement-item:last-child {
  border-bottom: none;
}

.announcement-title {
  font-weight: bold;
  margin-bottom: 5px;
}

.announcement-time {
  font-size: 12px;
  color: #909399;
  margin-bottom: 5px;
}

.quick-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.activity-card {
  margin-bottom: 20px;
}

.activity-timeline {
  padding: 20px;
}
</style> 