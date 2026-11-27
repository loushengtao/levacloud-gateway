// This panel is a design preview. All choices and values are local examples.
const symbols = {
  refresh: '<path d="M19.5 7.8A8 8 0 1 0 20 15M19.5 3.5v4.8h-4.8"/>',
  settings:
    '<path d="m10 3 .5-1h3l.5 2 2 .9 2-.6 1.7 2.6-1.3 1.6.4 2.3 1.7 1v2.9l-2 .8-.9 1.9.7 2-2.5 1.6-1.8-1.2-2.1.3-1.2 1.6H8.9l-.7-1.9-2.1-.9-1.8.5-1.7-2.5 1.3-1.6-.4-2.3-1.6-1V9.1l1.9-.8.9-2-.5-1.8 2.4-1.7 1.7 1.3z" transform="translate(1 0) scale(.94)"/><circle cx="12" cy="12" r="3.2"/>',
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
const { catalog } = pigeonPreferences;
// The preview accepts only these public fixtures. Persist the fixture ID only.
const demoKeys = {
  limited: "pigeon-demo-window-A7K2",
  wallet: "pigeon-demo-wallet-B9M4",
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
  $("refresh").hidden = editing;
  $("cancel-key").hidden = !boundProfile;
  $("binding-title").textContent = boundProfile
    ? "更换访问密钥"
    : "绑定访问密钥";
  $("binding-note").textContent = boundProfile
    ? "当前密钥尾号 " + suffix() + "。新密钥验证成功后生效。"
    : "绑定一次，Claude Desktop 和 Claude Code CLI 共用这把密钥。";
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
  },
  cli: {
    name: "Claude Code CLI",
    icon: "icons/claude-code.svg",
    model: "claude-sonnet-5-5",
    time: "14:31:54",
    capacity: 1_000_000,
    usage: { input: 8_000, write: 2_000, read: 30_000, output: 91 },
  },
};
let client = "desktop";
const compact = new Intl.NumberFormat("en-US", {
  notation: "compact",
  maximumFractionDigits: 1,
});
const percent = new Intl.NumberFormat("zh-CN", {
  style: "percent",
  maximumFractionDigits: 1,
});
function modelName(id) {
  return catalog.find(([key]) => key === id)?.[1] || id;
}
function shownTokens(value) {
  return compact.format(value).replace("K", "k");
}

function announce(text) {
  $("feedback").textContent = "示例 · " + text;
}
function bar(title, remainingPercent, reset) {
  const prefs = pigeonPreferences.current();
  const custom = prefs.quotaMode === "custom";
  const used = custom && prefs.quotaMetric === "used";
  const percent = used ? 100 - remainingPercent : remainingPercent;
  const label = used ? "已用" : "剩余";
  if (custom && prefs.resetTime === "off") reset = "";
  return (
    '<div class="quota-row"><div class="quota-label"><span class="period">' +
    title +
    '</span><span class="reset">' +
    reset +
    "</span><strong>" +
    label +
    " " +
    percent +
    '%</strong></div><progress aria-label="' +
    title +
    label +
    '额度" value="' +
    percent +
    '" max="100"></progress></div>'
  );
}
function showQuota() {
  const wallet = boundProfile === "wallet";
  if (!boundProfile) return;
  $("key-name").textContent = "•••• " + suffix();
  const p = pigeonPreferences.current();
  const displayWindow = p.quotaMode === "custom" ? p.quotaWindow : "all";
  const tiers = { pro: "Pro Plan", max: "Max Plan", ultra: "Ultra Plan" };
  $("map-plan-name").textContent = wallet
    ? "钱包计费"
    : Object.hasOwn(tiers, query.get("plan"))
      ? tiers[query.get("plan")]
      : "Max Plan";
  $("numbers").innerHTML = wallet
    ? '<div class="wallet-value">$268.40<small>USD 可用余额</small></div>'
    : (displayWindow !== "week" ? bar("5 小时", 62, "16:00 重置") : "") +
      (displayWindow !== "five" ? bar("7 天", 84, "周一 09:00 重置") : "");
}
function togglePanel(open) {
  if (!open && !$("binding").hidden) renderBinding(!boundProfile);
  $("panel").hidden = !open;
  $("menu-item").setAttribute("aria-expanded", String(open));
}
function showRequest() {
  const r = records[client];
  const usage = scene === "unknown" ? null : r.usage;
  const prefs = pigeonPreferences.current();
  $("next-model").hidden = prefs.modelMode !== "custom";
  $("next-model").textContent =
    "新请求模型 · " + modelName(prefs[client + "Model"]);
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
  const desktop = client === "desktop";
  $("map-client-icon").src = desktop
    ? "icons/claude-desktop.svg"
    : "icons/claude-code.svg";
  $("map-client-name").textContent = desktop ? "Desktop" : "Claude Code";
  $("map-action").textContent = desktop ? "打开客户端" : "复制命令";
  $("launch-client").setAttribute(
    "aria-label",
    desktop ? "打开 Claude Desktop" : "复制 Claude Code CLI 启动命令",
  );
}
function drawMeter(id, ratio) {
  const bar = $(id);
  bar.hidden = ratio == null;
  if (ratio != null) bar.value = Math.min(100, ratio * 100);
}
function activateClient(id) {
  client = id;
  $("cli-command").hidden = true;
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
renderBinding(!boundProfile || scene === "replace");
activateClient(query.get("client") === "cli" ? "cli" : "desktop");
window.addEventListener("pigeon-preferences-changed", () => {
  showQuota();
  showRequest();
});
window.addEventListener("leva-preview-close", () => {
  if (!$("binding").hidden) renderBinding(!boundProfile);
});
$("launch-client").onclick = async () => {
  if (client === "desktop") {
    announce("正式版将打开 Claude Desktop");
    return;
  }
  try {
    await navigator.clipboard.writeText("pigeon claude");
    announce("已复制启动命令");
  } catch {
    $("cli-command").textContent = "pigeon claude";
    $("cli-command").hidden = false;
  }
};

$("refresh").onclick = () => announce("额度刚刚更新");
$("menu-item").onclick = () => togglePanel($("panel").hidden);
document.addEventListener("keydown", (e) => {
  if (e.key !== "Escape" || $("settings-window").open) return;
  if (!$("binding").hidden && boundProfile) {
    $("cancel-key").click();
    return;
  }
  if (preview) {
    preview.postMessage({ close: true });
    return;
  }
  togglePanel(false);
  $("menu-item").focus();
});
if (preview && !window.pigeonSeparateSettings) {
  new ResizeObserver(() =>
    preview.postMessage({
      height: Math.ceil($("panel").getBoundingClientRect().height),
    }),
  ).observe($("panel"));
} else if (!preview) {
  const frame = document.querySelector(".anchor"),
    titlebar = document.querySelector("#panel > header");
  let drag = null,
    position = null;
  try {
    const saved = JSON.parse(localStorage.getItem("pigeon-preview-position"));
    if (Number.isFinite(saved?.x) && Number.isFinite(saved?.y))
      position = saved;
  } catch {
    /* Position is optional. */
  }
  function place() {
    if (!position || $("panel").hidden) return;
    const maxX = Math.max(0, innerWidth - frame.offsetWidth);
    const barHeight = document.querySelector(".menu-bar").offsetHeight;
    // Let tall panels scroll with the page; keep the title bar in view.
    const lower = Math.max(
      barHeight,
      innerHeight - Math.min(frame.offsetHeight, innerHeight - barHeight),
    );
    position.x = Math.max(0, Math.min(position.x, maxX));
    position.y = Math.max(barHeight, Math.min(position.y, lower));
    Object.assign(frame.style, {
      position: "absolute",
      margin: "0",
      left: position.x + "px",
      top: position.y + scrollY + "px",
    });
  }
  titlebar.addEventListener("pointerdown", (e) => {
    if (
      !e.isPrimary ||
      e.button !== 0 ||
      e.target.closest("button,input,select")
    )
      return;
    const box = frame.getBoundingClientRect();
    drag = {
      id: e.pointerId,
      dx: e.clientX - box.left,
      dy: e.clientY - box.top,
    };
    titlebar.setPointerCapture(e.pointerId);
  });
  titlebar.addEventListener("pointermove", (e) => {
    if (drag?.id !== e.pointerId) return;
    position = { x: e.clientX - drag.dx, y: e.clientY - drag.dy };
    place();
  });
  titlebar.addEventListener("lostpointercapture", () => {
    drag = null;
    if (position)
      try {
        localStorage.setItem(
          "pigeon-preview-position",
          JSON.stringify(position),
        );
      } catch {}
  });
  window.addEventListener("resize", place);
  $("menu-item").addEventListener("click", place);
  place();
}
