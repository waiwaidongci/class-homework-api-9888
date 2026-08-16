# Bug 复现

## Bug 是什么
提交修改历史归一化时，defer 在返回前清空了切片，导致明明有多条历史记录，接口仍返回空数组。

## 如何触发
```bash
cd <当前项目目录>
go test ./internal/service -run TestListSubmissionHistoryKeepsAllVersions -count=1
```

## 错误信息
```text
ListSubmissionHistory() returned 0 entries, want 2
```
