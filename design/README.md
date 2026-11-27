# Pigeon（鸽子）菜单栏面板

在 macOS 上运行下面两行即可打开原生设计预览。菜单栏的云形图标负责打开和收起面板，右键可以退出。

```sh
./design/build-preview.sh
open "dist/Pigeon Preview.app"
```

[浏览器预览](index.html) 与 AppKit 弹出面板共用同一份界面。两个客户端标签切换查看对象。用户看到 Pigeon 服务状态和自己请求的模型、用量、额度。预览中的请求和额度均为本地示例。

## 品牌图形

[Pigeon 剪影](icons/pigeon.svg) 用于菜单栏模板图标、面板标记与请求路径。macOS 应用图标从同一矢量母版生成，配色为墨蓝和暖白。[岩鸽插画](icons/pigeon-illustration.webp) 用于首次绑定和更换密钥。这是独立设计预览，服务端及密钥签发方为 Levacloud。

## 密钥绑定与更换

首次打开面板，点击「填入示例密钥」后选择「验证并绑定」。绑定成功会进入用量视图，密钥仅显示尾号。在「我的 Key 额度」右侧点击「更换密钥」可验证另一把示例密钥。验证失败或取消时保留当前密钥。原生与浏览器预览仅记住示例类型，输入内容不传输、不持久化。实际密钥请在正式版 Levacloud Gateway 中验证和保存。

## 模型与用量

- 服务端提供模型目录，界面里的模型均为只读。齿轮中列出的四项来自本机已配置的 Levacloud 供应商目录快照。正式接入时以鉴权后的模型目录和响应中的模型标识为准。
- 上下文窗口显示所选客户端最近一次请求的总输入 token、窗口上限及输入占比。示例中的 1M 是该请求的示例上限。
- 缓存命中率按该请求的输入 token 计算。总输入为未缓存输入、缓存写入和缓存读取之和。分母为零或缺少可用数据时显示「—」。[Claude 提示缓存文档](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- 请求明细包括由 Pigeon 应答的路径、实际模型、首字延迟、总耗时和 token 明细。服务内部账号及调度信息对用户透明。
- 我的 Key 继续支持 5 小时及 7 天额度和重置时间，钱包型显示可用余额。两把示例密钥分别展示时段额度与钱包余额。齿轮可切换用量示例和外观。

可使用 `?scene=bind`、`?scene=replace`、`?scene=wallet`、`?scene=unknown`、`?client=cli`、`?detail=open`、`?theme=dark` 预览不同状态。经典紧凑面板和客户端图标参考 [Magpie](https://github.com/yetone/magpie/blob/8da9dd851960d784378598f810551115fad5d4ac/site/public/img/panel-dark.png)，强调色沿用 [Meridian](https://github.com/loushengtao/meridian-design-language)。
