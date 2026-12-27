# go-args

调试命令行参数时，想确认每个 flag 被解析成了啥，总不至于到处打日志吧？

```bash
# 解析一段示例参数（文本输出）
go-args -demo "-name=foo -v --count 3 file1 file2"

# JSON 输出
go-args -demo "-name=foo -v --count 3 file1 file2" -json

# 直接解析本进程的 os.Args
go-args -name=foo -v file1
```

文本输出长这样：

```text
选项 (options):
  count = 3
  name = foo
开关 (flags):
  v = true
位置参数 (positional):
  [0] file1
  [1] file2
```

选项说明：

| 选项 | 说明 |
|------|------|
| `-demo` / `-raw` | 待解析的参数串（用引号包住） |
| `-json` | 以 JSON 形式输出 |

不带任何选项时，解析当前进程的 `os.Args[1:]`。
