# 智能运维平台快速启动指南

## 🚀 快速开始

### 环境要求
- Docker & Docker Compose
- Go 1.21+ (开发环境)
- Node.js 18+ (开发环境)
- Kubernetes 1.20+ (生产环境)

### 方式一：Docker Compose 部署（推荐）

1. **克隆项目**
```bash
git clone <repository-url>
cd smartops-platform
```

2. **启动所有服务**
```bash
cd deployments/docker
docker-compose up -d
```

3. **访问应用**
- 前端: http://localhost:3000
- 后端API: http://localhost:8080
- 默认账号: admin / admin123

### 方式二：开发环境部署

1. **启动数据库和缓存**
```bash
cd deployments/docker
docker-compose up -d mysql redis
```

2. **启动后端服务**
```bash
cd backend
go mod download
go run cmd/main.go
```

3. **启动前端服务**
```bash
cd frontend
npm install
npm run dev
```

### 方式三：Kubernetes 部署

1. **构建镜像**
```bash
# 构建后端镜像
docker build -t smartops/backend:latest ./backend

# 构建前端镜像
docker build -t smartops/frontend:latest ./frontend
```

2. **部署到开发环境**
```bash
cd deployments/k8s
kubectl kustomize overlays/development | kubectl apply -f -
```

3. **端口转发访问**
```bash
kubectl port-forward service/dev-smartops-frontend-service 3000:3000 -n smartops-dev
kubectl port-forward service/dev-smartops-backend-service 8080:8080 -n smartops-dev
```

## 📋 项目结构

```
smartops-platform/
├── backend/                 # 后端Go服务
│   ├── cmd/                # 应用入口
│   ├── internal/           # 内部包
│   │   ├── api/           # API处理器
│   │   ├── service/       # 业务逻辑
│   │   ├── repository/    # 数据访问
│   │   ├── model/         # 数据模型
│   │   └── middleware/    # 中间件
│   ├── configs/           # 配置文件
│   └── Dockerfile         # 后端镜像
├── frontend/              # 前端Next.js应用
│   ├── app/               # Next.js App Router
│   ├── components/        # React组件
│   ├── lib/               # 工具库
│   ├── stores/            # 状态管理
│   ├── types/             # TypeScript类型
│   └── Dockerfile         # 前端镜像
├── deployments/           # 部署配置
│   ├── docker/            # Docker Compose配置
│   └── k8s/               # Kubernetes配置
│       ├── base/          # 基础配置
│       └── overlays/      # 环境覆盖配置
├── scripts/               # 脚本文件
│   └── init.sql           # 数据库初始化
├── docs/                  # 文档
│   ├── PRODUCT.md         # 产品需求文档
│   └── DEVELOP.md         # 开发文档
├── README.md              # 项目说明
├── ROADMAP.md             # 开发路线图
└── QUICKSTART.md          # 快速启动指南
```

## 🔧 开发指南

### 后端开发
```bash
cd backend

# 安装依赖
go mod download

# 运行开发服务器
go run cmd/main.go

# 运行测试
go test ./...

# 构建二进制文件
go build -o bin/smartops cmd/main.go
```

### 前端开发
```bash
cd frontend

# 安装依赖
npm install

# 运行开发服务器
npm run dev

# 构建生产版本
npm run build

# 运行测试
npm run test
```

## 📊 功能特性

### ✅ 已实现功能
- [x] 用户认证系统
- [x] 服务器管理
- [x] 监控数据管理
- [x] 告警规则管理
- [x] 巡检管理
- [x] AI问答系统
- [x] 操作日志
- [x] Docker部署
- [x] Kubernetes部署

### 🚧 开发中功能
- [ ] 实时监控数据收集
- [ ] SSH连接功能
- [ ] 邮件告警
- [ ] 数据可视化图表
- [ ] 移动端支持

## 🛠️ 常用命令

### Docker命令
```bash
# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f backend
docker-compose logs -f frontend

# 重启服务
docker-compose restart backend

# 停止所有服务
docker-compose down
```

### Kubernetes命令
```bash
# 查看Pod状态
kubectl get pods -n smartops-dev

# 查看服务状态
kubectl get services -n smartops-dev

# 查看日志
kubectl logs -f deployment/dev-smartops-backend -n smartops-dev

# 进入容器
kubectl exec -it deployment/dev-smartops-backend -n smartops-dev -- /bin/sh

# 端口转发
kubectl port-forward service/dev-smartops-frontend-service 3000:3000 -n smartops-dev
```

## 🔍 故障排除

### 常见问题

1. **数据库连接失败**
   - 检查MySQL服务是否启动
   - 验证数据库配置信息
   - 确认网络连接正常

2. **前端无法访问后端API**
   - 检查后端服务是否启动
   - 验证API URL配置
   - 检查CORS设置

3. **Kubernetes部署失败**
   - 检查kubectl配置
   - 验证镜像是否构建成功
   - 查看Pod事件和日志

### 日志查看
```bash
# Docker环境
docker-compose logs -f [service-name]

# Kubernetes环境
kubectl logs -f deployment/[deployment-name] -n [namespace]
```

## 📞 获取帮助

- 查看详细文档: [README.md](README.md)
- 开发路线图: [ROADMAP.md](ROADMAP.md)
- 产品需求: [docs/PRODUCT.md](docs/PRODUCT.md)
- 开发文档: [docs/DEVELOP.md](docs/DEVELOP.md)

---

🎉 **恭喜！** 您已经成功启动了智能运维管理平台！
