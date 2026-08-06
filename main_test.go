package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseBasic(t *testing.T) {
	p := Parse([]string{"-name=foo", "-v", "file1", "file2"})
	if p.Options["name"] != "foo" {
		t.Fatalf("name 应为 foo, got %q", p.Options["name"])
	}
	if !p.Flags["v"] {
		t.Fatal("v 应为 true 开关")
	}
	if len(p.Pos) != 2 || p.Pos[0] != "file1" || p.Pos[1] != "file2" {
		t.Fatalf("位置参数异常: %v", p.Pos)
	}
}

func TestParseLongFlag(t *testing.T) {
	p := Parse([]string{"--count", "3", "--verbose"})
	if p.Options["count"] != "3" {
		t.Fatalf("count 应为 3, got %q", p.Options["count"])
	}
	if !p.Flags["verbose"] {
		t.Fatal("verbose 应为开关（放在末尾无后继值）")
	}
	if len(p.Pos) != 0 {
		t.Fatalf("位置参数应无, got %v", p.Pos)
	}

	// 长选项后跟普通值会被吸收为选项值
	p2 := Parse([]string{"--name", "alice", "--verbose", "rest"})
	if p2.Options["name"] != "alice" {
		t.Fatalf("name 应为 alice, got %q", p2.Options["name"])
	}
	if p2.Options["verbose"] != "rest" {
		t.Fatalf("verbose 应吸收后继值 rest, got %q", p2.Options["verbose"])
	}
	if len(p2.Pos) != 0 {
		t.Fatalf("此时位置参数应无, got %v", p2.Pos)
	}
}

func TestParseNegativeValue(t *testing.T) {
	// -offset -5 里的 -5 应作为值而非开关
	p := Parse([]string{"-offset", "-5"})
	if p.Options["offset"] != "-5" {
		t.Fatalf("offset 应为 -5, got %q", p.Options["offset"])
	}
}

func TestParseDoubleDash(t *testing.T) {
	p := Parse([]string{"--key=value"})
	if p.Options["key"] != "value" {
		t.Fatalf("key 应为 value, got %q", p.Options["key"])
	}
}

func TestSplitArgs(t *testing.T) {
	got := splitArgs(`-name="hello world" -v file`)
	want := []string{"-name=hello world", "-v", "file"}
	if len(got) != len(want) {
		t.Fatalf("splitArgs 长度 = %d, want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("splitArgs[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestAsJSON(t *testing.T) {
	p := Parse([]string{"-a=1", "--b", "2", "x"})
	out := p.asJSON()
	if !strings.Contains(out, "\"a\":\"1\"") {
		t.Fatalf("JSON 缺少 a: %q", out)
	}
	if !strings.Contains(out, "\"positional\":[\"x\"]") {
		t.Fatalf("JSON 位置参数异常: %q", out)
	}
}

func TestAsJSONEscaping(t *testing.T) {
	// 值含引号/反斜杠/换行时，必须输出合法 JSON（正确转义）
	p := Parse([]string{`-msg="he said \"hi\"` + "\n" + `end"`})
	out := p.asJSON()
	// 必须用 encoding/json 转义，生成可解析的合法 JSON
	var decoded struct {
		Options map[string]string `json:"options"`
	}
	if err := json.Unmarshal([]byte(out), &decoded); err != nil {
		t.Fatalf("asJSON 输出非法 JSON: %v\n%s", err, out)
	}
	if decoded.Options["msg"] != "\"he said \\\"hi\\\"\nend\"" {
		t.Fatalf("转义后值异常: %q", decoded.Options["msg"])
	}
}

func TestParseEmpty(t *testing.T) {
	p := Parse(nil)
	if len(p.Options) != 0 || len(p.Flags) != 0 || len(p.Pos) != 0 {
		t.Fatal("空输入应全空")
	}
}
