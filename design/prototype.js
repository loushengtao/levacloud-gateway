// This panel is a design preview. All choices and values are local examples.
const symbols = {
  cloud:
    '<path d="M6.5 18.3h10.8a4.5 4.5 0 0 0 .3-9 6.2 6.2 0 0 0-11.8-1.1 5.1 5.1 0 0 0 .7 10.1Z"/><path d="m9.2 13.3 2.1 2.1 3.9-4"/>',
  refresh: '<path d="M19.5 7.8A8 8 0 1 0 20 15M19.5 3.5v4.8h-4.8"/>',
  settings:
    '<path d="m10 3 .5-1h3l.5 2 2 .9 2-.6 1.7 2.6-1.3 1.6.4 2.3 1.7 1v2.9l-2 .8-.9 1.9.7 2-2.5 1.6-1.8-1.2-2.1.3-1.2 1.6H8.9l-.7-1.9-2.1-.9-1.8.5-1.7-2.5 1.3-1.6-.4-2.3-1.6-1V9.1l1.9-.8.9-2-.5-1.8 2.4-1.7 1.7 1.3z" transform="translate(1 0) scale(.94)"/><circle cx="12" cy="12" r="3.2"/>',
  chevron: '<path d="m9 5 7 7-7 7"/>',
};
function icon(name) {
  return (
    '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round" stroke-linecap="round" aria-hidden="true">' +
    symbols[name] +
    "</svg>"
  );
}
document.querySelectorAll("[data-symbol]").forEach((mark) => {
  mark.innerHTML = icon(mark.dataset.symbol);
});
const $ = (id) => document.getElementById(id);
const preview = window.webkit?.messageHandlers?.panel;
const query = new URLSearchParams(location.search);
const scene = query.get("scene");
const system = matchMedia("(prefers-color-scheme: dark)");
// Read-only snapshot of the Levacloud model catalog. Live request statistics
// below are fixtures, independent of the user's installed gateway and keys.
const catalog = [
  ["claude-opus-5-5", "Opus 5.5"],
  ["claude-fable-5-2", "Fable 5.2"],
  ["claude-sonnet-5-5", "Sonnet 5.5"],
  ["claude-fable-5", "Fable 5"],
];
// The preview accepts only these public fixtures. Persist the fixture ID only.
const demoKeys = {
  limited: "leva-demo-window-A7K2",
  wallet: "leva-demo-wallet-B9M4",
};
const preference = "leva-preview-bound-key-v1";
function savedDemo() {
  let value = window.levaDemoProfile;
  if (!preview) {
    try {
      value = localStorage.getItem(preference);
    } catch {
      /* Optional for file previews. */
    }
  }
  return Object.hasOwn(demoKeys, value) ? value : null;
}
let boundProfile = savedDemo();
if (scene === "bind") boundProfile = null;
if (scene === "wallet") boundProfile = "wallet";
if (
  !boundProfile &&
  (["replace", "limited", "unknown", "pool"].includes(scene) ||
    query.has("client") ||
    query.has("detail"))
)
  boundProfile = "limited";
let validationTimer;
const keyInput = $("candidate-key");
function suffix() {
  return demoKeys[boundProfile].slice(-4);
}
function message(text, isError = false) {
  $("form-status").textContent = text;
  $("form-status").dataset.error = String(isError);
  keyInput.setAttribute("aria-invalid", String(isError));
}
function setPending(busy) {
  keyInput.disabled = busy;
  $("fill-demo").disabled = busy;
  $("commit-key").disabled = busy;
  $("key-form").setAttribute("aria-busy", String(busy));
  $("commit-key").textContent = busy
    ? "验证中…"
    : boundProfile
      ? "验证并更换"
      : "验证并绑定";
}
function renderBinding(editing) {
  clearTimeout(validationTimer);
  keyInput.value = "";
  setPending(false);
  message("");
  $("binding").hidden = !editing;
  $("usage-view").hidden = editing;
  $("service-status").dataset.bound = String(!!boundProfile);
  $("service-label").textContent = boundProfile ? "Leva 正在服务" : "待绑定";
  $("refresh").hidden = editing;
  $("settings-toggle").hidden = editing;
  $("cancel-key").hidden = !boundProfile;
  $("binding-title").textContent = boundProfile
    ? "更换 Leva 密钥"
    : "绑定 Leva 密钥";
  $("binding-note").textContent = boundProfile
    ? "当前密钥尾号 " + suffix() + "。新密钥验证成功后生效。"
    : "绑定一次，Claude Desktop 和 Claude Code CLI 共用这把密钥。";
  toggleSettings(false);
  if (!editing) showQuota();
}
function writeDemo(id) {
  if (preview) preview.postMessage({ demoProfile: id });
  else {
    try {
      localStorage.setItem(preference, id);
    } catch {
      /* Keep this session usable. */
    }
  }
  // After binding via an onboarding link, reload should show the bound state.
  const url = new URL(location.href);
  if (
    ["bind", "replace", "wallet", "limited"].includes(
      url.searchParams.get("scene"),
    )
  ) {
    url.searchParams.delete("scene");
    try {
      history.replaceState(null, "", url);
    } catch {
      /* file:// may restrict URL changes. */
    }
  }
}
$("replace-key").onclick = () => {
  renderBinding(true);
  keyInput.focus();
};
$("cancel-key").onclick = () => {
  renderBinding(false);
  $("replace-key").focus();
};
$("fill-demo").onclick = () => {
  keyInput.value = demoKeys[boundProfile === "limited" ? "wallet" : "limited"];
  message("");
  keyInput.focus();
};
keyInput.addEventListener("input", () => message(""));
$("key-form").onsubmit = (event) => {
  event.preventDefault();
  if ($("commit-key").disabled) return;
  const candidate = keyInput.value.trim();
  if (!candidate) {
    message("请输入密钥，或填入示例密钥。", true);
    keyInput.focus();
    return;
  }
  const next = Object.keys(demoKeys).find((id) => demoKeys[id] === candidate);
  keyInput.value = "";
  setPending(true);
  message("正在验证示例密钥…");
  validationTimer = setTimeout(() => {
    if (!next) {
      setPending(false);
      message(
        boundProfile
          ? "验证失败，当前密钥仍然有效。请使用示例密钥重试。"
          : "验证失败，请使用示例密钥重试。",
        true,
      );
      keyInput.focus();
      return;
    }
    const replacing = !!boundProfile;
    boundProfile = next;
    writeDemo(next);
    renderBinding(false);
    toggleDetails(false);
    announce(replacing ? "已更换密钥" : "已绑定密钥");
    $("replace-key").focus();
  }, 320);
};
const records = {
  desktop: {
    name: "Claude Desktop",
    icon: "icons/claude-desktop.svg",
    model: "claude-fable-5-2",
    time: "14:32:08",
    capacity: 1_000_000,
    usage: { input: 6_656, write: 16_384, read: 104_960, output: 152 },
    firstMs: 380,
    durationMs: 1280,
  },
  cli: {
    name: "Claude Code CLI",
    icon: "icons/claude-code.svg",
    model: "claude-sonnet-5-5",
    time: "14:31:54",
    capacity: 1_000_000,
    usage: { input: 8_000, write: 2_000, read: 30_000, output: 91 },
    firstMs: 285,
    durationMs: 940,
  },
};
let client = "desktop";
const compact = new Intl.NumberFormat("en-US", {
  notation: "compact",
  maximumFractionDigits: 1,
});
const exact = new Intl.NumberFormat("en-US");
const percent = new Intl.NumberFormat("zh-CN", {
  style: "percent",
  maximumFractionDigits: 1,
});
function modelName(id) {
  return catalog.find(([key]) => key === id)?.[1] || id;
}
function seconds(ms) {
  return (ms / 1000).toFixed(2) + " s";
}
function shownTokens(value) {
  return compact.format(value).replace("K", "k");
}
const settings = $("settings");
const trace = $("trace");
function theme() {
  const appearance = $("appearance").value;
  document.documentElement.dataset.theme =
    appearance === "system" ? (system.matches ? "dark" : "light") : appearance;
}
function announce(text) {
  $("feedback").textContent = "示例 · " + text;
}
function bar(title, percent, reset) {
  return (
    '<div class="quota-row"><div class="quota-label"><span class="period">' +
    title +
    '</span><span class="reset">' +
    reset +
    "</span><strong>剩余 " +
    percent +
    '%</strong></div><progress aria-label="' +
    title +
    '剩余额度" value="' +
    percent +
    '" max="100"></progress></div>'
  );
}
function showQuota() {
  const wallet = boundProfile === "wallet";
  if (!boundProfile) return;
  $("key-name").textContent = "•••• " + suffix();
  $("numbers").innerHTML = wallet
    ? '<div class="wallet-value">$268.40<small>USD 可用余额</small></div>'
    : bar("5 小时", "62", "16:00 重置") + bar("7 天", "84", "周一 09:00 重置");
}
function toggleDetails(open) {
  trace.hidden = !open;
  $("last-toggle").setAttribute("aria-expanded", String(open));
}
function toggleSettings(open) {
  settings.hidden = !open;
  $("settings-toggle").setAttribute("aria-expanded", String(open));
}
function togglePanel(open) {
  if (!open && !$("binding").hidden) renderBinding(!boundProfile);
  $("panel").hidden = !open;
  $("menu-item").setAttribute("aria-expanded", String(open));
}
function showRequest() {
  const r = records[client];
  const usage = $("example").value === "unknown" ? null : r.usage;
  const input = usage ? usage.input + usage.read + usage.write : null;
  const contextRatio =
    input != null && r.capacity > 0 ? input / r.capacity : null;
  const hitRatio = input > 0 && usage.read != null ? usage.read / input : null;
  $("model-time").textContent = modelName(r.model) + " · " + r.time;
  $("context-used").textContent = input == null ? "—" : shownTokens(input);
  $("context-max").textContent = r.capacity
    ? "/ " + shownTokens(r.capacity)
    : "上限未知";
  $("hit-rate").textContent = hitRatio == null ? "—" : percent.format(hitRatio);
  drawMeter("context-meter", contextRatio);
  drawMeter("hit-meter", hitRatio);
  $("context-note").textContent =
    contextRatio == null
      ? "用量未返回"
      : "本次输入占窗口 " + percent.format(contextRatio);
  $("cache-note").textContent =
    hitRatio == null
      ? "暂无命中统计"
      : "读取 " + shownTokens(usage.read) + " / 输入 " + shownTokens(input);
  $("last-summary").textContent =
    "首字 " + seconds(r.firstMs) + " · 总耗时 " + seconds(r.durationMs);
  const facts = [
    ["实际模型", r.model],
    ["输入 token", input == null ? "—" : exact.format(input)],
    [
      "缓存读 / 写",
      usage
        ? exact.format(usage.read) + " / " + exact.format(usage.write)
        : "—",
    ],
    ["未缓存输入", usage ? exact.format(usage.input) : "—"],
    ["输出 token", usage ? exact.format(usage.output) : "—"],
  ];
  trace.innerHTML =
    '<div class="path"><span class="route-node"><img alt="" src="' +
    r.icon +
    '">' +
    r.name +
    '</span><span class="wire"></span><span class="route-node"><span data-symbol="cloud">' +
    icon("cloud") +
    '</span>Leva 服务</span><span class="wire"></span><span class="route-node"><strong>' +
    modelName(r.model) +
    "</strong>已应答</span></div>" +
    '<dl class="trace-facts">' +
    facts
      .map(([label, value]) => "<dt>" + label + "</dt><dd>" + value + "</dd>")
      .join("") +
    "</dl>";
}
function drawMeter(id, ratio) {
  const bar = $(id);
  bar.hidden = ratio == null;
  if (ratio != null) bar.value = Math.min(100, ratio * 100);
}
function activateClient(id) {
  client = id;
  for (const tab of document.querySelectorAll("[data-client]")) {
    const on = tab.dataset.client === client;
    tab.setAttribute("aria-selected", String(on));
    tab.tabIndex = on ? 0 : -1;
  }
  $("client-report").setAttribute("aria-labelledby", id + "-tab");
  showRequest();
}
for (const tab of document.querySelectorAll("[data-client]")) {
  tab.onclick = () => activateClient(tab.dataset.client);
  tab.onkeydown = (e) => {
    if (!["ArrowLeft", "ArrowRight", "Home", "End"].includes(e.key)) return;
    e.preventDefault();
    const next =
      e.key === "Home"
        ? "desktop"
        : e.key === "End"
          ? "cli"
          : client === "desktop"
            ? "cli"
            : "desktop";
    activateClient(next);
    $(next + "-tab").focus();
  };
}
$("catalog-count").textContent = catalog.length + " 个";
for (const [id, label] of catalog) {
  const li = document.createElement("li");
  li.textContent = label;
  li.title = id;
  $("model-list").append(li);
}
$("example").value = scene === "unknown" ? "unknown" : "normal";
$("example").onchange = showRequest;

if (["dark", "light"].includes(query.get("theme")))
  $("appearance").value = query.get("theme");
theme();
renderBinding(!boundProfile || scene === "replace");
activateClient(query.get("client") === "cli" ? "cli" : "desktop");
toggleDetails(scene === "pool" || query.get("detail") === "open");
$("appearance").addEventListener("change", theme);
system.addEventListener("change", theme);
window.addEventListener("leva-preview-close", () => {
  if (!$("binding").hidden) renderBinding(!boundProfile);
});
$("last-toggle").onclick = () => toggleDetails(trace.hidden);
$("settings-toggle").onclick = () => toggleSettings(settings.hidden);
$("refresh").onclick = () => announce("额度刚刚更新");
$("menu-item").onclick = () => togglePanel($("panel").hidden);
document.addEventListener("keydown", (e) => {
  if (e.key !== "Escape") return;
  if (!$("binding").hidden && boundProfile) {
    $("cancel-key").click();
    return;
  }
  if (!settings.hidden) {
    toggleSettings(false);
    $("settings-toggle").focus();
    return;
  }
  if (!trace.hidden) {
    toggleDetails(false);
    $("last-toggle").focus();
    return;
  }
  if (preview) {
    preview.postMessage({ close: true });
    return;
  }
  togglePanel(false);
  $("menu-item").focus();
});
if (preview) {
  new ResizeObserver(() =>
    preview.postMessage({
      height: Math.ceil($("panel").getBoundingClientRect().height),
    }),
  ).observe($("panel"));
} else {
  document.addEventListener("pointerdown", (e) => {
    if (!e.target.closest("#panel,#menu-item")) togglePanel(false);
  });
}
