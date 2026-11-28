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

首次打开面板，点击「填入示例密钥」后选择「验证并绑定」。绑定成功后主界面显示套餐额度。点主页「订阅额度」可展开或收起额度列表，右侧「更换绑定」在折叠时也可更换凭证。「设置 → 常规 → 管理绑定」也可进入同一表单。验证失败或取消时保留当前密钥。原生与浏览器预览仅记住示例类型，输入内容不传输、不持久化。实际密钥请在正式版 Levacloud Gateway 中验证和保存。

## 模型与用量

- 客户端选择模型并构造原生提示。Pigeon 透传请求体，主窗口依据上游响应显示模型。
- 上下文窗口显示所选客户端最近一次请求的总输入 token、窗口上限及输入占比。示例中的 1M 是该请求的示例上限。
- 缓存命中率按该请求的输入 token 计算。总输入为未缓存输入、缓存写入和缓存读取之和。分母为零或缺少可用数据时显示「—」。[Claude 提示缓存文档](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- 主面板底部的连接图展示所选客户端、Pigeon 与 Key 的套餐。正式版点击 Desktop 节点启动客户端，CLI 节点复制命令。浏览器示例可用 `?scene=limited&plan=max` 预览，`plan` 也支持 pro 和 ultra。
- 我的 Key 继续支持 5 小时及 7 天额度和重置时间，内部计费金额只用于换算百分比。Ultra 展示 Fable 专属周额度，缺少数据的窗口标为「暂未提供」。两把示例凭证分别展示已提供和未提供时段额度的情况。

可使用 `?scene=bind`、`?scene=replace`、`?scene=wallet`、`?scene=unknown`、`?client=cli`、`?theme=dark` 预览不同状态。经典紧凑面板和客户端图标参考 [Magpie](https://github.com/yetone/magpie/blob/8da9dd851960d784378598f810551115fad5d4ac/site/public/img/panel-dark.png)，强调色沿用 [Meridian](https://github.com/loushengtao/meridian-design-language)。


## 设置窗口

点齿轮或按 ⌘, 可打开独立的 macOS 设置窗口。在浏览器也可直接[打开设置](index.html?view=settings)。三个标签分别是常规、额度和版本更新。

- 常规包括系统/深浅外观、增加对比度、强调色、色盲模式、减弱动态效果和文字大小。
- 额度默认显示 Key 提供的窗口与剩余比例。自定义可选择 5 小时或 7 天窗口、剩余或已用比例，以及重置时间的显隐。内部金额不会出现在额度视图中。
- 设置保存在本机，切回预设即可恢复默认行为。版本页可与随包预览清单核对版本编号；正式发布渠道尚待接入。
