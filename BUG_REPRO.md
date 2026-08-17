# Bug 是什么

不同幂等发布产生的两条同标题公告都会保存，但站内提醒按用户、类型和标题去重，导致第二条公告没有对应提醒；提醒也无法指向具体公告。

# 如何触发

在项目根目录执行：

```bash
go test ./internal/application -run '^TestAnnouncementReminderIdentitySeparatesSameTitlePublications$' -count=1
```

# 错误信息

```text
announcement reminders=1 sources=map[string]bool{}
```
