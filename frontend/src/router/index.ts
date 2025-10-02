import { createRouter, createWebHistory, RouteRecordRaw } from 'vue-router'
import { useUserStore } from '../store/user'

const routes: Array<RouteRecordRaw> = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('../views/Login.vue'),
    meta: { requiresAuth: false }
  },
  {
    path: '/',
    component: () => import('../views/Layout.vue'),
    meta: { requiresAuth: true },
    children: [
      {
        path: '',
        name: 'Dashboard',
        component: () => import('../views/Dashboard.vue'),
        meta: { title: '首页' }
      },
      {
        path: 'users',
        name: 'Users',
        component: () => import('../views/Users.vue'),
        meta: { title: '用户管理', permission: 'user:view' }
      },
      {
        path: 'employees',
        name: 'Employees',
        component: () => import('../views/Employees.vue'),
        meta: { title: '员工管理', permission: 'employee:view' }
      },
      {
        path: 'departments',
        name: 'Departments',
        component: () => import('../views/Departments.vue'),
        meta: { title: '部门管理', permission: 'department:view' }
      },
      {
        path: 'roles',
        name: 'Roles',
        component: () => import('../views/Roles.vue'),
        meta: { title: '角色管理', permission: 'role:view' }
      },
      {
        path: 'permissions',
        name: 'Permissions',
        component: () => import('../views/Permissions.vue'),
        meta: { title: '权限管理', permission: 'permission:view' }
      },
      {
        path: 'logs',
        name: 'Logs',
        component: () => import('../views/Logs.vue'),
        meta: { title: '操作日志', permission: 'log:view' }
      },
      {
        path: 'profile',
        name: 'Profile',
        component: () => import('../views/Profile.vue'),
        meta: { title: '个人资料' }
      }
    ]
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('../views/NotFound.vue')
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach((to, from, next) => {
  const userStore = useUserStore()
  const requiresAuth = to.matched.some(record => record.meta.requiresAuth)

  if (requiresAuth && !userStore.token) {
    // 需要认证但未登录，跳转到登录页面
    next('/login')
  } else if (to.path === '/login' && userStore.token) {
    // 已登录但访问登录页面，重定向到首页
    next('/')
  } else if (requiresAuth && to.meta.permission) {
    // 检查权限
    if (userStore.user && userStore.hasPermission(to.meta.permission as string)) {
      next()
    } else {
      // 无权限访问，跳转到首页
      next('/')
    }
  } else {
    // 其他情况正常通过
    next()
  }
})

export default router 