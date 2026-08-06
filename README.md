# go-args

零依赖的命令行参数解析与自检小工具。把一段参数解析成命名选项、布尔开关、位置参数，并以文本或 JSON 输出，适合调试参数解析或教学。

## 功能

- 支持 `-k=v`、`--key=value`、`-k v`、`--key value` 键值对
- 支持独立的布尔开关 `-v` / `--verbose`
- 负数值（如 `-5`）自动识别为值而非开关
- 引号包裹的参数按整体解析（如 `"hello world"` 不拆）
- 文本 / JSON 两种输出

## 安装

```bash
go build -o go-args .
```

## 用法

```bash
# 解析一段示例参数（文本输出）
go-args -demo "-name=foo -v --count 3 file1 file2"

# JSON 输出
go-args -demo "-name=foo -v --count 3 file1 file2" -json

# 直接解析本进程的 os.Args
go-args -name=foo -v file1
```

## 示例输出（文本）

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

## 选项

| 选项 | 说明 |
|------|------|
| `-demo` / `-raw` | 待解析的参数串（用引号包住） |
| `-json` | 以 JSON 形式输出 |

不带任何选项时，解析当前进程的 `os.Args[1:]`。

## 测试

```bash
go test ./...
```
