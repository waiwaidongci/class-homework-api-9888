# Bug 复现

## Bug 是什么
查看作业列表和统计信息时，调用方已取消的 context 没有继续传递到 repository 查询，导致取消请求后仍可能返回数据。

## 如何触发
```bash
cd <当前项目目录>
go test ./internal/service -run TestListHomeworksHonorsCanceledContext -count=1
```

## 错误信息
```text
ListHomeworks() error = <nil>, want context.Canceled
```
