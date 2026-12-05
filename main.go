package main

import (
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

	// 菜单项提升为包级变量,便于语言切换后统一刷新标题。
	itemStart   *systray.MenuItem
	itemStop    *systray.MenuItem
	itemRestart *systray.MenuItem
	itemWeb     *systray.MenuItem
	itemLog     *systray.MenuItem
	itemAuto    *systray.MenuItem
	itemSettings *systray.MenuItem
	itemAbout   *systray.MenuItem
	itemQuit    *systray.MenuItem
)

// autostartOn 开机自启状态(菜单标题实时反映,点击切换)。
var autostartOn bool

// cfg 运行时配置,来自 config.json(设置界面可改)。
var cfg AppConfig

func main() {
	exePath, _ = os.Executable()
	cfg = loadConfig()
	langSetting = cfg.Language
	if langSetting != "zh" && langSetting != "en" {
		langSetting = detectLang()
	}
	logTray("main: boot, version=%s, lang=%s, cfg=%+v", version, langSetting, cfg)
	iconGreen = buildIcon(true)
	iconGray = buildIcon(false)

	// 托盘启动即保证服务可用(开机自启场景)。
	lastState, _ := healthOK()
	if !lastState {
		if err := startGitea(); err != nil {
			notifyError(tErr("gitea 启动失败") + err.Error(), err)
		}
		lastState = true
	}

	autostartOn = isAutostartEnabled()

	systray.Run(func() {
		systray.SetTooltip(tTooltip())

		itemStart = systray.AddMenuItem(tStart(), "")
		itemStop = systray.AddMenuItem(tStop(), "")
		itemRestart = systray.AddMenuItem(tRestart(), "")
		systray.AddSeparator()
		itemWeb = systray.AddMenuItem(tWeb(), "")
		itemLog = systray.AddMenuItem(tLog(), "")
		systray.AddSeparator()
		itemAuto = systray.AddMenuItem(tAutostartLabel(autostartOn), "")
		systray.AddSeparator()
		itemSettings = systray.AddMenuItem(tSettings(), "")
		itemAbout = systray.AddMenuItem(tAbout(), "")
		itemQuit = systray.AddMenuItem(tQuit(), "")

		// systray v1.2.2 通过 ClickedCh 通知菜单点击。
		go listen(itemStart, func() {
			if err := startGitea(); err != nil {
				notifyError(tErr("启动失败"), err)
			}
		})
		go listen(itemStop, func() {
			if err := stopGitea(); err != nil {
				notifyError(tErr("停止失败"), err)
			}
		})
		go listen(itemRestart, func() {
			if err := restartGitea(); err != nil {
				notifyError(tErr("重启失败"), err)
			}
		})
		go listen(itemWeb, func() { openWeb() })
		go listen(itemLog, func() { openLogFile() })
		go listen(itemAuto, func() {
			want := !autostartOn
			logTray("autostart: click, toggling to %v (before=%v)", want, autostartOn)
			if err := setAutostartEnabled(want); err != nil {
				notifyError(tErr("设置开机自启失败"), err)
				return
			}
			autostartOn = want
			itemAuto.SetTitle(tAutostartLabel(autostartOn))
			logTray("autostart: toggled to %v", autostartOn)
		})
		go listen(itemSettings, func() { openSettings() })
		go listen(itemAbout, func() {
			flashTitle(tAboutVersion(version))
		})
		go listen(itemQuit, func() { systray.Quit() })

		// 自检模式:验证启停闭环后自动退出(运维排障用)。
		if len(os.Args) > 1 && os.Args[1] == "--selftest" {
			go func() {
				time.Sleep(1500 * time.Millisecond)
				if err := stopGitea(); err != nil {
					notifyError(tErr("自检:停止失败"), err)
				}
				time.Sleep(1200 * time.Millisecond)
				if err := startGitea(); err != nil {
					notifyError(tErr("自检:启动失败"), err)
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
						flashTitle(tStarted())
					} else {
						flashTitle(tStopped())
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

// refreshMenuLabels 语言切换后重写所有菜单标题与托盘提示。
func refreshMenuLabels() {
	systray.SetTooltip(tTooltip())
	itemStart.SetTitle(tStart())
	itemStop.SetTitle(tStop())
	itemRestart.SetTitle(tRestart())
	itemWeb.SetTitle(tWeb())
	itemLog.SetTitle(tLog())
	itemAuto.SetTitle(tAutostartLabel(autostartOn))
	itemSettings.SetTitle(tSettings())
	itemAbout.SetTitle(tAbout())
	itemQuit.SetTitle(tQuit())
	updateState(isRunning())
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

func titleText(v bool) string {
	if v {
		return tTitleRun(baseHost())
	}
	return tTitleStop()
}

func tooltipText(v bool) string {
	if v {
		return tTooltipRun(baseHost())
	}
	return tTooltipStop()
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