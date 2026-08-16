# 项目：班级作业管理系统API

从0做一个Go班级作业管理系统API，用Gin和PostgreSQL实现，角色分为教师和学生。教师可以创建班级、布置作业、设置截止时间、查看学生提交情况、批改打分并留评语；学生可以查看作业、提交文字答案或附件地址、在截止前修改提交。支持按班级和作业查看提交列表、统计已提交和未提交人数、按分数筛选。代码按Go企业分层组织：cmd/api/main.go、cmd/migrate、internal/config、internal/model、internal/repository、internal/service、internal/handler、internal/middleware、internal/router、internal/pkg、migrations。截止时间校验放在service层，重复提交覆盖前要保留修改历史，教师权限通过middleware控制。
