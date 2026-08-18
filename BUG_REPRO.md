# Bug 是什么

设备档案仓储浅拷贝 metadata map，读取结果被修改后会污染后续查询。

# 如何触发

取得档案后改写 metadata，再次读取同一档案。

# 错误信息

`metadata leaked: map[string]string{"serial":"tampered"}`
