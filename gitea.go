package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// healthOK 通过 HTTP 探活判断 gitea 是否真正可用,比进程名更可靠。
func healthOK() (bool, error) {
	settingsMu.Lock()
	base := cfg.BaseURL
	settingsMu.Unlock()
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(base + "/api/v1/version")
	if err != nil {
		return false, nil
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK, nil
}

// startGitea 启动 gitea 并等待其 HTTP 探活通过(最多 40 秒)。
func startGitea() error {
	if ok, _ := healthOK(); ok {
		return errors.New("gitea 已在运行")
	}
	settingsMu.Lock()
	exe, dir, args := cfg.GiteaExe, cfg.GiteaDir, cfg.GiteaArgs
	settingsMu.Unlock()
	cmd := exec.Command(exe, args)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("拉起进程失败: %w", err)
	}

	// 进程若提前退出(如端口被占用),立即回报错误而不是干等。
	exitErr := make(chan error, 1)
	go func() { exitErr <- cmd.Wait() }()

	deadline := time.Now().Add(40 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-exitErr:
			if err != nil {
				return fmt.Errorf("gitea 进程退出: %w", err)
			}
		default:
		}
		if ok, _ := healthOK(); ok {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	settingsMu.Lock()
	logf := cfg.LogFile
	settingsMu.Unlock()
	return errors.New("启动超时,请查看日志 " + logf)
}

// findGiteaPIDs 枚举本机 gitea.exe 进程(可能有多个实例)。
func findGiteaPIDs() ([]uint32, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(snap)

	var pids []uint32
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	for err = windows.Process32First(snap, &pe); err == nil; err = windows.Process32Next(snap, &pe) {
		name := windows.UTF16ToString(pe.ExeFile[:])
		if strings.EqualFold(name, "gitea.exe") {
			pids = append(pids, pe.ProcessID)
		}
	}
	return pids, nil
}

// stopGitea 结束 gitea 进程并等待 HTTP 探活失败(最多 15 秒)。
func stopGitea() error {
	pids, err := findGiteaPIDs()
	if err != nil {
		return err
	}
	logTray("stopGitea: found pids=%v", pids)
	if len(pids) == 0 {
		return errors.New("gitea 未在运行")
	}
	for _, pid := range pids {
		h, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, pid)
		logTray("stopGitea: pid=%d openErr=%v", pid, err)
		if err == nil {
			windows.TerminateProcess(h, 1)
			windows.CloseHandle(h)
		}
	}

	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if ok, _ := healthOK(); !ok {
			return nil
		}
		time.Sleep(300 * time.Millisecond)
	}
	return errors.New("停止超时,请手动结束 gitea.exe")
}

func restartGitea() error {
	if err := stopGitea(); err != nil {
		return err
	}
	return startGitea()
}

// logTray 写托盘自身日志,便于无人值守排障。
func logTray(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintln(os.Stderr, msg)
	settingsMu.Lock()
	logf := cfg.TrayLog
	settingsMu.Unlock()
	if f, err := os.OpenFile(logf, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		fmt.Fprintln(f, time.Now().Format("2006-01-02 15:04:05"), msg)
		f.Close()
	}
}

// notifyError 短暂在标题上显示错误提示。
func notifyError(title string, err error) {
	logTray("%s: %v", title, err)
	flashTitle(title + ": " + err.Error())
}

func openWeb() {
	settingsMu.Lock()
	u := cfg.WebURL
	settingsMu.Unlock()
	exec.Command("cmd", "/c", "start", "", u).Start()
}

func openLogFile() {
	settingsMu.Lock()
	logf := cfg.LogFile
	settingsMu.Unlock()
	if _, err := os.Stat(logf); err != nil {
		return
	}
	exec.Command("cmd", "/c", "start", "", logf).Start()
}
