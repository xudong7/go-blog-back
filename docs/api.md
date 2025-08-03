# Go Blog Backend API 文档

## 概述

Go Blog Backend 提供完整的 RESTful API，支持用户认证、博客管理、全文搜索等功能。

## 基础信息

- **基础URL**: `http://localhost:8080/api/v1`
- **认证方式**: JWT Bearer Token
- **数据格式**: JSON
- **字符编码**: UTF-8

## 通用响应格式

```json
{
  "code": 200,
  "message": "success",
  "data": {}
}
```

### 状态码说明

- **200**: 成功
- **400**: 请求参数错误
- **401**: 未认证
- **403**: 权限不足
- **404**: 资源不存在
- **500**: 服务器内部错误

## 认证方式

### JWT Token 获取

```bash
curl -X POST "http://localhost:8080/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"username": "your_username", "password": "your_password"}'
```

### Token 使用

```bash
curl -X GET "http://localhost:8080/api/v1/users/profile" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## API 接口详情

### 用户认证模块

**用户注册**: `POST /api/v1/auth/register`
```json
{
  "username": "string",
  "email": "string", 
  "password": "string"
}
```

**邮箱验证**: `POST /api/v1/auth/verify`
```json
{
  "username": "string",
  "email": "string",
  "verification_code": "string"
}
```

**用户登录**: `POST /api/v1/auth/login`
```json
{
  "username": "string",
  "password": "string"
}
```

**用户登出**: `POST /api/v1/auth/logout`

### 博客管理模块

**创建博客**: `POST /api/v1/blogs` (需要认证)
```json
{
  "title": "string",
  "content": "string",
  "summary": "string",
  "status": 1
}
```

**获取博客列表**: `GET /api/v1/blogs` (可选认证)
- `page`: 页码（默认1）
- `limit`: 每页数量（默认10，最大100）
- `status`: 博客状态（可选）

**获取博客详情**: `GET /api/v1/blogs/:id` (可选认证)

**更新博客**: `PUT /api/v1/blogs/:id` (需要认证)

**删除博客**: `DELETE /api/v1/blogs/:id` (需要认证)

**同步浏览计数**: `POST /api/v1/blogs/sync-view-counts` (需要认证)

### 用户管理模块

**获取用户资料**: `GET /api/v1/users/profile` (需要认证)

### 作者模块

**获取作者博客列表**: `GET /api/v1/authors/:author_id/blogs` (可选认证)

### 搜索模块

**博客搜索**: `GET /api/v1/search/blogs` (可选认证)
- `q`: 搜索关键词（必需）
- `page`: 页码（默认1）
- `limit`: 每页数量（默认10，最大100）

**同步所有博客**: `POST /api/v1/search/sync-all` (需要认证)

**同步最近博客**: `POST /api/v1/search/sync-recent` (需要认证)
```json
{
  "hours": 24
}
```

### 系统模块

**健康检查**: `GET /api/v1/ping` (无需认证)

## 错误处理

### 常见错误响应

**400 Bad Request**: 请求参数错误
**401 Unauthorized**: 未认证
**403 Forbidden**: 权限不足
**404 Not Found**: 资源不存在
**500 Internal Server Error**: 服务器内部错误

## 数据模型

### 用户状态
- `0`: 未启用
- `1`: 已启用

### 用户角色
- `0`: 普通用户
- `1`: 管理员

### 博客状态
- `0`: 草稿
- `1`: 已发布
- `2`: 已归档

## 使用示例

### 完整流程

```bash
# 1. 用户注册
curl -X POST "http://localhost:8080/api/v1/auth/register" \
  -H "Content-Type: application/json" \
  -d '{"username": "test_user", "email": "test@example.com", "password": "password123"}'

# 2. 邮箱验证
curl -X POST "http://localhost:8080/api/v1/auth/verify" \
  -H "Content-Type: application/json" \
  -d '{"username": "test_user", "email": "test@example.com", "verification_code": "123456"}'

# 3. 用户登录
curl -X POST "http://localhost:8080/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"username": "test_user", "password": "password123"}'

# 4. 创建博客
curl -X POST "http://localhost:8080/api/v1/blogs" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{"title": "我的第一篇博客", "content": "这是博客内容...", "summary": "博客摘要", "status": 1}'

# 5. 搜索博客
curl -X GET "http://localhost:8080/api/v1/search/blogs?q=博客&page=1&limit=10"
```

## 注意事项

- **JWT Token**: 24小时有效期
- **邮箱验证码**: 5分钟有效期
- **Redis缓存**: 博客浏览计数每5分钟同步到MySQL
- **搜索索引**: 博客数据自动同步到Elasticsearch
- **安全保护**: API响应排除敏感信息（密码、邮箱）
- **分页限制**: 单次请求最多返回100条记录

## 性能特性

- **Redis缓存**: 高性能博客计数
- **Elasticsearch**: 全文搜索支持
- **Gzip压缩**: 自动响应压缩
- **数据库索引**: 查询性能优化