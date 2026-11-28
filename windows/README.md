# Pigeon for Windows · x64 试用包

适用 Windows 10 / 11 x64，需要 .NET Framework 4.8 和 Microsoft Edge WebView2 Runtime。将整个 ZIP 解压到固定目录，双击 **Pigeon.exe**。Pigeon.exe、pigeon-cli.exe 和 WebView2 运行文件需保存在一起。

首次打开绑定 Levacloud 订阅凭证。主窗口可拖动、缩放和最小化；点关闭按钮会收进任务栏通知区域，网关继续运行。点鸽子图标再次显示，右键选择「退出 Pigeon」结束网关。设置支持 Ctrl+,。网关仅监听 127.0.0.1:3426。

- **Claude Desktop**：先安装 Windows 版 Claude Desktop。在 Pigeon 的 Desktop 标签点击连接图左侧启动按钮。Pigeon 将自己的第三方网关配置加入 Claude 的配置库。Windows 使用系统中这份 Claude Desktop 的 3P 模式；切换配置后，已经运行的 Claude 需要自行完全退出并重新打开。从 Claude 的部署模式选择器可切换回原模式。
- **Claude Code CLI**：先安装 Windows 原生 Claude Code。选择 CLI 标签、复制启动命令，在项目目录的 **PowerShell** 中粘贴。手动执行也可使用 `& '完整路径\pigeon-cli.exe' claude`。运行 `.\pigeon-cli.exe quota` 查询当前凭证的套餐和额度。
- **本地数据**：保存在 `%LOCALAPPDATA%\Pigeon`。凭证和本机访问令牌使用当前 Windows 用户的 DPAPI 加密；Claude 客户端只接收派生的本机令牌。偏好与窗口位置按 Windows 用户保存。
- **关闭/更新**：先从托盘退出，再替换全部程序文件。此试用包未做 Windows Authenticode 签名。

从源码构建需 Go 1.25+、.NET SDK 8 和网络连接。在仓库根目录运行 `.\windows\build.ps1`，生成 `dist\Pigeon-Windows-x64.zip`。GitHub Actions 的 **Build Pigeon for Windows** 工作流也可手动生成相同的 x64 试用包，仅编译和打包。
