# Bug 是什么

维修完成后的公开记录没有停用影响快照，无法同时取得停用边界、持续时间、活动影响和恢复通知状态。

# 如何触发

在当前目录执行 `go test ./internal/domain -run '^TestCompletedRepairPublishesDowntimeImpactSnapshot$' -count=20`。

# 错误信息

`completed repair does not expose a downtime impact snapshot`
