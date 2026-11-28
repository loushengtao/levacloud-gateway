// Both the native panel and its design preview use the same display rules.
const pigeonQuotaView = (() => {
  const usd = new Intl.NumberFormat("en-US", {
    style: "currency",
    currency: "USD",
    minimumFractionDigits: 2,
    maximumFractionDigits: 4,
  });
  const number = new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 4 });
  const stamp = new Intl.DateTimeFormat("zh-CN", {
    month: "numeric",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  });
  function element(tag, text, cls) {
    const node = document.createElement(tag);
    if (text != null) node.textContent = text;
    if (cls) node.className = cls;
    return node;
  }
  function tier(q, billingPlan) {
    const confirmed = q.routePlan || billingPlan;
    if (confirmed) return { name: confirmed, assumed: false };
    if (q.balance != null) return { name: "Ultra Plan", assumed: true };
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
      node.title = "服务端尚未返回这把 Key 的" + title + "数据";
      return node;
    }
    if (w.reset && (prefs.quotaMode !== "custom" || prefs.resetTime === "on")) {
      const time = new Date(w.reset);
      if (Number.isFinite(time.getTime()))
        line.append(element("span", stamp.format(time) + " 重置", "reset"));
    }
    const used = prefs.quotaMode === "custom" && prefs.quotaMetric === "used";
    const value = (100 * (used ? w.used : w.remaining)) / w.limit;
    const caption = (used ? "已用 " : "剩余 ") + Number(value.toFixed(1)) + "%";
    line.append(element("strong", caption));
    const bar = element("progress");
    bar.max = 100;
    bar.value = Math.min(100, Math.max(0, value));
    bar.setAttribute("aria-label", title + " " + caption);
    node.append(bar);
    const format = (n) =>
      !w.unit || w.unit === "USD"
        ? usd.format(n)
        : number.format(n) + " " + w.unit;
    node.title = "已用 " + format(w.used) + " / " + format(w.limit);
    return node;
  }
  function render(container, planLabel, q, billingPlan, prefs) {
    const plan = tier(q, billingPlan),
      windows = q.windows || [];
    planLabel.textContent = plan.name;
    planLabel.title = plan.assumed
      ? "默认展示档位，套餐待服务端确认"
      : plan.name;
    planLabel.setAttribute(
      "aria-label",
      plan.assumed ? plan.name + "，" + planLabel.title : plan.name,
    );
    const selected = prefs.quotaMode === "custom" ? prefs.quotaWindow : "all";
    const expected = [
      ["5h", "5 小时额度"],
      ["7d", "7 天周额度"],
    ];
    if (plan.name === "Ultra Plan")
      expected.push(["7d-fable", "Fable 专属周额度"]);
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
    if (q.balance != null) {
      const balance = element("div", null, "quota-balance");
      balance.append(
        element("span", "可用余额"),
        element("strong", usd.format(q.balance) + " USD"),
      );
      nodes.push(balance);
    }
    if (q.expires) {
      const time = new Date(q.expires);
      if (Number.isFinite(time.getTime()))
        nodes.push(element("p", "到期 " + stamp.format(time), "caption"));
    }
    if (q.status && q.status !== "active")
      nodes.push(element("p", "Key 状态 · " + q.status, "caption"));
    container.replaceChildren(...nodes);
  }
  return { render };
})();
