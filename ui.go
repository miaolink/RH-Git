package main

import (
	"os"
	"strings"
	"sync"
)

// langSetting 由设置页修改,启动时按系统语言初始化。取值 "zh" 或 "en"。
var langSetting string

// langMu 保护语言切换(设置页保存)与托盘渲染的并发访问。
var langMu sync.RWMutex

// detectLang 自动检测系统语言:locale 含 zh 返回中文,否则英文;检测失败默认中文。
func detectLang() string {
	for _, e := range []string{"LANG", "LC_ALL", "LC_CTYPE"} {
		if v := os.Getenv(e); v != "" {
			if strings.Contains(strings.ToLower(v), "zh") {
				return "zh"
			}
			if strings.Contains(strings.ToLower(v), "en") {
				return "en"
			}
		}
	}
	return "zh"
}

// lang 返回当前界面语言。
func lang() string {
	langMu.RLock()
	defer langMu.RUnlock()
	if langSetting == "en" || langSetting == "zh" {
		return langSetting
	}
	return "zh"
}

// setLang 切换语言并广播刷新事件。
func setLang(l string) {
	langMu.Lock()
	langSetting = l
	langMu.Unlock()
	refreshMenuLabels()
}

// isZh 返回当前是否为中文界面。
func isZh() bool { return lang() == "zh" }

// ---- 托盘文案(单语,按当前语言输出) ----

func tTooltip() string {
	if isZh() {
		return "RH-Gitea 仓库服务后台"
	}
	return "RH-Gitea Service Tray"
}

func tTitleRun(base string) string {
	if isZh() {
		return "RH-Gitea: ● 运行中  " + base
	}
	return "RH-Gitea: ● Running  " + base
}

func tTitleStop() string {
	if isZh() {
		return "RH-Gitea: ○ 已停止"
	}
	return "RH-Gitea: ○ Stopped"
}

func tTooltipRun(base string) string {
	if isZh() {
		return "RH-Gitea 仓库服务后台: 运行中  " + base
	}
	return "RH-Gitea Service Tray: Running  " + base
}

func tTooltipStop() string {
	if isZh() {
		return "RH-Gitea 仓库服务后台: 已停止"
	}
	return "RH-Gitea Service Tray: Stopped"
}

func tStart() string {
	if isZh() {
		return "▶  启动服务"
	}
	return "▶  Start"
}

func tStop() string {
	if isZh() {
		return "■  停止服务"
	}
	return "■  Stop"
}

func tRestart() string {
	if isZh() {
		return "⟳  重启服务"
	}
	return "⟳  Restart"
}

func tWeb() string {
	if isZh() {
		return "🌐  打开管理页面"
	}
	return "🌐  Open Web"
}

func tLog() string {
	if isZh() {
		return "📄  打开日志"
	}
	return "📄  Open Log"
}

func tAutostartLabel(on bool) string {
	if isZh() {
		if on {
			return "✓ 开机自启已开启"
		}
		return "✗ 开机自启已关闭"
	}
	if on {
		return "✓ Autostart: ON"
	}
	return "✗ Autostart: OFF"
}

func tSettings() string {
	if isZh() {
		return "⚙  设置"
	}
	return "⚙  Settings"
}

func tAbout() string {
	if isZh() {
		return "ℹ  关于"
	}
	return "ℹ  About"
}

func tQuit() string {
	if isZh() {
		return "退出"
	}
	return "Quit"
}

func tStarted() string {
	if isZh() {
		return "gitea 已启动"
	}
	return "gitea started"
}

func tStopped() string {
	if isZh() {
		return "gitea 已停止"
	}
	return "gitea stopped"
}

func tAboutVersion(v string) string {
	if isZh() {
		return "RH-GiteaTray v" + v
	}
	return "RH-GiteaTray v" + v
}

// tErr 错误提示前缀(带冒号)。
func tErr(prefix string) string {
	if isZh() {
		return prefix + ": "
	}
	return prefix + ": "
}