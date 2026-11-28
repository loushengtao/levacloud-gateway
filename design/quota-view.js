// Both the native panel and its design preview use the same display rules.
const pigeonQuotaView = (() => {
  const stamp = new Intl.DateTimeFormat("zh-CN", {
    month: "numeric",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  });
  const toggle = document.getElementById("quota-toggle");
  const content = document.getElementById("quota-content");
  toggle.addEventListener("click", () => {
    content.hidden = !content.hidden;
    toggle.setAttribute("aria-expanded", String(!content.hidden));
  });
  function setPlan(name, assumed = false) {
    for (const label of document.querySelectorAll("[data-plan-label]")) {
      label.textContent = name;
      label.title = assumed ? "默认展示档位，套餐待服务端确认" : name;
    }
  }
  function element(tag, text, cls) {
    const node = document.createElement(tag);
    if (text != null) node.textContent = text;
    if (cls) node.className = cls;
    return node;
  }
  function tier(q, billingPlan) {
    const confirmed = q.routePlan || billingPlan;
    if (confirmed) return { name: confirmed, assumed: false };
    if (q.wallet) return { name: "Ultra Plan", assumed: true };
    return {
      name: q.windows?.some((w) => w.scope === "套餐共享")
        ? "订阅套餐"
        : "套餐未标明",
      assumed: false,
    };
  }
  function row(title, w, prefs) {
    const node = element("div", null, "quota-row");
    const line = element("div", null, "quota-label");
    line.append(
      element(
        "span",
        title + (w?.scope === "套餐共享" ? " · 共享" : ""),
        "period",
      ),
    );
    node.append(line);
    if (!w) {
      line.append(element("span", "暂未提供", "quota-unreported"));
      node.append(element("div", null, "quota-track-unknown"));
      node.title = "服务端尚未返回此订阅的" + title + "数据";
      return node;
    }
    if (w.reset && (prefs.quotaMode !== "custom" || prefs.resetTime === "on")) {
      const time = new Date(w.reset);
      if (Number.isFinite(time.getTime()))
        line.append(element("span", stamp.format(time) + " 重置", "reset"));
    }
    const used = prefs.quotaMode === "custom" && prefs.quotaMetric === "used";
    const value = used ? w.usedPercent : w.remainingPercent;
    const caption = (used ? "已用 " : "剩余 ") + Number(value.toFixed(1)) + "%";
    line.append(element("strong", caption));
    const bar = element("progress");
    bar.max = 100;
    bar.value = Math.min(100, Math.max(0, value));
    bar.setAttribute("aria-label", title + " " + caption);
    node.append(bar);
    return node;
  }
  function render(container, q, billingPlan, prefs) {
    const plan = tier(q, billingPlan),
      windows = q.windows || [];
    setPlan(plan.name, plan.assumed);
    const selected = prefs.quotaMode === "custom" ? prefs.quotaWindow : "all";
    const expected = [
      ["5h", "5 小时额度"],
      ["7d", "每周 · 所有模型"],
    ];
    if (plan.name === "Ultra Plan") expected.push(["7d-fable", "每周 · Fable"]);
    const nodes = [];
    for (const [id, label] of expected) {
      if (
        (selected === "five" && id !== "5h") ||
        (selected === "week" && id === "5h")
      )
        continue;
      const found = windows.filter((w) => w.id === id);
      if (!found.length) nodes.push(row(label, null, prefs));
      for (const w of found) nodes.push(row(label, w, prefs));
    }
    if (selected === "all")
      for (const w of windows) {
        if (!["5h", "7d", "7d-fable"].includes(w.id))
          nodes.push(row(w.label, w, prefs));
      }
    if (q.expires) {
      const time = new Date(q.expires);
      if (Number.isFinite(time.getTime()))
        nodes.push(element("p", "到期 " + stamp.format(time), "caption"));
    }
    if (q.status && q.status !== "active")
      nodes.push(element("p", "订阅状态 · " + q.status, "caption"));
    container.replaceChildren(...nodes);
  }
  return { render, setPlan };
})();
