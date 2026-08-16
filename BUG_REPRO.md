# Bug 复现

## Bug 是什么
提交作业时，查询已有提交返回的底层数据库错误被误判为“可以创建”，导致错误被吞掉；老师按作业筛选提交时，作业不存在的错误也没有映射成统一的服务层错误。

## 如何触发
```bash
cd <当前项目目录>
go test ./internal/service -run 'TestSubmitHomeworkDoesNotMaskRepositoryFailure|TestTeacherListSubmissionsMapsHomeworkNotFound' -count=1
```

## 错误信息
```text
SubmitHomework() error = <nil>, want database error
ListSubmissions() error = <nil>, want ErrNotFound
```
