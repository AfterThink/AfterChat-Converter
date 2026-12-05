package main

import (
	"bufio"
	"bytes"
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

// sidecarFS 内嵌单个 afterchat CLI（由 cmd/prepare-sidecars 从 workspace
// 编译产物复制而来）。运行时解压到用户缓存目录，再以子进程方式调用。
//
//go:embed all:sidecars
var sidecarFS embed.FS

// LaunchConfig 启动参数：导入模式的固定输出路径与界面语言。
type LaunchConfig struct {
	OutputPath string `json:"outputPath"`
	Lang       string `json:"lang"`
}

// InputInfo 输入探测结果，由 `afterchat inspect --json` 映射而来。
// Rejected 表示 CLI 明确判定不支持该后缀/容器。
type InputInfo struct {
	Path       string `json:"path"`
	Name       string `json:"name"`
	IsDir      bool   `json:"isDir"`
	Rejected   bool   `json:"rejected"`
	Supported  bool   `json:"supported"`
	Source     string `json:"source,omitempty"`
	Confidence string `json:"confidence,omitempty"`
	OutputKind string `json:"outputKind,omitempty"`
	OutputExt  string `json:"outputExt,omitempty"`
	Archive    bool   `json:"archive,omitempty"`
}

// ConvertRequest 一次转换请求。始终走 `afterchat auto`，由 CLI 负责
// 来源判定、回退与 AfterChat ZIP 解包。
type ConvertRequest struct {
	InputPath  string `json:"inputPath"`
	OutputPath string `json:"outputPath,omitempty"`
}

// ConvertResult 转换结果。ErrorCode 直接映射 CLI 的 JSON 错误码，
// 前端不再靠正则猜错误类型。
type ConvertResult struct {
	ExitCode   int    `json:"exitCode"`
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	OutputPath string `json:"outputPath"`
	ErrorCode  string `json:"errorCode,omitempty"`
	Message    string `json:"message,omitempty"`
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
			{Name: "Export Files", Extensions: []string{"json", "zip", "db", "sqlite"}},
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
		Filters:     []mygo.FileFilter{{Name: "Export", Extensions: []string{"md", "zip"}}},
	})
	if err != nil {
		return "", err
	}
	return path, nil
}

// InspectInput 调用 `afterchat inspect --json`，把探测结果映射成 InputInfo。
func (App) InspectInput(path string) (InputInfo, error) {
	exe, err := ensureSidecar()
	if err != nil {
		return InputInfo{}, err
	}

	stdout, stderr, exitCode, err := runCapture(exe, buildInspectArgs(path))
	if err != nil {
		return InputInfo{}, err
	}

	var payload inspectPayload
	if err := json.Unmarshal(stdout, &payload); err != nil {
		return InputInfo{}, fmt.Errorf(
			"inspect 失败（exit %d）：%s",
			exitCode,
			firstNonEmpty(strings.TrimSpace(stderr), strings.TrimSpace(string(stdout))),
		)
	}
	if !payload.OK {
		return InputInfo{}, fmt.Errorf("%s", firstNonEmpty(payload.Message, "inspect failed"))
	}

	info := inputInfoFromPayload(path, payload)
	return info, nil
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

// RunConversion 调用 `afterchat auto --json`。stdout 严格是单个 JSON，
// 进度/日志从 stderr 逐行流式发给页面。
func (App) RunConversion(ctx context.Context, req ConvertRequest, lines *mygo.Channel[string]) (ConvertResult, error) {
	exe, err := ensureSidecar()
	if err != nil {
		return ConvertResult{}, err
	}

	cmd := exec.CommandContext(ctx, exe, buildConvertArgs(req.InputPath, req.OutputPath)...)
	hideConsoleWindow(cmd)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return ConvertResult{}, fmt.Errorf("无法创建 afterchat stdout 管道: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return ConvertResult{}, fmt.Errorf("无法创建 afterchat stderr 管道: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return ConvertResult{}, fmt.Errorf("无法启动 afterchat: %w", err)
	}

	var (
		wg        sync.WaitGroup
		stdoutBuf strings.Builder
		stderrBuf strings.Builder
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(&stdoutBuf, stdout)
	}()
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
			return ConvertResult{}, fmt.Errorf("afterchat 运行失败: %w", err)
		}
	}

	result := ConvertResult{
		ExitCode: exitCode,
		Stdout:   strings.TrimSpace(stdoutBuf.String()),
		Stderr:   strings.TrimSpace(stderrBuf.String()),
	}

	payload, parseErr := parseConvertPayload(result.Stdout)
	if parseErr == nil {
		if payload.OK {
			result.OutputPath = chooseOutputPath(payload.Outputs, req.OutputPath, req.InputPath)
		} else {
			result.ErrorCode = payload.Code
			result.Message = payload.Message
		}
	}

	if exitCode != 0 && result.ErrorCode == "" {
		result.ErrorCode = errorCodeFromExit(exitCode)
		result.Message = firstNonEmpty(strings.TrimSpace(result.Stderr), result.Stdout)
	}
	if exitCode == 0 && parseErr != nil {
		return ConvertResult{}, fmt.Errorf("afterchat 返回了无效 JSON: %w", parseErr)
	}

	return result, nil
}

// ---- afterchat 调用 ----

type inspectPayload struct {
	OK         bool    `json:"ok"`
	Path       string  `json:"path"`
	Kind       string  `json:"kind"`
	Supported  bool    `json:"supported"`
	Source     *string `json:"source"`
	Confidence string  `json:"confidence"`
	Archive    bool    `json:"archive"`
	OutputKind string  `json:"outputKind"`
	OutputExt  *string `json:"outputExt"`
	Reason     *string `json:"reason"`
	Code       string  `json:"code"`
	Message    string  `json:"message"`
}

type convertPayload struct {
	OK            bool     `json:"ok"`
	Source        string   `json:"source"`
	Outputs       []string `json:"outputs"`
	Conversations int      `json:"conversations"`
	Failed        int      `json:"failed"`
	Warnings      []string `json:"warnings"`
	Code          string   `json:"code"`
	Message       string   `json:"message"`
}

func buildInspectArgs(inputPath string) []string {
	return []string{"inspect", inputPath, "--json"}
}

func buildConvertArgs(inputPath, outputPath string) []string {
	args := []string{"auto", inputPath}
	if outputPath != "" {
		args = append(args, "-o", outputPath)
	}
	args = append(args, "--json")
	return args
}

func inputInfoFromPayload(path string, payload inspectPayload) InputInfo {
	info := InputInfo{
		Path:       path,
		Name:       filepath.Base(path),
		IsDir:      payload.Kind == "dir",
		Rejected:   !payload.Supported,
		Supported:  payload.Supported,
		Confidence: payload.Confidence,
		OutputKind: payload.OutputKind,
		Archive:    payload.Archive,
	}
	if payload.Source != nil {
		info.Source = *payload.Source
	}
	if payload.OutputExt != nil {
		info.OutputExt = *payload.OutputExt
	}
	return info
}

func parseConvertPayload(stdout string) (convertPayload, error) {
	var payload convertPayload
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		return convertPayload{}, err
	}
	return payload, nil
}

func chooseOutputPath(outputs []string, requested, inputPath string) string {
	if len(outputs) > 0 {
		return outputs[0]
	}
	if requested != "" {
		return requested
	}
	if info, err := os.Stat(inputPath); err == nil && info.IsDir() {
		return inputPath
	}
	return filepath.Dir(inputPath)
}

func errorCodeFromExit(exitCode int) string {
	switch exitCode {
	case 2:
		return "usage"
	case 3:
		return "unsupported"
	case 4:
		return "not_found"
	case 5:
		return "parse_failed"
	case 6:
		return "conversion_failed"
	default:
		return "internal"
	}
}

func runCapture(exe string, args []string) ([]byte, string, int, error) {
	cmd := exec.Command(exe, args...)
	hideConsoleWindow(cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	exitCode := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			return nil, "", 0, err
		}
	}
	return stdout.Bytes(), stderr.String(), exitCode, nil
}

var (
	sidecarOnce sync.Once
	sidecarPath string
	sidecarErr  error
)

// ensureSidecar 把内嵌的 afterchat 二进制解压到用户缓存目录，按版本分目录，
// 已存在且内容一致时跳过。
func ensureSidecar() (string, error) {
	sidecarOnce.Do(func() {
		version := mygo.App.Version()
		cache, err := mygo.App.Path(mygo.PathCache)
		if err != nil {
			sidecarErr = err
			return
		}
		dir := filepath.Join(cache, "sidecars", version)
		entries, err := sidecarFS.ReadDir("sidecars")
		if err != nil {
			sidecarErr = fmt.Errorf("读取内嵌 sidecar 失败：%w", err)
			return
		}

		var name string
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasPrefix(entry.Name(), "afterchat") {
				name = entry.Name()
				break
			}
		}
		if name == "" {
			sidecarErr = fmt.Errorf("内嵌 sidecar 中没有 afterchat 二进制")
			return
		}

		data, err := sidecarFS.ReadFile("sidecars/" + name)
		if err != nil {
			sidecarErr = fmt.Errorf("读取内嵌 sidecar %s 失败：%w", name, err)
			return
		}
		target := filepath.Join(dir, name)
		if existing, err := os.ReadFile(target); err == nil && bytes.Equal(existing, data) {
			sidecarPath = target
			return
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			sidecarErr = err
			return
		}
		if err := os.WriteFile(target, data, 0o755); err != nil {
			sidecarErr = fmt.Errorf("解压 sidecar %s 失败：%w", name, err)
			return
		}
		sidecarPath = target
	})
	return sidecarPath, sidecarErr
}

// streamInto 把命令 stderr 逐行流式发给页面并收集到 buffer。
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

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

// ---- 启动参数 ----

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
