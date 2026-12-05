# 一键构建:产出无控制台窗口、嵌入 git.ico 图标的托盘程序到 bin\RH-GiteaTray.exe
# 用法: .\build.ps1              → 用默认版本号(dev)
#        .\build.ps1 1.0.0        → 注入指定版本号
param([string]$Version = "dev")

$ErrorActionPreference = "Stop"
Set-Location -LiteralPath $PSScriptRoot

# 本机直连 proxy.golang.org 超时,走国内镜像。
$env:GOPROXY = "https://goproxy.cn,direct"
$env:GOFLAGS = "-mod=mod"

# 从 git.ico 生成 Windows 资源 syso,go build 自动链接进 exe(任务栏/资源管理器图标)。
# 用 `go env GOPATH` 取路径,不依赖调用方 shell 的环境变量。
$gopath = (go env GOPATH).Trim()
if (-not $gopath) {
    throw "无法获取 GOPATH,请确认已安装 Go"
}
$rsrc = Join-Path $gopath "bin\rsrc.exe"
if (-not (Test-Path $rsrc)) {
    go install github.com/akavel/rsrc@latest
}
& $rsrc -ico git.ico -o resource_windows_amd64.syso
if ($LASTEXITCODE -ne 0) { throw "rsrc 生成图标资源失败" }

New-Item -ItemType Directory -Force -Path "bin" | Out-Null

go build -trimpath -ldflags "-H windowsgui -s -w -X main.version=$Version" -o "bin\RH-GiteaTray.exe" .
if ($LASTEXITCODE -ne 0) { throw "go build 失败" }

Write-Output "构建完成: $PSScriptRoot\bin\RH-GiteaTray.exe (version=$Version)"
