# Pigeon（鸽子）桌面窗口

在 macOS 上运行下面两行即可打开原生设计预览。主窗口可拖动和缩放，Dock 和菜单栏鸽子均可唤回窗口，右键菜单可退出。

```sh
./design/build-preview.sh
open "dist/Pigeon Preview.app"
```

[浏览器预览](index.html) 与 AppKit 主窗口共用同一份界面。两个客户端标签切换查看对象。用户可以查看自己请求的模型、用量、额度。预览中的请求和额度均为本地示例。

## 品牌图形

[Pigeon 剪影](icons/pigeon.svg) 用于菜单栏模板图标、面板标记与请求路径。macOS 应用图标从同一矢量母版生成，配色为墨蓝和暖白。这是独立设计预览，服务端及密钥签发方为 Levacloud。

## 密钥绑定与更换

首次打开面板，点击「填入示例密钥」后选择「验证并绑定」。绑定成功会进入用量视图，密钥仅显示尾号。在「我的 Key 额度」右侧点击「更换密钥」可验证另一把示例密钥。验证失败或取消时保留当前密钥。原生与浏览器预览仅记住示例类型，输入内容不传输、不持久化。实际密钥请在正式版 Levacloud Gateway 中验证和保存。

## 模型与用量

- 服务端提供默认模型，菜单栏展示实际应答模型。设置里的四个可选项来自本机已配置的 Levacloud 供应商目录快照。正式接入时以鉴权后的模型目录和响应中的模型标识为准。
- 上下文窗口显示所选客户端最近一次请求的总输入 token、窗口上限及输入占比。示例中的 1M 是该请求的示例上限。
- 缓存命中率按该请求的输入 token 计算。总输入为未缓存输入、缓存写入和缓存读取之和。分母为零或缺少可用数据时显示「—」。[Claude 提示缓存文档](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- 主面板底部的连接图展示所选客户端、Pigeon 与 Key 的套餐。正式版点击 Desktop 节点启动客户端，CLI 节点复制命令。浏览器示例可用 `?scene=limited&plan=max` 预览，`plan` 也支持 pro 和 ultra。
- 我的 Key 继续支持 5 小时及 7 天额度和重置时间，钱包型显示可用余额。两把示例密钥分别展示时段额度与钱包余额。

可使用 `?scene=bind`、`?scene=replace`、`?scene=wallet`、`?scene=unknown`、`?client=cli`、`?theme=dark` 预览不同状态。经典紧凑面板和客户端图标参考 [Magpie](https://github.com/yetone/magpie/blob/8da9dd851960d784378598f810551115fad5d4ac/site/public/img/panel-dark.png)，强调色沿用 [Meridian](https://github.com/loushengtao/meridian-design-language)。


## 设置窗口

点齿轮或按 ⌘, 可打开独立的 macOS 设置窗口。在浏览器也可直接[打开设置](index.html?view=settings)。四个标签分别是常规、额度、模型和版本更新。

- 常规包括系统/深浅外观、增加对比度、强调色、色盲模式、减弱动态效果和文字大小。
- 额度默认显示 Key 提供的窗口与剩余比例。自定义可选择 5 小时或 7 天窗口、剩余或已用比例，以及重置时间的显隐。钱包型仍显示实际余额。
- 模型默认跟随 Pigeon 预设。选择自定义后可分别指定 Desktop 和 CLI 的新请求模型，已经完成的请求保留应答时的模型。
- 设置保存在本机，切回预设即可恢复默认行为。版本页可与随包预览清单核对版本编号；正式发布渠道尚待接入。
