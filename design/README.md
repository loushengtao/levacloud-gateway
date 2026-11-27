# Levacloud 菜单栏面板

在 macOS 上运行下面两行即可打开原生设计预览。菜单栏中的云形图标负责打开和收起面板，右键可以退出。

```sh
./design/build-preview.sh
open "dist/Levacloud Panel Preview.app"
```

[浏览器预览](index.html) 与 AppKit 弹出面板共用同一份界面。设计稿的模型、请求和额度均为本地示例。

- 两个客户端各占一行。右侧直接选择模型，修改选择后，上一条请求仍保留实际使用的模型。
- 当前 Key 按时段计费时，显示 5 小时与 7 天的剩余比例、重置时间。齿轮中的「示例 Key」可切换到钱包计费。
- 最近请求默认收成一行，点开可查看客户端、本机网关、应答 Key、模型和响应状态。
- 面板跟随系统外观。网页预览支持 `?scene=wallet`、`?scene=pool` 和 `?theme=dark`。

布局和客户端图标参考 [Magpie 经典菜单栏面板](https://github.com/yetone/magpie/blob/8da9dd851960d784378598f810551115fad5d4ac/site/public/img/panel-dark.png)。额度强调色沿用 [Meridian](https://github.com/loushengtao/meridian-design-language)。
