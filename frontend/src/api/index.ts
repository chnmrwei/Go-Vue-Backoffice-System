import axios from 'axios'

// 确保为开发环境使用代理和生产环境使用实际URL
axios.defaults.baseURL = import.meta.env.VITE_API_URL || ''

// 请求拦截器，添加token
axios.interceptors.request.use(
  config => {
    const token = localStorage.getItem('token')
    if (token && config.headers) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  error => {
    return Promise.reject(error)
  }
)

// 响应拦截器处理错误
axios.interceptors.response.use(
  response => response,
  error => {
    // 处理错误状态码
    if (error.response) {
      // 处理401未授权错误，可能是token过期
      if (error.response.status === 401) {
        // 只清除token，但不进行自动跳转
        localStorage.removeItem('token')
        // 移除自动重定向，让错误继续传播到调用者处理
      }
    }
    return Promise.reject(error)
  }
)

// 用户相关API
export const userApi = {
  login: (username: string, password: string) => {
    return axios.post('/api/login', { username, password })
  },
  register: (userData: any) => {
    return axios.post('/api/register', userData)
  },
  getCurrentUser: () => {
    return axios.get('/api/me')
  },
  getUsers: (params?: any) => {
    return axios.get('/api/users', { params })
  },
  getUserById: (id: number) => {
    return axios.get(`/api/users/${id}`)
  },
  updateUser: (id: number, userData: any) => {
    return axios.put(`/api/users/${id}`, userData)
  },
  deleteUser: (id: number) => {
    return axios.delete(`/api/users/${id}`)
  },
  exportUsers: () => {
    return axios.get('/api/users/export', { responseType: 'blob' })
  },
  importUsers: (file: File) => {
    const formData = new FormData()
    formData.append('file', file)
    return axios.post('/api/users/import', formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    })
  }
}

// 部门相关API
export const departmentApi = {
  getDepartments: (params?: any) => {
    return axios.get('/api/departments', { params })
  },
  getDepartmentById: (id: number) => {
    return axios.get(`/api/departments/${id}`)
  },
  createDepartment: (departmentData: any) => {
    return axios.post('/api/departments', departmentData)
  },
  updateDepartment: (id: number, departmentData: any) => {
    return axios.put(`/api/departments/${id}`, departmentData)
  },
  deleteDepartment: (id: number) => {
    return axios.delete(`/api/departments/${id}`)
  },
  getDepartmentTree: () => {
    return axios.get('/api/department-tree')
  }
}

// 员工相关API
export const employeeApi = {
  getEmployees: (params?: any) => {
    return axios.get('/api/employees', { params })
  },
  getEmployeeById: (id: number) => {
    return axios.get(`/api/employees/${id}`)
  },
  createEmployee: (employeeData: any) => {
    return axios.post('/api/employees', employeeData)
  },
  updateEmployee: (id: number, employeeData: any) => {
    return axios.put(`/api/employees/${id}`, employeeData)
  },
  deleteEmployee: (id: number) => {
    return axios.delete(`/api/employees/${id}`)
  }
}

// 角色相关API
export const roleApi = {
  getRoles: (params?: any) => {
    return axios.get('/api/roles', { params })
  },
  getRoleById: (id: number) => {
    return axios.get(`/api/roles/${id}`)
  },
  createRole: (roleData: any) => {
    return axios.post('/api/roles', roleData)
  },
  updateRole: (id: number, roleData: any) => {
    return axios.put(`/api/roles/${id}`, roleData)
  },
  deleteRole: (id: number) => {
    return axios.delete(`/api/roles/${id}`)
  },
  getAllPermissions: () => {
    return axios.get('/api/permissions')
  },
  getRolePermissions: (id: number) => {
    return axios.get(`/api/roles/${id}/permissions`)
  },
  assignPermissions: (id: number, data: { permissionIds: number[] }) => {
    return axios.post(`/api/roles/${id}/permissions`, data)
  },
  createPermission: (permissionData: any) => {
    return axios.post('/api/permissions', permissionData)
  },
  updatePermission: (id: number, permissionData: any) => {
    return axios.put(`/api/permissions/${id}`, permissionData)
  },
  deletePermission: (id: number) => {
    return axios.delete(`/api/permissions/${id}`)
  }
}

// 权限相关API
export const permissionApi = {
  getPermissionsTree: () => {
    return axios.get('/api/permissions/tree')
  }
}

// 仪表盘相关API
export const dashboardApi = {
  getStatistics: () => {
    return axios.get('/api/statistics')
  }
}

// 活动记录相关API
export const activityApi = {
  getRecentActivities: (limit?: number) => {
    // 使用相对路径而不是硬编码URL
    return axios.get('/api/activities/recent', { 
      params: { limit }
    });
  },
  createActivity: (activityData: any) => {
    return axios.post('/api/activities', activityData)
  }
} 