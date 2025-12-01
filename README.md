# 用户注册 API 服务

基于 go-zero 框架的用户注册服务，支持手机号注册、密码验证和新手优惠券发放。

## 功能特性

- ✅ 中国大陆手机号格式验证（1开头11位）
- ✅ 密码强度验证（8-20位，必须包含大小写字母和数字）
- ✅ 手机号唯一性检查（已存在返回错误码 10001）
- ✅ 密码 MD5 加密存储
- ✅ 自动生成默认头像
- ✅ 注册成功自动发放新手优惠券

## API 接口

### 用户注册

**请求地址：** `POST /api/user/register`

**请求参数：**
```json
{
  "phone": "13812345678",    // 手机号（中国大陆格式）
  "password": "Test123456"   // 密码（8-20位，包含大小写字母和数字）
}
```

**响应格式：**

注册成功：
```json
{
  "code": 200,
  "message": "注册成功",
  "data": {
    "user_id": 1,
    "phone": "13812345678",
    "avatar_url": "https://api.dicebear.com/7.x/avataaars/svg?seed=1",
    "coupons": [
      {
        "coupon_id": 1,
        "coupon_name": "新手专享10元优惠券",
        "discount_amount": 1000
      },
      {
        "coupon_id": 2,
        "coupon_name": "注册礼包20元优惠券",
        "discount_amount": 2000
      }
    ]
  }
}
```

错误响应：
```json
{
  "code": 10001,
  "message": "手机号已存在"
}
```

**错误码说明：**
- `200`: 注册成功
- `400`: 参数错误（手机号格式、密码格式等）
- `10001`: 手机号已存在
- `500`: 系统错误

## 快速开始

### 1. 环境准备

- Go 1.25.3+
- MySQL 5.7+

### 2. 初始化数据库

```bash
# 创建数据库和表
mysql -u root -p < init.sql
```

### 3. 配置数据库连接

编辑 `etc/user_service-api.yaml`：

```yaml
MySQL:
  Host: localhost
  Port: 3306
  Username: root
  Password: "your_password"
  Database: user_service
  Charset: utf8mb4
  ParseTime: true
  Loc: Local
```

### 4. 启动服务

```bash
# 安装依赖
go mod tidy

# 构建服务
go build -o user_service .

# 启动服务
./user_service
```

服务启动后会在 `http://localhost:8888` 提供 API 服务。

### 5. 测试 API

```bash
# 运行测试脚本
./test_api.sh
```

或手动测试：

```bash
curl -X POST "http://localhost:8888/api/user/register" \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "13812345678",
    "password": "Test123456"
  }'
```

## 项目结构

```
.
├── README.md                    # 项目说明
├── user_service.api             # API 规范文件
├── user_service.go              # 服务入口
├── init.sql                     # 数据库初始化脚本
├── test_api.sh                  # API 测试脚本
├── etc/
│   └── user_service-api.yaml    # 配置文件
├── internal/
│   ├── config/
│   │   └── config.go            # 配置结构
│   ├── db/
│   │   └── db.go                # 数据库连接
│   ├── handler/
│   │   └── *.go                 # HTTP 处理器
│   ├── logic/
│   │   └── *.go                 # 业务逻辑
│   ├── model/
│   │   └── user_model.go        # 数据模型
│   ├── service/
│   │   └── user_service.go      # 业务服务层
│   ├── svc/
│   │   └── service_context.go   # 服务上下文
│   └── types/
│       └── types.go             # 类型定义
└── go.mod                       # Go 模块文件
```

## 技术栈

- **框架**: go-zero
- **数据库**: MySQL
- **密码加密**: MD5
- **头像生成**: DiceBear API

## 注意事项

1. 生产环境建议使用更安全的密码加密方式（如 bcrypt）
2. 建议添加验证码防刷机制
3. 建议添加接口限流
4. 头像 URL 中的 DiceBear API 仅用于演示，生产环境建议使用自有头像服务