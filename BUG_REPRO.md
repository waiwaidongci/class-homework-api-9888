# Bug 复现

## Bug 是什么
老师批改提交后，服务返回的提交对象里评分相关字段被置空，前端拿不到分数、批改人和批改时间。

## 如何触发
```bash
cd <当前项目目录>
go test ./internal/service -run TestGradeSubmissionReturnsGradingMetadata -count=1
```

## 错误信息
```text
GradeSubmission() returned nil score
```
