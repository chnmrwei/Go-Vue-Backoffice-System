import { defineStore } from 'pinia'
import { ref } from 'vue'
import axios from 'axios'

interface User {
  id: number
  username: string
  email: string
  role_id: number
  role?: {
    id: number
    name: string
    permissions?: Array<{
      id: number
      name: string
      code: string
    }>
  }
}

export const useUserStore = defineStore('user', () => {
  const token = ref<string>(localStorage.getItem('token') || '')
  const user = ref<User | null>(null)
  const loading = ref<boolean>(false)

  // 登录
  async function login(username: string, password: string): Promise<{ success: boolean; message?: string }> {
    try {
      loading.value = true;
      // 创建一个新的axios实例，设置更长的超时时间，避免请求超时
      const instance = axios.create({
        baseURL: axios.defaults.baseURL,
        timeout: 10000, // 10秒
        headers: axios.defaults.headers
      });
      
      const response = await instance.post('/api/login', { username, password });
      const { token: newToken, user: userData } = response.data;
      token.value = newToken;
      user.value = userData;
      
      // 保存token到本地存储
      localStorage.setItem('token', newToken);
      
      // 设置axios授权头
      axios.defaults.headers.common['Authorization'] = `Bearer ${newToken}`;
      
      return { success: true };
    } catch (error: any) {
      console.error('Login error:', error);
      let errorMessage = '登录失败，请稍后重试';
      
      if (error.response) {
        // 服务器返回了错误响应
        if (error.response.status === 401) {
          errorMessage = '用户名或密码错误';
        } else if (error.response.data && error.response.data.error) {
          errorMessage = error.response.data.error;
        } else {
          errorMessage = `服务器错误: ${error.response.status}`;
        }
      } else if (error.request) {
        // 请求已经发出，但没有收到响应
        errorMessage = '无法连接到服务器，请检查后端服务是否正常运行';
      } else {
        // 在设置请求时出了点问题
        errorMessage = '请求设置错误';
      }
      
      return { success: false, message: errorMessage };
    } finally {
      loading.value = false;
    }
  }

  // 注册
  async function register(userData: any) {
    try {
      loading.value = true
      const response = await axios.post('/api/register', userData)
      return response.data
    } catch (error) {
      console.error('Register error:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  // 获取当前用户信息
  async function fetchCurrentUser() {
    if (!token.value) return null
    
    try {
      loading.value = true
      const response = await axios.get('/api/me')
      user.value = response.data
      return response.data
    } catch (error) {
      console.error('Fetch user error:', error)
      // 如果获取用户信息失败（如token过期），则清除认证状态
      logout()
      return null
    } finally {
      loading.value = false
    }
  }

  // 登出
  function logout() {
    token.value = ''
    user.value = null
    localStorage.removeItem('token')
    delete axios.defaults.headers.common['Authorization']
  }

  // 检查是否有指定权限
  function hasPermission(permissionCode: string): boolean {
    if (!user.value || !user.value.role || !user.value.role.permissions) {
      return false
    }
    return user.value.role.permissions.some(p => p.code === permissionCode)
  }

  // 自动设置认证头
  if (token.value) {
    axios.defaults.headers.common['Authorization'] = `Bearer ${token.value}`
  }

  return {
    token,
    user,
    loading,
    login,
    register,
    fetchCurrentUser,
    logout,
    hasPermission
  }
}) 