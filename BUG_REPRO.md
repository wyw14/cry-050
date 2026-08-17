# Bug 是什么

高风险异常的隔离时间由应用层事后取时钟补写，可能脱离异常创建时确定的上报边界。

# 如何触发

在当前目录执行 `go test ./internal/application -run '^TestIncidentCreateKeepsAutomaticIsolationOnReportBoundary$' -count=20`。

# 错误信息

`automatic isolation ... drifted from report boundary ...`
