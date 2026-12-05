package main

import (
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"strings"
	"sync"
)

// settingsMu 保护 cfg 的并发读写(设置页保存 vs 托盘轮询)。
var settingsMu sync.Mutex

// settingsOnce 保证设置页 HTTP 服务只启动一次(多次点击设置复用)。
var settingsOnce sync.Once

// settingsPort 设置页实际监听端口,由系统分配(避开保留端口区间)。
var settingsPort int

// openSettings 启动设置页服务(仅一次)并用默认浏览器打开。
func openSettings() {
	settingsOnce.Do(func() {
		settingsMu.Lock()
		cfg := cfg
		settingsMu.Unlock()

		mux := http.NewServeMux()
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			serveSettingsPage(w, r, cfg)
		})
		mux.HandleFunc("/save", func(w http.ResponseWriter, r *http.Request) {
			handleSave(w, r)
		})

		ln, err := net.Listen("tcp", "127.0.0.1:0") // 端口 0 = 系统分配可用端口
		if err != nil {
			logTray("openSettings: 设置页监听失败 %v", err)
			return
		}
		settingsPort = ln.Addr().(*net.TCPAddr).Port

		go func() {
			if err := http.Serve(ln, mux); err != nil {
				logTray("openSettings: 设置页服务退出 %v", err)
			}
		}()
		logTray("openSettings: 设置页就绪 http://127.0.0.1:%d", settingsPort)
	})

	url := fmt.Sprintf("http://127.0.0.1:%d/", settingsPort)
	exec.Command("cmd", "/c", "start", "", url).Start()
}

// serveSettingsPage 渲染设置表单(当前值预填)。
func serveSettingsPage(w http.ResponseWriter, r *http.Request, c AppConfig) {
	langSel := c.Language
	if langSel != "zh" && langSel != "en" {
		langSel = detectLang()
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, `<!DOCTYPE html>
<html lang="`+langSel+`-CN">
<head>
<meta charset="utf-8">
<title>RH-GiteaTray 设置</title>
<style>
  body { font-family: "Segoe UI", "Microsoft YaHei", sans-serif; background: #f5f6f8; margin: 0; padding: 24px; color: #222; }
  .card { background: #fff; border: 1px solid #e3e6ea; border-radius: 10px; padding: 24px 28px; max-width: 640px; margin: 0 auto; box-shadow: 0 1px 3px rgba(0,0,0,.06); }
  h1 { font-size: 18px; margin: 0 0 4px; }
  .sub { color: #888; font-size: 12px; margin-bottom: 20px; }
  label { display: block; font-size: 13px; color: #555; margin: 14px 0 4px; }
  input { width: 100%; box-sizing: border-box; padding: 7px 10px; border: 1px solid #ccd; border-radius: 6px; font-size: 13px; }
  input:focus { outline: none; border-color: #4a9; }
  select { padding: 7px 10px; border: 1px solid #ccd; border-radius: 6px; font-size: 13px; }
  .hint { font-size: 11px; color: #999; margin-top: 3px; }
  .btns { margin-top: 22px; display: flex; gap: 10px; }
  button { padding: 8px 22px; border: none; border-radius: 6px; font-size: 14px; cursor: pointer; }
  .primary { background: #2e9e4f; color: #fff; }
  .primary:hover { background: #288a45; }
  .ghost { background: #eef0f3; color: #555; }
  #msg { margin-top: 14px; font-size: 13px; min-height: 18px; }
  .ok { color: #2c7a3f; }
  .err { color: #c0392b; }
</style>
</head>
<body>
<div class="card">
  <h1>⚙ <span data-i18n="title">设置 Settings</span></h1>
  <div class="sub">RH-GiteaTray v`+version+` — <span data-i18n="sub">修改后点击保存,服务路径变化时会自动重启生效。</span></div>
  <form id="f">
    <label><span data-i18n="l_exe">gitea.exe 路径 Gitea executable</span></label>
    <input name="gitea_exe" value="`+htmlEscape(c.GiteaExe)+`" placeholder="D:\git\gitea.exe">
    <div class="hint"><span data-i18n="h_exe">Gitea 服务端可执行文件完整路径 / Full path to gitea.exe</span></div>

    <label><span data-i18n="l_dir">gitea 工作目录 Working directory</span></label>
    <input name="gitea_dir" value="`+htmlEscape(c.GiteaDir)+`" placeholder="D:\git">
    <div class="hint"><span data-i18n="h_dir">app.ini 等配置的相对路径基准 / Base dir for app.ini &amp; relative paths</span></div>

    <label><span data-i18n="l_args">启动参数 Startup args</span></label>
    <input name="gitea_args" value="`+htmlEscape(c.GiteaArgs)+`" placeholder="web">

    <label><span data-i18n="l_base">健康探测地址 Health probe URL</span></label>
    <input name="base_url" value="`+htmlEscape(c.BaseURL)+`" placeholder="http://127.0.0.1:3000">
    <div class="hint"><span data-i18n="h_base">托盘用它探活判断服务真实可用性</span></div>

    <label><span data-i18n="l_web">管理页面地址 Web UI URL</span></label>
    <input name="web_url" value="`+htmlEscape(c.WebURL)+`" placeholder="http://192.168.100.168:3000/">

    <label><span data-i18n="l_log">日志文件路径 Log file</span></label>
    <input name="log_file" value="`+htmlEscape(c.LogFile)+`" placeholder="D:\git\log\gitea.log">

    <label><span data-i18n="l_lang">界面语言 Interface language</span></label>
    <select name="language">
      <option value="zh"`+selAttr(langSel, "zh")+`>中文</option>
      <option value="en"`+selAttr(langSel, "en")+`>English</option>
    </select>
    <div class="hint"><span data-i18n="h_lang">切换后重新打开设置页或重启托盘生效</span></div>

    <div class="btns">
      <button type="submit" class="primary"><span data-i18n="save">保存 Save</span></button>
      <button type="button" class="ghost" onclick="history.back()"><span data-i18n="cancel">取消 Cancel</span></button>
    </div>
    <div id="msg"></div>
  </form>
</div>
<script>
var I18N = {
  zh: { title:"设置", sub:"修改后点击保存,服务路径变化时会自动重启生效。", l_exe:"gitea.exe 路径", h_exe:"Gitea 服务端可执行文件完整路径", l_dir:"gitea 工作目录", h_dir:"app.ini 等配置的相对路径基准", l_args:"启动参数", l_base:"健康探测地址", h_base:"托盘用它探活判断服务真实可用性", l_web:"管理页面地址", l_log:"日志文件路径", l_lang:"界面语言", h_lang:"切换后重新打开设置页或重启托盘生效", save:"保存", cancel:"取消" },
  en: { title:"Settings", sub:"Save to apply; gitea restarts automatically if its path or probe URL changed.", l_exe:"gitea.exe path", h_exe:"Full path to gitea.exe", l_dir:"Working directory", h_dir:"Base dir for app.ini & relative paths", l_args:"Startup args", l_base:"Health probe URL", h_base:"HTTP probe against the API", l_web:"Web UI URL", l_log:"Log file path", l_lang:"Interface language", h_lang:"Reopen settings or restart tray to apply", save:"Save", cancel:"Cancel" }
};
function applyI18n(lang) {
  var t = I18N[lang] || I18N.zh;
  document.querySelectorAll('[data-i18n]').forEach(function(el) {
    var k = el.getAttribute('data-i18n');
    if (t[k] !== undefined) el.textContent = t[k];
  });
}
var curLang = document.querySelector('select[name=language]').value;
applyI18n(curLang);
document.querySelector('select[name=language]').addEventListener('change', function() {
  curLang = this.value; applyI18n(curLang);
});
document.getElementById('f').addEventListener('submit', async (e) => {
  e.preventDefault();
  const msg = document.getElementById('msg');
  msg.className = ''; msg.textContent = '保存中 Saving...';
  const body = new URLSearchParams(new FormData(e.target));
  try {
    const res = await fetch('/save?' + body.toString());
    const text = await res.text();
    msg.className = res.ok ? 'ok' : 'err';
    msg.textContent = text;
    if (res.ok) setTimeout(() => { window.close(); }, 2500);
  } catch (err) {
    msg.className = 'err'; msg.textContent = '请求失败: ' + err;
  }
});
</script>
</body>
</html>`)
}

// selAttr 返回 selected 属性字符串(当前值与 val 匹配时)。
func selAttr(cur, val string) string {
	if cur == val {
		return " selected"
	}
	return ""
}

// handleSave 接收表单并持久化配置;路径变化时自动重启 gitea 使新配置生效。
// 兼容 GET(浏览器表单)与 POST(前端 fetch)。
func handleSave(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	next := AppConfig{
		GiteaExe:  q.Get("gitea_exe"),
		GiteaDir:  q.Get("gitea_dir"),
		GiteaArgs: q.Get("gitea_args"),
		BaseURL:   q.Get("base_url"),
		WebURL:    q.Get("web_url"),
		LogFile:   q.Get("log_file"),
		TrayLog:   cfg.TrayLog,
		Language:  q.Get("language"),
	}
	next.TrayLog = cfg.TrayLog
	if next.GiteaExe == "" {
		next.GiteaExe = cfg.GiteaExe
	}
	if next.BaseURL == "" {
		next.BaseURL = cfg.BaseURL
	}
	if next.WebURL == "" {
		next.WebURL = cfg.WebURL
	}
	if next.Language != "zh" && next.Language != "en" {
		next.Language = "zh"
	}

	needRestart := giteaExeChanged(cfg, next) || cfg.BaseURL != next.BaseURL

	if err := saveConfig(next); err != nil {
		writeMsg(w, false, "保存失败 Save failed: "+err.Error())
		return
	}

	settingsMu.Lock()
	cfg = next
	settingsMu.Unlock()

	// 语言变化立即生效:刷新托盘菜单与提示。
	if next.Language != lang() {
		setLang(next.Language)
		logTray("handleSave: 语言已切换为 %s", next.Language)
	}

	logTray("handleSave: 配置已保存, needRestart=%v", needRestart)
	if needRestart {
		if err := restartGitea(); err != nil {
			writeMsg(w, false, fmt.Sprintf("已保存,但重启服务失败 Saved, restart failed: %v", err))
			return
		}
	}
	writeMsg(w, true, "已保存并生效 Saved & applied")
}

func giteaExeChanged(old, next AppConfig) bool {
	return strings.TrimSpace(old.GiteaExe) != strings.TrimSpace(next.GiteaExe)
}

// writeMsg 输出单行结果文本(供前端展示)。
func writeMsg(w http.ResponseWriter, ok bool, msg string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if ok {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusInternalServerError)
	}
	fmt.Fprintln(w, msg)
}

func htmlEscape(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, `"`, "&quot;")
	return s
}