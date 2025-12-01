-- 创建数据库
CREATE DATABASE IF NOT EXISTS user_service CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE user_service;

-- 创建用户表
CREATE TABLE IF NOT EXISTS users (
  id bigint PRIMARY KEY AUTO_INCREMENT,
  phone varchar(11) UNIQUE NOT NULL COMMENT '手机号',
  password varchar(255) NOT NULL COMMENT '密码(MD5加密)',
  avatar_url varchar(255) DEFAULT NULL COMMENT '头像URL',
  created_at timestamp DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at timestamp DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

-- 创建优惠券表
CREATE TABLE IF NOT EXISTS coupons (
  id bigint PRIMARY KEY AUTO_INCREMENT,
  user_id bigint NOT NULL COMMENT '用户ID',
  coupon_name varchar(100) NOT NULL COMMENT '优惠券名称',
  discount_amount int NOT NULL COMMENT '优惠金额(分)',
  status tinyint DEFAULT 0 COMMENT '状态: 0-未使用, 1-已使用, 2-已过期',
  created_at timestamp DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='优惠券表';

-- 创建索引
CREATE INDEX idx_phone ON users(phone);
CREATE INDEX idx_user_id ON coupons(user_id);
CREATE INDEX idx_status ON coupons(status);