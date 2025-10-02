<template>
  <div class="layout-container" v-if="!loading">
    <!-- 侧边栏 -->
    <div class="sidebar" :class="{ collapsed: isCollapsed }">
      <div class="logo">
        <h3 v-if="!isCollapsed">企业管理系统</h3>
        <h3 v-else>EMS</h3>
      </div>
      <el-menu 
        :default-active="activeMenu" 
        :collapse="isCollapsed"
        background-color="#001529"
        text-color="#fff"
        active-text-color="#ffd04b"
        router
      >
        <el-menu-item index="/">
          <el-icon><el-icon-odometer /></el-icon>
          <span>首页</span>
        </el-menu-item>
        
        <el-sub-menu index="1" v-if="userStore.hasPermission('user:view')">
          <template #title>
            <el-icon><el-icon-user /></el-icon>
            <span>用户管理</span>
          </template>
          <el-menu-item index="/users">用户列表</el-menu-item>
          <el-menu-item index="/roles">角色管理</el-menu-item>
          <el-menu-item index="/permissions" v-if="userStore.hasPermission('permission:view')">权限管理</el-menu-item>
        </el-sub-menu>
        
        <el-sub-menu index="2" v-if="userStore.hasPermission('employee:view')">
          <template #title>
            <el-icon><el-icon-user-filled /></el-icon>
            <span>员工管理</span>
          </template>
          <el-menu-item index="/employees">员工列表</el-menu-item>
        </el-sub-menu>
        
        <el-sub-menu index="3" v-if="userStore.hasPermission('department:view')">
          <template #title>
            <el-icon><el-icon-office-building /></el-icon>
            <span>部门管理</span>
          </template>
          <el-menu-item index="/departments">部门列表</el-menu-item>
        </el-sub-menu>
        
        <el-menu-item index="/logs" v-if="userStore.hasPermission('log:view')">
          <el-icon><el-icon-document /></el-icon>
          <span>操作日志</span>
        </el-menu-item>
        
        <el-menu-item index="/profile">
          <el-icon><el-icon-setting /></el-icon>
          <span>个人中心</span>
        </el-menu-item>
      </el-menu>
    </div>
    
    <!-- 内容区域 -->
    <div class="main-container">
      <!-- 头部导航 -->
      <div class="header">
        <div class="left">
          <el-button type="text" @click="toggleSidebar">
            <el-icon v-if="isCollapsed"><el-icon-expand /></el-icon>
            <el-icon v-else><el-icon-fold /></el-icon>
          </el-button>
          <el-breadcrumb separator="/">
            <el-breadcrumb-item :to="{ path: '/' }">首页</el-breadcrumb-item>
            <el-breadcrumb-item>{{ currentMenu }}</el-breadcrumb-item>
          </el-breadcrumb>
        </div>
        <div class="right">
          <el-dropdown trigger="click" @command="handleCommand">
            <span class="user-info">
              {{ userStore.user?.username }}
              <el-icon><el-icon-caret-bottom /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="profile">个人中心</el-dropdown-item>
                <el-dropdown-item divided command="logout">退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </div>
      
      <!-- 主要内容 -->
      <div class="content">
        <router-view />
      </div>
    </div>
  </div>
  <div v-else class="loading-container">
    <el-loading :fullscreen="true" text="加载中..." />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessageBox } from 'element-plus'
import { useUserStore } from '../store/user'

const userStore = useUserStore()
const route = useRoute()
const router = useRouter()
const loading = ref(true)

// 侧边栏折叠状态
const isCollapsed = ref(false)

// 当前菜单
const activeMenu = computed(() => {
  return route.path
})

// 当前菜单标题
const currentMenu = computed(() => {
  return route.meta.title || '首页'
})

// 切换侧边栏
const toggleSidebar = () => {
  isCollapsed.value = !isCollapsed.value
}

// 下拉菜单命令处理
const handleCommand = (command: string) => {
  if (command === 'logout') {
    ElMessageBox.confirm('确定要退出登录吗?', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    }).then(() => {
      userStore.logout()
      router.push('/login')
    }).catch(() => {})
  } else if (command === 'profile') {
    router.push('/profile')
  }
}

// 在组件挂载时获取用户信息
onMounted(async () => {
  try {
    loading.value = true
    if (!userStore.user || !userStore.user.role) {
      await userStore.fetchCurrentUser()
    }
  } catch (error) {
    console.error('获取用户信息失败', error)
    // 如果获取用户信息失败，跳转到登录页
    router.push('/login')
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.layout-container {
  height: 100%;
  display: flex;
}

.sidebar {
  width: 220px;
  background-color: #001529;
  color: #fff;
  transition: width 0.3s;
  overflow: hidden;
}

.sidebar.collapsed {
  width: 64px;
}

.logo {
  height: 64px;
  display: flex;
  justify-content: center;
  align-items: center;
  color: #fff;
  font-size: 14px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
}

.main-container {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: auto;
}

.header {
  height: 64px;
  background-color: #fff;
  box-shadow: 0 1px 4px rgba(0, 21, 41, 0.08);
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 16px;
}

.left, .right {
  display: flex;
  align-items: center;
}

.content {
  flex: 1;
  padding: 16px;
  overflow: auto;
  background-color: #f0f2f5;
}

.user-info {
  cursor: pointer;
  display: flex;
  align-items: center;
}

.loading-container {
  height: 100%;
  width: 100%;
  display: flex;
  justify-content: center;
  align-items: center;
}
</style> 