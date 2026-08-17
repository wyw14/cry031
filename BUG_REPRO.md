# Bug 是什么

负责人取消活动后，活动状态没有进入已取消，岗位仍被重新计算为开放；候补认领也没有一并取消，后续撤销认领或手动递补会再次激活候补成员。

# 如何触发

在项目根目录执行：

```bash
go test ./...
```

# 错误信息

```text
late claim error = <nil>
promotion after cancellation error=<nil>, want activity closed
cancelled activity error = <nil>, want activity is not accepting claims
```
