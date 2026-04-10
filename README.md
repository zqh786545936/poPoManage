# 试卷解析后台管理系统 (Exam Assistant)

本系统是一个基于 AI 的试卷解析与管理平台，包含 Go 后端和 Vue 3 前端。

## 目录结构

- `backend/`：Go 后端服务目录
- `frontend/`：Vue 3 前端项目目录
- `examData/`：测试试卷源文件存放目录（不提交 Git）
- `docs/`：项目规范与文档目录

## 开发约束与规范

**【强制】所有开发人员及 AI 助手（如 Trae）在编写代码前，必须严格遵守 `docs/PROJECT_SPEC.md` 中的约束与指引。**

核心约束包括但不限于：
1. 前后端物理隔离，通过 RESTful API 交互。
2. 数据库连接、API Key 等敏感信息必须通过环境变量读取，严禁硬编码。
3. 数据库设计必须符合扩展性要求（如地区编码、题型编码、数组类型存储等）。
4. Go 后端需遵循分层架构，禁止循环引用，强制处理并发和错误。
5. Vue 3 前端必须使用 TypeScript，统一封装 API 请求。

详见：[PROJECT_SPEC.md](./docs/PROJECT_SPEC.md)

## 启动指南

### 数据库
参考 `backend/README.md` 执行 `migrations/001_init.sql` 初始化 PostgreSQL 数据库。

### 后端 (Go)
```bash
cd backend
cp .env.example .env
# 编辑 .env 文件，配置数据库连接与豆包 API Key
go run main.go
```

### 前端 (Vue 3)
```bash
cd frontend
npm install
npm run dev
```
