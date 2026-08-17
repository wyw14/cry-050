package httptransport

// OpenAPISpec returns the OpenAPI 3.0 specification as a JSON string. The
// spec is kept as a literal string to avoid needing a code generator at build
// time, satisfying the offline-runnable requirement.
func OpenAPISpec() string {
	return `{
  "openapi": "3.0.3",
  "info": {
    "title": "社区厨房设备安全维护平台 API",
    "version": "1.0.0",
    "description": "社区厨房设备安全维护平台：异常上报、隔离、维修、复检、恢复全流程。"
  },
  "servers": [
    {"url": "/api/v1"}
  ],
  "paths": {
    "/healthz": {"get": {"summary": "存活检查", "responses": {"200": {"description": "ok"}}}},
    "/readyz": {"get": {"summary": "就绪检查", "responses": {"200": {"description": "ready"}}}},
    "/kitchens": {
      "get": {"summary": "厨房列表", "responses": {"200": {"description": "list"}}},
      "post": {"summary": "创建厨房", "responses": {"201": {"description": "created"}}}
    },
    "/kitchens/{id}": {
      "get": {"summary": "厨房详情"},
      "put": {"summary": "更新厨房"},
      "delete": {"summary": "删除厨房"}
    },
    "/equipment": {
      "get": {"summary": "设备列表"},
      "post": {"summary": "创建设备"}
    },
    "/equipment/{id}": {
      "get": {"summary": "设备详情"},
      "put": {"summary": "更新设备"},
      "delete": {"summary": "删除设备"}
    },
    "/incidents": {
      "get": {"summary": "异常列表"},
      "post": {"summary": "上报异常"}
    },
    "/incidents/{id}": {"get": {"summary": "异常详情"}},
    "/incidents/{id}/confirm": {"post": {"summary": "确认异常"}},
    "/incidents/{id}/force_isolate": {"post": {"summary": "强制隔离"}},
    "/incidents/{id}/start_repair": {"post": {"summary": "开始维修"}},
    "/incidents/{id}/complete_repair": {"post": {"summary": "完成维修"}},
    "/incidents/{id}/recover": {"post": {"summary": "恢复使用"}},
    "/incidents/{id}/scrap": {"post": {"summary": "报废设备"}},
    "/incidents/{id}/timeline": {"get": {"summary": "事件时间线"}},
    "/repairs": {"get": {"summary": "维修列表"}, "post": {"summary": "开始维修"}},
    "/repairs/{id}": {"get": {"summary": "维修详情"}},
    "/repairs/{id}/steps": {"post": {"summary": "新增处理步骤"}},
    "/repairs/{id}/parts": {"post": {"summary": "新增备件消耗"}},
    "/repairs/{id}/external": {"post": {"summary": "新增外部服务记录占位"}},
    "/repairs/{id}/complete": {"post": {"summary": "完成维修"}},
    "/repairs/{id}/cancel": {"post": {"summary": "取消维修"}},
    "/inspections/templates": {"get": {"summary": "巡检模板列表"}, "post": {"summary": "创建巡检模板"}},
    "/inspections/tasks": {"get": {"summary": "巡检任务列表"}, "post": {"summary": "创建巡检任务"}},
    "/inspections/tasks/{id}/start": {"post": {"summary": "开始巡检"}},
    "/inspections/tasks/{id}/result": {"post": {"summary": "提交巡检结果"}},
    "/inspections/plans": {"get": {"summary": "维护计划列表"}, "post": {"summary": "创建维护计划"}},
    "/recovery/evidence": {"post": {"summary": "新增复检证据"}},
    "/recovery/incidents/{id}/evidence": {"get": {"summary": "复检证据列表"}},
    "/recovery/inbox": {"get": {"summary": "本地通知收件箱"}},
    "/alerts": {"get": {"summary": "风险告警列表"}},
    "/alerts/open": {"get": {"summary": "未处理告警"}},
    "/alerts/mine": {"get": {"summary": "我的待办告警"}},
    "/alerts/{id}/ack": {"post": {"summary": "确认告警"}},
    "/alerts/{id}/resolve": {"post": {"summary": "解决告警"}},
    "/audit": {"get": {"summary": "审计日志"}},
    "/audit/export": {"get": {"summary": "导出审计日志"}},
    "/audit/profiles": {"get": {"summary": "设备档案列表"}},
    "/attachments": {"post": {"summary": "上传附件"}},
    "/attachments/{path}": {"get": {"summary": "下载附件"}}
  },
  "components": {
    "securitySchemes": {
      "actor_header": {
        "type": "apiKey",
        "in": "header",
        "name": "X-Actor-Id"
      }
    }
  }
}`
}
