# Bug 是什么

个人服务记录列表收到白名单之外的排序值时，非法筛选错误在应用层丢失错误链，HTTP 列表专用错误响应又绕过统一契约，最终返回 500、没有字段提示且 request_id 为空。

# 如何触发

在项目根目录执行：

```bash
go test ./tests -run '^TestServiceRecordFilterErrorContract010$' -count=1
```

# 错误信息

```text
invalid record sort status=500 body={"error":{"code":"internal_error","message":"服务器内部错误","request_id":""}}
```
