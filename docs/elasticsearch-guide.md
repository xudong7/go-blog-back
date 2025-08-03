# Elasticsearch 搜索功能使用说明

## 功能概述

本项目已成功集成 Elasticsearch 搜索功能，提供高性能的博客全文搜索能力。

## 架构设计

### 搜索流程
1. **数据存储**: MySQL 作为主数据库
2. **搜索引擎**: Elasticsearch 提供全文搜索
3. **数据同步**: 博客创建/更新/删除时自动同步到 ES
4. **缓存层**: Redis 提供计数缓存

### 核心组件
- **`internal/search/`**: 搜索模块
  - `index.go`: ES 索引管理
  - `search_service.go`: 搜索业务逻辑
- **`internal/db/elasticsearch.go`**: ES 连接管理
- **`internal/handlers/search_handler.go`**: 搜索 API 处理器
- **`internal/routes/search_route.go`**: 搜索路由

## API 端点

### 搜索博客
```
GET /api/v1/search/blogs?q=关键词&page=1&limit=10
```

**参数**:
- `q`: 搜索关键词（必需）
- `page`: 页码（默认1）
- `limit`: 每页数量（默认10，最大100）

**响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "total_hits": 25,
    "hits": [
      {
        "id": 1,
        "title": "博客标题",
        "content": "博客内容",
        "summary": "博客摘要",
        "author_id": 1,
        "author": "作者名",
        "status": 1,
        "view_count": 100,
        "created_at": "2024-01-01T00:00:00Z",
        "updated_at": "2024-01-01T00:00:00Z"
      }
    ],
    "took": 5,
    "page": 1,
    "limit": 10
  }
}
```

### 同步所有博客
```
POST /api/v1/search/sync-all
```

### 同步最近博客
```
POST /api/v1/search/sync-recent
```

**请求体**:
```json
{
  "hours": 24
}
```

## 搜索特性

### 1. 全文搜索
- 支持标题、内容、摘要的全文搜索
- 使用 IK 中文分词器
- 模糊搜索支持

### 2. 权重配置
- 标题权重: 2.0
- 摘要权重: 1.5
- 作者权重: 1.2
- 内容权重: 1.0

### 3. 排序规则
- 相关性评分（主要）
- 浏览量（次要）
- 创建时间（最后）

### 4. 过滤条件
- 只搜索已发布的博客（status = 1）
- 支持分页和限制数量

## 部署说明

### 1. 启动服务
```bash
# 启动所有服务（包括 Elasticsearch）
make docker-up

# 构建并运行应用
make run
```

### 2. 数据同步
应用启动时会自动：
- 检查 ES 索引是否存在
- 如果不存在，创建索引结构
- 同步所有现有博客数据

### 3. 容错机制
- 如果 Elasticsearch 不可用，搜索会返回空结果而不影响其他功能
- 博客的 CRUD 操作会异步同步到 ES，失败时记录日志

## 性能优化

### 1. 索引优化
- 使用 IK 中文分词器
- 合理的字段权重配置
- 适当的分片和副本设置

### 2. 查询优化
- 只搜索已发布的博客
- 使用 bool 查询组合多个条件
- 支持模糊搜索提高召回率

### 3. 缓存策略
- Redis 缓存浏览量数据
- 减少数据库查询压力

## 使用示例

### 1. 搜索博客
```bash
curl -X GET "http://localhost:8080/api/v1/search/blogs?q=Go语言&page=1&limit=10"
```

### 2. 同步数据
```bash
# 首先获取 JWT token
curl -X POST "http://localhost:8080/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"username": "your_username", "password": "your_password"}'

# 使用 token 同步数据
curl -X POST "http://localhost:8080/api/v1/search/sync-all" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## 注意事项

1. **中文分词**: 需要安装 IK 分词器插件
2. **内存配置**: Elasticsearch 建议至少 1GB 内存
3. **数据一致性**: 异步同步可能导致短暂的数据不一致
4. **错误处理**: ES 故障时搜索功能降级，不影响博客 CRUD 操作

## 扩展功能

未来可考虑添加：
- 搜索关键词高亮
- 搜索热词统计
- 相关文章推荐
- 高级搜索过滤器
- 搜索性能监控