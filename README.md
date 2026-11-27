# Levacloud Gateway

Levacloud 的 macOS 专属网关，供 Claude Desktop 和 Claude Code CLI 共用一个 Levacloud API Key。网关仅监听 `127.0.0.1:3426`，唯一上游为 `https://levacloud.cc/sub2api`。应用使用官网的 Meridian 设计、品牌图标和深浅主题。

## 安装和使用

在装有 Go 1.25 或更高版本及 Xcode Command Line Tools 的 Mac 上执行

```sh
make install
open -a "Levacloud Gateway"
```

在「供应商密钥」中输入 Levacloud Key 并选择「验证并绑定」。原 Magpie 已经配置 Levacloud 时，也可以点击「沿用原 Magpie 的 Levacloud Key」。迁移仅接受与固定上游完全匹配的密钥。关闭窗口后网关继续运行，可从 Dock 重新打开，按 ⌘Q 退出。

- **Claude Desktop** 在窗口里选择「打开 Desktop」。应用会用独立的 Levacloud 第三方配置启动已安装的 Claude.app。
- **Claude Code CLI** 在项目目录运行 `levacloud claude`。原有的 `claude` 命令仍使用自己的配置。`levacloud claude` 支持继续传入 CLI 参数。
- **额度查询** 可在窗口手动刷新，窗口可见时每分钟更新。在终端用 `levacloud quota` 即时查询。命令安装于 `~/.local/bin`。

## 配额与本机数据

数据来自 Sub2API 的 `GET /v1/usage`。Key 单独限额显示 USD 已用、上限、剩余以及服务商返回的重置时间。支持 5 小时、7 天、1 天与总额度。套餐级限额标为「套餐共享」，钱包余额单独显示。缺少的窗口显示「供应商未返回」，查询失败时注明上次成功读取的时间。

上游 Key 和随机本机客户端令牌保存在 `~/Library/Application Support/Levacloud Gateway/credentials.json`（权限 0600）。Claude 客户端仅拿到本机令牌。管理窗口的授权每次启动重新生成。更换密钥时，先向 Levacloud 验证成功，再原子替换旧密钥。

## 开发

```sh
make test
go vet ./...
make app
```

产物为 `dist/Levacloud Gateway.app`，使用本地 ad-hoc 签名。网关转发 Anthropic 消息、SSE、token 计数、模型列表和 Key 用量。macOS 窗口由 AppKit 与 WebKit 提供。测试覆盖消息流式到达、429、密钥轮换、配额缺失与耗尽，以及 Desktop / CLI 专属配置。

此版本沿用 [Magpie](https://github.com/yetone/magpie/tree/8da9dd851960d784378598f810551115fad5d4ac) 的 Claude Desktop 独立 3P 配置、CLI 启动配置和 Sub2API 额度窗口处理方式。上游 MIT 声明见 [LICENSE.magpie](LICENSE.magpie)。Manrope 的授权见 [字体许可证](web/Manrope-LICENSE.txt)。
