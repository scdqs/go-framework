#!/bin/bash

# API 测试脚本 - 测试中文编码

echo "================================"
echo "测试 API 接口中文编码"
echo "================================"

BASE_URL="http://127.0.0.1:8000"

echo ""
echo "1. 测试获取所有学生信息"
echo "URL: ${BASE_URL}/v1/students"
curl -s "${BASE_URL}/v1/students" | jq '.' 2>/dev/null || curl -s "${BASE_URL}/v1/students"

echo ""
echo "================================"
echo "2. 测试获取单个学生信息 (ID=1)"
echo "URL: ${BASE_URL}/v1/student/1"
curl -s "${BASE_URL}/v1/student/1" | jq '.' 2>/dev/null || curl -s "${BASE_URL}/v1/student/1"

echo ""
echo "================================"
echo "3. 测试创建学生信息"
echo "URL: ${BASE_URL}/v1/student"
curl -s -X POST "${BASE_URL}/v1/student" \
  -H "Content-Type: application/json" \
  -d '{"name": "赵六", "age": 23, "sex": "男"}' | jq '.' 2>/dev/null || \
curl -s -X POST "${BASE_URL}/v1/student" \
  -H "Content-Type: application/json" \
  -d '{"name": "赵六", "age": 23, "sex": "男"}'

echo ""
echo "================================"
echo "测试完成"
