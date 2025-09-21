-- 创建数据库
CREATE DATABASE IF NOT EXISTS smartops CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE smartops;

-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role ENUM('admin', 'user') DEFAULT 'user',
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    INDEX idx_username (username),
    INDEX idx_email (email),
    INDEX idx_deleted_at (deleted_at)
);

-- 服务器分组表
CREATE TABLE IF NOT EXISTS server_groups (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    INDEX idx_name (name),
    INDEX idx_deleted_at (deleted_at)
);

-- 服务器表
CREATE TABLE IF NOT EXISTS servers (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL,
    ip_address VARCHAR(45) NOT NULL,
    hostname VARCHAR(255),
    os_type VARCHAR(50),
    os_version VARCHAR(100),
    cpu_cores INT,
    memory_gb DECIMAL(10,2),
    disk_gb DECIMAL(10,2),
    status ENUM('online', 'offline', 'unknown') DEFAULT 'unknown',
    group_id BIGINT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    FOREIGN KEY (group_id) REFERENCES server_groups(id),
    INDEX idx_name (name),
    INDEX idx_ip_address (ip_address),
    INDEX idx_status (status),
    INDEX idx_group_id (group_id),
    INDEX idx_deleted_at (deleted_at)
);

-- 监控指标表
CREATE TABLE IF NOT EXISTS monitor_metrics (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    server_id BIGINT NOT NULL,
    metric_type ENUM('cpu', 'memory', 'disk', 'network') NOT NULL,
    value DECIMAL(15,4) NOT NULL,
    timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (server_id) REFERENCES servers(id),
    INDEX idx_server_metric_time (server_id, metric_type, timestamp),
    INDEX idx_timestamp (timestamp)
);

-- 告警规则表
CREATE TABLE IF NOT EXISTS alert_rules (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL,
    metric_type ENUM('cpu', 'memory', 'disk', 'network') NOT NULL,
    threshold DECIMAL(15,4) NOT NULL,
    operator ENUM('>', '<', '>=', '<=') NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_metric_type (metric_type),
    INDEX idx_is_active (is_active)
);

-- 告警表
CREATE TABLE IF NOT EXISTS alerts (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    rule_id BIGINT NOT NULL,
    server_id BIGINT NOT NULL,
    metric_value DECIMAL(15,4) NOT NULL,
    status ENUM('active', 'resolved') DEFAULT 'active',
    triggered_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    resolved_at TIMESTAMP NULL,
    FOREIGN KEY (rule_id) REFERENCES alert_rules(id),
    FOREIGN KEY (server_id) REFERENCES servers(id),
    INDEX idx_rule_id (rule_id),
    INDEX idx_server_id (server_id),
    INDEX idx_status (status),
    INDEX idx_triggered_at (triggered_at)
);

-- 巡检表
CREATE TABLE IF NOT EXISTS inspections (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    server_id BIGINT NOT NULL,
    inspector_id BIGINT NOT NULL,
    status ENUM('pending', 'running', 'completed', 'failed') DEFAULT 'pending',
    started_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP NULL,
    result JSON,
    FOREIGN KEY (server_id) REFERENCES servers(id),
    FOREIGN KEY (inspector_id) REFERENCES users(id),
    INDEX idx_server_id (server_id),
    INDEX idx_inspector_id (inspector_id),
    INDEX idx_status (status),
    INDEX idx_started_at (started_at)
);

-- AI对话表
CREATE TABLE IF NOT EXISTS ai_conversations (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT NOT NULL,
    session_id VARCHAR(100) NOT NULL,
    question TEXT NOT NULL,
    answer TEXT,
    status ENUM('pending', 'completed', 'failed') DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id),
    INDEX idx_user_id (user_id),
    INDEX idx_session_id (session_id),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at)
);

-- 操作日志表
CREATE TABLE IF NOT EXISTS operation_logs (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT NOT NULL,
    action VARCHAR(100) NOT NULL,
    resource_type VARCHAR(50) NOT NULL,
    resource_id BIGINT,
    details JSON,
    ip_address VARCHAR(45),
    user_agent TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id),
    INDEX idx_user_id (user_id),
    INDEX idx_action (action),
    INDEX idx_resource_type (resource_type),
    INDEX idx_resource_id (resource_id),
    INDEX idx_created_at (created_at)
);

-- 插入默认管理员用户
INSERT INTO users (username, email, password_hash, role, is_active) VALUES 
('admin', 'admin@smartops.com', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'admin', TRUE);

-- 插入示例服务器分组
INSERT INTO server_groups (name, description) VALUES 
('生产环境', '生产服务器分组'),
('测试环境', '测试服务器分组'),
('开发环境', '开发服务器分组');

-- 插入示例服务器
INSERT INTO servers (name, ip_address, hostname, os_type, os_version, cpu_cores, memory_gb, disk_gb, status, group_id) VALUES 
('Web服务器-01', '192.168.1.10', 'web01.example.com', 'Ubuntu', '20.04', 4, 8.0, 100.0, 'online', 1),
('数据库服务器-01', '192.168.1.11', 'db01.example.com', 'CentOS', '7.9', 8, 16.0, 500.0, 'online', 1),
('测试服务器-01', '192.168.2.10', 'test01.example.com', 'Ubuntu', '22.04', 2, 4.0, 50.0, 'online', 2);

-- 插入示例告警规则
INSERT INTO alert_rules (name, metric_type, threshold, operator, is_active) VALUES 
('CPU使用率告警', 'cpu', 80.0, '>', TRUE),
('内存使用率告警', 'memory', 85.0, '>', TRUE),
('磁盘使用率告警', 'disk', 90.0, '>', TRUE);
