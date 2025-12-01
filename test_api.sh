#!/bin/bash

# 用户注册 API 测试脚本
API_URL="http://localhost:8888/api/user/register"

echo "=== 用户注册 API 测试 ==="

# 测试用例1: 正常注册
echo -e "\n1. 测试正常注册:"
curl -X POST "$API_URL" \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "13812345678",
    "password": "Test123456"
  }' | jq .

# 测试用例2: 手机号格式错误
echo -e "\n2. 测试手机号格式错误:"
curl -X POST "$API_URL" \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "12812345678",
    "password": "Test123456"
  }' | jq .

# 测试用例3: 密码格式错误（缺少数字）
echo -e "\n3. 测试密码格式错误（缺少数字）:"
curl -X POST "$API_URL" \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "13812345679",
    "password": "TestPassword"
  }' | jq .

# 测试用例4: 密码格式错误（缺少大写字母）
echo -e "\n4. 测试密码格式错误（缺少大写字母）:"
curl -X POST "$API_URL" \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "13812345680",
    "password": "test123456"
  }' | jq .

# 测试用例5: 密码长度错误（太短）
echo -e "\n5. 测试密码长度错误（太短）:"
curl -X POST "$API_URL" \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "13812345681",
    "password": "Test12"
  }' | jq .

# 测试用例6: 手机号已存在
echo -e "\n6. 测试手机号已存在:"
curl -X POST "$API_URL" \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "13812345678",
    "password": "Another123456"
  }' | jq .

echo -e "\n=== 测试完成 ==="