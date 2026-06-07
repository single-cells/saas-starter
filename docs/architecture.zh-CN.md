# 系统架构

## 应用组成

系统采用单仓库、前后端分离结构：

- Next.js Web 提供认证、工作台、成员管理和设置页面。
- Go API 负责认证、Workspace 上下文、RBAC、计费主体和数据访问。
- Go Worker 从 Redis 读取邮件任务并通过 Resend API 发送。
- PostgreSQL 保存用户、Workspace、成员、邀请、订阅和审计数据。
- MinIO 提供本机 S3 兼容对象存储。
- Caddy 是唯一公网 Web 入口，负责 TLS 和反向代理。

## 数据边界

Workspace 是统一的数据归属边界。业务表必须使用非空 `workspace_id`，API 从已验证的
访问令牌中获取当前 Workspace，不能信任客户端提交的数据归属。

组织模式通过 Membership 和角色控制访问；个人模式仍创建 Workspace，但只允许其所有者
访问。这样切换模式时无需删除隔离字段或复制业务数据。

## 认证与权限

- 密码使用 Argon2id 哈希。
- Access Token 有效期较短。
- Refresh Token 只通过 HttpOnly Cookie 传递，并保存在数据库中以支持撤销。
- Go API 是最终权限边界，前端隐藏菜单不替代后端鉴权。
- 组织默认角色为 `owner`、`admin`、`member`。

## 基础设施

开发和单服务器生产环境均由 Docker Compose 管理。PostgreSQL、Redis 和 MinIO 只加入
内部网络，Caddy 对外开放 HTTP/HTTPS，SSH 由服务器本身管理。
