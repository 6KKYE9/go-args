# go-args

把一段命令行参数解析成命名选项、布尔开关和位置参数，再用文本或 JSON 打出来。拿来调试参数解析还挺方便。

支持的写法：

- 键值对：`-k=v`、`--key=value`、`-k v`、`--key value`
- 独立的布尔开关：`-v` / `--verbose`
- 负数值（如 `-5`）会被当成值，不会误判成开关
- 引号包裹的参数当整体处理（`"hello world"` 不会拆开）

JSON 输出使用标准库 `encoding/json` 生成，值里的引号、反斜杠、换行等
特殊字符会被正确转义，保证输出是合法 JSON，可被其它程序直接解析。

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
