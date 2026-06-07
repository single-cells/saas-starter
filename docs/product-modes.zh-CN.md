# 产品模式与安全切换

## 模式说明

`SAAS_MODE=organization`：

- 用户注册时创建组织 Workspace。
- 支持成员邀请、RBAC 和 Workspace 切换。
- 订阅主体仍是 Workspace，而不是某个成员。

`SAAS_MODE=individual`：

- 用户注册时创建唯一的个人 Workspace。
- 不展示成员、邀请、组织设置和 Workspace 切换功能。
- 后端直接调用组织接口也会返回功能已关闭。

## 为什么不能直接修改环境变量

API 启动时会比较环境变量与数据库 `system_settings.saas_mode`。两者不一致时 API 拒绝
启动，防止界面模式改变但数据库所有权关系尚未转换。

## 组织版切换到个人版

先执行预检：

```powershell
./deploy/scripts/switch-mode.ps1 -Target individual -DryRun -EnvFile .env
```

以下任一情况都会阻止切换：

- 组织没有唯一的有效 Owner。
- 同一 Owner 拥有多个组织。
- 仍存在有效的待接受邀请。

预检全部为零后执行：

```powershell
./deploy/scripts/switch-mode.ps1 -Target individual -Apply -EnvFile .env
```

脚本会先备份数据库，在事务中停用非 Owner 成员和邀请，把 Workspace 转换为个人类型，
保留 Workspace ID 和业务数据，然后更新数据库模式标记并重启服务。

## 个人版切换到组织版

```powershell
./deploy/scripts/switch-mode.ps1 -Target organization -DryRun -EnvFile .env
./deploy/scripts/switch-mode.ps1 -Target organization -Apply -EnvFile .env
```

个人 Workspace 会转为组织 Workspace，当前所有者成为组织 Owner，随后才开放成员功能。

