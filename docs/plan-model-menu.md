# 套餐模型菜单接口 v1

Pigeon 在启动专属 Claude Desktop 或 Claude Code CLI 会话时读取绑定凭证的模型菜单。后台按该凭证的实际套餐返回配置，可以随套餐调整，无需发布新的客户端。终端用户不需要在 Pigeon 里手动选模型。

## 请求

`GET https://levacloud.cc/sub2api/v1/models?limit=1000`，即 Sub2API 现有的 `GET /v1/models`。

```http
X-Api-Key: <当前用户绑定的订阅凭证>
X-Pigeon-Model-Menu: 1
Anthropic-Version: 2023-06-01
Accept: application/json
```

服务端从凭证解析套餐。该请求头仅用于内容协商，不承担鉴权。响应建议加 `Cache-Control: private, no-store`；如有服务端缓存，按凭证授权范围、套餐配置版本和请求视图区分。

## 响应

返回标准的模型目录，再增加一个可选的顶层字段 **`pigeon_model_ids`**。示例为某一套餐的展示配置，具体商业档位及其模型由服务端决定。

```json
{
  "object": "list",
  "data": [
    {"id":"claude-opus-5-5","type":"model","display_name":"Opus 5.5"},
    {"id":"claude-sonnet-5-5","type":"model","display_name":"Sonnet 5.5"},
    {"id":"claude-haiku-5-5","type":"model","display_name":"Haiku 5.5"}
  ],
  "pigeon_model_ids": ["claude-sonnet-5-5","claude-opus-5-5"],
  "has_more": false
}
```

- **`data`** 必须是该凭证有权使用的模型数组。保留现有字段，Pigeon 使用原始 `id` 及可选 `display_name`。缺少展示名时用 ID。
- **`pigeon_model_ids`** 是服务端为这个套餐配置的有序模型 ID 数组。Pigeon 按原顺序取与 `data` 的交集，重复项保留第一次。示例会在菜单中显示 Sonnet、Opus 两项。第一项是菜单排序，不会强制改写请求模型。
- **显式空数组** 表示没有可展示的模型；交集为空也会在启动时提示检查套餐配置。`null` 不是有效配置。
- **兼容老服务端**：省略整个字段时，从实际授权目录中优先取 Sonnet 5.5、Opus 5.5、Fable 5.2、Haiku 5.5，最多四项。如果一项都没匹配到，则取上游返回的前四个不同 ID。未确认的套餐名称（含客户端 UI 默认显示的 Ultra Plan）不用于计算模型权限。
- **分页**：可以一次返回完整目录；分页时使用 `has_more`、`last_id` 与查询参数 `after_id`。第一页传完整的套餐菜单，后续页可省略该字段或重复同一数组。交集在合并各页后计算。
- **错误**：无效凭证返回 401，无权访问返回 403。鉴权失败、响应结构错误、显式空菜单均不会回退到另一把凭证或扩展菜单。目录临时不可用（网络错误、404/405/429、5xx）时，专属启动器恢复客户端原生菜单行为；不沿用上次凭证的套餐配置。

## 应用时机与边界

macOS 和 Windows 共用解析逻辑。Desktop 把条目写入专属第三方配置的 `inferenceModels`，CLI 通过专属 `--settings` 写入 `modelPicker.options`（支持此配置的 Claude Code 版本为 2.1.242 及以上）。更换凭证或后台调整后，从 Pigeon 重新启动客户端；已打开的 Desktop 须完全退出再开，新 CLI 会话重新读取目录。

普通本地模型目录接口继续转发上游响应。模型菜单仅影响客户端选择器。上游应继续负责每次调用的鉴权；Pigeon 原样转发消息和 token 计数请求的 `model`、`system`、`messages`、工具定义及其余正文。
