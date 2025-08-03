# 部署指南

## 系统要求

### 最低要求
- **操作系统**: Linux/macOS/Windows
- **Go**: 1.23.0 或更高版本
- **内存**: 2GB RAM
- **存储**: 5GB 可用空间
- **网络**: 可访问互联网以下载依赖

### 推荐配置
- **操作系统**: Ubuntu 20.04 LTS 或更高版本
- **Go**: 1.23.0
- **内存**: 4GB RAM 或更高
- **存储**: 20GB SSD
- **CPU**: 2核心或更高

## 环境准备

### 安装 Go
```bash
# Ubuntu/Debian
sudo apt update
sudo apt install -y golang-go

# 或者使用官方安装包
wget https://golang.org/dl/go1.23.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.23.0.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
```

### 安装 Docker 和 Docker Compose
```bash
# Ubuntu/Debian
sudo apt update
sudo apt install -y docker.io docker-compose
sudo systemctl start docker
sudo systemctl enable docker

# 添加当前用户到 docker 组
sudo usermod -aG docker $USER
newgrp docker
```

### 安装 Make
```bash
# Ubuntu/Debian
sudo apt install -y build-essential
```

### 2. 项目配置

#### 配置文件结构
```
internal/config/settings/
├── common.yml          # 主配置文件
└── common.example.yml   # 配置文件模板
```

#### 配置文件详解
```yaml
# 数据库配置
database:
  mysql:
    host: "localhost"
    port: 3306
    user: "root"
    password: "password"
    database: "blog_db"
  redis:
    host: "localhost"
    port: 6379
    password: ""
    db: 0
  elasticsearch:
    hosts:
      - "http://localhost:9200"
    username: ""
    password: ""

# 邮件配置
email:
  smtp:
    host: "smtp.qq.com"
    port: 465
    username: "your-email@qq.com"
    password: "your-email-password"
  from: "your-email@qq.com"
  verification_code:
    expire_minutes: 5

# JWT 配置
jwt:
  secret: "your-jwt-secret-key-here"
  expire_hours: 24

# 应用配置
app:
  port: 8080
  mode: "debug"  # debug, release, test
```

#### 环境变量配置
可以通过环境变量覆盖配置文件中的设置：

```bash
# 数据库配置
export DATABASE_MYSQL_HOST=production-db
export DATABASE_MYSQL_PASSWORD=secure-password
export DATABASE_REDIS_HOST=redis-cluster
export DATABASE_ELASTICSEARCH_HOSTS=http://es-cluster:9200

# 邮件配置
export EMAIL_SMTP_USERNAME=production-email@qq.com
export EMAIL_SMTP_PASSWORD=production-email-password

# JWT 配置
export JWT_SECRET=production-jwt-secret-key

# 应用配置
export APP_PORT=8080
export APP_MODE=release
```

### 3. 依赖服务部署

#### 使用 Docker Compose
项目提供了完整的 Docker Compose 配置：

```yaml
# docker-compose.yml
version: '3.8'
services:
  mysql:
    image: mysql:8.0
    environment:
      MYSQL_ROOT_PASSWORD: password
      MYSQL_DATABASE: blog_db
    ports:
      - "3306:3306"
    volumes:
      - mysql_data:/var/lib/mysql
      - ./scripts:/docker-entrypoint-initdb.d
    networks:
      - blog-network

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    networks:
      - blog-network

  elasticsearch:
    image: elasticsearch:8.8.0
    environment:
      - discovery.type=single-node
      - xpack.security.enabled=false
      - "ES_JAVA_OPTS=-Xms512m -Xmx512m"
    ports:
      - "9200:9200"
    volumes:
      - es_data:/usr/share/elasticsearch/data
    networks:
      - blog-network

  phpmyadmin:
    image: phpmyadmin/phpmyadmin
    environment:
      PMA_HOST: mysql
      PMA_PORT: 3306
    ports:
      - "8081:80"
    networks:
      - blog-network

  redis-insight:
    image: redislabs/redisinsight:latest
    ports:
      - "5540:8000"
    networks:
      - blog-network

volumes:
  mysql_data:
  redis_data:
  es_data:

networks:
  blog-network:
    driver: bridge
```

#### 启动服务
```bash
# 启动所有服务
make docker-up

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f
```

#### 停止服务
```bash
# 停止所有服务
make docker-down

# 清理数据（谨慎使用）
docker-compose down -v
```

### 4. 数据库初始化

#### MySQL 初始化
```sql
-- 创建数据库（如果不存在）
CREATE DATABASE IF NOT EXISTS blog_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 使用数据库
USE blog_db;

-- 创建用户表
CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    nickname VARCHAR(100) DEFAULT '',
    bio TEXT DEFAULT '',
    avatar VARCHAR(255) DEFAULT '',
    role INT DEFAULT 0 COMMENT '0-普通用户，1-管理员',
    status INT DEFAULT 0 COMMENT '0-未启用，1-启用',
    email VARCHAR(100) UNIQUE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_username (username),
    INDEX idx_email (email),
    INDEX idx_status (status)
);

-- 创建博客表
CREATE TABLE IF NOT EXISTS blogs (
    id INT AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    summary VARCHAR(500) DEFAULT '',
    author_id INT NOT NULL,
    status INT DEFAULT 0 COMMENT '0-草稿，1-已发布，2-已归档',
    view_count INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (author_id) REFERENCES users(id) ON DELETE CASCADE,
    INDEX idx_title (title),
    INDEX idx_author_id (author_id),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at),
    FULLTEXT INDEX ft_content (title, content, summary)
);

-- 创建示例用户（密码：password123）
INSERT INTO users (username, password, nickname, email, role, status) VALUES 
('admin', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2uheWG/igi.', 'Administrator', 'admin@example.com', 1, 1),
('user1', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2uheWG/igi.', 'User One', 'user1@example.com', 0, 1);

-- 创建示例博客
INSERT INTO blogs (title, content, summary, author_id, status) VALUES 
('欢迎使用Go博客系统', '这是一个基于Go语言开发的博客系统后端...', '欢迎使用Go博客系统', 1, 1),
('Go语言入门指南', 'Go语言是一门开源的编程语言...', 'Go语言入门指南', 1, 1),
('Elasticsearch集成教程', '本文介绍如何在Go项目中集成Elasticsearch...', 'Elasticsearch集成教程', 1, 1);
```

#### Elasticsearch 初始化
Elasticsearch 索引会在应用启动时自动创建，无需手动初始化。

### 5. 应用构建和部署

#### 开发环境
```bash
# 安装开发依赖
go mod tidy

# 使用 Air 进行热重载开发
make dev

# 或者直接运行
go run cmd/main.go
```

#### 生产环境构建
```bash
# 构建生产版本
make build

# 或者使用 Go 命令构建
CGO_ENABLED=0 GOOS=linux go build -o bin/app ./cmd/main.go

# 设置执行权限
chmod +x bin/app
```

#### 创建系统服务（可选）
```bash
# 创建 systemd 服务文件
sudo tee /etc/systemd/system/go-blog.service > /dev/null <<EOF
[Unit]
Description=Go Blog Backend
After=network.target

[Service]
Type=simple
User=www-data
WorkingDirectory=/path/to/go-blog-back
ExecStart=/path/to/go-blog-back/bin/app
Restart=always
RestartSec=5
Environment=APP_MODE=release
Environment=APP_PORT=8080

[Install]
WantedBy=multi-user.target
EOF

# 启用服务
sudo systemctl daemon-reload
sudo systemctl enable go-blog
sudo systemctl start go-blog

# 查看服务状态
sudo systemctl status go-blog
```

### 6. 反向代理配置

#### Nginx 配置
```nginx
server {
    listen 80;
    server_name your-domain.com;

    # 重定向到 HTTPS
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name your-domain.com;

    # SSL 配置
    ssl_certificate /path/to/your/cert.pem;
    ssl_certificate_key /path/to/your/private.key;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;

    # 静态文件
    location /static/ {
        alias /path/to/static/files/;
        expires 1y;
        add_header Cache-Control "public, immutable";
    }

    # API 代理
    location /api/ {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        
        # 启用 gzip 压缩
        gzip on;
        gzip_types application/json application/xml text/plain text/css;
    }

    # 健康检查
    location /health {
        proxy_pass http://localhost:8080/api/v1/ping;
        access_log off;
    }
}
```

#### Apache 配置
```apache
<VirtualHost *:80>
    ServerName your-domain.com
    Redirect permanent / https://your-domain.com/
</VirtualHost>

<VirtualHost *:443>
    ServerName your-domain.com
    
    SSLEngine on
    SSLCertificateFile /path/to/your/cert.pem
    SSLCertificateKeyFile /path/to/your/private.key
    
    # 静态文件
    Alias /static/ /path/to/static/files/
    <Directory /path/to/static/files/>
        Options Indexes FollowSymLinks
        AllowOverride None
        Require all granted
        ExpiresActive On
        ExpiresDefault "access plus 1 year"
    </Directory>
    
    # API 代理
    ProxyPass /api/ http://localhost:8080/api/
    ProxyPassReverse /api/ http://localhost:8080/api/
    
    # 健康检查
    ProxyPass /health http://localhost:8080/api/v1/ping
</VirtualHost>
```

### 7. 监控和日志

#### 应用日志
应用使用 Zap 日志库，日志输出到控制台：

```bash
# 查看应用日志
journalctl -u go-blog -f

# 或者直接运行
./bin/app
```

#### 日志配置
日志级别可以通过环境变量配置：
```bash
export LOG_LEVEL=info  # debug, info, warn, error
```

#### 监控面板
- **phpMyAdmin**: http://localhost:8081 - MySQL 管理
- **Redis Insight**: http://localhost:5540 - Redis 管理
- **Elasticsearch**: http://localhost:9200 - ES 管理

### 8. 安全配置

#### 生产环境安全建议
1. **更改默认密码**：
   ```bash
   # MySQL
   export DATABASE_MYSQL_PASSWORD=strong-password
   
   # Redis
   export DATABASE_REDIS_PASSWORD=redis-password
   
   # Elasticsearch
   export DATABASE_ELASTICSEARCH_USERNAME=elastic
   export DATABASE_ELASTICSEARCH_PASSWORD=elastic-password
   ```

2. **使用 HTTPS**：
   ```bash
   # 配置 SSL 证书
   # 使用 Let's Encrypt 免费证书
   sudo apt install certbot
   sudo certbot --nginx -d your-domain.com
   ```

3. **防火墙配置**：
   ```bash
   # Ubuntu UFW
   sudo ufw allow 22/tcp
   sudo ufw allow 80/tcp
   sudo ufw allow 443/tcp
   sudo ufw enable
   ```

4. **定期备份**：
   ```bash
   # MySQL 备份脚本
   #!/bin/bash
   BACKUP_DIR="/backups"
   DATE=$(date +%Y%m%d_%H%M%S)
   mysqldump -u root -p blog_db > $BACKUP_DIR/blog_db_$DATE.sql
   gzip $BACKUP_DIR/blog_db_$DATE.sql
   ```

#### JWT 安全
```bash
# 使用强密钥
export JWT_SECRET=$(openssl rand -base64 32)

# 设置合理的过期时间
export JWT_EXPIRE_HOURS=24
```

#### 数据库安全
```sql
-- 创建专用数据库用户
CREATE USER 'blog_user'@'localhost' IDENTIFIED BY 'strong_password';
GRANT SELECT, INSERT, UPDATE, DELETE, CREATE, INDEX, DROP ON blog_db.* TO 'blog_user'@'localhost';
FLUSH PRIVILEGES;
```

### 9. 性能优化

#### 数据库优化
```sql
-- 添加索引
CREATE INDEX idx_blogs_title_status ON blogs(title, status);
CREATE INDEX idx_blogs_author_created ON blogs(author_id, created_at);

-- 优化查询
EXPLAIN SELECT * FROM blogs WHERE status = 1 ORDER BY created_at DESC LIMIT 10;
```

#### Redis 配置优化
```bash
# Redis 配置文件
maxmemory 512mb
maxmemory-policy allkeys-lru
save 900 1
save 300 10
save 60 10000
```

#### Elasticsearch 配置优化
```yaml
# Elasticsearch 配置
cluster.name: blog-cluster
node.name: node-1
network.host: 0.0.0.0
http.port: 9200
discovery.type: single-node

# 内存设置
-Xms1g
-Xmx1g

# 索引设置
index.number_of_shards: 1
index.number_of_replicas: 0
```

#### 应用性能优化
```bash
# 设置 GOMAXPROCS
export GOMAXPROCS=$(nproc)

# 启用 GC 优化
export GOGC=100

# 设置内存限制
export GOMEMLIMIT=1GiB
```

### 10. 故障排除

#### 常见问题

1. **端口冲突**
   ```bash
   # 检查端口占用
   netstat -tulpn | grep :8080
   
   # 修改应用端口
   export APP_PORT=8081
   ```

2. **数据库连接失败**
   ```bash
   # 检查 MySQL 连接
   mysql -u root -p -h localhost
   
   # 检查 Redis 连接
   redis-cli ping
   
   # 检查 Elasticsearch 连接
   curl -X GET "http://localhost:9200/_cluster/health"
   ```

3. **权限问题**
   ```bash
   # 检查文件权限
   ls -la bin/app
   
   # 设置正确权限
   chmod +x bin/app
   chown www-data:www-data bin/app
   ```

4. **内存不足**
   ```bash
   # 检查内存使用
   free -h
   
   # 优化 Elasticsearch 内存
   export ES_JAVA_OPTS="-Xms512m -Xmx512m"
   ```

#### 日志分析
```bash
# 查看应用日志
tail -f /var/log/go-blog/app.log

# 查看 Docker 日志
docker-compose logs -f mysql
docker-compose logs -f redis
docker-compose logs -f elasticsearch

# 查看系统日志
journalctl -u go-blog -f
```

### 11. 维护和更新

#### 应用更新
```bash
# 备份当前版本
cp bin/app bin/app.backup

# 拉取最新代码
git pull origin main

# 更新依赖
go mod tidy

# 重新构建
make build

# 重启服务
sudo systemctl restart go-blog
```

#### 数据库维护
```bash
# 备份数据库
mysqldump -u root -p blog_db > backup_$(date +%Y%m%d).sql

# 优化表
mysql -u root -p -e "USE blog_db; OPTIMIZE TABLE users, blogs;"

# 清理日志
mysql -u root -p -e "USE blog_db; DELETE FROM logs WHERE created_at < DATE_SUB(NOW(), INTERVAL 30 DAY);"
```

#### 系统维护
```bash
# 系统更新
sudo apt update && sudo apt upgrade -y

# 清理磁盘空间
sudo apt autoremove -y
sudo apt clean
docker system prune -f
```

### 12. 生产环境检查清单

- [ ] 更改所有默认密码
- [ ] 配置 HTTPS
- [ ] 设置防火墙
- [ ] 配置数据库备份
- [ ] 设置日志轮转
- [ ] 配置监控告警
- [ ] 优化性能配置
- [ ] 测试故障恢复
- [ ] 更新文档
- [ ] 培训运维人员

## 联系和支持

如有问题，请查看以下资源：
- 项目文档：`/docs/` 目录
- 问题报告：GitHub Issues
- 技术支持：技术团队联系方式