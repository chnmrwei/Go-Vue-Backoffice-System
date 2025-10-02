declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<{}, {}, any>
  export default component
}

// 扩展Vue Router的RouteMeta接口
import 'vue-router'

declare module 'vue-router' {
  interface RouteMeta {
    title?: string
    requiresAuth?: boolean
    permission?: string
  }
}

// 添加其他模块的声明
declare module 'vue' {
  // 声明Vue模块
}

declare module 'element-plus' {
  // 声明Element Plus模块
}

declare module 'pinia' {
  // 声明Pinia模块
}

declare module '@/store/user' {
  // 用户存储的声明
} 