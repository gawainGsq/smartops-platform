# 简化构建阶段
FROM node:18-alpine AS builder

# 设置工作目录
WORKDIR /app

# 复制所有文件
COPY . .

# 安装依赖并构建
RUN npm install && npm run build

# 运行阶段 - 使用nginx
FROM nginx:alpine

# 复制构建产物到nginx目录
COPY --from=builder /app/out /usr/share/nginx/html

# 复制nginx配置模板
COPY nginx.conf /etc/nginx/templates/default.conf.template

# 设置默认环境变量
ENV BACKEND_URL=http://backend:8080

# 暴露端口
EXPOSE 80

# 启动nginx
CMD ["nginx", "-g", "daemon off;"]
