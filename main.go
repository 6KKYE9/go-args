// go-args 是一个零依赖的命令行参数解析与自检小工具。
// 它能把一段参数（或真实 os.Args）解析成：命名选项（-k=v / -k v / --flag）、
// 布尔开关（-bool）、位置参数，并以结构化方式输出，方便调试或教学。
package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
)

// Parsed 是解析结果。
type Parsed struct {
	Options map[string]string // -k=v 或 -k v 收集到的键值
	Flags   map[string]bool   // 独立布尔开关
	Pos     []string          // 位置参数
}

// Parse 解析参数切片。
// 规则：
//   - "--key" 或 "-key" 单独出现 → 记为布尔开关 true（除非后面紧跟非 - 值，则视为键值）
//   - "--key=value" / "-key=value" → 键值对
//   - "--key value" / "-key value" → 键值对（值为下一个参数）
//   - 其余为位置参数
func Parse(args []string) *Parsed {
	p := &Parsed{Options: map[string]string{}, Flags: map[string]bool{}, Pos: []string{}}
	i := 0
	for i < len(args) {
		a := args[i]
		if isFlag(a) {
			double := strings.HasPrefix(a, "--")
			key := a[1:]
			if strings.HasPrefix(key, "-") {
				key = key[1:] // 去掉第二个横杠
			}
			if eq := strings.Index(key, "="); eq >= 0 {
				p.Options[key[:eq]] = key[eq+1:]
				i++
				continue
			}
			// 单字符短开关（如 -v）一律视为布尔开关，不吸收下一个值，
			// 避免 -v file 被误解析成 v=file。双横杠（--b）即使是单字符也按长选项。
			if len(key) == 1 && !double {
				p.Flags[key] = true
				i++
				continue
			}
			// 长选项：看下一个参数是否像值（非 - 开头，或本身就是 - 数字）
			if i+1 < len(args) && (!isFlag(args[i+1]) || looksLikeNegativeNumber(args[i+1])) {
				p.Options[key] = args[i+1]
				i += 2
				continue
			}
			p.Flags[key] = true
			i++
			continue
		}
		p.Pos = append(p.Pos, a)
		i++
	}
	return p
}

func isFlag(s string) bool {
	return strings.HasPrefix(s, "-") && s != "-"
}

// looksLikeNegativeNumber 判断像负数（如 -5），避免被当开关。
func looksLikeNegativeNumber(s string) bool {
	if len(s) < 2 || s[0] != '-' {
		return false
	}
	_, err := fmt.Sscanf(s, "%f", new(float64))
	return err == nil
}

// String 把解析结果渲染成可读文本。
func (p *Parsed) String() string {
	var sb strings.Builder
	sb.WriteString("选项 (options):\n")
	keys := make([]string, 0, len(p.Options))
	for k := range p.Options {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		sb.WriteString("  (无)\n")
	}
	for _, k := range keys {
		fmt.Fprintf(&sb, "  %s = %s\n", k, p.Options[k])
	}
	sb.WriteString("开关 (flags):\n")
	fkeys := make([]string, 0, len(p.Flags))
	for k := range p.Flags {
		fkeys = append(fkeys, k)
	}
	sort.Strings(fkeys)
	if len(fkeys) == 0 {
		sb.WriteString("  (无)\n")
	}
	for _, k := range fkeys {
		fmt.Fprintf(&sb, "  %s = %v\n", k, p.Flags[k])
	}
	sb.WriteString("位置参数 (positional):\n")
	if len(p.Pos) == 0 {
		sb.WriteString("  (无)\n")
	}
	for i, v := range p.Pos {
		fmt.Fprintf(&sb, "  [%d] %s\n", i, v)
	}
	return sb.String()
}

// asJSON 返回简化 JSON（避免引入额外依赖，手写拼装）。
func (p *Parsed) asJSON() string {
	var sb strings.Builder
	sb.WriteString("{\n")
	sb.WriteString("  \"options\": {")
	okeys := sortedKeys(p.Options)
	parts := make([]string, 0, len(okeys))
	for _, k := range okeys {
		parts = append(parts, fmt.Sprintf("%q: %q", k, p.Options[k]))
	}
	sb.WriteString(strings.Join(parts, ", "))
	sb.WriteString("},\n")
	sb.WriteString("  \"flags\": {")
	fkeys := sortedKeysBool(p.Flags)
	fparts := make([]string, 0, len(fkeys))
	for _, k := range fkeys {
		fparts = append(fparts, fmt.Sprintf("%q: %v", k, p.Flags[k]))
	}
	sb.WriteString(strings.Join(fparts, ", "))
	sb.WriteString("},\n")
	sb.WriteString("  \"positional\": [")
	q := make([]string, len(p.Pos))
	for i, v := range p.Pos {
		q[i] = fmt.Sprintf("%q", v)
	}
	sb.WriteString(strings.Join(q, ", "))
	sb.WriteString("]\n}")
	return sb.String()
}

func sortedKeys(m map[string]string) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func sortedKeysBool(m map[string]bool) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func usage() {
	fmt.Print(`go-args 命令行参数解析器

用法（解析示例字符串）:
  go-args -demo "-name=foo -v --count 3 file1 file2"
  go-args -raw "-name=foo -v --count 3 file1 file2" -json

选项:
  -demo  后接一段待解析的参数串（用引号包住）
  -raw   同 -demo，直接给参数串
  -json  以 JSON 形式输出（默认文本）
  （不带参数则解析当前进程的 os.Args[1:]）
`)
}

func main() {
	demo := flag.String("demo", "", "待解析的参数串")
	raw := flag.String("raw", "", "同 -demo")
	asJSON := flag.Bool("json", false, "以 JSON 输出")
	flag.Usage = usage
	flag.Parse()

	input := *demo
	if input == "" {
		input = *raw
	}

	var args []string
	if input != "" {
		// 用一个临时 flag.FlagSet 把字符串按 shell 风格切分（简单按空格，引号内不拆）
		args = splitArgs(input)
	} else {
		args = flag.Args()
		if len(args) == 0 {
			// 解析真实 os.Args（去掉程序名）
			args = os.Args[1:]
		}
	}

	parsed := Parse(args)
	if *asJSON {
		fmt.Println(parsed.asJSON())
	} else {
		fmt.Print(parsed.String())
	}
}

// splitArgs 把一段参数串按空格切分，支持双引号/单引号包裹（不展开内部空格）。
func splitArgs(s string) []string {
	var out []string
	var cur strings.Builder
	inQuote := byte(0)
	has := false
	flush := func() {
		if has {
			out = append(out, cur.String())
		}
		cur.Reset()
		has = false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case inQuote != 0:
			if c == inQuote {
				inQuote = 0
			} else {
				cur.WriteByte(c)
				has = true
			}
		case c == '"' || c == '\'':
			inQuote = c
			has = true
		case c == ' ' || c == '\t':
			flush()
		default:
			cur.WriteByte(c)
			has = true
		}
	}
	flush()
	return out
}
