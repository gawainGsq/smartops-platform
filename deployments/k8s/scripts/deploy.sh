#!/bin/bash

# 智能运维平台部署脚本
# 使用方法: ./deploy.sh [environment] [action]
# 环境: development, production
# 操作: deploy, rollback, status

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置
NAMESPACE_PREFIX="smartops"
BASE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

# 打印带颜色的消息
print_message() {
    local color=$1
    local message=$2
    echo -e "${color}${message}${NC}"
}

# 检查依赖
check_dependencies() {
    print_message $BLUE "检查依赖..."
    
    if ! command -v kubectl &> /dev/null; then
        print_message $RED "错误: kubectl 未安装"
        exit 1
    fi
    
    if ! command -v docker &> /dev/null; then
        print_message $RED "错误: docker 未安装"
        exit 1
    fi
    
    print_message $GREEN "依赖检查通过"
}

# 构建并推送镜像
build_images() {
    local environment=$1
    print_message $BLUE "构建镜像..."

    # 镜像名称
    local backend_image="smartops/backend:${environment}"
    local frontend_image="smartops/frontend:${environment}"
    local dockerhub_backend_image="gawain47/smartops-backend:${environment}"
    local dockerhub_frontend_image="gawain47/smartops-frontend:${environment}"

    # 构建后端镜像
    print_message $YELLOW "构建后端镜像..."
    docker build -t ${backend_image} ${BASE_DIR}/../../backend

    # 构建前端镜像
    print_message $YELLOW "构建前端镜像..."
    docker build -t ${frontend_image} ${BASE_DIR}/../../frontend

    print_message $GREEN "镜像构建完成"

    # 标记并推送到DockerHub
    print_message $BLUE "推送镜像到DockerHub gawain47 仓库..."

    # 标记镜像
    docker tag ${backend_image} ${dockerhub_backend_image}
    docker tag ${frontend_image} ${dockerhub_frontend_image}

    # 推送镜像
    docker push ${dockerhub_backend_image}
    docker push ${dockerhub_frontend_image}

    print_message $GREEN "镜像已推送到DockerHub gawain47 仓库"
}

# 部署到Kubernetes
deploy_to_k8s() {
    local environment=$1
    print_message $BLUE "部署到Kubernetes环境: ${environment}"
    
    # 应用Kustomize配置
    kubectl kustomize ${BASE_DIR}/overlays/${environment} | kubectl apply -f -
    
    # 等待部署完成
    print_message $YELLOW "等待部署完成..."
    
    # 等待后端部署完成
    kubectl rollout status deployment/${environment}-smartops-backend -n ${NAMESPACE_PREFIX}-${environment} --timeout=300s
    
    # 等待前端部署完成
    kubectl rollout status deployment/${environment}-smartops-frontend -n ${NAMESPACE_PREFIX}-${environment} --timeout=300s
    
    print_message $GREEN "部署完成"
}

# 回滚部署
rollback_deployment() {
    local environment=$1
    print_message $BLUE "回滚部署..."
    
    # 回滚后端
    kubectl rollout undo deployment/${environment}-smartops-backend -n ${NAMESPACE_PREFIX}-${environment}
    
    # 回滚前端
    kubectl rollout undo deployment/${environment}-smartops-frontend -n ${NAMESPACE_PREFIX}-${environment}
    
    print_message $GREEN "回滚完成"
}

# 检查部署状态
check_status() {
    local environment=$1
    print_message $BLUE "检查部署状态..."
    
    echo "=== Pod状态 ==="
    kubectl get pods -n ${NAMESPACE_PREFIX}-${environment} -l app=smartops-platform
    
    echo "=== 服务状态 ==="
    kubectl get services -n ${NAMESPACE_PREFIX}-${environment} -l app=smartops-platform
    
    echo "=== 部署状态 ==="
    kubectl get deployments -n ${NAMESPACE_PREFIX}-${environment} -l app=smartops-platform
    
    echo "=== Ingress状态 ==="
    kubectl get ingress -n ${NAMESPACE_PREFIX}-${environment} -l app=smartops-platform
}

# 清理资源
cleanup() {
    local environment=$1
    print_message $BLUE "清理资源..."
    
    kubectl delete namespace ${NAMESPACE_PREFIX}-${environment} --ignore-not-found=true
    
    print_message $GREEN "清理完成"
}

# 显示帮助信息
show_help() {
    echo "智能运维平台部署脚本"
    echo ""
    echo "使用方法:"
    echo "  $0 [environment] [action]"
    echo ""
    echo "环境:"
    echo "  development  开发环境"
    echo "  production   生产环境"
    echo ""
    echo "操作:"
    echo "  deploy       部署应用"
    echo "  rollback     回滚部署"
    echo "  status       检查状态"
    echo "  cleanup      清理资源"
    echo ""
    echo "示例:"
    echo "  $0 development deploy"
    echo "  $0 production status"
}

# 主函数
main() {
    local environment=$1
    local action=$2
    
    # 检查参数
    if [ -z "$environment" ] || [ -z "$action" ]; then
        show_help
        exit 1
    fi
    
    # 验证环境参数
    if [ "$environment" != "development" ] && [ "$environment" != "production" ]; then
        print_message $RED "错误: 无效的环境参数"
        show_help
        exit 1
    fi
    
    # 验证操作参数
    if [ "$action" != "deploy" ] && [ "$action" != "rollback" ] && [ "$action" != "status" ] && [ "$action" != "cleanup" ]; then
        print_message $RED "错误: 无效的操作参数"
        show_help
        exit 1
    fi
    
    print_message $GREEN "开始执行: ${action} -> ${environment}"
    
    case $action in
        deploy)
            check_dependencies
            build_images $environment
            deploy_to_k8s $environment
            check_status $environment
            ;;
        rollback)
            rollback_deployment $environment
            check_status $environment
            ;;
        status)
            check_status $environment
            ;;
        cleanup)
            cleanup $environment
            ;;
    esac
    
    print_message $GREEN "操作完成"
}

# 执行主函数
main "$@"
