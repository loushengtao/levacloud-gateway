// Outline icons shared with the Levacloud web workspace.
const paths = {
  dash: '<rect x="3" y="3" width="7" height="9" rx="1"/><rect x="14" y="3" width="7" height="5" rx="1"/><rect x="14" y="12" width="7" height="9" rx="1"/><rect x="3" y="16" width="7" height="5" rx="1"/>',
  activity: '<path d="M22 12h-4l-3 9L9 3l-3 9H2"/>',
  key: '<circle cx="7.5" cy="15.5" r="5.5"/><path d="m21 2-9.6 9.6M15.5 7.5l3 3L22 7l-3-3"/>',
  seat: '<rect x="3" y="4" width="18" height="12" rx="2"/><path d="M7 20h10M12 16v4"/>',
  server:
    '<rect x="2" y="3" width="20" height="8" rx="2"/><rect x="2" y="13" width="20" height="8" rx="2"/><path d="M6 7h.01M6 17h.01"/>',
  cloud:
    '<path d="M17.5 19a4.5 4.5 0 1 0-1.4-8.8A6 6 0 0 0 4.3 13 3.5 3.5 0 0 0 6.5 19Z"/>',
  check: '<path d="M20 6 9 17l-5-5"/>',
  layers:
    '<path d="m12 2 10 5-10 5L2 7l10-5Z"/><path d="m2 17 10 5 10-5M2 12l10 5 10-5"/>',
  refresh:
    '<path d="M21 12a9 9 0 0 1-15.5 6.2L3 16M3 12a9 9 0 0 1 15.5-6.2L21 8"/><path d="M21 3v5h-5M3 21v-5h5"/>',
  link: '<path d="M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7l-1.7 1.7"/><path d="M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7l1.7-1.7"/>',
  copy: '<rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>',
  wallet:
    '<path d="M19 7V5a2 2 0 0 0-2-2H5a2 2 0 0 0 0 4h15a1 1 0 0 1 1 1v4h-3a2 2 0 0 0 0 4h3a1 1 0 0 0 1-1v-2a1 1 0 0 0-1-1"/><path d="M3 5v14a2 2 0 0 0 2 2h15a1 1 0 0 0 1-1v-4"/>',
  shield: '<path d="M12 2 3 6v6c0 5 3.8 9.3 9 10 5.2-.7 9-5 9-10V6l-9-4Z"/>',
  zap: '<path d="M13 2 3 14h9l-1 8 10-12h-9l1-8Z"/>',
};
Object.assign(paths, {
  terminal:
    '<rect x="2.5" y="4" width="19" height="16" rx="3"/><path d="m6.5 9 3 3-3 3m6 0h4"/>',
  route:
    '<circle cx="5" cy="7" r="2"/><circle cx="19" cy="17" r="2"/><path d="M7 7h7a3 3 0 0 1 0 6h-4a2 2 0 0 0 0 4h7"/>',
  time: '<circle cx="12" cy="12" r="8.5"/><path d="M12 7v5l3 2"/>',
  forward: '<path d="M4 12h15m-6-6 6 6-6 6"/>',
  down: '<path d="m6 9 6 6 6-6"/>',
  up: '<path d="m6 15 6-6 6 6"/>',
  moon: '<path d="M20 14a8 8 0 0 1-10-10 8.5 8.5 0 1 0 10 10Z"/>',
  sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M5 19l1.5-1.5m11-11L19 5"/>',
  alert: '<path d="m12 3 10 17H2Z"/><path d="M12 9v4m0 3h.01"/>',
  pause: '<path d="M8 5v14m8-14v14"/>',
});
const icon = (name) =>
  '<svg class="ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' +
  paths[name] +
  "</svg>";
const views = {
  home: ["网关概览", "dash"],
  history: ["请求记录", "activity"],
  keys: ["Key 与额度", "key"],
  clients: ["客户端接入", "link"],
};
const names = { desk: "Claude Desktop", cli: "Claude Code CLI" };
const model = "claude-fable-5-2";
const alternate = "claude-sonnet-4-6";
const samples = [
  {
    id: "7A31",
    at: "14:32:08",
    client: "desk",
    model,
    ms: 1280,
    status: "ok",
    tokens: 380,
  },
  {
    id: "7A30",
    at: "14:31:54",
    client: "cli",
    model: alternate,
    ms: 940,
    status: "ok",
    tokens: 264,
  },
  {
    id: "7A2F",
    at: "14:30:19",
    client: "cli",
    model: alternate,
    ms: 317,
    status: "limited",
    tokens: 0,
  },
  {
    id: "7A2E",
    at: "14:28:43",
    client: "desk",
    model,
    ms: 2130,
    status: "ok",
    tokens: 642,
  },
  {
    id: "7A2D",
    at: "14:25:16",
    client: "cli",
    model,
    ms: 1150,
    status: "ok",
    tokens: 195,
  },
];
const $ = (id) => document.getElementById(id);
const start = new URLSearchParams(location.search);
const scenes = ["wallet", "limited", "pool", "empty", "stale", "stream"];
const state = {
  view: Object.hasOwn(views, start.get("view")) ? start.get("view") : "home",
  scene: scenes.includes(start.get("scene")) ? start.get("scene") : "wallet",
  picked: samples[0].id,
  expanded: false,
  streamEnd: null,
  filterClient: "all",
  filterStatus: "all",
  key: "工作主 Key",
};
const app = $("workspace");
const money = (n) =>
  n.toLocaleString("en-US", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
const sec = (ms) => (ms / 1000).toFixed(2) + " s";
const isPool = () => state.scene === "pool";
const isWindow = () => state.scene === "limited" || isPool();
function rows() {
  if (state.scene === "empty") return [];
  return samples.map((row, i) => {
    const r = { ...row, answer: "工作主 Key", switched: false };
    if (state.scene === "stream" && i === 0) {
      r.status = state.streamEnd || "stream";
      r.ms = r.status === "stream" ? 980 : 1540;
      r.tokens = r.status === "ok" ? 380 : 126;
    }
    if (isPool() && r.status === "limited") {
      r.answer = "备用 Key";
    }
    if (isPool() && i === 0) {
      r.switched = true;
      r.answer = "备用 Key";
      r.ms = 1910;
    }
    return r;
  });
}
function picked() {
  return rows().find((r) => r.id === state.picked);
}
function status(r) {
  const states = {
    ok: ["check", r.switched ? "接续成功" : "已完成", ""],
    limited: ["alert", "限流 · 429", "err"],
    stream: ["activity", "正在响应", "live"],
    broken: ["alert", "流已中断", "err"],
  };
  const [glyph, label, tone] = states[r.status];
  return '<span class="status ' + tone + '">' + icon(glyph) + label + "</span>";
}
function title(desc) {
  return (
    '<div class="page-heading"><div><h1>' +
    views[state.view][0] +
    "</h1><p>" +
    desc +
    '</p></div><span class="day-stamp">11 月 27 日 · 本地时间</span></div>'
  );
}
function link(label, action, name = "forward") {
  return (
    '<button class="link" data-act="' +
    action +
    '">' +
    label +
    icon(name) +
    "</button>"
  );
}
function routeNode(type, kind, label, note, glyph) {
  return (
    '<div class="node ' +
    type +
    '"><div class="node-kind">' +
    icon(glyph) +
    kind +
    "</div><strong>" +
    label +
    "</strong><code>" +
    note +
    "</code></div>"
  );
}
function attempts(r) {
  if (!r) return "";
  const client = names[r.client];
  const steps = r.switched
    ? [
        "工作主 Key 收到 HTTP 429，尚未输出内容。",
        "同一 Levacloud 上游的备用 Key 接续并完成响应。",
      ]
    : r.status === "stream"
      ? [
          "工作主 Key 已返回首段内容，首字节耗时 0.41 s。",
          "已向客户端交付 126 个输出 token，等待下一段响应。",
        ]
      : r.status === "broken"
        ? [
            "工作主 Key 已向客户端交付 126 个输出 token。",
            "上游连接中断，本次请求结束。已开始输出的请求不会自动重放。",
          ]
        : r.status === "limited"
          ? isPool()
            ? [
                "工作主 Key 在输出前返回 HTTP 429。",
                "备用 Key 也返回 HTTP 429，两次尝试均未产生输出。",
              ]
            : ["工作主 Key 收到 HTTP 429。", "只有一个启用的 Key，此请求结束。"]
          : [
              "本机网关收到 " + client + " 的请求。",
              "工作主 Key 返回 HTTP 200，响应已结束。",
            ];
  return (
    '<div id="attempt-detail" class="outcome-detail"><h3>尝试记录</h3><ol>' +
    steps.map((s) => "<li>" + s + "</li>").join("") +
    "</ol>" +
    (r.status === "stream"
      ? '<div class="stream-actions"><button class="outline" data-finish="ok">演示正常结束</button><button class="outline" data-finish="broken">演示流中断</button></div>'
      : "") +
    "</div>"
  );
}
function routePanel() {
  const r = picked();
  if (!r)
    return (
      '<section class="panel"><div class="panel-head"><h2>请求路径</h2></div><div class="empty"><h3>等待第一条请求</h3><p>绑定 Levacloud Key 并接入客户端后，这里会显示实际处理路径。</p>' +
      link("查看接入方式", "clients") +
      "</div></section>"
    );
  const result = {
    limited: "上游限流",
    stream: "正在响应",
    broken: "响应中断",
    ok: "本次应答",
  }[r.status];
  return (
    '<section class="panel route" aria-label="所选请求的路径"><div class="panel-head route-heading"><div class="dual-title">' +
    icon("route") +
    '<h2>请求路径</h2></div><span class="route-mode">' +
    (isPool() ? "2 个 Key 已启用" : "单 Key 直连") +
    "</span></div>" +
    '<div class="plot"><canvas aria-hidden="true"></canvas><div class="path">' +
    routeNode(
      "source",
      "请求来源",
      names[r.client],
      "/v1/messages",
      r.client === "desk" ? "seat" : "terminal",
    ) +
    '<span class="segment"></span>' +
    routeNode(
      "gateway",
      "本机网关",
      "Levacloud Gateway",
      "127.0.0.1:3426",
      "server",
    ) +
    '<span class="segment"></span>' +
    routeNode(
      "answer" + (["limited", "broken"].includes(r.status) ? " rejected" : ""),
      "Levacloud · " + result,
      r.answer,
      r.model,
      "key",
    ) +
    "</div></div>" +
    '<div class="route-foot"><div class="row-meta"><code>#' +
    r.id +
    "</code><span>" +
    r.at +
    "</span><span>" +
    (r.status === "stream" ? "已执行 " : "总耗时 ") +
    sec(r.ms) +
    "</span>" +
    status(r) +
    "</div>" +
    '<button class="link" data-act="expand" aria-expanded="' +
    state.expanded +
    '" aria-controls="attempt-detail">' +
    (state.expanded ? "收起明细" : "展开明细") +
    icon(state.expanded ? "up" : "down") +
    "</button></div>" +
    (state.expanded ? attempts(r) : "") +
    "</section>"
  );
}
function record(r) {
  return (
    '<button class="record" data-request="' +
    r.id +
    '" aria-pressed="' +
    (r.id === state.picked) +
    '"><span class="record-main"><span class="sign">' +
    icon(r.client === "desk" ? "seat" : "terminal") +
    "</span><span><strong>" +
    names[r.client] +
    "</strong><small>" +
    r.at +
    " · " +
    r.model +
    '</small></span></span><span class="record-end">' +
    status(r) +
    "<small>" +
    sec(r.ms) +
    "</small></span></button>"
  );
}
function recent() {
  const all = rows(),
    list = all.slice(0, 3);
  return (
    '<section class="panel"><div class="panel-head"><div class="head-copy"><h2>最近请求</h2><p>点击记录查看该次处理路径</p></div>' +
    link("全部记录", "history") +
    '</div><div class="record-list">' +
    (list.length
      ? list.map(record).join("")
      : '<p class="empty">还没有请求记录。</p>') +
    "</div></section>"
  );
}
function windowMetric(label, used, limit, reset) {
  const pct = Math.min(100, Math.round((100 * used) / limit));
  return (
    '<div class="quota-window"><div class="metric-label"><strong>' +
    label +
    "</strong><span>已用 " +
    pct +
    '%</span></div><progress max="' +
    limit +
    '" value="' +
    used +
    '" aria-label="' +
    label +
    '已用比例"></progress><div class="fine">剩余 $' +
    money(Math.max(0, limit - used)) +
    " / $" +
    money(limit) +
    " · " +
    reset +
    " 重置</div></div>"
  );
}
function quotaCard(full = false) {
  const empty = state.scene === "empty",
    stale = state.scene === "stale",
    secondary =
      isPool() && (full ? state.key : picked()?.answer) === "备用 Key";
  let numbers = "";
  if (empty)
    numbers =
      '<p class="quota-note">等待绑定 Key，额度将在验证成功后显示。</p>';
  else if (isWindow()) {
    const day = secondary ? [1.25, 20] : [8.4, 20],
      week = secondary ? [10, 100] : [42.1, 100];
    numbers =
      '<div class="window-stack">' +
      windowMetric("5 小时额度", ...day, "16:00") +
      windowMetric("7 天额度", ...week, "12 月 1 日 09:00") +
      "</div>";
  } else {
    numbers =
      '<div class="money">$' +
      money(268.4) +
      ' <small>USD</small></div><p class="fine">钱包可用余额</p>';
    if (full)
      numbers +=
        '<p class="quota-note">此 Key 按余额计费，供应商未返回 5 小时或 7 天窗口。</p>';
  }
  const stamp = stale ? "13:46" : "14:32";
  return (
    '<section class="quota-card"><div class="panel-head"><h2>' +
    (full ? "额度详情" : "Key 额度") +
    "</h2>" +
    (full ? "" : link("查看额度", "selected-key")) +
    "</div>" +
    (empty
      ? ""
      : '<div class="key-name">' +
        icon(isWindow() ? "key" : "wallet") +
        (secondary ? "备用 Key" : "工作主 Key") +
        " · " +
        (isWindow() ? "Key 独享" : "钱包计费") +
        "</div>") +
    numbers +
    (stale
      ? '<p class="alert">本次刷新失败，当前显示 ' + stamp + " 的上次结果。</p>"
      : !empty
        ? '<div class="quota-time"><span>' +
          icon("time") +
          " 数据更新于 " +
          stamp +
          "</span></div>"
        : "") +
    "</section>"
  );
}
function overview() {
  return (
    title("查看 Claude 客户端的请求流向与可用额度。") +
    routePanel() +
    '<div class="overview-lower">' +
    recent() +
    quotaCard() +
    "</div>"
  );
}
function history() {
  const all = rows();
  const filtered = all.filter(
    (r) =>
      (state.filterClient === "all" || r.client === state.filterClient) &&
      (state.filterStatus === "all" || r.status === state.filterStatus),
  );
  const selects =
    '<div class="filters"><label>客户端 <select id="client-filter"><option value="all">全部</option><option value="desk">Claude Desktop</option><option value="cli">Claude Code CLI</option></select></label><label>结果 <select id="result-filter"><option value="all">全部</option><option value="ok">成功</option><option value="limited">限流</option><option value="stream">正在响应</option><option value="broken">流已中断</option></select></label><span>' +
    filtered.length +
    " 条</span></div>";
  return (
    title("按客户端和响应结果筛选，点选记录可回看该次请求。") +
    '<div class="history-layout"><section class="panel"><div class="panel-head"><h2>请求列表</h2><small>11 月 27 日 · 本地时间</small></div>' +
    selects +
    '<div class="record-list">' +
    (filtered.length
      ? filtered.map(record).join("")
      : '<div class="empty">没有符合条件的请求。</div>') +
    "</div></section>" +
    (filtered.some((r) => r.id === state.picked) ? routePanel() : "") +
    "</div>"
  );
}
function keys() {
  let inventory = "";
  if (state.scene === "empty") inventory = "<p>尚未绑定 Levacloud Key。</p>";
  else
    for (const key of isPool() ? ["工作主 Key", "备用 Key"] : ["工作主 Key"]) {
      inventory +=
        '<button class="key-row" data-key="' +
        key +
        '" aria-pressed="' +
        (state.key === key) +
        '"><span class="sign">' +
        icon("key") +
        "</span><span><strong>" +
        key +
        "</strong><small>" +
        (key === "备用 Key" ? "•••• 4C39" : "•••• 8F21") +
        '</small></span><span class="key-selected">' +
        (state.key === key ? "已选中" : "查看额度") +
        "</span></button>";
    }
  return (
    title("查看同一 Levacloud 供应商下的 Key、计费方式和重置窗口。") +
    '<div class="cards"><section class="panel key-panel"><div class="dual-title">' +
    icon("cloud") +
    "<h2>Levacloud</h2></div><p><code>levacloud.cc/sub2api</code></p>" +
    inventory +
    '<p class="quota-note">' +
    (isPool()
      ? "本例按优先顺序接续。主 Key 在输出前限流时，可尝试已启用的备用 Key。"
      : state.scene === "empty"
        ? "正式客户端可在验证 Key 后开始转发请求。"
        : "已启用 1 个 Key，所有请求使用这把 Key。") +
    "</p></section>" +
    quotaCard(true) +
    "</div>"
  );
}
function clients() {
  return (
    title("两个客户端各自连接同一个本机网关。") +
    '<div class="cards">' +
    ["desk", "cli"]
      .map((id) => {
        const cli = id === "cli",
          recent = rows().find((r) => r.client === id);
        return (
          '<section class="panel clients-panel"><div class="client-title"><span class="sign">' +
          icon(cli ? "terminal" : "seat") +
          "</span><h2>" +
          names[id] +
          "</h2></div>" +
          "<p>" +
          (cli
            ? "在项目终端通过专属启动命令连接。"
            : "使用独立的 Levacloud 配置启动 Claude Desktop。") +
          "</p>" +
          (cli
            ? '<div class="command">levacloud claude</div>'
            : '<div class="command">Levacloud Gateway → 打开 Desktop</div>') +
          '<p class="fine">' +
          (recent ? "最近请求 " + recent.at + " · #" + recent.id : "暂无请求") +
          "</p>" +
          (recent
            ? '<button class="link" data-client-history="' +
              id +
              '">查看此客户端的请求' +
              icon("forward") +
              "</button>"
            : "") +
          "</section>"
        );
      })
      .join("") +
    "</div>"
  );
}
function grid() {
  const c = document.querySelector(".plot canvas");
  if (!c) return;
  const ctx = c.getContext("2d"),
    rect = c.getBoundingClientRect(),
    ratio = window.devicePixelRatio || 1;
  c.width = Math.round(rect.width * ratio);
  c.height = Math.round(rect.height * ratio);
  ctx.scale(ratio, ratio);
  ctx.fillStyle = getComputedStyle(c).getPropertyValue("--ds-rule").trim();
  const step = parseFloat(getComputedStyle(document.documentElement).fontSize);
  for (let x = step / 2; x < rect.width; x += step)
    for (let y = step / 2; y < rect.height; y += step) {
      ctx.fillRect(x, y, 1.25, 1.25);
    }
}
function render() {
  $("crumb").textContent = views[state.view][0];
  $("nav").innerHTML = Object.entries(views)
    .map(
      ([id, [name, glyph]]) =>
        '<button data-act="' +
        id +
        '" ' +
        (state.view === id ? 'aria-current="page"' : "") +
        ">" +
        icon(glyph) +
        name +
        "</button>",
    )
    .join("");
  $("scenario").value = state.scene;
  app.innerHTML = { home: overview, history, keys, clients }[state.view]();
  if (state.view === "history") {
    $("client-filter").value = state.filterClient;
    $("result-filter").value = state.filterStatus;
  }
  grid();
}
function theme(mode) {
  document.documentElement.dataset.theme = mode;
  const label = mode === "light" ? "切换深色外观" : "切换浅色外观";
  $("theme").innerHTML = icon(mode === "light" ? "moon" : "sun");
  $("theme").setAttribute("aria-label", label);
  $("theme").title = label;
  grid();
}
function resetScene(scene) {
  Object.assign(state, {
    scene,
    picked: samples[0].id,
    expanded: scene === "pool" || scene === "stream",
    streamEnd: null,
    key: "工作主 Key",
    filterClient: "all",
    filterStatus: "all",
  });
  render();
}
function go(view, focus = true) {
  state.view = view;
  render();
  if (focus) app.focus({ preventScroll: true });
  window.scrollTo(0, 0);
}
function matchFilter() {
  const list = rows().filter(
    (r) =>
      (state.filterClient === "all" || state.filterClient === r.client) &&
      (state.filterStatus === "all" || state.filterStatus === r.status),
  );
  if (!list.some((r) => r.id === state.picked)) {
    state.picked = list[0]?.id || "";
    state.expanded = false;
  }
}
document.addEventListener("click", (e) => {
  const b = e.target.closest("button");
  if (!b) return;
  if (b.id === "theme") {
    theme(
      document.documentElement.dataset.theme === "light" ? "dark" : "light",
    );
    return;
  }
  if (b.dataset.finish) {
    state.streamEnd = b.dataset.finish;
    matchFilter();
    render();
    document
      .querySelector('[data-act="expand"]')
      ?.focus({ preventScroll: true });
    return;
  }
  if (b.dataset.request) {
    state.picked = b.dataset.request;
    state.expanded = true;
    render();
    document
      .querySelector('[data-request="' + state.picked + '"]')
      ?.focus({ preventScroll: true });
    document.querySelector(".route")?.scrollIntoView({ block: "nearest" });
    return;
  }
  if (b.dataset.key) {
    state.key = b.dataset.key;
    render();
    document
      .querySelector('[data-key="' + state.key + '"]')
      ?.focus({ preventScroll: true });
    return;
  }
  if (b.dataset.act === "selected-key") {
    state.key = picked()?.answer || "工作主 Key";
    go("keys");
    return;
  }
  if (b.dataset.clientHistory) {
    state.filterClient = b.dataset.clientHistory;
    state.filterStatus = "all";
    matchFilter();
    go("history");
    return;
  }
  if (b.dataset.act === "expand") {
    state.expanded = !state.expanded;
    render();
    document
      .querySelector('[data-act="expand"]')
      .focus({ preventScroll: true });
    return;
  }
  if (Object.hasOwn(views, b.dataset.act)) {
    if (b.dataset.act === "home" && !picked())
      state.picked = rows()[0]?.id || "";
    go(b.dataset.act);
  }
});
document.addEventListener("change", (e) => {
  if (e.target.id === "scenario") {
    resetScene(e.target.value);
    return;
  }
  if (e.target.id === "client-filter" || e.target.id === "result-filter") {
    const field = e.target.id;
    state.filterClient = $("client-filter").value;
    state.filterStatus = $("result-filter").value;
    matchFilter();
    render();
    $(field).focus();
  }
});
window.addEventListener("resize", grid);
theme(start.get("theme") === "dark" ? "dark" : "light");
resetScene(state.scene);
