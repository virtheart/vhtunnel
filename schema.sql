-- VHTunnel MVP Database Schema
-- 创建时间: 2026-01-20

-- 创建数据库
CREATE DATABASE IF NOT EXISTS vhtunnel DEFAULT CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE vhtunnel;

-- 用户表
CREATE TABLE IF NOT EXISTS vh_users (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT '用户ID',
    username VARCHAR(64) NOT NULL UNIQUE COMMENT '用户名',
    password VARCHAR(255) NOT NULL COMMENT '密码（bcrypt加密）',
    email VARCHAR(128) UNIQUE COMMENT '邮箱',
    role ENUM('admin', 'user') NOT NULL DEFAULT 'user' COMMENT '角色：admin-管理员, user-普通用户',
    membership_type ENUM('free', 'premium') NOT NULL DEFAULT 'free' COMMENT '会员类型：free-免费, premium-付费',
    quota_used INT NOT NULL DEFAULT 0 COMMENT '已使用配额',
    quota_limit INT NOT NULL DEFAULT 10 COMMENT '配额限制：0表示无限制',
    status ENUM('active', 'disabled') NOT NULL DEFAULT 'active' COMMENT '状态',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',

    INDEX idx_username (username),
    INDEX idx_email (email),
    INDEX idx_role (role),
    INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

-- 服务端节点表
CREATE TABLE IF NOT EXISTS vh_server_nodes (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT '节点ID',
    name VARCHAR(64) NOT NULL COMMENT '节点名称',
    address VARCHAR(128) NOT NULL COMMENT '节点地址（IP或域名）',
    control_port INT NOT NULL COMMENT '控制端口',
    region VARCHAR(64) DEFAULT '' COMMENT '区域',
    status ENUM('online', 'offline', 'maintenance') NOT NULL DEFAULT 'offline' COMMENT '状态',
    capacity INT NOT NULL DEFAULT 0 COMMENT '最大客户端数',
    current_load INT NOT NULL DEFAULT 0 COMMENT '当前负载',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',

    INDEX idx_status (status),
    INDEX idx_region (region)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='服务端节点表';

-- 代理规则表
CREATE TABLE IF NOT EXISTS vh_proxy_rules (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT '代理规则ID',
    user_id BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
    server_node_id BIGINT UNSIGNED NOT NULL COMMENT '服务端节点ID',
    name VARCHAR(64) NOT NULL COMMENT '代理名称',
    proxy_type ENUM('tcp', 'http', 'https', 'udp') NOT NULL COMMENT '代理类型',
    local_ip VARCHAR(64) NOT NULL DEFAULT '127.0.0.1' COMMENT '本地IP',
    local_port INT NOT NULL COMMENT '本地端口',
    remote_port INT NOT NULL COMMENT '服务端监听端口',
    custom_domain VARCHAR(255) DEFAULT NULL COMMENT '自定义域名（HTTP/HTTPS）',
    status ENUM('active', 'inactive') NOT NULL DEFAULT 'active' COMMENT '状态',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',

    UNIQUE KEY uk_user_proxy_name (user_id, name) COMMENT '用户下的代理名称唯一',
    INDEX idx_user_id (user_id),
    INDEX idx_server_node_id (server_node_id),
    INDEX idx_status (status),
    INDEX idx_proxy_type (proxy_type),

    FOREIGN KEY (user_id) REFERENCES vh_users(id) ON DELETE CASCADE,
    FOREIGN KEY (server_node_id) REFERENCES vh_server_nodes(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='代理规则表';

-- 插入测试数据
-- 默认管理员用户（用户名: admin, 密码: admin123）
-- 密码使用 bcrypt 加密，成本因子为 10
INSERT INTO vh_users (username, password, email, role, membership_type, quota_used, quota_limit, status) VALUES
('admin', '$2a$10$c54HS0LC2Gietb18do46qOXGDBBh/PXmuu3uG3nUex/YXahf3wTQu', 'admin@vhtunnel.com', 'admin', 'premium', 0, 0, 'active');

-- 测试普通用户（用户名: test, 密码: test123）
INSERT INTO vh_users (username, password, email, role, membership_type, quota_used, quota_limit, status) VALUES
('test', '$2a$10$VUvNeWbazpxSPYOKDrftZemX8daZPupR/23zst3NO7WSPhpSmHt3.', 'test@vhtunnel.com', 'user', 'free', 0, 10, 'active');

-- 默认服务端节点
INSERT INTO vh_server_nodes (name, address, control_port, region, status, capacity, current_load) VALUES
('Node-Beijing', '127.0.0.1', 7000, 'Beijing', 'online', 1000, 0),
('Node-Shanghai', '127.0.0.1', 7001, 'Shanghai', 'online', 1000, 0);
