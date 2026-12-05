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
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, `<!DOCTYPE html>
<html lang="zh-CN">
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
  <h1>⚙ 设置 Settings</h1>
  <div class="sub">RH-GiteaTray v`+version+` — 修改后点击保存,服务路径变化时会自动重启生效。</div>
  <form id="f">
    <label>gitea.exe 路径 Gitea executable</label>
    <input name="gitea_exe" value="`+htmlEscape(c.GiteaExe)+`" placeholder="D:\git\gitea.exe">
    <div class="hint">Gitea 服务端可执行文件完整路径 / Full path to gitea.exe</div>

    <label>gitea 工作目录 Working directory</label>
    <input name="gitea_dir" value="`+htmlEscape(c.GiteaDir)+`" placeholder="D:\git">
    <div class="hint">app.ini 等配置的相对路径基准 / Base dir for app.ini &amp; relative paths</div>

    <label>启动参数 Startup args</label>
    <input name="gitea_args" value="`+htmlEscape(c.GiteaArgs)+`" placeholder="web">

    <label>健康探测地址 Health probe URL</label>
    <input name="base_url" value="`+htmlEscape(c.BaseURL)+`" placeholder="http://127.0.0.1:3000">
    <div class="hint">托盘用它探活判断服务真实可用性</div>

    <label>管理页面地址 Web UI URL</label>
    <input name="web_url" value="`+htmlEscape(c.WebURL)+`" placeholder="http://192.168.100.168:3000/">

    <label>日志文件路径 Log file</label>
    <input name="log_file" value="`+htmlEscape(c.LogFile)+`" placeholder="D:\git\log\gitea.log">

    <div class="btns">
      <button type="submit" class="primary">保存 Save</button>
      <button type="button" class="ghost" onclick="history.back()">取消 Cancel</button>
    </div>
    <div id="msg"></div>
  </form>
</div>
<script>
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

	needRestart := giteaExeChanged(cfg, next) || cfg.BaseURL != next.BaseURL

	if err := saveConfig(next); err != nil {
		writeMsg(w, false, "保存失败 Save failed: "+err.Error())
		return
	}

	settingsMu.Lock()
	cfg = next
	settingsMu.Unlock()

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