# Bug 是什么

同一志愿者并发认领两个时间重叠活动时，两个请求都能从旧快照通过冲突检查，并在版本冲突合并后同时形成有效认领、占用两个岗位名额。

# 如何触发

在项目根目录执行：

```bash
go test -race ./tests -run '^TestClaimSchedulingRegression009$' -count=20
```

# 错误信息

```text
overlapping claims succeeded=2 schedule_conflicts=0
```
