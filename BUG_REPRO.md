# Bug 复现

## Bug 是什么
学生查看某个作业的提交列表时，结果中混入了长度占位产生的空白记录，导致返回数量多于学生自己的提交数。

## 如何触发
```bash
cd <当前项目目录>
go test ./internal/service -run TestStudentSubmissionListKeepsOnlyOwnEntries -count=1
```

## 错误信息
```text
ListSubmissions() returned 2 entries, want 1
```
