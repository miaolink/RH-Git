package main

import (
	"errors"

	"golang.org/x/sys/windows/registry"
)

// autostartRunKey 开机自启写入 HKCU Run 键,仅影响当前用户,无需管理员权限。
const autostartRunKey = `SOFTWARE\Microsoft\Windows\CurrentVersion\Run`

const autostartValueName = "RH-GiteaTray"

func isAutostartEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, autostartRunKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()

	val, _, err := k.GetStringValue(autostartValueName)
	if err != nil {
		return false
	}
	return val == exePath
}

func setAutostartEnabled(on bool) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, autostartRunKey, registry.SET_VALUE)
	if err != nil {
		return errors.New("打开自启注册表失败: " + err.Error())
	}
	defer k.Close()

	if on {
		if err := k.SetStringValue(autostartValueName, exePath); err != nil {
			return errors.New("写入自启注册表失败: " + err.Error())
		}
		return nil
	}
	// 值不存在时 DeleteValue 会报错,视为已关闭即可(幂等)。
	if err := k.DeleteValue(autostartValueName); err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return errors.New("删除自启注册表失败: " + err.Error())
	}
	return nil
}
