# MongoDB 到 PostgreSQL 迁移指南

## 概述

本项目已从 MongoDB 迁移到 PostgreSQL。本指南将帮助您设置和运行新的数据库系统。

## 前置要求

1. 安装 PostgreSQL (推荐版本 14 或更高)
2. 确保 PostgreSQL 服务正在运行

## 数据库设置

### 1. 创建数据库

```bash
# 登录 PostgreSQL
# psql -U postgres 用户刚装好postgresql，是没有postgres这个用户的
psql postgres 

# 创建数据库
CREATE DATABASE taskify;

# 创建用户
CREATE USER taskify_user WITH PASSWORD 'your_password';

# 授予权限
GRANT ALL PRIVILEGES ON DATABASE taskify TO taskify_user;

# 退出
\q
```

### 2. 运行迁移脚本

```bash
# 使用 psql 运行迁移脚本 (废弃)
psql -U postgres -d taskify -f migrations/001_init_tasks_table.sql

# 或者使用创建的用户（推荐）
psql -U taskify_user -d taskify -f migrations/001_init_tasks_table.sql
```

注意：应用程序会在启动时自动创建 tasks 表（如果不存在），但建议手动运行迁移脚本以确保数据库结构正确。

### 3. 配置环境变量

创建或更新 `.env` 文件：

```env
DB_URL=postgres://username:password@localhost:5432/taskify?sslmode=disable
```

连接字符串格式说明：
- `username`: PostgreSQL 用户名
- `password`: PostgreSQL 密码
- `localhost`: 数据库主机地址
- `5432`: PostgreSQL 端口（默认）
- `taskify`: 数据库名称
- `sslmode=disable`: SSL 模式（开发环境可以禁用，生产环境建议启用）

示例：
```env
DB_URL=postgres://taskify_user:your_password@localhost:5432/taskify?sslmode=disable
```

## 主要变更

### 1. 依赖变更

- **移除**: `go.mongodb.org/mongo-driver`
- **新增**: 
  - `github.com/lib/pq` - PostgreSQL 驱动
  - `github.com/google/uuid` - UUID 生成

### 2. 数据模型变更

- `Task.ID`: 从 `primitive.ObjectID` 改为 `int` (自增主键)
- `Task.TaskId`: 从 MongoDB ObjectID Hex 改为 UUID
- 新增时间戳字段: `CreatedAt` 和 `UpdatedAt`

### 3. API 响应变更

部分 API 响应格式有轻微调整，但保持向后兼容。

## 数据迁移（可选）

如果您需要从现有的 MongoDB 数据迁移到 PostgreSQL：

1. 从 MongoDB 导出数据：
```bash
mongoexport --db=taskify --collection=tasks --out=tasks.json
```

2. 编写脚本将 JSON 数据转换并导入到 PostgreSQL
3. 或者使用应用程序的 API 重新创建任务

## 运行应用程序

```bash
# 安装依赖
go mod tidy

# 设置环境变量（如果未使用 .env 文件）
export DB_URL="postgres://username:password@localhost:5432/taskify?sslmode=disable"

# 运行应用
go run main.go
```

应用程序将在 `http://localhost:8080` 上运行。

## 验证迁移

1. 启动应用程序
2. 测试以下 API 端点：
   - `GET /tasks` - 获取所有任务
   - `POST /tasks` - 创建新任务
   - `GET /tasks/:id` - 获取单个任务
   - `PUT /tasks/:id` - 更新任务
   - `PATCH /tasks/:id` - 更新任务状态
   - `DELETE /tasks/:id` - 删除任务

## 故障排除

### 连接错误

如果遇到数据库连接错误：

1. 检查 PostgreSQL 是否正在运行：
   ```bash
   pg_isready
   ```

2. 验证连接字符串是否正确

3. 检查防火墙设置

4. 查看应用程序日志获取详细错误信息

### 表不存在错误

如果遇到表不存在的错误，运行迁移脚本：
```bash
psql -U postgres -d taskify -f migrations/001_init_tasks_table.sql
```

## 性能优化建议

1. 为生产环境启用 SSL：
   ```
   DB_URL=postgres://username:password@localhost:5432/taskify?sslmode=require
   ```

2. 使用连接池（应用程序已配置）

3. 定期运行 VACUUM 和 ANALYZE：
   ```sql
   VACUUM ANALYZE tasks;
   ```

4. 监控数据库性能和查询计划

## 支持

如有问题，请查看日志文件或联系开发团队。