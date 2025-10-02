# 企业管理系统

基于Golang和Vue.js的企业管理系统设计与实现

## 技术栈

### 后端
- Golang
- Gin框架 (Web框架)
- GORM (ORM框架)
- MySQL (数据库)
- JWT (认证)

### 前端
- Vue 3
- Vue Router
- Pinia (状态管理)
- Element Plus (UI组件库)
- Axios (HTTP客户端)

## 系统功能

- 用户管理：用户注册、登录、注销、权限控制
- 员工管理：员工信息的CRUD操作
- 部门管理：部门信息的CRUD操作
- 角色与权限：基于RBAC的权限管理
- 数据管理：企业数据的存储与管理
- 报表功能：数据可视化与报表生成

## 项目结构

```
.
├── backend/                # 后端Go代码
│   ├── api/                # API处理函数
│   ├── config/             # 配置文件
│   ├── dao/                # 数据访问对象
│   ├── middleware/         # 中间件
│   ├── models/             # 数据模型
│   ├── routes/             # 路由配置
│   └── utils/              # 工具函数
├── frontend/               # 前端Vue代码
│   ├── public/             # 静态资源
│   ├── src/                # 源代码
│   │   ├── assets/         # 静态资源
│   │   ├── components/     # 组件
│   │   ├── router/         # 路由
│   │   ├── store/          # 状态管理
│   │   └── views/          # 视图
└── README.md               # 项目说明
```

## 开发与部署

### 后端开发
```bash
cd backend
go mod tidy
go run main.go
```

### 前端开发
```bash
cd frontend
npm install
npm run dev
```

### 部署
```bash
# 后端编译
cd backend
go build -o server main.go

# 前端编译
cd frontend
npm run build
``` 