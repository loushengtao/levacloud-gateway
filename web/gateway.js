"use strict";
const $ = (id) => document.getElementById(id),
  api = window.pigeonLive.api;
const bridge = window.webkit?.messageHandlers?.panel;
const separate =
  !!window.pigeonSeparateSettings ||
  new URLSearchParams(location.search).get("view") === "settings";
const format = new Intl.NumberFormat("en-US", {
  maximumFractionDigits: 1,
  notation: "compact",
});
const usd = new Intl.NumberFormat("en-US", {
  style: "currency",
  currency: "USD",
  minimumFractionDigits: 2,
  maximumFractionDigits: 4,
});
const clock = (t) =>
  new Date(t).toLocaleTimeString("zh-CN", {
    hour12: false,
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
const date = (t) =>
  new Date(t).toLocaleString("zh-CN", {
    month: "numeric",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  });
let state = null,
  lastQuota = null,
  client = "desktop",
  editing = false,
  busy = false,
  visible = true,
  reading = false,
  stateJob = 0,
  quotaJob = 0,
  lastCheck = 0;
const symbols = {
  refresh: '<path d="M19.5 7.8A8 8 0 1 0 20 15M19.5 3.5v4.8h-4.8"/>',
  settings:
    '<path d="M9 4l1-2h4l1 2 2 1 2.2-.1 2 3.2-1.2 2 .2 2.4 1.2 1.9-2 3.5-2.2-.1-2 1-1 2.2h-4L9 19l-2-1-2.2.1-2-3.5L4 12.7v-2.4L2.8 8.4l2-3.5L7 5z"/><circle cx="12" cy="11.5" r="3.2"/>',
};
document.querySelectorAll("[data-symbol]").forEach((n) => {
  n.innerHTML =
    '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' +
    symbols[n.dataset.symbol] +
    "</svg>";
});
function el(tag, text, cls) {
  const n = document.createElement(tag);
  if (text != null) n.textContent = text;
  if (cls) n.className = cls;
  return n;
}
function status(text) {
  $("feedback").textContent = text;
}
function modelName(id) {
  return (
    pigeonPreferences.catalog.find(([key]) => key === id)?.[1] ||
    id ||
    "模型未知"
  );
}
function binding(open) {
  editing = open;
  $("binding").hidden = !open;
  $("usage-view").hidden = open;
  $("refresh").hidden = open;
  $("candidate-key").value = "";
  $("form-status").textContent = "";
  $("forget-key").hidden = $("cancel-key").hidden = !state?.bound;
  $("import").hidden = !!state?.bound || !state?.canImport;
  $("binding-title").textContent = state?.bound
    ? "更换访问密钥"
    : "绑定访问密钥";
  $("binding-note").textContent = state?.bound
    ? "当前密钥尾号 " + state.suffix + "。新密钥验证成功后生效。"
    : "Claude Desktop 与 Claude Code CLI 共用这把密钥。";
  $("commit-key").textContent = state?.bound ? "验证并更换" : "验证并绑定";
  $("forget-key").textContent = "移除密钥";
}
function pending(value) {
  busy = value;
  for (const id of [
    "commit-key",
    "candidate-key",
    "import",
    "forget-key",
    "cancel-key",
  ]) {
    $(id).disabled = value;
  }
}
async function bind(imported) {
  if (busy) return;
  const key = $("candidate-key").value.trim();
  if (!imported && !key) {
    $("form-status").textContent = "请输入 API Key。";
    return;
  }
  pending(true);
  $("form-status").textContent = "正在验证密钥…";
  try {
    const q = await api(
      imported ? "import" : "key",
      "POST",
      imported ? undefined : { key },
    );
    await loadState(true);
    lastQuota = q;
    updatePlan(q);
    lastCheck = Date.now();
    binding(false);
    renderQuota();
    status("密钥已保存");
  } catch (e) {
    $("form-status").textContent = e.message;
  } finally {
    pending(false);
  }
}
let planLookup = 0,
  billingPlan = "";
async function updatePlan(q) {
  const turn = ++planLookup;
  const fallback =
    q.balance != null
      ? "钱包计费"
      : q.windows?.some((w) => w.scope === "套餐共享")
        ? "订阅套餐"
        : "套餐未标明";
  const label = $("map-plan-name");
  label.textContent = q.routePlan || billingPlan || fallback;
  if (q.routePlan) {
    billingPlan = "";
    return;
  }
  try {
    const result = await api("plan");
    if (turn !== planLookup) return;
    billingPlan = result.name || "";
    label.textContent = billingPlan || fallback;
  } catch {
    if (turn === planLookup) {
      billingPlan = "";
      label.textContent = fallback;
    }
  }
}
function renderQuota() {
  if (!state?.bound) return;
  $("key-name").textContent = "•••• " + state.suffix;
  const n = $("numbers");
  n.replaceChildren();
  if (!lastQuota) {
    n.append(el("p", "等待读取额度", "caption"));
    return;
  }
  const q = lastQuota,
    p = pigeonPreferences.current();
  if (q.balance != null) {
    const amount = el("div", usd.format(q.balance), "wallet-value");
    amount.append(el("small", "USD 可用余额"));
    n.append(amount);
  }
  let count = 0;
  for (const w of q.windows || []) {
    const selected = p.quotaMode === "custom" ? p.quotaWindow : "all";
    if (selected !== "all" && w.id !== (selected === "week" ? "7d" : "5h"))
      continue;
    const used = p.quotaMode === "custom" && p.quotaMetric === "used",
      pct = (100 * (used ? w.used : w.remaining)) / w.limit;
    const row = el("div", null, "quota-row"),
      label = el("div", null, "quota-label");
    label.append(
      el("span", w.label + (w.scope === "套餐共享" ? " · 共享" : ""), "period"),
    );
    if (w.reset && (p.quotaMode !== "custom" || p.resetTime === "on"))
      label.append(el("span", date(w.reset) + " 重置", "reset"));
    label.append(
      el("strong", (used ? "已用 " : "剩余 ") + Math.round(pct) + "%"),
    );
    const bar = el("progress");
    bar.max = 100;
    bar.value = Math.min(100, Math.max(0, pct));
    bar.setAttribute("aria-label", w.label);
    row.title = "已用 " + usd.format(w.used) + " / " + usd.format(w.limit);
    row.append(label, bar);
    n.append(row);
    count++;
  }
  if (!count && q.balance == null)
    n.append(el("p", "供应商未返回所选窗口。", "caption"));
  if (q.expires) n.append(el("p", "到期 " + date(q.expires), "caption"));
  if (q.status && q.status !== "active")
    n.append(el("p", "Key 状态 · " + q.status, "caption"));
}
async function refresh() {
  if (!state?.bound || separate || busy) return;
  const job = ++quotaJob,
    gen = state.generation;
  lastCheck = Date.now();
  $("refresh").disabled = true;
  try {
    const q = await api("quota");
    if (job !== quotaJob || state?.generation !== gen) return;
    lastQuota = q;
    updatePlan(q);
    renderQuota();
    $("quota-status").textContent = "更新于 " + clock(q.checked);
  } catch (e) {
    if (job === quotaJob && !lastQuota)
      $("map-plan-name").textContent = "套餐未获取";
    if (job === quotaJob)
      $("quota-status").textContent =
        e.message +
        (lastQuota ? " · 上次成功 " + clock(lastQuota.checked) : "");
  } finally {
    if (job === quotaJob) $("refresh").disabled = false;
  }
}
function meter(id, pct) {
  const n = $(id);
  n.hidden = pct == null;
  if (pct != null) n.value = Math.min(100, pct);
}
function renderReport() {
  const r = state?.records?.[client],
    u = r?.usage || {},
    parts = [
      u.input_tokens,
      u.cache_read_input_tokens,
      u.cache_creation_input_tokens,
    ];
  const input = parts.every(Number.isFinite)
    ? parts.reduce((a, b) => a + b, 0)
    : null;
  const capacity =
    r?.model && pigeonPreferences.catalog.some(([id]) => id === r.model)
      ? 1_000_000
      : null;
  const ctx = input != null && capacity ? (input / capacity) * 100 : null,
    hit = input > 0 ? (u.cache_read_input_tokens / input) * 100 : null;
  $("context-used").textContent = input == null ? "—" : format.format(input);
  $("context-max").textContent = capacity ? "/ " + format.format(capacity) : "";
  $("hit-rate").textContent = hit == null ? "—" : Number(hit.toFixed(1)) + "%";
  meter("context-meter", ctx);
  meter("hit-meter", hit);
  $("context-note").textContent =
    ctx == null
      ? r
        ? "窗口或输入用量未返回"
        : "等待首个请求"
      : "占模型标称窗口 " + Number(ctx.toFixed(1)) + "%";
  $("cache-note").textContent =
    hit == null
      ? r
        ? "缺少缓存统计"
        : "等待首个请求"
      : "读取 " +
        format.format(u.cache_read_input_tokens) +
        " / 输入 " +
        format.format(input);
  $("model-time").textContent = r
    ? modelName(r.model || r.requested) + " · " + clock(r.started)
    : "暂无记录";
  const prefs = pigeonPreferences.current();
  $("next-model").hidden = prefs.modelMode !== "custom";
  $("next-model").textContent =
    "新请求模型 · " + modelName(prefs[client + "Model"]);
}
function selectClient(id) {
  client = id;
  for (const tab of document.querySelectorAll("[data-client]")) {
    const active = tab.dataset.client === id;
    tab.setAttribute("aria-selected", String(active));
    tab.tabIndex = active ? 0 : -1;
  }
  $("client-report").setAttribute("aria-labelledby", id + "-tab");
  const desktop = id === "desktop";
  $("map-client-icon").src =
    "/ui/icons/" + (desktop ? "claude-desktop.svg" : "claude-code.svg");
  $("map-client-name").textContent = desktop ? "Desktop" : "Claude Code";
  $("map-action").textContent = desktop ? "打开客户端" : "复制命令";
  $("launch-client").setAttribute(
    "aria-label",
    desktop ? "打开 Claude Desktop" : "复制 Claude Code CLI 启动命令",
  );
  $("launch-client").title = desktop
    ? "打开 Claude Desktop"
    : window.pigeonCLICommand || "pigeon claude";
  $("cli-command").hidden = true;
  renderReport();
}
async function loadState(force = false) {
  if (reading && !force) return;
  reading = true;
  const request = ++stateJob;
  try {
    const next = await api("state"),
      changed = !state || state.generation !== next.generation;
    if (request !== stateJob) return;
    state = next;
    window.pigeonLive.loadPreferences(next.preferences);
    if (changed) {
      quotaJob++;
      lastQuota = null;
      planLookup++;
      billingPlan = "";
      $("map-plan-name").textContent = "读取中…";
      lastCheck = 0;
      $("quota-status").textContent = "";
      $("refresh").disabled = false;
      binding(!state.bound);
      renderQuota();
    }
    renderReport();
    if (!force && state.bound && !editing && Date.now() - lastCheck >= 60000)
      refresh();
  } catch (e) {
    status(e.message);
    if (force) throw e;
  } finally {
    if (request === stateJob) reading = false;
  }
}
$("candidate-key").addEventListener("input", () => {
  $("form-status").textContent = "";
});
$("key-form").onsubmit = (e) => {
  e.preventDefault();
  bind(false);
};
$("import").onclick = () => bind(true);
$("replace-key").onclick = () => {
  binding(true);
  $("candidate-key").focus();
};
$("cancel-key").onclick = () => binding(false);
$("forget-key").onclick = async () => {
  if ($("forget-key").textContent !== "确认移除") {
    $("forget-key").textContent = "确认移除";
    return;
  }
  pending(true);
  try {
    await api("key", "DELETE");
    await loadState(true);
    binding(true);
    status("密钥已移除");
  } catch (e) {
    $("form-status").textContent = e.message;
  } finally {
    pending(false);
  }
};
for (const tab of document.querySelectorAll("[data-client]")) {
  tab.onclick = () => selectClient(tab.dataset.client);
  tab.onkeydown = (e) => {
    if (["ArrowLeft", "ArrowRight", "Home", "End"].includes(e.key)) {
      e.preventDefault();
      selectClient(
        e.key === "Home"
          ? "desktop"
          : e.key === "End"
            ? "cli"
            : client === "cli"
              ? "desktop"
              : "cli",
      );
      $(client + "-tab").focus();
    }
  };
}
$("launch-client").onclick = async () => {
  const id = client;
  $("launch-client").disabled = true;
  try {
    if (id === "desktop") {
      await api("desktop", "POST");
      status("已打开 Claude Desktop");
    } else {
      await navigator.clipboard.writeText(
        window.pigeonCLICommand || "pigeon claude",
      );
      status("启动命令已复制");
    }
  } catch (e) {
    if (id === "cli" && client === "cli") {
      $("cli-command").textContent = window.pigeonCLICommand || "pigeon claude";
      $("cli-command").hidden = false;
      status("请选中并复制启动命令");
    } else {
      status(e.message);
    }
  } finally {
    $("launch-client").disabled = false;
  }
};
$("refresh").onclick = refresh;
window.addEventListener("pigeon-preferences-changed", () => {
  renderReport();
  renderQuota();
});
window.addEventListener("pigeon-show", () => {
  visible = true;
  loadState();
});
window.addEventListener("pigeon-hide", () => {
  visible = false;
  if (!busy && editing) binding(!state?.bound);
});
document.addEventListener("keydown", (e) => {
  if (e.key === "Escape" && !$("settings-window").open) {
    if (editing && state?.bound && !busy) {
      binding(false);
      return;
    }
    bridge?.postMessage({ close: true });
  }
});
if (bridge && !separate)
  new ResizeObserver(() =>
    bridge.postMessage({
      height: Math.ceil($("panel").getBoundingClientRect().height),
    }),
  ).observe($("panel"));
selectClient("desktop");
loadState();
if (!separate)
  setInterval(() => {
    if (visible && !document.hidden) loadState();
  }, 3000);
