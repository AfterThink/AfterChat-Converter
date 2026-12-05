package main

import (
	"os"
	"path/filepath"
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

func TestBuildArgs(t *testing.T) {
	inspect := buildInspectArgs("D:/in.zip")
	wantInspect := []string{"inspect", "D:/in.zip", "--json"}
	for i := range wantInspect {
		if inspect[i] != wantInspect[i] {
			t.Fatalf("inspect args = %v, want %v", inspect, wantInspect)
		}
	}

	convert := buildConvertArgs("D:/in.zip", "D:/out")
	wantConvert := []string{"auto", "D:/in.zip", "-o", "D:/out", "--json"}
	for i := range wantConvert {
		if convert[i] != wantConvert[i] {
			t.Fatalf("convert args = %v, want %v", convert, wantConvert)
		}
	}

	noOutput := buildConvertArgs("D:/in.zip", "")
	if len(noOutput) != 3 || noOutput[0] != "auto" || noOutput[2] != "--json" {
		t.Fatalf("no output args = %v", noOutput)
	}
}

func TestInputInfoFromPayload(t *testing.T) {
	source := "chatgpt"
	ext := ".md"
	info := inputInfoFromPayload(filepath.Join("dir", "export.zip"), inspectPayload{
		Kind:       "file",
		Supported:  true,
		Source:     &source,
		Confidence: "definite",
		OutputKind: "file",
		OutputExt:  &ext,
	})
	if info.Name != "export.zip" || info.Rejected || !info.Supported {
		t.Fatalf("unexpected info: %+v", info)
	}
	if info.Source != "chatgpt" || info.OutputExt != ".md" || info.OutputKind != "file" {
		t.Fatalf("unexpected mapping: %+v", info)
	}

	rejected := inputInfoFromPayload("x.png", inspectPayload{Supported: false})
	if !rejected.Rejected || rejected.Supported {
		t.Fatalf("rejected mapping: %+v", rejected)
	}

	archive := inputInfoFromPayload("export.zip", inspectPayload{
		Supported: true,
		Archive:   true,
		Kind:      "file",
	})
	if !archive.Archive || archive.Source != "" {
		t.Fatalf("archive mapping: %+v", archive)
	}
}

func TestParseConvertPayload(t *testing.T) {
	success, err := parseConvertPayload(`{"ok":true,"source":"chatgpt","outputs":["a.zip"],"conversations":2}`)
	if err != nil {
		t.Fatal(err)
	}
	if !success.OK || success.Source != "chatgpt" || len(success.Outputs) != 1 {
		t.Fatalf("success payload: %+v", success)
	}

	failure, err := parseConvertPayload(`{"ok":false,"code":"parse_failed","message":"bad input"}`)
	if err != nil {
		t.Fatal(err)
	}
	if failure.OK || failure.Code != "parse_failed" || failure.Message != "bad input" {
		t.Fatalf("failure payload: %+v", failure)
	}

	if _, err := parseConvertPayload("not json"); err == nil {
		t.Fatal("invalid json should error")
	}
}

func TestChooseOutputPath(t *testing.T) {
	if got := chooseOutputPath([]string{"D:/out.zip"}, "D:/ignored", "D:/in.zip"); got != "D:/out.zip" {
		t.Fatalf("outputs should win: %s", got)
	}
	if got := chooseOutputPath(nil, "D:/explicit", "D:/in.zip"); got != "D:/explicit" {
		t.Fatalf("requested should be fallback: %s", got)
	}
	dir := t.TempDir()
	if got := chooseOutputPath(nil, "", dir); got != dir {
		t.Fatalf("dir input fallback: %s", got)
	}
}

func TestErrorCodeFromExit(t *testing.T) {
	cases := map[int]string{
		2: "usage",
		3: "unsupported",
		4: "not_found",
		5: "parse_failed",
		6: "conversion_failed",
		9: "internal",
	}
	for code, want := range cases {
		if got := errorCodeFromExit(code); got != want {
			t.Errorf("exit %d: got %s, want %s", code, got, want)
		}
	}
}
