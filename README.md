# 班级作业管理系统 API

基于 Gin 和 PostgreSQL 的班级作业管理 API，支持教师创建班级和作业、批改评分，学生查看作业、在截止时间前提交或修改答案。重复提交会保留完整修改历史。

## 技术栈

- Go 1.26
- Gin
- PostgreSQL
- pgx
- JWT

## 目录结构

```text
cmd/api/             HTTP 服务入口
cmd/migrate/         数据库迁移入口
internal/config/     配置读取
internal/model/      领域模型
internal/repository/ PostgreSQL 数据访问
internal/service/    业务逻辑与截止校验
internal/handler/    HTTP 处理器
internal/middleware/ 鉴权与教师权限中间件
internal/router/     Gin 路由
internal/pkg/        可复用包（auth、database）
migrations/          SQL 迁移
```

## 环境变量

| 变量 | 默认值 |
| --- | --- |
| `DATABASE_URL` | `postgres://postgres:postgres@127.0.0.1:55432/class_homework?sslmode=disable` |
| `HTTP_PORT` | `18109` |
| `JWT_SECRET` | `class-homework-demo-secret-change-me` |
| `TOKEN_TTL` | `24h` |
| `SHUTDOWN_TIMEOUT` | `10s` |
| `MIGRATIONS_DIR` | `migrations` |

## 本地运行

```bash
go test ./...
go run ./cmd/migrate
go run ./cmd/api
```

迁移会创建 `users`、`classes`、`class_members`、`homeworks`、`submissions`、`submission_history` 表，并写入演示账号：

| 用户名 | 密码 | 角色 |
| --- | --- | --- |
| `teacher` | `teacher123` | teacher |
| `student` | `student123` | student |
| `student2` | `student2123` | student |

## API 摘要

公共接口：

- `POST /api/v1/auth/login`
- `GET /health`

鉴权后接口使用 `Authorization: Bearer <token>`。

教师接口：

- `POST /api/v1/classes`
- `GET /api/v1/classes`
- `POST /api/v1/classes/:id/students`
- `GET /api/v1/classes/:id/students`
- `POST /api/v1/classes/:id/homeworks`
- `GET /api/v1/classes/:id/homeworks`
- `GET /api/v1/classes/:id/submissions?homework_id=&min_score=&max_score=`
- `GET /api/v1/classes/:id/submissions/stats?homework_id=`
- `PATCH /api/v1/submissions/:id/grade`

学生接口：

- `GET /api/v1/classes`
- `GET /api/v1/classes/:id/homeworks`
- `POST /api/v1/homeworks/:id/submissions`
- `PUT /api/v1/submissions/:id`

师生共用：

- `GET /api/v1/me`
- `GET /api/v1/homeworks/:id`
- `GET /api/v1/homeworks/:id/submissions`
- `GET /api/v1/submissions/:id`
- `GET /api/v1/submissions/:id/history`

截止时间校验在 `internal/service` 中完成。学生的重复提交会覆盖当前答案，但每次版本都会写入 `submission_history`。
