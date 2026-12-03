package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseLaunchConfig(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	tests := []struct {
		args     []string
		wantOut  string
		wantLang string
	}{
		{[]string{"app"}, "", ""},
		{[]string{"app", "-o", "D:/out/x.md"}, "D:/out/x.md", ""},
		{[]string{"app", "--output", "D:/out/x.md", "-l", "zh"}, "D:/out/x.md", "zh"},
		{[]string{"app", "-l", "en"}, "", "en"},
		{[]string{"app", "-o"}, "", ""},
	}
	for _, tt := range tests {
		os.Args = tt.args
		config := parseLaunchConfig()
		if config.OutputPath != tt.wantOut || config.Lang != tt.wantLang {
			t.Errorf("args %v: got {%s %s}, want {%s %s}",
				tt.args, config.OutputPath, config.Lang, tt.wantOut, tt.wantLang)
		}
	}
}

func TestPredictOutputPath(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "conversations.json")

	if got := predictOutputPath(nil, input, ""); got != dir {
		t.Errorf("nil converter: got %s, want %s", got, dir)
	}

	cherry := converterCherry
	if got := predictOutputPath(&cherry, input, ""); got != filepath.Join(dir, "cherry-studio-export") {
		t.Errorf("cherry: got %s", got)
	}
	claude := converterClaude
	if got := predictOutputPath(&claude, input, ""); got != filepath.Join(dir, "claude_markdowns") {
		t.Errorf("claude: got %s", got)
	}
	chatgpt := converterChatGPT
	if got := predictOutputPath(&chatgpt, input, ""); got != filepath.Join(dir, "chatgpt_markdowns") {
		t.Errorf("chatgpt: got %s", got)
	}
	deepseek := converterDeepSeek
	if got := predictOutputPath(&deepseek, input, ""); got != filepath.Join(dir, "deepseek_markdowns") {
		t.Errorf("deepseek: got %s", got)
	}

	// 显式输出路径优先
	explicit := filepath.Join("D", "explicit.md")
	if got := predictOutputPath(nil, input, explicit); got != explicit {
		t.Errorf("explicit output: got %s", got)
	}
}

func TestPredictOutputPathDirInput(t *testing.T) {
	dir := t.TempDir()
	if got := predictOutputPath(nil, dir, ""); got != dir {
		t.Errorf("dir input: got %s, want %s", got, dir)
	}
}

func TestUnpackDestination(t *testing.T) {
	tests := []struct {
		input string
		out   string
		want  string
	}{
		{filepath.Join("D", "a", "afterchat.zip"), "", filepath.Join("D", "a", "afterchat")},
		{filepath.Join("D", "a", "afterchat.zip"), filepath.Join("D", "dest", "result.zip"), filepath.Join("D", "dest")},
		{filepath.Join("D", "a", "afterchat.zip"), filepath.Join("D", "dest", "result"), filepath.Join("D", "dest", "result")},
	}
	for _, tt := range tests {
		if got := unpackDestination(tt.input, tt.out); got != tt.want {
			t.Errorf("unpackDestination(%s, %s): got %s, want %s", tt.input, tt.out, got, tt.want)
		}
	}
}

func TestBuildArgs(t *testing.T) {
	got := buildArgs("D:/in.json", "D:/out.md")
	want := []string{"D:/in.json", "-o", "D:/out.md"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := buildArgs("D:/in.json", ""); len(got) != 1 {
		t.Errorf("no output: got %v", got)
	}
}

func makeTestZip(t *testing.T, entries map[string]string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.zip")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := zip.NewWriter(f)
	for name, content := range entries {
		fw, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestIsAfterChatZip(t *testing.T) {
	// 仅 Markdown：是 AfterChat 归档包
	if !isAfterChatZip(makeTestZip(t, map[string]string{
		"2024-01-01 chat.md": "hello",
		"notes/2024.md":      "world",
	})) {
		t.Error("md-only zip should be an afterchat zip")
	}
	// 含原始平台 JSON：不是
	if isAfterChatZip(makeTestZip(t, map[string]string{
		"conversations.json": "[]",
		"readme.md":          "",
	})) {
		t.Error("zip with raw json should not be an afterchat zip")
	}
	if isAfterChatZip(makeTestZip(t, map[string]string{
		"conversations.db": "",
	})) {
		t.Error("zip with raw db should not be an afterchat zip")
	}
	// 非 zip 文件
	if isAfterChatZip(filepath.Join(t.TempDir(), "missing.zip")) {
		t.Error("missing file should not be an afterchat zip")
	}
}

func TestUnpackZip(t *testing.T) {
	source := makeTestZip(t, map[string]string{
		"a.md":       "content-a",
		"sub/b.md":   "content-b",
		"../evil.md": "should-skip",
		"sub/":       "",
	})
	dest := filepath.Join(t.TempDir(), "out")

	count, err := unpackZip(source, dest)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Errorf("count = %d, want 2", count)
	}
	if data, err := os.ReadFile(filepath.Join(dest, "a.md")); err != nil || string(data) != "content-a" {
		t.Errorf("a.md: %q, %v", data, err)
	}
	if data, err := os.ReadFile(filepath.Join(dest, "sub", "b.md")); err != nil || string(data) != "content-b" {
		t.Errorf("sub/b.md: %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(dest, "..", "evil.md")); err == nil {
		t.Error("path traversal entry must be skipped")
	}
}

func TestDirectoryContainsJSON(t *testing.T) {
	dir := t.TempDir()
	if ok, _ := directoryContainsJSON(dir); ok {
		t.Error("empty dir should have no json")
	}
	if err := os.WriteFile(filepath.Join(dir, "data.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !mustContains(t, dir) {
		t.Error("dir with json should report true")
	}
	nested := filepath.Join(dir, "nested")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nested, "x.JSON"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !mustContains(t, dir) {
		t.Error("nested json (case-insensitive) should report true")
	}
}

func mustContains(t *testing.T, dir string) bool {
	t.Helper()
	got, err := directoryContainsJSON(dir)
	if err != nil {
		t.Fatal(err)
	}
	return got
}
