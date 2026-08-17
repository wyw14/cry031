# Bug 是什么

负责人工作台的活动结束复盘列表错误依赖仍然存在的运营岗位。已经完成的活动在岗位被归档，或从未创建过岗位时，不再出现在 `completed_recaps` 中。

# 如何触发

1. 准备一个状态为 `completed`、属于当前负责人小队且没有任何岗位记录的活动。
2. 以该小队负责人身份读取工作台。
3. 运行 `go test ./tests -run '^TestCompletedActivityWithoutSlotsRemainsInDashboard011$' -count=1`。

# 错误信息

```text
--- FAIL: TestCompletedActivityWithoutSlotsRemainsInDashboard011
    dashboard_recap_contract_test.go:38: completed activity "activity-cleanup" disappeared after its operational slots were archived
FAIL
```
