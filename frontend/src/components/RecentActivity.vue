<template>
  <div class="recent-activity-container">
    <h3 class="title">
      最近活动
      <el-button type="primary" size="small" :icon="Refresh" @click="fetchActivities" circle class="refresh-btn" />
    </h3>
    <div class="timeline" v-loading="loading">
      <div 
        v-for="(activity, index) in activities" 
        :key="index" 
        class="timeline-item"
      >
        <div class="timeline-dot" :class="getDotClass(activity.type)"></div>
        <div class="timeline-content">
          <div class="activity-text">{{ activity.content }}</div>
          <div class="activity-time">{{ activity.time }}</div>
        </div>
      </div>
      <div v-if="activities.length === 0 && !loading" class="empty-data">
        暂无活动记录
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue';
import { activityApi } from '../api';
import { ElMessage } from 'element-plus';
import { eventBus, EVENTS } from '../utils/eventBus';
import { Refresh } from '@element-plus/icons-vue';

// 活动数据
const activities = ref([]);
const loading = ref(false);
const refreshInterval = ref(null);
const POLL_INTERVAL = 30000; // 轮询间隔，30秒

// 获取最近活动
const fetchActivities = async () => {
  loading.value = true;
  try {
    const response = await activityApi.getRecentActivities(10);
    console.log('Recent activities response:', response.data);
    if (response.data && response.data.activities) {
      activities.value = response.data.activities;
    } else {
      // 如果API返回的数据格式不符预期，使用备用数据
      console.warn('API returned unexpected data format, using fallback data');
      useFallbackData();
    }
  } catch (error) {
    console.error('Failed to fetch recent activities:', error);
    ElMessage.error('获取最近活动失败');
    useFallbackData();
  } finally {
    loading.value = false;
  }
};

// 使用备用数据（出错时）
const useFallbackData = () => {
  activities.value = [
    {
      id: 1,
      type: 'system',
      content: '系统更新至 1.2.0版本',
      time: '2023-11-15 10:00'
    },
    {
      id: 2,
      type: 'user',
      content: '张三加入公司',
      time: '2023-11-14 14:30'
    },
    {
      id: 3,
      type: 'department',
      content: '新增开发部门',
      time: '2023-11-13 09:15'
    },
    {
      id: 4,
      type: 'security',
      content: '系统安全策略更新',
      time: '2023-11-12 16:45'
    }
  ];
};

// 启动自动轮询
const startPolling = () => {
  stopPolling(); // 确保先清除之前的计时器
  refreshInterval.value = setInterval(() => {
    console.log('Auto-polling activities...');
    fetchActivities();
  }, POLL_INTERVAL);
};

// 停止轮询
const stopPolling = () => {
  if (refreshInterval.value) {
    clearInterval(refreshInterval.value);
    refreshInterval.value = null;
  }
};

// 根据活动类型获取不同颜色的样式类
const getDotClass = (type) => {
  switch (type) {
    case 'system': return 'blue-dot';
    case 'user': return 'green-dot';
    case 'department': return 'orange-dot';
    case 'security': return 'red-dot';
    default: return 'blue-dot'; // 默认颜色
  }
};

// 注册事件监听
const refreshHandler = () => {
  console.log('Refreshing activities via event...');
  fetchActivities();
};

// 初始化
onMounted(() => {
  console.log('RecentActivity组件已加载');
  fetchActivities();
  
  // 开始自动轮询
  startPolling();
  
  // 监听刷新事件
  eventBus.on(EVENTS.REFRESH_ACTIVITIES, refreshHandler);
});

// 组件卸载时清理
onUnmounted(() => {
  eventBus.off(EVENTS.REFRESH_ACTIVITIES, refreshHandler);
  stopPolling();
});
</script>

<style scoped>
.recent-activity-container {
  background-color: #1e1e1e;
  border-radius: 4px;
  padding: 16px;
  color: #ffffff;
}

.title {
  margin-top: 0;
  margin-bottom: 16px;
  font-size: 18px;
  font-weight: 500;
  color: #e5e5e5;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.refresh-btn {
  opacity: 0.7;
  transition: opacity 0.3s;
}

.refresh-btn:hover {
  opacity: 1;
}

.timeline {
  position: relative;
  padding-left: 20px;
  min-height: 100px;
}

.timeline::before {
  content: '';
  position: absolute;
  left: 7px;
  top: 0;
  height: 100%;
  width: 2px;
  background-color: #333;
}

.timeline-item {
  position: relative;
  padding-bottom: 24px;
}

.timeline-item:last-child {
  padding-bottom: 0;
}

.timeline-dot {
  position: absolute;
  left: -20px;
  top: 4px;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  z-index: 1;
}

.blue-dot {
  background-color: #409eff;
}

.green-dot {
  background-color: #67c23a;
}

.orange-dot {
  background-color: #e6a23c;
}

.red-dot {
  background-color: #f56c6c;
}

.timeline-content {
  padding-left: 10px;
}

.activity-text {
  font-size: 14px;
  margin-bottom: 4px;
}

.activity-time {
  font-size: 12px;
  color: #909399;
}

.empty-data {
  text-align: center;
  color: #909399;
  padding: 20px 0;
}
</style> 