# Bug

已隔离设备可以不经过维修直接变为待机状态。

## Trigger

创建或取得 isolated 设备，直接请求将状态设置为 standby。

## Error

状态转换返回成功，设备绕过 repairing 阶段。
