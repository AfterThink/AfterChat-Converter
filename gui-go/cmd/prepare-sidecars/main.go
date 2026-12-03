// prepare-sidecars 编译 workspace 内 7 个 Rust 转换器 CLI，并复制到
// gui-go/sidecars/ 供 go:embed 打进 mygo 应用。
//
// 用法（在 gui-go/ 目录下）：
//
//	go run ./cmd/prepare-sidecars            # release 构建
//	go run ./cmd/prepare-sidecars --debug    # debug 构建，开发用更快
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

var binaries = []string{
	"ai-studio",
	"cherry",
	"qwen",
	"claude",
	"rikka",
	"chatgpt",
	"deepseek",
}

func main() {
	debug := flag.Bool("debug", false, "使用 cargo debug 构建而非 release")
	flag.Parse()

	here, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	// gui-go/ 下仓库根在上一级；从任意目录运行时按脚本位置回溯
	if base := filepath.Base(here); base == "prepare-sidecars" {
		here = filepath.Dir(here) // cmd/prepare-sidecars -> gui-go
	}
	guiGo := here
	if filepath.Base(guiGo) != "gui-go" {
		guiGo = filepath.Join(guiGo, "gui-go")
	}
	repoRoot := filepath.Dir(guiGo)
	outDir := filepath.Join(guiGo, "sidecars")

	profile := "release"
	if *debug {
		profile = "debug"
	}

	start := time.Now()
	args := []string{"build", "--bins"}
	if !*debug {
		args = append(args, "--release") // debug 是 cargo 默认 profile，无需传参
	}
	fmt.Printf("cargo build --%s （workspace 二进制）...\n", profile)
	cargo := exec.Command("cargo", args...)
	cargo.Dir = repoRoot
	cargo.Stdout = os.Stdout
	cargo.Stderr = os.Stderr
	if err := cargo.Run(); err != nil {
		log.Fatalf("cargo build 失败: %v", err)
	}

	exeSuffix := ""
	if runtime.GOOS == "windows" {
		exeSuffix = ".exe"
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	for _, bin := range binaries {
		source := filepath.Join(repoRoot, "target", profile, bin+exeSuffix)
		if _, err := os.Stat(source); err != nil {
			log.Fatalf("未找到 sidecar 二进制：%s", source)
		}
		target := filepath.Join(outDir, bin+exeSuffix)
		data, err := os.ReadFile(source)
		if err != nil {
			log.Fatal(err)
		}
		if existing, err := os.ReadFile(target); err == nil && len(existing) == len(data) {
			fmt.Printf("skipped %s (up to date)\n", bin)
			continue
		}
		if err := os.WriteFile(target, data, 0o755); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("copied %s -> %s\n", bin, target)
	}

	fmt.Printf("done in %s\n", time.Since(start).Round(time.Millisecond))
}
