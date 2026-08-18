# Bug 是什么

巡检逾期扫描在 context 已取消后仍返回成功，并继续把任务写成逾期和发送风险告警。

# 如何触发

在逾期扫描开始前取消 context，再调用扫描入口。

# 错误信息

`MarkOverdue error = <nil>, want context.Canceled`
