"use strict";
const $ = (id) => document.getElementById(id);
const session = location.hash.slice(1) || sessionStorage.getItem("console");
if (session) sessionStorage.setItem("console", session);
history.replaceState(null, "", location.pathname);
const theme = matchMedia("(prefers-color-scheme: dark)");
const applyTheme = () =>
  (document.documentElement.dataset.theme = theme.matches ? "dark" : "light");
applyTheme();
theme.addEventListener("change", applyTheme);

const amount = new Intl.NumberFormat("en-US", {
  style: "currency",
  currency: "USD",
  minimumFractionDigits: 2,
  maximumFractionDigits: 4,
});
const localTime = (date) =>
  new Date(date).toLocaleString("zh-CN", {
    month: "numeric",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  });
const placeholderPeriods = [
  ["5h", "5 小时额度"],
  ["7d", "周额度"],
];
let canImport = false,
  bound = false,
  last = null,
  pending = false,
  revision = 0;
async function api(path, method = "GET", data) {
  const res = await fetch("/console/" + path, {
    method,
    headers: {
      Authorization: "Bearer " + (session || ""),
      "Content-Type": "application/json",
    },
    body: data ? JSON.stringify(data) : undefined,
    cache: "no-store",
  });
  if (res.status === 204) return;
  const json = await res.json();
  if (!res.ok) throw Error(json.error?.message || "无法读取本机网关");
  return json;
}
function el(tag, text, cls) {
  const node = document.createElement(tag);
  if (text != null) node.textContent = text;
  if (cls) node.className = cls;
  return node;
}
function announce(id, text, error = false) {
  const n = $(id);
  n.textContent = text;
  n.classList.toggle("error", error);
}
function controls() {
  $("refresh").disabled = !bound || pending;
  $("save").disabled = pending || !session;
  $("key").disabled = pending || !session;
  $("import").hidden = bound || !canImport;
  $("import").disabled = pending;
  $("remove").hidden = !bound;
  $("remove").disabled = pending;
  $("desktop").disabled = !bound || pending;
  $("bound").textContent = bound ? "已绑定" : "未绑定";
  $("save").textContent = bound ? "验证并更换" : "验证并绑定";
}
function metric(label, value) {
  const card = el("article", null, "metric" + (value ? "" : " empty"));
  const top = el("div", null, "metric-top");
  top.append(el("h3", label), el("span", value?.scope || "", "scope"));
  card.append(top);
  const big = el(
    "div",
    value ? amount.format(value.remaining) : "—",
    "metric-value",
  );
  big.append(
    el(
      "small",
      value
        ? "剩余"
        : bound
          ? last
            ? "供应商未返回此窗口"
            : "等待额度数据"
          : "等待绑定 Key",
    ),
  );
  card.append(big);
  if (!value) {
    card.append(el("div", null, "empty-track"));
    return card;
  }
  const progress = el("progress");
  progress.max = value.limit;
  progress.value = Math.min(value.used, value.limit);
  progress.setAttribute("aria-label", label + "已使用比例");
  card.append(progress);
  const foot = el("div", null, "metric-foot");
  foot.append(
    el(
      "span",
      "已用 " + amount.format(value.used) + " / " + amount.format(value.limit),
    ),
  );
  if (value.reset) foot.append(el("span", localTime(value.reset) + " 重置"));
  card.append(foot);
  return card;
}
function render() {
  const windows = last?.windows || [];
  const list = $("quota-list");
  list.replaceChildren();
  if (last?.balance != null) {
    const wallet = el("article", null, "metric wallet");
    wallet.append(
      el("h3", "钱包可用余额"),
      el("div", amount.format(last.balance), "metric-value"),
    );
    if (!windows.length)
      wallet.append(
        el(
          "p",
          "这把 Key 按钱包余额计费。供应商未返回 5 小时或 7 天限额。",
          "wallet-note",
        ),
      );
    list.append(wallet);
  }
  for (const [id, label] of placeholderPeriods) {
    const values = windows.filter((v) => v.id === id);
    if (values.length)
      for (const value of values) list.append(metric(label, value));
    else if (last?.balance == null || windows.length)
      list.append(metric(label, null));
  }
  for (const v of windows)
    if (!placeholderPeriods.some(([id]) => id === v.id))
      list.append(metric(v.label, v));
  const detail = $("details");
  detail.replaceChildren();
  for (const v of [
    last?.plan && last.balance == null && "套餐 · " + last.plan,
    last?.status &&
      "Key 状态 · " +
        ({
          active: "有效",
          quota_exhausted: "额度已耗尽",
          expired: "已过期",
          disabled: "已停用",
        }[last.status] || last.status),
    last?.expires && "到期时间 · " + localTime(last.expires),
  ])
    if (v) detail.append(el("p", v));
  controls();
}
function updated(q) {
  last = q;
  render();
  announce("freshness", "更新于 " + localTime(q.checked) + " · 金额单位 USD");
}
async function refresh() {
  if (!bound || pending) return;
  const turn = ++revision;
  $("refresh").disabled = true;
  try {
    const q = await api("quota");
    if (revision === turn) updated(q);
  } catch (e) {
    if (revision === turn)
      announce(
        "freshness",
        e.message +
          (last ? "。显示 " + localTime(last.checked) + " 的记录。" : "。"),
        true,
      );
  } finally {
    if (revision === turn) controls();
  }
}
async function bindKey(importing) {
  if (pending) return;
  pending = true;
  revision++;
  controls();
  announce("key-msg", "正在向 Levacloud 验证密钥…");
  try {
    const q = importing
      ? await api("import", "POST")
      : await api("key", "POST", { key: $("key").value });
    $("key").value = "";
    bound = true;
    updated(q);
    announce("key-msg", "密钥已验证并保存到本机。");
  } catch (e) {
    announce("key-msg", e.message, true);
  } finally {
    pending = false;
    controls();
  }
}
$("key-form").onsubmit = (e) => {
  e.preventDefault();
  bindKey(false);
};
$("import").onclick = () => bindKey(true);
$("remove").onclick = async () => {
  if (pending) return;
  // Confirm inline, since native WebKit may have no JavaScript dialog delegate.
  if ($("remove").textContent !== "确认移除") {
    $("remove").textContent = "确认移除";
    setTimeout(() => ($("remove").textContent = "移除 Key"), 4500);
    return;
  }
  pending = true;
  revision++;
  controls();
  try {
    await api("key", "DELETE");
    bound = false;
    last = null;
    $("key").value = "";
    render();
    announce("freshness", "绑定 Key 后显示供应商返回的额度。");
    announce("key-msg", "已从本机移除密钥。");
  } catch (e) {
    announce("key-msg", e.message, true);
  } finally {
    pending = false;
    $("remove").textContent = "移除 Key";
    controls();
  }
};
$("desktop").onclick = async () => {
  $("desktop").disabled = true;
  try {
    await api("desktop", "POST");
    announce("client-msg", "已请求打开 Claude Desktop 的 Levacloud 配置。");
  } catch (e) {
    announce("client-msg", e.message, true);
  } finally {
    controls();
  }
};
$("copy").onclick = async () => {
  try {
    await navigator.clipboard.writeText("levacloud claude");
    announce("client-msg", "已复制终端命令。");
  } catch {
    announce("client-msg", "请选中上方的命令并复制。");
  }
};
$("refresh").onclick = refresh;
setInterval(() => {
  if (!document.hidden) refresh();
}, 60000);
document.addEventListener("visibilitychange", () => {
  if (!document.hidden) refresh();
});
render();
(async () => {
  try {
    const state = await api("state");
    bound = state.bound;
    canImport = state.canImport;
    $("service").textContent = "本机网关已启动";
    $("service").classList.add("online");
    $("address").textContent = state.base;
    render();
    if (bound) await refresh();
  } catch (e) {
    announce("service", "控制台未连接");
    announce("key-msg", e.message, true);
  }
})();
