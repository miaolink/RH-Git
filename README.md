# RH-GiteaTray

[![Platform](https://img.shields.io/badge/platform-Windows-lightgrey?style=flat-square)](https://www.microsoft.com/windows)
[![Built with](https://img.shields.io/badge/Built%20with-Go-00ADD8?style=flat-square)](https://go.dev)
[![Gitea](https://img.shields.io/badge/Gitea-%E2%89%A5%201.21-teal?style=flat-square)](https://gitea.com)
[![License](LICENSE)](#license)
[![Release](https://img.shields.io/github/v/release/miaolink/RH-Git?style=flat-square)](https://github.com/miaolink/RH-Git/releases/latest)

**English** — RH-GiteaTray is a lightweight Windows tray utility that keeps a self-hosted [Gitea](https://gitea.com) instance one click away. It lives quietly in the system tray and gives you instant visibility of the service state: a green filled-circle icon means *running*, a gray hollow-ring icon means *stopped*. From the tray menu you can start / stop / restart the service, open the web UI or the log file, and toggle boot-time autostart. Health is verified by an HTTP probe against the API (more reliable than watching process names), the tray menu items enable/disable themselves according to the real state, and exiting the tray never stops Gitea — it stays up as a background service.

**中文** — RH-GiteaTray 是一个轻量的 Windows 托盘管理程序,让自托管的 Gitea 仓库服务一目了然、一键可达。托盘常驻系统图标栏,绿色实心圆表示服务运行中,灰色空心圆环表示已停止;托盘菜单可启动 / 停止 / 重启服务、打开管理页面与日志文件、切换开机自启。健康状态通过 HTTP 探活 API 判断(比进程名可靠),菜单项按真实状态自动启用或禁用,而退出托盘不会停止 Gitea —— 它作为后台服务持续运行。

## 功能

- 系统托盘常驻,状态一目了然:运行中绿色实心圆图标 / 已停止灰色空心圆环图标
- 快捷菜单:启动 / 停止 / 重启 / 打开管理页面 / 打开日志,菜单项按当前状态自动启用或禁用
- HTTP 探活判断服务真实可用性(比进程名可靠),状态变化时标题闪烁提示
- 开机自启开关(HKCU Run 键,免管理员权限)
- 托盘启动时自动拉起服务,保证开机自启后服务可用
- 退出托盘不会停止 gitea——它是后台服务,托盘只是管理入口

## 设置(免改代码)

托盘菜单新增"**设置 Settings**"项,点击后浏览器打开设置页,无需修改代码即可按机器调整:

- gitea.exe 完整路径(不同用户安装目录不同,在此填写)
- gitea 工作目录(app.ini 相对路径基准)
- 启动参数
- 健康探测地址、管理页面地址、日志文件路径
- **界面语言**:中文 / English 切换,保存后托盘菜单即时切换为纯中文或纯英文显示

**界面语言**:托盘启动时自动检测系统语言(LANG/LC_ALL 含 zh 则中文),默认中文;可在设置页切换中/英,保存后立即生效。托盘菜单按当前语言单语显示,不再中英并列。配置保存在 `%APPDATA%\RH-GiteaTray\config.json`。保存后立即生效——若 gitea 路径或探测地址有变化,托盘会自动重启服务使新配置生效。首次运行会自动生成默认配置。

### Gitea 服务端下载

托盘管理的是 [Gitea](https://gitea.com) 服务端,需先自行下载安装。官方下载页:

- 最新版本:https://dl.gitea.com/gitea/latest/
- 历史版本:https://dl.gitea.com/gitea/
- Windows x64 直接下载示例(以 28.4.0 为例):
  `https://dl.gitea.com/gitea/28.4.0/gitea-28.4.0-windows-amd64.exe`

下载后把 `gitea.exe` 放到你机器上的固定路径,然后在设置界面填入该路径即可。首次启动 Gitea 需先生成 `app.ini` 配置(见 [Gitea 文档](https://docs.gitea.com/installation/install-from-binary/))。

### 配置项

| 配置项 | 含义 | 默认值 |
| --- | --- | --- |
| `gitea_exe` | gitea 可执行文件 | `D:\git\gitea.exe` |
| `gitea_dir` | gitea 工作目录(app.ini 相对路径基准) | `D:\git` |
| `gitea_args` | 启动参数 | `web` |
| `base_url` | 健康探测地址 | `http://127.0.0.1:3000` |
| `web_url` | 菜单打开的页面地址 | `http://192.168.100.168:3000/` |
| `log_file` | gitea 日志文件路径 | `D:\git\log\gitea.log` |
| `tray_log` | 托盘自身日志路径 | `D:\git\log\rh-tray.log` |
| `language` | 界面语言(zh/en,空=自动检测) | `zh` |

## 构建与运行

```powershell
# 构建(自动走 goproxy.cn 镜像,产出无窗口、嵌入 git.ico 图标的 bin\RH-GiteaTray.exe)
.\build.ps1
.\build.ps1 1.0.0   # 指定版本号,注入到 About 菜单与启动日志

# 直接运行
bin\RH-GiteaTray.exe
```

## 下载

Releases 页面提供免安装的可执行文件:https://github.com/miaolink/RH-Git/releases/latest

下载 `RH-GiteaTray.exe` 直接运行即可,无需安装。

## 开机自启

托盘菜单"**开机自启已开启 Autostart: ON** / "**开机自启已关闭 Autostart: OFF**"项,点击即切换,标题实时反映当前状态。开启后写入当前用户的 Run 键:

`HKCU\Software\Microsoft\Windows\CurrentVersion\Run\RH-GiteaTray`

值为程序完整路径。取消勾选即删除。也可手动执行:

```powershell
# 开启
Set-ItemProperty -Path "HKCU:\Software\Microsoft\Windows\CurrentVersion\Run" -Name "RH-GiteaTray" -Value "D:\git\RH-Git\bin\RH-GiteaTray.exe"
# 关闭
Remove-ItemProperty -Path "HKCU:\Software\Microsoft\Windows\CurrentVersion\Run" -Name "RH-GiteaTray"
```

## 自检模式

`--selftest` 参数启动时自动执行 停止→重启 闭环后退出,用于无人值守验证:

```powershell
bin\RH-GiteaTray.exe --selftest
```

托盘自身日志在 `D:\git\log\rh-tray.log`,记录启动、自检与启停细节。

## 结构

```
main.go      入口、托盘与菜单、状态轮询与可观性同步(图标/标题/提示/菜单可用性)
gitea.go     HTTP 探活、进程启停(windows API 枚举 + 终止)、托盘日志
config.go    运行时配置:JSON 持久化到 %APPDATA%,默认值回退
settings.go  设置页:本地 HTTP 服务 + 浏览器表单,保存即生效
ui.go        语言检测与中/英单语文案,语言切换刷新菜单
autostart.go 开机自启注册表读写
icon.go      程序化生成 32x32 ICO:运行中绿色实心圆 / 停止灰色空心环
git.ico      Gitea 官方图标,经 rsrc 生成 syso 嵌入 exe(资源管理器/任务栏图标)
```