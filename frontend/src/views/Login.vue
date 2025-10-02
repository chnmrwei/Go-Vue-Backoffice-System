<template>
  <div class="login-container">
    <div class="login-box">
      <div class="login-header">
        <h2>企业管理系统</h2>
      </div>
      
      <div class="tab-container">
        <div class="tab-header">
          <button 
            :class="['tab-button', activeTab === 'login' ? 'active' : '']" 
            @click="activeTab = 'login'">
            登录
          </button>
          <button 
            :class="['tab-button', activeTab === 'register' ? 'active' : '']" 
            @click="activeTab = 'register'">
            注册
          </button>
        </div>
        
        <!-- 登录表单 -->
        <div v-if="activeTab === 'login'" class="form-container">
          <form @submit.prevent="handleLogin">
            <div class="form-item">
              <label>用户名</label>
              <input 
                v-model="loginForm.username" 
                type="text"
                class="form-input"
                placeholder="请输入用户名" />
            </div>
            <div class="form-item">
              <label>密码</label>
              <input 
                v-model="loginForm.password" 
                type="password"
                class="form-input"
                placeholder="请输入密码" />
            </div>
            <div class="form-item">
              <button type="submit" class="submit-button" :disabled="loading">
                <span v-if="loading">登录中...</span>
                <span v-else>登录</span>
              </button>
            </div>
          </form>
        </div>
        
        <!-- 注册表单 -->
        <div v-if="activeTab === 'register'" class="form-container">
          <form @submit.prevent="handleRegister">
            <div class="form-item">
              <label>用户名 <span class="required">*</span></label>
              <input 
                v-model="registerForm.username" 
                type="text"
                class="form-input"
                placeholder="请输入用户名" />
              <small class="error-tip">用户名长度在3-50个字符之间</small>
            </div>
            <div class="form-item">
              <label>密码 <span class="required">*</span></label>
              <input 
                v-model="registerForm.password" 
                type="password"
                class="form-input"
                placeholder="请输入密码" />
            </div>
            <div class="form-item">
              <label>确认密码 <span class="required">*</span></label>
              <input 
                v-model="registerForm.confirmPassword" 
                type="password"
                class="form-input"
                placeholder="请确认密码" />
            </div>
            <div class="form-item">
              <label>邮箱 <span class="required">*</span></label>
              <input 
                v-model="registerForm.email" 
                type="email"
                class="form-input"
                placeholder="请输入邮箱" />
            </div>
            <div class="form-item">
              <label>角色 <span class="required">*</span></label>
              <select v-model="registerForm.role_id" class="form-input">
                <option v-for="role in roleList" :key="role.id" :value="role.id">
                  {{ role.name }}
                </option>
              </select>
            </div>
            <div class="form-item">
              <button type="submit" class="submit-button" :disabled="loading">
                <span v-if="loading">注册中...</span>
                <span v-else>注册</span>
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from '../store/user'
import { userApi, roleApi } from '../api'

const router = useRouter()
const userStore = useUserStore()
const activeTab = ref('login')
const loading = ref(false)

// 登录表单
const loginForm = reactive({
  username: '',
  password: ''
})

// 注册表单
const registerForm = reactive({
  username: '',
  password: '',
  confirmPassword: '',
  email: '',
  role_id: 2 // 默认注册为普通用户
})

// 角色列表
const roleList = ref<{ id: number, name: string }[]>([
  { id: 1, name: "超级管理员" },
  { id: 2, name: "普通用户" }
])

// 获取所有角色
const fetchRoles = async () => {
  try {
    const response = await roleApi.getRoles()
    if (response.data && response.data.roles && response.data.roles.length > 0) {
      roleList.value = response.data.roles
    } else {
      console.log('使用默认角色列表，因为API返回的角色列表为空')
    }
  } catch (error) {
    console.error('获取角色列表失败:', error)
    console.log('使用默认角色列表，因为API调用失败')
  }
}

// 初始化页面
onMounted(() => {
  fetchRoles()
})

// 登录处理
const handleLogin = async (event: Event) => {
  // 防止事件冒泡和默认行为
  event.preventDefault();
  event.stopPropagation();
  
  if (!validateLogin()) return;
  
  loading.value = true;
  try {
    const result = await userStore.login(loginForm.username, loginForm.password);
    if (result.success) {
      // 确保获取到完整的用户信息，包括角色和权限
      await userStore.fetchCurrentUser();
      
      showMessage('登录成功', 'success');
      router.push('/');
    } else {
      showMessage(result.message || '登录失败', 'error');
    }
  } catch (error) {
    console.error('Login failed:', error);
    showMessage('登录失败，请检查后端服务是否正常运行', 'error');
  } finally {
    loading.value = false;
  }
};

// 注册处理
const handleRegister = async (event: Event) => {
  // 防止事件冒泡和默认行为
  event.preventDefault();
  event.stopPropagation();
  
  if (!validateRegister()) return;
  
  loading.value = true;
  try {
    // 移除confirmPassword字段，后端不需要
    const { confirmPassword, ...registerData } = registerForm;
    await userApi.register(registerData);
    showMessage('注册成功，请登录', 'success');
    activeTab.value = 'login';
  } catch (error) {
    console.error('Registration failed:', error);
    if (error && typeof error === 'object' && 'response' in error && 
        error.response && typeof error.response === 'object' && 'data' in error.response && 
        error.response.data && typeof error.response.data === 'object' && 'error' in error.response.data) {
      const errorMsg = String(error.response.data.error);
      showMessage(errorMsg, 'error');
    } else {
      showMessage('注册失败，请检查后端服务是否正常运行', 'error');
    }
  } finally {
    loading.value = false;
  }
};

// 验证登录表单
const validateLogin = () => {
  if (!loginForm.username) {
    showMessage('请输入用户名', 'error');
    return false;
  }
  if (loginForm.username.length < 3 || loginForm.username.length > 50) {
    showMessage('用户名长度在3-50个字符之间', 'error');
    return false;
  }
  if (!loginForm.password) {
    showMessage('请输入密码', 'error');
    return false;
  }
  if (loginForm.password.length < 6) {
    showMessage('密码长度至少为6个字符', 'error');
    return false;
  }
  return true;
}

// 验证注册表单
const validateRegister = () => {
  if (!registerForm.username) {
    showMessage('请输入用户名', 'error');
    return false;
  }
  if (registerForm.username.length < 3 || registerForm.username.length > 50) {
    showMessage('用户名长度在3-50个字符之间', 'error');
    return false;
  }
  if (!registerForm.password) {
    showMessage('请输入密码', 'error');
    return false;
  }
  if (registerForm.password.length < 6) {
    showMessage('密码长度至少为6个字符', 'error');
    return false;
  }
  if (!registerForm.confirmPassword) {
    showMessage('请确认密码', 'error');
    return false;
  }
  if (registerForm.confirmPassword !== registerForm.password) {
    showMessage('两次输入的密码不一致', 'error');
    return false;
  }
  if (!registerForm.email) {
    showMessage('请输入邮箱', 'error');
    return false;
  }
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
  if (!emailRegex.test(registerForm.email)) {
    showMessage('请输入正确的邮箱格式', 'error');
    return false;
  }
  return true;
}

// 显示消息
const showMessage = (message: string, type: 'success' | 'error') => {
  const messageEl = document.createElement('div');
  messageEl.className = `message ${type}`;
  messageEl.textContent = message;
  
  document.body.appendChild(messageEl);
  
  setTimeout(() => {
    messageEl.style.opacity = '1';
  }, 10);
  
  setTimeout(() => {
    messageEl.style.opacity = '0';
    setTimeout(() => {
      document.body.removeChild(messageEl);
    }, 300);
  }, 3000);
}
</script>

<style>
/* 消息提示样式 */
.message {
  position: fixed;
  top: 20px;
  left: 50%;
  transform: translateX(-50%);
  padding: 10px 20px;
  border-radius: 4px;
  color: white;
  opacity: 0;
  transition: opacity 0.3s;
  z-index: 9999;
}

.message.success {
  background-color: #67c23a;
}

.message.error {
  background-color: #f56c6c;
}
</style>

<style scoped>
.login-container {
  height: 100%;
  background-color: #f0f2f5;
  display: flex;
  justify-content: center;
  align-items: center;
}

.login-box {
  width: 400px;
  padding: 30px;
  background: #fff;
  border-radius: 4px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  position: relative;
  z-index: 1;
}

.login-header {
  text-align: center;
  margin-bottom: 30px;
}

.login-header h2 {
  font-weight: 500;
  color: #333;
  margin: 0;
}

.tab-container {
  width: 100%;
}

.tab-header {
  display: flex;
  border-bottom: 2px solid #e4e7ed;
  margin-bottom: 20px;
}

.tab-button {
  flex: 1;
  border: none;
  background: none;
  padding: 10px 0;
  font-size: 16px;
  cursor: pointer;
  color: #606266;
  outline: none;
  position: relative;
  transition: all 0.3s;
}

.tab-button.active {
  color: #409eff;
}

.tab-button.active::after {
  content: '';
  position: absolute;
  bottom: -2px;
  left: 0;
  width: 100%;
  height: 2px;
  background-color: #409eff;
}

.form-container {
  margin-top: 20px;
}

.form-item {
  margin-bottom: 20px;
}

.form-item label {
  display: block;
  margin-bottom: 8px;
  font-weight: 500;
  color: #606266;
}

.form-input {
  width: 100%;
  height: 40px;
  line-height: 40px;
  padding: 0 15px;
  box-sizing: border-box;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  color: #606266;
  transition: border-color .2s;
  outline: none;
}

.form-input:focus {
  border-color: #409eff;
}

.submit-button {
  width: 100%;
  height: 40px;
  background-color: #409eff;
  border: none;
  border-radius: 4px;
  color: white;
  font-size: 16px;
  cursor: pointer;
  transition: background-color 0.3s;
}

.submit-button:hover {
  background-color: #66b1ff;
}

.submit-button:disabled {
  background-color: #a0cfff;
  cursor: not-allowed;
}

.required {
  color: #f56c6c;
  margin-right: 4px;
}

.error-tip {
  display: block;
  color: #f56c6c;
  font-size: 12px;
  line-height: 1;
  margin-top: 4px;
}
</style> 