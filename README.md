# 社区厨房设备安全维护平台 (community-kitchen)

共享厨房的烤箱、冰柜、排烟和燃气设备出现异常时，志愿者需要立即隔离风险、安排检查并在确认安全后恢复使用。本平台覆盖异常上报 → 隔离 → 维修 → 复检 → 恢复的完整生命周期，燃气/高温等高风险异常必须先进入“已隔离”状态，复检未通过不得恢复使用。

后端使用 Go 1.24+ / Gin / pgx / go-playground/validator / zap / OpenAPI 3.0，持久化目标为 PostgreSQL；前端使用 Vue 3 / TypeScript / Vite / Pinia。应用完全离线可运行：通知、文件、回调和定时事件均提供本地可验证适配器，默认内存存储不依赖外部服务即可启动与测试。

## 目录结构 / 模块职责

| 路径 | 职责 |
| --- | --- |
| `cmd/server` | 应用入口，加载配置、装配依赖、启动 HTTP 服务并处理优雅停机 |
| `internal/config` | 环境变量与校验，组装 `Config` |
| `internal/domain` | 领域模型、状态机、仓储接口、错误常量 |
| `internal/application` | 应用服务（用例编排），跨领域对象的事务边界与告警/时间线/审计 |
| `internal/repository` | 内存仓储实现（共享 `MemoryStore`），用于离线演示与测试 |
| `internal/service` | 装配 HTTP 服务、CORS、安全头、优雅停机 |
| `internal/transport/http` | Gin 路由、DTO、校验、OpenAPI、Handlers |
| `internal/middleware` | RequestID / AccessLog / Recover / SecurityHeaders / ActorInjector / Authorize |
| `internal/platform` | `db` (pgx 池)、`logger` (zap)、`notification` (本地收件箱)、`storage` (本地附件)、`validator` |
| `migrations` | PostgreSQL 迁移脚本（`IF NOT EXISTS` 可重复执行） |
| `api/openapi` | OpenAPI 3.0 规范（`openapi.json` 与 `/api/v1/openapi.json` 同源） |
| `web` | Vue 3 + TypeScript + Vite + Pinia 中文前端 |
| `scripts` | 演示数据种子脚本 |
| `tests` | 端到端 / 集成测试目录 |

## 业务模块

1. **厨房 / 设备 / 风险等级 / 责任班组 / 可用状态**：`Kitchen`、`Equipment`、`ResponsibleTeam`、`RiskLevel`、`EquipmentStatus`。
2. **异常上报 / 照片 / 故障分类 / 紧急处置 / 停用确认**：`Incident`、`IncidentPhoto`、`IncidentCategory`、`Confirm`、`ForceIsolate`。
3. **巡检任务 / 维护计划 / 现场检查表 / 安全阈值**：`InspectionTemplate`、`InspectionTask`、`MaintenancePlan`、`ThresholdValue`、`ChecklistItem`。
4. **维修协作 / 处理步骤 / 备件消耗 / 外部服务记录占位**：`Repair`、`RepairStep`、`PartConsumption`、`ExternalServiceRecord`（离线占位，不发起真实外部调用）。
5. **待确认 / 已隔离 / 处理中 / 待复检 / 已恢复 / 报废状态**：见 `IncidentStatus`，由 `Incident` 与 `Equipment` 的状态机协同保证。
6. **停用时段 / 替代设备 / 活动影响 / 恢复通知**：`SuspensionPeriod`、`AlternativeEquipment`、`ActivityImpact`、`RecoveryNotification`。
7. **复检证据 / 责任人确认 / 历史故障关联**：`ReinspectionEvidence`、`Incident.ListByEquipment`、`MaintenanceCostSummary`。
8. **风险告警 / 逾期处置 / 个人待办 / 事件时间线**：`Alert`、`EventTimelineEntry`、`InspectionTask.MarkOverdue`。
9. **设备档案 / 维护费用 / 审计导出**：`EquipmentProfile`、`MaintenanceCostSummary`、`AuditExportRow`（CSV）。

### 状态规则

- 设备状态：`active → isolated → repairing → standby → active`，`scrapped` 为终态；`isolated` 不能直接回 `active`，必须经过 `repairing` 与 `standby`。
- 异常状态：`pending_confirmation → isolated → repairing → pending_reinspect → recovered`；`scrapped` 为终态。
- 燃气（`gas`）与高温（`high_temp`）类异常**进入 `isolated`**，且复检未通过不得恢复：`Recover` 时必须存在 `ReinspectionEvidence`。
- 异常幂等键：`idempotency_key` 唯一，重复请求返回原始记录。
- 乐观并发：所有 `Update*` 操作比对 `Version`，不一致返回 `ErrConflict`。

## 本地启动

```bash
# 1. 拷贝环境变量
cp .env.example .env

# 2. 启动后端（内存仓储，无需 PostgreSQL）
make run
# 或：go run ./cmd/server

# 3. 启动前端
make web-install
make web-build      # 生产构建到 web/dist
# 或开发模式：cd web && npm run dev
```

访问：
- 后端 API：`http://localhost:8080/api/v1/...`
- 健康检查：`http://localhost:8080/healthz` / `/readyz`
- OpenAPI：`http://localhost:8080/api/v1/openapi.json`
- 前端开发服务器：`http://localhost:5173`

## 配置

主要环境变量（详见 `.env.example`）：

| 变量 | 默认 | 说明 |
| --- | --- | --- |
| `SERVER_HOST` / `SERVER_PORT` | `0.0.0.0` / `8080` | 监听地址 |
| `SERVER_ALLOWED_ORIGINS` | `http://localhost:5173` | CORS 允许来源 |
| `DB_*` | — | PostgreSQL 连接（生产用，演示不依赖） |
| `LOG_LEVEL` / `LOG_FORMAT` / `LOG_OUTPUT` | `info` / `json` / `stderr` | zap 日志 |
| `STORAGE_ROOT_DIR` / `STORAGE_MAX_UPLOAD_BYTES` / `STORAGE_ALLOWED_TYPES` | `./var/attachments` / `10MiB` / `image/jpeg,image/png,image/webp,application/pdf` | 本地附件 |

## 迁移

```bash
# 使用 psql：
psql "$DATABASE_URL" -f migrations/0001_init.sql
psql "$DATABASE_URL" -f migrations/0002_indexes.sql
```

迁移使用 `IF NOT EXISTS`，可重复执行。演示模式默认使用内存仓储，无需 PostgreSQL。

## 演示数据

```bash
make seed
# 或：go run ./scripts/seed
```

种子脚本幂等：通过名称查找后跳过已存在数据；不会覆盖已有记录。

## 接口示例

```bash
# 创建厨房（演示用 actor 头部）
curl -X POST http://localhost:8080/api/v1/kitchens \
  -H 'Content-Type: application/json' \
  -H 'X-Actor-Id: admin' -H 'X-Actor-Name: 管理员' -H 'X-Actor-Role: admin' \
  -d '{"name":"阳光社区共享厨房","address":"上海","manager_name":"李芳"}'

# 上报高风险异常（自动隔离设备）
curl -X POST http://localhost:8080/api/v1/incidents \
  -H 'Content-Type: application/json' \
  -H 'X-Actor-Id: v1' -H 'X-Actor-Name: 志愿者' -H 'X-Actor-Role: volunteer' \
  -d '{
    "equipment_id":"<id>",
    "category":"gas",
    "risk_level":"high",
    "title":"燃气味",
    "occurred_at":"2026-01-01T10:00:00Z",
    "idempotency_key":"demo-001"
  }'

# 错误响应示例（稳定 code + request_id）
# {"error":{"code":"invalid_state_transition","message":"...","request_id":"..."}}
```

完整规范见 `api/openapi/openapi.json` 或运行中的 `/api/v1/openapi.json`。

## 测试命令

```bash
# Go
make fmt
make vet
make test         # go test ./...
make test-race    # go test -race ./...
make tidy         # go mod tidy
make build        # go build ./...

# 前端
make web-test     # vitest --run
make web-build    # vue-tsc + vite build

# 一键全套
make all          # fmt, vet, test, web-build
```

测试自包含：使用内存仓储 `application.NewInMemoryDeps`，不要求运行 PostgreSQL。`go test -race ./...` 覆盖并发幂等键与乐观并发场景。

## 实际验证结果

| 命令 | 结果 |
| --- | --- |
| `gofmt -l .` | 通过（无输出） |
| `go mod tidy` | 通过 |
| `go build ./...` | 通过 |
| `go test ./...` | 通过 |
| `go test -race ./...` | 通过 |
| `go vet ./...` | 通过 |
| `npm install`（web/） | 通过 |
| `npm run test`（web/） | 通过 |
| `npm run build`（web/） | 通过 |

## 安全与运维

- `Recover` 中间件捕获 panic，返回 500 + `request_id`。
- `SecurityHeaders` 设置 `X-Content-Type-Options`、`X-Frame-Options`、`Referrer-Policy` 等。
- CORS 通过 `gin-contrib/cors` 配置；默认仅允许本地前端来源。
- 附件上传校验类型与大小（`storage.Validate`），随机目录名规避冲突与路径穿越。
- `ActorInjector` 与 `Authorize` 实现基于角色（admin/manager/volunteer）的简单权限控制；`admin` 全量放行。
- `AccessLog` 写入结构化日志（含 `request_id`、状态码、延迟）。
- 审计日志：所有写操作通过 `application.audit` 写入 `AuditRepository`；`/api/v1/audit/export` 提供 CSV 导出。
- 敏感字段脱敏：DSN / 密码仅在 `Config` 中流转，不出现在日志或响应中。
