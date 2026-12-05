package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// 默认值:首次运行或配置缺失时使用,等效于早期的硬编码常量。
const (
	defaultGiteaExe  = `D:\git\gitea.exe`
	defaultGiteaDir  = `D:\git`
	defaultGiteaArgs = "web"
	defaultBaseURL   = "http://127.0.0.1:3000"
	defaultWebURL   = "http://192.168.100.168:3000/"
	defaultLogFile  = `D:\git\log\gitea.log`
	defaultTrayLog  = `D:\git\log\rh-tray.log`
)

// AppConfig 用户可在设置界面修改的运行时配置,持久化到 %APPDATA%。
type AppConfig struct {
	GiteaExe  string `json:"gitea_exe"`
	GiteaDir  string `json:"gitea_dir"`
	GiteaArgs string `json:"gitea_args"`
	BaseURL   string `json:"base_url"`
	WebURL    string `json:"web_url"`
	LogFile   string `json:"log_file"`
	TrayLog   string `json:"tray_log"`
	// Language UI 语言:"zh" 中文 / "en" English;为空时自动检测系统语言。
	Language string `json:"language"`
}

// configDir 返回配置目录(%APPDATA%\RH-GiteaTray),不存在则创建。
func configDir() (string, error) {
	appData, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(appData, "RH-GiteaTray")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// loadConfig 读取配置文件;缺失或损坏时回退到默认值,保证程序始终可启动。
func loadConfig() AppConfig {
	cfg := AppConfig{
		GiteaExe:  defaultGiteaExe,
		GiteaDir:  defaultGiteaDir,
		GiteaArgs: defaultGiteaArgs,
		BaseURL:   defaultBaseURL,
		WebURL:    defaultWebURL,
		LogFile:   defaultLogFile,
		TrayLog:   defaultTrayLog,
	}
	dir, err := configDir()
	if err != nil {
		logTray("loadConfig: 无法定位配置目录 %v", err)
		return cfg
	}
	data, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		logTray("loadConfig: 使用默认配置(未找到配置文件): %v", err)
		return cfg
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		logTray("loadConfig: 配置损坏,使用默认配置: %v", err)
		return cfg
	}
	return cfg
}

// saveConfig 原子写入配置文件(先写临时文件再替换),供设置界面调用。
func saveConfig(cfg AppConfig) error {
	dir, err := configDir()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, "config.json.tmp")
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, "config.json"))
}

// configFilePath 返回配置文件完整路径(设置界面显示用)。
func configFilePath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}