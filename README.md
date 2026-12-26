# Weekly System

我的 Go 学习与学习周报系统练习仓库。

## 已完成小练习
- practice/score：输入 3 名学生成绩并求和
- practice/wordfreq：统计固定句子中各单词出现次数
- weekly-cli v0.1：统计指定目录下 Markdown 文件数、总行数、非空白字符数

## 运行方式
- 成绩程序：进入 practice/score 后执行 `go run .\main.go`
- 词频程序：进入 practice/wordfreq 后执行 `go run .\main.go`
- weekly-cli：进入 weekly-cli 后执行 `go run . ..` 或 `go run . 'E:\周报'`
- 运行 weekly-cli 测试：进入 weekly-cli 后执行 `go test ./...`