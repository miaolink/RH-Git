package main

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/getlantern/systray"
)

// version 通过 ldflags 在构建时注入,缺省为 dev。
var version = "dev"

var (
	statusMu sync.Mutex
	running  bool

	iconGreen []byte
	iconGray  []byte
	exePath   string

	itemStart *systray.MenuItem
	itemStop  *systray.MenuItem
)

// autostartOn 开机自启的期望状态(不依赖菜单项被点击后自动翻转的 Checked)。
// systray 在 Windows 上点击复选项后 Checked() 会立即翻转,因此必须自己跟踪。
var autostartOn bool

// cfg 运行时配置,来自 config.json(设置界面可改)。
var cfg AppConfig

func main() {
	exePath, _ = os.Executable()
	cfg = loadConfig()
	logTray("main: boot, version=%s, cfg=%+v, selftest=%v", version, cfg, func() string { if len(os.Args) > 1 { return os.Args[1] }; return "" }())
	iconGreen = buildIcon(true)
	iconGray = buildIcon(false)

	// 托盘启动即保证服务可用(开机自启场景)。
	lastState, _ := healthOK()
	if !lastState {
		if err := startGitea(); err != nil {
			notifyError("gitea 启动失败 Start failed", err)
		}
		lastState = true
	}

	systray.Run(func() {
		systray.SetTooltip("RH-Gitea 仓库服务后台 / Gitea Service Tray")

		autostartOn = isAutostartEnabled()
		itemStart = systray.AddMenuItem("▶  启动服务 Start", "")
		itemStop = systray.AddMenuItem("■  停止服务 Stop", "")
		itemRestart := systray.AddMenuItem("⟳  重启服务 Restart", "")
		systray.AddSeparator()
		itemWeb := systray.AddMenuItem("🌐  打开管理页面 Open Web", "")
		itemLog := systray.AddMenuItem("📄  打开日志 Open Log", "")
		systray.AddSeparator()
		itemAuto := systray.AddMenuItem(autostartLabel(), "")
		systray.AddSeparator()
		itemSettings := systray.AddMenuItem("⚙  设置 Settings", "")
		itemAbout := systray.AddMenuItem("ℹ  关于 About", "")
		itemQuit := systray.AddMenuItem("退出 Quit", "")

		// systray v1.2.2 通过 ClickedCh 通知菜单点击。
		go listen(itemStart, func() {
			if err := startGitea(); err != nil {
				notifyError("启动失败 Start failed", err)
			}
		})
		go listen(itemStop, func() {
			if err := stopGitea(); err != nil {
				notifyError("停止失败 Stop failed", err)
			}
		})
		go listen(itemRestart, func() {
			if err := restartGitea(); err != nil {
				notifyError("重启失败 Restart failed", err)
			}
		})
		go listen(itemWeb, func() { openWeb() })
		go listen(itemLog, func() { openLogFile() })
		go listen(itemAuto, func() {
			want := !autostartOn
			logTray("autostart: click, toggling to %v (before=%v)", want, autostartOn)
			if err := setAutostartEnabled(want); err != nil {
				notifyError("设置开机自启失败 Autostart failed", err)
				return
			}
			autostartOn = want
			itemAuto.SetTitle(autostartLabel())
			logTray("autostart: toggled to %v", autostartOn)
		})
		go listen(itemSettings, func() { openSettings() })
		go listen(itemAbout, func() {
			flashTitle(fmt.Sprintf("RH-GiteaTray v%s", version))
		})
		go listen(itemQuit, func() { systray.Quit() })

		// 自检模式:验证启停闭环后自动退出(运维排障用)。
		if len(os.Args) > 1 && os.Args[1] == "--selftest" {
			go func() {
				time.Sleep(1500 * time.Millisecond)
				if err := stopGitea(); err != nil {
					notifyError("自检:停止失败 Selftest: stop failed", err)
				}
				time.Sleep(1200 * time.Millisecond)
				if err := startGitea(); err != nil {
					notifyError("自检:启动失败 Selftest: start failed", err)
				}
				time.Sleep(1200 * time.Millisecond)
				systray.Quit()
			}()
		}

		// 轮询服务状态,同步托盘图标、标题、提示与菜单可用性。
		go func() {
			for {
				ok, _ := healthOK()
				if ok != lastState {
					lastState = ok
					if ok {
						flashTitle("gitea 已启动 Started")
					} else {
						flashTitle("gitea 已停止 Stopped")
					}
				}
				updateState(ok)
				time.Sleep(2 * time.Second)
			}
		}()
	}, func() {
		// 退出时保持 gitea 运行:它是后台服务,托盘只是管理入口。
	})
}

// listen 阻塞等待菜单项点击后执行动作。
func listen(item *systray.MenuItem, action func()) {
	<-item.ClickedCh
	action()
}

// updateState 把服务状态同步到托盘图标、标题、提示与菜单项可用性。
func updateState(v bool) {
	statusMu.Lock()
	running = v
	statusMu.Unlock()

	systray.SetIcon(iconFor(v))
	systray.SetTitle(titleText(v))
	systray.SetTooltip(tooltipText(v))

	if v {
		itemStart.Disable()
		itemStop.Enable()
	} else {
		itemStart.Enable()
		itemStop.Disable()
	}
}

func iconFor(v bool) []byte {
	if v {
		return iconGreen
	}
	return iconGray
}

// baseHost 从 baseURL 提取 host:port 用于标题展示。
func baseHost() string {
	s := cfg.BaseURL
	s = trimScheme(s)
	if i := indexByte(s, '/'); i >= 0 {
		s = s[:i]
	}
	return s
}

func trimScheme(s string) string {
	for _, p := range []string{"http://", "https://"} {
		if len(s) > len(p) && s[:len(p)] == p {
			return s[len(p):]
		}
	}
	return s
}

func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}

func titleText(v bool) string {
	if v {
		return "RH-Gitea: ● 运行中 Running  " + baseHost()
	}
	return "RH-Gitea: ○ 已停止 Stopped"
}

func tooltipText(v bool) string {
	if v {
		return "RH-Gitea 仓库服务后台 / Gitea Service Tray: 运行中 Running  " + baseHost()
	}
	return "RH-Gitea 仓库服务后台 / Gitea Service Tray: 已停止 Stopped"
}

// autostartLabel 自启菜单标题,直接反映当前状态(替代不可靠的 checkbox)。
func autostartLabel() string {
	if autostartOn {
		return "✓ 开机自启已开启 Autostart: ON"
	}
	return "✗ 开机自启已关闭 Autostart: OFF"
}

// flashTitle 短暂显示提示信息,3 秒后恢复为当前状态标题。
func flashTitle(msg string) {
	systray.SetTitle(msg)
	time.Sleep(3 * time.Second)
	systray.SetTitle(titleText(isRunning()))
}

func isRunning() bool {
	statusMu.Lock()
	defer statusMu.Unlock()
	return running
}