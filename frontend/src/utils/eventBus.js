import { createApp } from 'vue'

const app = createApp({})
export const eventBus = app.config.globalProperties.eventBus = {
  events: {},
  emit(event, ...args) {
    if (this.events[event]) {
      this.events[event].forEach(callback => callback(...args))
    }
  },
  on(event, callback) {
    if (!this.events[event]) {
      this.events[event] = []
    }
    this.events[event].push(callback)
  },
  off(event, callback) {
    if (this.events[event]) {
      this.events[event] = this.events[event].filter(cb => cb !== callback)
    }
  }
}

// 常用事件名称常量
export const EVENTS = {
  REFRESH_ACTIVITIES: 'refresh_activities',
  REFRESH_DEPARTMENTS: 'refresh_departments',
  REFRESH_EMPLOYEES: 'refresh_employees',
  REFRESH_DASHBOARD: 'refresh_dashboard'
} 