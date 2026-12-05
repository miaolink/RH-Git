## RH-GiteaTray v1.1.2

修复开机自启无法关闭的问题。

### 问题

点击"开机自启"取消勾选后，菜单项仍保持勾选状态——托盘调用了 itemAuto.Check() 强制重新勾上，用户以为没关掉(实际注册表已被删除/写入)。

### 修复

- 用独立变量 autostartOn 跟踪自启期望状态，不再依赖 systray 的 Checked()(Windows 上点击复选项不会自动翻转)
- 关闭时调用 itemAuto.Uncheck(),勾选状态与实际注册表一致
- 删除不存在的 Run 值时幂等处理(ErrNotExist 视为已关闭),不再报错

### 下载

RH-GiteaTray.exe — 直接运行,无需安装。升级后"开机自启"可正常开/关。

### 许可证

MIT
