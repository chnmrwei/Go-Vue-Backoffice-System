// 用户相关类型
interface User {
  id: number;
  username: string;
  email: string;
  phone?: string;
  role_id: number;
  role?: Role;
  created_at?: string;
  updated_at?: string;
}

// 角色相关类型
interface Role {
  id: number;
  name: string;
  description?: string;
  permissions?: Permission[];
  created_at?: string;
  updated_at?: string;
}

// 权限相关类型
interface Permission {
  id: number;
  name: string;
  code: string;
  description?: string;
  created_at?: string;
  updated_at?: string;
}

// 部门相关类型
interface Department {
  id: number;
  name: string;
  parent_id?: number;
  level: number;
  sort_order: number;
  description?: string;
  created_at?: string;
  updated_at?: string;
  children?: Department[];
}

// 员工相关类型
interface Employee {
  id: number;
  name: string;
  email: string;
  phone?: string;
  position?: string;
  department_id: number;
  department?: Department;
  address?: string;
  created_at?: string;
  updated_at?: string;
}

// 日志相关类型
interface OperationLog {
  id: number;
  user_id: number;
  username: string;
  module: string;
  operation: string;
  method: string;
  path: string;
  ip: string;
  user_agent: string;
  status: number;
  request_body?: string;
  response?: string;
  created_at: string;
  updated_at?: string;
}

// 分页参数
interface PaginationParams {
  page: number;
  pageSize: number;
  [key: string]: any;
}

// 响应数据结构
interface ApiResponse<T> {
  data?: T;
  total?: number;
  page?: number;
  message?: string;
  error?: string;
} 