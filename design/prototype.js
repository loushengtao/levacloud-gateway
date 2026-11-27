// This panel is a design preview. All choices and values are local examples.
const symbols = {
  cloud:
    '<path d="M6.5 18.3h10.8a4.5 4.5 0 0 0 .3-9 6.2 6.2 0 0 0-11.8-1.1 5.1 5.1 0 0 0 .7 10.1Z"/><path d="m9.2 13.3 2.1 2.1 3.9-4"/>',
  refresh: '<path d="M19.5 7.8A8 8 0 1 0 20 15M19.5 3.5v4.8h-4.8"/>',
  settings:
    '<path d="m10 3 .5-1h3l.5 2 2 .9 2-.6 1.7 2.6-1.3 1.6.4 2.3 1.7 1v2.9l-2 .8-.9 1.9.7 2-2.5 1.6-1.8-1.2-2.1.3-1.2 1.6H8.9l-.7-1.9-2.1-.9-1.8.5-1.7-2.5 1.3-1.6-.4-2.3-1.6-1V9.1l1.9-.8.9-2-.5-1.8 2.4-1.7 1.7 1.3z" transform="translate(1 0) scale(.94)"/><circle cx="12" cy="12" r="3.2"/>',
  select: '<path d="m6 9 6-6 6 6M6 15l6 6 6-6"/>',
  chevron: '<path d="m9 5 7 7-7 7"/>',
  key: '<circle cx="8" cy="14.5" r="4.5"/><path d="m11.5 11 8-8m-3.5 3.5 3 3m-1-5 2 2"/>',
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
const models = ["Fable 5.2", "Sonnet 4.6", "Opus 4.6"];
const lastRequest = {
  model: "claude-fable-5-2",
  key: scene === "pool" ? "备用 Key" : "工作 Key",
  duration: scene === "pool" ? "1.91 s" : "1.28 s",
};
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
  const wallet = $("billing").value === "wallet";
  $("key-name").textContent =
    lastRequest.key + " · " + (wallet ? "钱包" : "时段");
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
  $("panel").hidden = !open;
  $("menu-item").setAttribute("aria-expanded", String(open));
}
for (const [id, index] of [
  ["desk", 0],
  ["cli", 1],
]) {
  const select = $(id);
  models.forEach((m) => select.add(new Option(m, m)));
  select.selectedIndex = index;
  select.addEventListener("change", () => announce("模型选择已更新"));
}
$("last-summary").textContent = "Claude Desktop · " + lastRequest.duration;
trace.innerHTML =
  '<div class="path"><span class="route-node"><img alt="" src="icons/claude-desktop.svg">Desktop</span><span class="wire"></span><span class="route-node"><span data-symbol="cloud">' +
  icon("cloud") +
  '</span>本机网关</span><span class="wire"></span><span class="route-node"><span data-symbol="key">' +
  icon("key") +
  "</span>" +
  lastRequest.key +
  "</span></div>" +
  '<div class="attempt"><code>' +
  lastRequest.model +
  "</code><span>已应答 · HTTP 200</span></div>" +
  (scene === "pool"
    ? '<p class="attempt-note">工作 Key 在输出前限流，备用 Key 完成了这次请求。</p>'
    : "");
$("billing").value = scene === "wallet" ? "wallet" : "limited";
if (["dark", "light"].includes(query.get("theme")))
  $("appearance").value = query.get("theme");
theme();
showQuota();
toggleDetails(scene === "pool");
$("appearance").addEventListener("change", theme);
system.addEventListener("change", theme);
$("billing").addEventListener("change", showQuota);
$("last-toggle").onclick = () => toggleDetails(trace.hidden);
$("settings-toggle").onclick = () => toggleSettings(settings.hidden);
$("refresh").onclick = () => announce("额度刚刚更新");
$("menu-item").onclick = () => togglePanel($("panel").hidden);
document.addEventListener("keydown", (e) => {
  if (e.key !== "Escape") return;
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
