# Pigeon

Pigeon 是 Claude Desktop 和 Claude Code CLI 共用的 macOS / Windows 本地网关。唯一上游为 Levacloud Sub2API，本机地址为 `127.0.0.1:3426`。在[发布页](https://github.com/loushengtao/levacloud-gateway/releases/latest)下载 Apple 芯片版，将 Pigeon.app 拖入「应用程序」并打开。

## Windows 试用

Windows 10/11 x64 使用系统托盘和 WebView2 桌面窗口。解压完整试用包后双击 `Pigeon.exe`。平台特有的 Desktop 配置方式、PowerShell 命令和构建步骤见 [Windows 使用说明](windows/README.md)。试用包可从 [Windows 构建记录](https://github.com/loushengtao/levacloud-gateway/actions/workflows/windows-build.yml) 的 Artifacts 下载。

## macOS 开始使用

启动后会打开可拖动和缩放的主窗口。拖动系统标题栏即可摆放，窗口位置与手动调整的大小会保存。关闭或最小化后网关继续运行，点 Dock 或菜单栏的鸽子即可唤回。首次使用时绑定 Levacloud API Key，之后可直接点击主页「订阅额度」右侧的「更换绑定」更换凭证，也可从「设置 → 常规 → 管理绑定」进入。升级会读取旧版保存在 `~/Library/Application Support/Levacloud Gateway/` 的配置。此目录中凭据文件权限为 0600。

- **Claude Desktop** 选择 Desktop 标签，点击连接图左侧的 Desktop 图标。专属 3P 配置独立保存在原有目录。
- **Claude Code CLI** 在 CLI 标签复制启动命令，在项目目录运行。开发安装提供 `pigeon claude`、`pigeon quota`，原命令 `levacloud` 继续可用。
- **套餐模型菜单** 从 Pigeon 启动客户端时，按绑定凭证读取服务端的展示清单。推荐顺序和模型名称来自模型目录，推理请求继续原样转发。[服务端对接契约](docs/plan-model-menu.md)
- **请求统计** 在客户端第一次通过 Pigeon 发起请求后显示。面板分别显示最近完成的请求，展示上下文输入与缓存命中率。数值来自实际 JSON 或 SSE 回复；供应商缺少用量字段时显示未知。窗口容量使用目录中已知模型的标称值。最近请求的统计仅保留在内存中。
- **连接图** 随客户端标签显示「Desktop / Claude Code → Pigeon → 当前套餐」。优先使用服务商确认的套餐名称。钱包型 Key 尚无可识别档位时，客户端默认展示 Ultra Plan，悬停可查看来源。
- **额度** 来自 `/v1/usage`。额度卡默认收起，点标题可展开查看 5 小时与全模型周额度，Ultra 增列 Fable 专属周额度；订阅接口直接返回的百分比优先使用，旧格式的金额仅在内部用于换算。没有返回的窗口显示「暂未提供」。显示档位不改变计费与权限。绑定密钥时先验证再保存；本机客户端凭据由 Pigeon 生成。
- **设置** 点齿轮或按 ⌘,。模型由 Claude Desktop 或 CLI 选择。消息与 token 计数接口透传客户端发送的原始请求体，包括 model、system、messages、工具定义和压缩编码。Pigeon 负责目标地址与鉴权，面板的应答模型来自上游响应。通用 Anthropic 调用方可继续使用原有本机令牌。版本检查通过 GitHub 查询 Releases，也可直接打开发布页手动下载。

## 本地构建

需要 macOS、Go 1.25 或更高版本以及 Xcode Command Line Tools。

```sh
make test
go vet ./...
make install
open /Applications/Pigeon.app
```

`make app` 产出 `dist/Pigeon.app`。构建脚本默认本地签名，发布构建可指定 `SIGN_ID='Developer ID Application'`。首次启动仅监听本机回环地址。菜单栏右键可退出网关。

经典小面板、Claude Desktop 独立配置与 CLI 启动方式参考 [Magpie](https://github.com/yetone/magpie)；MIT 声明见 [LICENSE.magpie](LICENSE.magpie)。[独立交互设计稿](design/README.md)使用隔离的示例数据。
