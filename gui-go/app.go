package main

import (
	"archive/zip"
	"bufio"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo"
)

//go:embed mygo.json
var appConfigFS embed.FS

// sidecarFS 内嵌 7 个 Rust 转换器 CLI（由 cmd/prepare-sidecars 从 workspace
// 编译产物复制而来）。go:embed 把它们打进单个可执行文件，运行时解压到
// 用户缓存目录后以子进程方式调用——沿用 Tauri 版的 sidecar 语义。
//
//go:embed all:sidecars
var sidecarFS embed.FS

type converterKind string

const (
	converterAIStudio converterKind = "ai-studio"
	converterCherry   converterKind = "cherry"
	converterQwen     converterKind = "qwen"
	converterClaude   converterKind = "claude"
	converterRikka    converterKind = "rikka"
	converterChatGPT  converterKind = "chatgpt"
	converterDeepSeek converterKind = "deepseek"
)

var allConverters = []converterKind{
	converterAIStudio,
	converterCherry,
	converterQwen,
	converterClaude,
	converterRikka,
	converterChatGPT,
	converterDeepSeek,
}

// LaunchConfig 启动参数：导入模式的固定输出路径与界面语言。
type LaunchConfig struct {
	OutputPath string `json:"outputPath"`
	Lang       string `json:"lang"`
}

// InputInfo 输入路径的基本信息。Rejected 为 true 表示后缀不在白名单
// （zip/json/无后缀），前端直接显示不识别，不拉起任何 CLI。
type InputInfo struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	IsDir    bool   `json:"isDir"`
	Rejected bool   `json:"rejected"`
}

// ConvertRequest 一次转换请求，Converter 为 nil 时依次尝试全部转换器。
type ConvertRequest struct {
	Converter  *string `json:"converter,omitempty"`
	InputPath  string  `json:"inputPath"`
	OutputPath string  `json:"outputPath,omitempty"`
}

// ConvertResult 转换结果，语义与 Tauri 版 main.rs 的 ConvertResponse 一致。
type ConvertResult struct {
	ExitCode   int    `json:"exitCode"`
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	OutputPath string `json:"outputPath"`
}

// App 暴露给前端页面的服务。页面通过 window.mygo.call("App.Xxx", ...) 调用。
type App struct{}

func (App) Version() string {
	if v := mygo.App.Version(); v != "" {
		return v
	}
	// 裸 go build（dev / e2e）不经 mygo build 的 ldflags 注入版本，回退读配置
	if data, err := appConfigFS.ReadFile("mygo.json"); err == nil {
		var config struct {
			Version string `json:"version"`
		}
		if json.Unmarshal(data, &config) == nil {
			return config.Version
		}
	}
	return ""
}

func (App) LaunchConfig() LaunchConfig {
	return parseLaunchConfig()
}

// ChooseInputFile 打开"选择输入文件"对话框，返回所选路径，取消时返回空串。
func (App) ChooseInputFile(ctx context.Context) (string, error) {
	picked, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: mygo.CallerWindow(ctx),
		Title:  "Select input file",
		Filters: []mygo.FileFilter{
			{Name: "Export Files", Extensions: []string{"json", "zip", "db"}},
		},
	})
	if err != nil {
		return "", err
	}
	if len(picked) == 0 {
		return "", nil
	}
	return picked[0], nil
}

// ChooseDirectory 打开"选择输出目录"对话框，取消时返回空串。
func (App) ChooseDirectory(ctx context.Context, defaultPath string) (string, error) {
	picked, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:      mygo.CallerWindow(ctx),
		Title:       "Select destination...",
		DefaultPath: defaultPath,
		Directory:   true,
	})
	if err != nil {
		return "", err
	}
	if len(picked) == 0 {
		return "", nil
	}
	return picked[0], nil
}

// ChooseSaveFile 打开"另存为"对话框，取消时返回空串。
func (App) ChooseSaveFile(ctx context.Context, defaultPath string) (string, error) {
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      mygo.CallerWindow(ctx),
		Title:       "Select destination...",
		DefaultPath: defaultPath,
		Filters:     []mygo.FileFilter{{Name: "Markdown", Extensions: []string{"md"}}},
	})
	if err != nil {
		return "", err
	}
	return path, nil
}

// InspectInput 校验输入路径存在（目录时还须含 JSON 文件），返回基本信息。
// 后缀白名单：zip / json / 无后缀（aistudio 导出），其余直接拒绝。
func (App) InspectInput(path string) (InputInfo, error) {
	info, err := os.Stat(path)
	if err != nil {
		return InputInfo{}, fmt.Errorf("无法读取输入路径 %s: %w", path, err)
	}

	name := filepath.Base(path)
	if info.IsDir() {
		contains, err := directoryContainsJSON(path)
		if err != nil {
			return InputInfo{}, fmt.Errorf("无法读取目录 %s: %w", path, err)
		}
		if !contains {
			return InputInfo{}, fmt.Errorf("目录中没有可转换的 JSON 文件：%s", path)
		}
		return InputInfo{Path: path, Name: name, IsDir: true}, nil
	}

	switch strings.ToLower(filepath.Ext(path)) {
	case ".zip", ".json", "":
		// 放行：各家导出包与 aistudio 的无后缀 JSON
	default:
		return InputInfo{Path: path, Name: name, Rejected: true}, nil
	}

	return InputInfo{Path: path, Name: name}, nil
}

// RevealInFileManager 在文件管理器中显示输出路径：文件则选中之，目录则打开。
func (App) RevealInFileManager(path string) error {
	target := path
	info, err := os.Stat(path)
	if err != nil {
		parent := filepath.Dir(path)
		if st, err := os.Stat(parent); err != nil || !st.IsDir() {
			return fmt.Errorf("输出路径不存在：%s", path)
		}
		target = parent
	} else if info.IsDir() {
		target = path
	}
	return revealPath(target)
}

// RunConversion 执行转换：优先处理 AfterChat ZIP 直接解包；否则拉起
// sidecar CLI。stdout/stderr 逐行经 lines 流式发给页面刷进度，调用结束后
// 返回汇总结果。
func (App) RunConversion(ctx context.Context, req ConvertRequest, lines *mygo.Channel[string]) (ConvertResult, error) {
	inputPath := req.InputPath
	var outputPath string
	if req.OutputPath != "" {
		outputPath = req.OutputPath
	}

	// 1. 输入本身是 AfterChat 规范 ZIP 时直接解压提取
	if isAfterChatZip(inputPath) {
		destDir := unpackDestination(inputPath, outputPath)
		count, err := unpackZip(inputPath, destDir)
		if err != nil {
			return ConvertResult{}, fmt.Errorf("解压 AfterChat 归档包失败：%w", err)
		}
		_ = lines.Send(fmt.Sprintf("已直接解压提取 %d 个 AfterChat Markdown 文件至 %s", count, destDir))
		return ConvertResult{
			ExitCode:   0,
			Stdout:     fmt.Sprintf("已直接解压提取 %d 个 AfterChat Markdown 文件至 %s", count, destDir),
			OutputPath: destDir,
		}, nil
	}

	args := buildArgs(inputPath, outputPath)

	// 2. 指定转换器时只跑那一个
	if req.Converter != nil && *req.Converter != "" {
		kind := converterKind(*req.Converter)
		result, err := runSidecar(ctx, kind, args, lines)
		if err != nil {
			return ConvertResult{}, err
		}
		result.OutputPath = predictOutputPath(&kind, inputPath, outputPath)
		return result, nil
	}

	// 3. 未指定时依次尝试全部转换器，首个 exit 0 者胜出
	lastError := ""
	for _, kind := range allConverters {
		result, err := runSidecar(ctx, kind, args, lines)
		if err != nil {
			return ConvertResult{}, err
		}
		if result.ExitCode == 0 {
			result.OutputPath = predictOutputPath(&kind, inputPath, outputPath)
			return result, nil
		}
		combined := strings.TrimSpace(strings.Join([]string{result.Stderr, result.Stdout}, "\n"))
		if combined != "" {
			if lastError != "" {
				lastError += "\n"
			}
			lastError += combined
		}
	}

	return ConvertResult{
		ExitCode:   1,
		Stderr:     lastError,
		OutputPath: predictOutputPath(nil, inputPath, outputPath),
	}, nil
}

// ---- sidecar 调用 ----

var (
	extractOnce sync.Once
	extractDir  string
	extractErr  error
)

// ensureSidecars 把内嵌的 CLI 二进制解压到用户缓存目录，按版本分目录，
// 已存在且大小一致时跳过。
func ensureSidecars() (string, error) {
	extractOnce.Do(func() {
		version := mygo.App.Version()
		cache, err := mygo.App.Path(mygo.PathCache)
		if err != nil {
			extractErr = err
			return
		}
		dir := filepath.Join(cache, "sidecars", version)
		entries, err := sidecarFS.ReadDir("sidecars")
		if err != nil {
			extractErr = fmt.Errorf("读取内嵌 sidecar 失败：%w", err)
			return
		}
		for _, entry := range entries {
			if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			data, err := sidecarFS.ReadFile("sidecars/" + entry.Name())
			if err != nil {
				extractErr = fmt.Errorf("读取内嵌 sidecar %s 失败：%w", entry.Name(), err)
				return
			}
			target := filepath.Join(dir, entry.Name())
			if st, err := os.Stat(target); err == nil && st.Size() == int64(len(data)) {
				continue
			}
			if err := os.MkdirAll(dir, 0o755); err != nil {
				extractErr = err
				return
			}
			if err := os.WriteFile(target, data, 0o755); err != nil {
				extractErr = fmt.Errorf("解压 sidecar %s 失败：%w", entry.Name(), err)
				return
			}
		}
		extractDir = dir
	})
	return extractDir, extractErr
}

func runSidecar(ctx context.Context, kind converterKind, args []string, lines *mygo.Channel[string]) (ConvertResult, error) {
	dir, err := ensureSidecars()
	if err != nil {
		return ConvertResult{}, fmt.Errorf("无法准备转换器 %s: %w", kind, err)
	}

	exeName := string(kind)
	if filepath.Separator == '\\' {
		exeName += ".exe"
	}
	exePath := filepath.Join(dir, exeName)
	if _, err := os.Stat(exePath); err != nil {
		return ConvertResult{}, fmt.Errorf("无法找到转换器二进制 %s: %w", exeName, err)
	}

	cmd := exec.CommandContext(ctx, exePath, args...)
	hideConsoleWindow(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return ConvertResult{}, fmt.Errorf("无法创建转换器 %s 的 stdout 管道: %w", kind, err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return ConvertResult{}, fmt.Errorf("无法创建转换器 %s 的 stderr 管道: %w", kind, err)
	}
	if err := cmd.Start(); err != nil {
		return ConvertResult{}, fmt.Errorf("无法启动转换器 %s: %w", kind, err)
	}

	var (
		wg        sync.WaitGroup
		stdoutBuf strings.Builder
		stderrBuf strings.Builder
	)
	wg.Add(2)
	go streamInto(&wg, stdout, &stdoutBuf, lines)
	go streamInto(&wg, stderr, &stderrBuf, lines)
	wg.Wait()

	exitCode := 0
	if err := cmd.Wait(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else if ctx.Err() != nil {
			exitCode = -1
		} else {
			return ConvertResult{}, fmt.Errorf("转换器 %s 运行失败: %w", kind, err)
		}
	}

	return ConvertResult{
		ExitCode: exitCode,
		Stdout:   strings.TrimSpace(stdoutBuf.String()),
		Stderr:   strings.TrimSpace(stderrBuf.String()),
	}, nil
}

// streamInto 把命令输出逐行流式发给页面并收集到 buffer。进度条类输出
// （\r 刷新、无换行结尾）按行读取，行内 \r 保留原样。
func streamInto(wg *sync.WaitGroup, r io.Reader, buf *strings.Builder, lines *mygo.Channel[string]) {
	defer wg.Done()
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	first := true
	for scanner.Scan() {
		line := scanner.Text()
		if !first {
			buf.WriteByte('\n')
		}
		first = false
		buf.WriteString(line)
		if lines != nil {
			_ = lines.Send(line)
		}
	}
}

// ---- 输入输出路径逻辑（与 Tauri 版 main.rs 对齐）----

func parseLaunchConfig() LaunchConfig {
	var config LaunchConfig
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		if (args[i] == "-o" || args[i] == "--output") && i+1 < len(args) {
			config.OutputPath = args[i+1]
			i++
			continue
		}
		if (args[i] == "-l" || args[i] == "--lang") && i+1 < len(args) {
			config.Lang = args[i+1]
			i++
			continue
		}
	}
	return config
}

func unpackDestination(inputPath, outputPath string) string {
	if outputPath == "" {
		base := filepath.Base(inputPath)
		if ext := filepath.Ext(base); ext != "" {
			base = strings.TrimSuffix(base, ext)
		}
		if base == "" {
			base = "afterchat_extracted"
		}
		return filepath.Join(filepath.Dir(inputPath), base)
	}
	if strings.EqualFold(filepath.Ext(outputPath), ".zip") {
		return filepath.Dir(outputPath)
	}
	return outputPath
}

func buildArgs(inputPath, outputPath string) []string {
	args := []string{inputPath}
	if outputPath != "" {
		args = append(args, "-o", outputPath)
	}
	return args
}

func predictOutputPath(converter *converterKind, inputPath, outputPath string) string {
	if outputPath != "" {
		return outputPath
	}
	parent := filepath.Dir(inputPath)
	if converter != nil {
		switch *converter {
		case converterCherry:
			return filepath.Join(parent, "cherry-studio-export")
		case converterClaude:
			return filepath.Join(parent, "claude_markdowns")
		case converterChatGPT:
			return filepath.Join(parent, "chatgpt_markdowns")
		case converterDeepSeek:
			return filepath.Join(parent, "deepseek_markdowns")
		}
	}
	if info, err := os.Stat(inputPath); err == nil && info.IsDir() {
		return inputPath
	}
	return parent
}

func directoryContainsJSON(dir string) (bool, error) {
	stack := []string{dir}
	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		entries, err := os.ReadDir(current)
		if err != nil {
			return false, err
		}
		for _, entry := range entries {
			path := filepath.Join(current, entry.Name())
			if entry.IsDir() {
				stack = append(stack, path)
				continue
			}
			if strings.EqualFold(filepath.Ext(entry.Name()), ".json") {
				return true, nil
			}
		}
	}
	return false, nil
}

// ---- AfterChat ZIP（对应 afterchat-chatformat 的 is_afterchat_zip / unpack_zip）----

// isAfterChatZip 报告 ZIP 是否为已符合 AfterChat 规范的归档包：
// 含 Markdown 文件且无原始平台数据文件（json/db/sqlite）。
func isAfterChatZip(zipPath string) bool {
	archive, err := zip.OpenReader(zipPath)
	if err != nil {
		return false
	}
	defer archive.Close()

	hasMD := false
	for _, entry := range archive.File {
		name := strings.ToLower(entry.Name)
		if strings.HasSuffix(name, ".md") {
			hasMD = true
		}
		if strings.HasSuffix(name, ".json") ||
			strings.HasSuffix(name, ".db") ||
			strings.HasSuffix(name, ".sqlite") ||
			strings.HasSuffix(name, ".sqlite3") {
			return false
		}
	}
	return hasMD
}

// unpackZip 把 AfterChat 规范 ZIP 解压提取到目标目录，返回写入的文件数。
func unpackZip(zipPath, outputDir string) (int, error) {
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return 0, err
	}
	archive, err := zip.OpenReader(zipPath)
	if err != nil {
		return 0, fmt.Errorf("failed to read zip %s: %w", zipPath, err)
	}
	defer archive.Close()

	count := 0
	for _, entry := range archive.File {
		name := entry.Name
		// 安全检查：防路径穿越
		if strings.Contains(name, "..") || strings.HasPrefix(name, "/") || strings.HasPrefix(name, `\`) {
			continue
		}
		target := filepath.Join(outputDir, filepath.FromSlash(name))
		if entry.Mode().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return count, err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return count, err
		}
		if err := extractEntry(entry, target); err != nil {
			return count, fmt.Errorf("failed to create %s: %w", target, err)
		}
		count++
	}
	return count, nil
}

func extractEntry(entry *zip.File, target string) error {
	src, err := entry.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, entry.Mode().Perm())
	if err != nil {
		return err
	}
	defer dst.Close()
	_, err = io.Copy(dst, src)
	return err
}
