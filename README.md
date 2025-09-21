# 智能运维管理平台 (SmartOps Platform)

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.21+-blue.svg)](https://golang.org/)
[![Next.js Version](https://img.shields.io/badge/Next.js-14+-black.svg)](https://nextjs.org/)
[![Docker](https://img.shields.io/badge/Docker-supported-blue.svg)](https://www.docker.com/)
[![Kubernetes](https://img.shields.io/badge/Kubernetes-supported-blue.svg)](https://kubernetes.io/)

## 📖 项目简介

智能运维管理平台是一个面向中小型企业的轻量级运维管理平台，提供服务器管理、监控告警、AI智能运维等核心功能。平台采用现代化的云原生架构，支持容器化部署，具备强大的扩展性和稳定性。

## ✨ 核心功能

### 🔧 服务器管理
- **服务器资产管理**: 统一的服务器信息管理和分组
- **远程操作**: SSH连接、命令执行、文件传输
- **状态监控**: 实时服务器状态查看和管理

### 📊 监控告警
- **实时监控**: CPU、内存、磁盘、网络等关键指标监控
- **智能告警**: 基于阈值的告警规则配置
- **数据可视化**: 直观的监控图表和趋势分析

### 🤖 AI智能运维
- **智能问答**: 基于AI的运维知识问答和故障诊断
- **智能分析**: 日志分析、性能预测、异常识别
- **配置优化**: 基于数据的配置优化建议

### 🔍 基础巡检
- **手动巡检**: 服务器健康状态检查
- **巡检记录**: 巡检结果记录和历史查看
- **报告导出**: 巡检报告生成和导出

## 🏗️ 技术架构

### 后端技术栈
- **语言**: Go 1.21+
- **框架**: Gin
- **ORM**: GORM
- **数据库**: MySQL 8.0+
- **缓存**: Redis 6.0+
- **AI集成**: DeepSeek API

### 前端技术栈
- **框架**: Next.js 14+
- **语言**: TypeScript
- **UI库**: Ant Design
- **样式**: Tailwind CSS
- **图表**: ECharts
- **状态管理**: Zustand

### 部署方案
- **容器化**: Docker + Docker Compose
- **编排**: Kubernetes
- **配置管理**: Kustomize
- **监控**: Prometheus + Grafana

## 🚀 快速开始

### 环境要求
- Docker & Docker Compose
- Kubernetes 1.20+ (可选)
- kubectl (可选)

### 开发环境部署

1. **克隆项目**
```bash
git clone <repository-url>
cd smartops-platform
```

2. **构建镜像**
```bash
docker build -t smartops/backend:dev ./backend
docker build -t smartops/frontend:dev ./frontend
```

3. **部署到开发环境**
```bash
kubectl kustomize deployments/k8s/overlays/development | kubectl apply -f -
```

4. **访问应用**
```bash
# 端口转发
kubectl port-forward service/dev-smartops-frontend-service 3000:3000 -n smartops-dev
kubectl port-forward service/dev-smartops-backend-service 8080:8080 -n smartops-dev

# 访问地址
# 前端: http://localhost:3000
# 后端API: http://localhost:8080
```

### Docker Compose 部署

```bash
# 启动所有服务
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f
```

## 📁 项目结构

```
smartops-platform/
├── backend/                 # 后端服务
│   ├── cmd/                # 应用入口
│   ├── internal/           # 内部包
│   │   ├── api/           # API层
│   │   ├── service/       # 业务逻辑层
│   │   ├── repository/    # 数据访问层
│   │   ├── model/         # 数据模型
│   │   └── middleware/    # 中间件
│   ├── pkg/               # 公共包
│   ├── configs/           # 配置文件
│   ├── Dockerfile         # 后端Docker配置
│   └── go.mod             # Go模块文件
├── frontend/              # 前端应用
│   ├── app/               # Next.js App Router
│   ├── components/        # React组件
│   ├── lib/               # 工具库
│   ├── stores/            # 状态管理
│   ├── types/             # TypeScript类型
│   ├── Dockerfile         # 前端Docker配置
│   └── package.json       # 前端依赖
├── deployments/           # 部署配置
│   ├── docker/            # Docker配置
│   │   └── docker-compose.yml
│   └── k8s/               # Kubernetes配置
│       ├── base/          # 基础配置
│       └── overlays/      # 环境覆盖配置
├── docs/                  # 文档
│   ├── PRODUCT.md         # 产品需求文档
│   └── DEVELOP.md         # 开发文档
├── scripts/               # 脚本文件
│   └── init.sql           # 数据库初始化脚本
├── README.md              # 项目说明
├── ROADMAP.md             # 开发路线图
└── LICENSE                # 开源协议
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

### 数据库初始化

```bash
# 创建数据库
mysql -u root -p -e "CREATE DATABASE smartops;"

# 导入初始化脚本
mysql -u root -p smartops < scripts/init.sql
```

## 📊 监控和日志

### 查看应用日志
```bash
# Kubernetes环境
kubectl logs -f deployment/dev-smartops-backend -n smartops-dev
kubectl logs -f deployment/dev-smartops-frontend -n smartops-dev

# Docker环境
docker-compose logs -f backend
docker-compose logs -f frontend
```

### 监控指标
- **应用指标**: 请求数、响应时间、错误率
- **系统指标**: CPU、内存、磁盘使用率
- **业务指标**: 用户数、服务器数、告警数

## 🤝 贡献指南

1. Fork 项目
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 创建 Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 📞 联系我们

- 项目主页: [GitHub Repository](https://github.com/your-org/smartops-platform)
- 问题反馈: [Issues](https://github.com/your-org/smartops-platform/issues)
- 讨论交流: [Discussions](https://github.com/your-org/smartops-platform/discussions)

## 🙏 致谢

感谢所有为这个项目做出贡献的开发者们！

---

⭐ 如果这个项目对你有帮助，请给我们一个 Star！
