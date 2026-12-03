# mygo GUI e2e 自动化演示脚本（PowerShell）
# 前置：Go 工具链（>=1.27.3）
# 用法：在 gui-go/ 目录下执行  pwsh scripts/e2e-demo.ps1

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location $root

Write-Host "== 1. 构建测试版应用（e2e 标签：automation 插件 + 内嵌前端） ==" -ForegroundColor Cyan
go build -tags e2e -o build/app-e2e.exe .
if ($LASTEXITCODE -ne 0) { throw "build failed" }

Write-Host "== 2. 安装 mygo-automation CLI（与应用同版本） ==" -ForegroundColor Cyan
$auto = Join-Path (go env GOPATH) "bin/mygo-automation.exe"
if (-not (Test-Path $auto)) {
    go install github.com/egoist/mygo/plugins/automation/cmd/mygo-automation
}

Write-Host "== 3. 启动应用（监听自动化 socket） ==" -ForegroundColor Cyan
$sockDir = Join-Path $env:TEMP "ac-e2e-demo"
New-Item -ItemType Directory -Force -Path $sockDir | Out-Null
$sock = Join-Path $sockDir "app.sock"
if (Test-Path $sock) { Remove-Item $sock -Force }
$env:MYGO_AUTOMATION = $sock
$app = Start-Process -FilePath (Join-Path $root "build/app-e2e.exe") -PassThru
Start-Sleep -Seconds 3

try {
    & $auto open --socket $sock

    Write-Host "== 4. 读取初始 UI 状态 ==" -ForegroundColor Cyan
    & $auto wait --settle
    & $auto eval "document.querySelector('#i18n-hint').textContent"
    & $auto eval "document.querySelector('#app-version').textContent"

    Write-Host "== 5. 驱动拖放转换（AfterChat ZIP 全流程） ==" -ForegroundColor Cyan
    $zip = ($root -replace '\\', '/') + "/testdata/afterchat-sample.zip"
    $result = & $auto eval "__afterchat.handleDrop(['$zip']).then(() => JSON.stringify({phase: __afterchat.state.phase, revealPath: __afterchat.state.revealPath}))"
    Write-Host $result
    if ($result -notmatch '"phase":"success"') { throw "conversion did not succeed: $result" }
    & $auto eval "document.querySelector('#i18n-hint').textContent"

    Write-Host "== 6. 失败路径（无效导出，sidecar 真实运行并流式回传错误） ==" -ForegroundColor Cyan
    $bad = ($root -replace '\\', '/') + "/testdata/chatgpt-test-invalid.json"
    & $auto eval "__afterchat.handleDrop(['$bad']).then(() => JSON.stringify({phase: __afterchat.state.phase, streamed: __afterchat.state.streamLines.length}))"
    & $auto eval "document.querySelector('#details-text').textContent"

    Write-Host "== 7. 截图取证 ==" -ForegroundColor Cyan
    & $auto eval "__afterchat.resetToReady(); __afterchat.handleDrop(['$zip']).then(() => __afterchat.state.phase)"
    & $auto screenshot (Join-Path $root "testdata/e2e-demo-final.png")

    Write-Host "== 演示全部通过 ==" -ForegroundColor Green
} finally {
    & $auto close 2>$null
    Stop-Process -Id $app.Id -Force -ErrorAction SilentlyContinue
}
