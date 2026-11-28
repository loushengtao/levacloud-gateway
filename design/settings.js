(() => {
  const dialog = document.getElementById("settings-window");
  const tabbar = document.getElementById("settings-tabs");
  const content = document.getElementById("settings-content");
  const search = document.getElementById("settings-search");
  const gear = document.getElementById("settings-toggle");
  const native = window.pigeonBridge || window.webkit?.messageHandlers?.panel;
  const params = new URLSearchParams(location.search);
  const separate =
    !!window.pigeonSeparateSettings || params.get("view") === "settings";
  const tabs = {
    general: "常规",
    quota: "额度",
    updates: "版本更新",
  };
  let tab = Object.hasOwn(tabs, params.get("tab"))
    ? params.get("tab")
    : "general";
  let updateState = "";
  let checking = false;
  const { accents, defaults } = pigeonPreferences;
  const installed = window.pigeonBundleVersion || { version: "1.1", build: 2 };
  function segment(key, label, options, p) {
    return (
      '<div class="segments" role="radiogroup" aria-label="' +
      label +
      '">' +
      options
        .map(
          ([value, text]) =>
            '<label><input type="radio" id="pref-' +
            key +
            "-" +
            value +
            '" name="' +
            key +
            '" data-pref="' +
            key +
            '" value="' +
            value +
            '" ' +
            (p[key] === value ? "checked" : "") +
            "><span>" +
            text +
            "</span></label>",
        )
        .join("") +
      "</div>"
    );
  }
  function select(key, label, options, p, enabled = true) {
    return (
      '<select id="pref-' +
      key +
      '" aria-label="' +
      label +
      '" data-pref="' +
      key +
      '" ' +
      (enabled ? "" : "disabled") +
      ">" +
      options
        .map(
          ([value, text]) =>
            '<option value="' +
            value +
            '" ' +
            (p[key] === value ? "selected" : "") +
            ">" +
            text +
            "</option>",
        )
        .join("") +
      "</select>"
    );
  }
  function swatches(p) {
    return (
      '<div class="swatches" role="radiogroup" aria-label="强调色">' +
      accents
        .map(
          ([id, label, color]) =>
            '<label title="' +
            label +
            '" style="--swatch:' +
            color +
            '"><input aria-label="' +
            label +
            '" id="pref-accent-' +
            id +
            '" name="accent" data-pref="accent" type="radio" value="' +
            id +
            '" ' +
            (p.accent === id ? "checked" : "") +
            "><span></span></label>",
        )
        .join("") +
      "</div>"
    );
  }
  const onOff = [
    ["off", "关闭"],
    ["on", "开启"],
  ];
  const modes = [
    ["preset", "使用预设"],
    ["custom", "自定义"],
  ];
  function rows(p) {
    const customQuota = p.quotaMode === "custom";

    const quota = customQuota ? p : defaults;
    return {
      general: [
        [
          "服务连接",
          '<button type="button" id="manage-access" class="utility-button">管理绑定</button>',
        ],
        [
          "外观",
          segment(
            "appearance",
            "外观",
            [
              ["system", "跟随系统"],
              ["light", "浅色"],
              ["dark", "深色"],
            ],
            p,
          ),
        ],
        ["增加对比度", segment("contrast", "增加对比度", onOff, p)],
        ["强调色", swatches(p)],
        ["色盲模式", segment("patterns", "色盲模式", onOff, p)],
        [
          "减弱动态效果",
          segment(
            "motion",
            "减弱动态效果",
            [
              ["system", "跟随系统"],
              ["reduced", "开启"],
            ],
            p,
          ),
        ],
        [
          "文字大小",
          segment(
            "scale",
            "文字大小",
            [
              ["100", "100%"],
              ["110", "110%"],
              ["125", "125%"],
            ],
            p,
          ),
        ],
      ],
      quota: [
        ["额度显示", segment("quotaMode", "额度显示", modes, p)],
        [
          "时段窗口",
          customQuota
            ? select(
                "quotaWindow",
                "时段窗口",
                [
                  ["all", "5 小时和 7 天"],
                  ["five", "仅 5 小时"],
                  ["week", "仅 7 天"],
                ],
                p,
              )
            : "5 小时和 7 天",
        ],
        [
          "额度比例",
          customQuota
            ? segment(
                "quotaMetric",
                "额度比例",
                [
                  ["remaining", "剩余"],
                  ["used", "已用"],
                ],
                p,
              )
            : "剩余",
        ],
        [
          "重置时间",
          customQuota
            ? segment(
                "resetTime",
                "重置时间",
                [
                  ["on", "显示"],
                  ["off", "隐藏"],
                ],
                quota,
              )
            : "显示",
        ],
      ],
      updates: [
        [
          "当前版本",
          "Pigeon " + installed.version + " (" + installed.build + ")",
        ],
        [
          "更新来源",
          window.pigeonLive
            ? '<button type="button" id="open-releases" class="utility-button">GitHub 发布页 ↗</button>'
            : "内置预览版本清单",
        ],
        [
          "版本检查",
          '<button type="button" id="check-update" class="utility-button" ' +
            (checking ? "disabled" : "") +
            ">" +
            (checking ? "正在检查…" : "检查更新") +
            "</button>",
        ],
      ],
    };
  }
  function render() {
    const query = search.value.trim().toLowerCase();
    const focusId = document.activeElement?.id;
    const all = rows(pigeonPreferences.current());
    const categories = query ? Object.keys(tabs) : [tab];
    tabbar.innerHTML = Object.entries(tabs)
      .map(
        ([id, text]) =>
          '<button type="button" role="tab" id="tab-' +
          id +
          '" tabindex="' +
          (tab === id ? "0" : "-1") +
          '" data-tab="' +
          id +
          '" aria-selected="' +
          (tab === id) +
          '">' +
          text +
          "</button>",
      )
      .join("");
    const groups = [];
    for (const id of categories) {
      const shown = all[id].filter(
        ([label]) => !query || (tabs[id] + label).toLowerCase().includes(query),
      );
      if (!shown.length) continue;
      groups.push(
        '<section aria-label="' +
          tabs[id] +
          '">' +
          (query ? "<h3>" + tabs[id] + "</h3>" : "") +
          '<div class="setting-list">' +
          shown
            .map(
              ([label, control]) =>
                '<div class="setting-row"><span class="row-label">' +
                label +
                '</span><div class="row-control">' +
                control +
                "</div></div>",
            )
            .join("") +
          "</div>" +
          (id === "updates" ? '<p id="update-result" role="status"></p>' : "") +
          "</section>",
      );
    }
    content.innerHTML =
      groups.join("") ||
      '<p class="search-empty" role="status">没有找到匹配的设置。</p>';
    const status = document.getElementById("update-result");
    if (status) status.textContent = updateState;
    if (focusId && !document.activeElement?.id)
      document.getElementById(focusId)?.focus({ preventScroll: true });
  }
  async function checkUpdate() {
    if (checking) return;
    checking = true;
    updateState = "";
    render();
    try {
      if (window.pigeonLive) {
        const result = await window.pigeonLive.api("update");
        updateState = result.newer
          ? "可下载新版 " + result.tag + "。"
          : "已是最新版本（" + installed.version + "）。";
      } else {
        let release = window.pigeonPreviewRelease;
        if (!release) {
          const res = await fetch("preview-release.json", {
            cache: "no-store",
          });
          if (!res.ok) throw Error();
          release = await res.json();
        }
        if (!Number.isSafeInteger(release.build) || !release.version)
          throw Error();
        updateState =
          release.build > installed.build
            ? "发现预览版 " + release.version + " (" + release.build + ")。"
            : "当前已是清单中的最新预览版。";
      }
    } catch (err) {
      updateState = window.pigeonLive
        ? err.message
        : "无法读取预览版本清单，请重试。";
    }
    checking = false;
    render();
    document.getElementById("check-update")?.focus();
  }
  function choose(id) {
    tab = id;
    search.value = "";
    render();
    document.getElementById("tab-" + id)?.focus();
  }
  function openSettings() {
    if (native && !separate) {
      native.postMessage({ openSettings: true });
      return;
    }
    if (!dialog.open) {
      render();
      dialog.showModal();
    }
    document.getElementById("tab-" + tab)?.focus({ preventScroll: true });
  }
  function closeSettings() {
    if (native && separate) {
      native.postMessage({ closeSettings: true });
      return;
    }
    if (separate) {
      const url = new URL(location.href);
      url.searchParams.delete("view");
      url.searchParams.delete("tab");
      location.replace(url);
      return;
    }
    dialog.close();
    gear.focus({ preventScroll: true });
  }
  gear.onclick = openSettings;
  document.getElementById("close-settings").onclick = closeSettings;
  dialog.addEventListener("cancel", (event) => {
    event.preventDefault();
    closeSettings();
  });
  dialog.addEventListener("click", (e) => {
    const target = e.target.closest("button");
    if (target?.dataset.tab) choose(target.dataset.tab);
    if (target?.id === "manage-access") {
      if (native && separate) {
        native.postMessage({ manageAccess: true });
      } else if (separate) {
        const url = new URL(location.href);
        url.searchParams.delete("view");
        url.searchParams.delete("tab");
        url.searchParams.set("manage", "access");
        location.replace(url);
      } else {
        dialog.close();
        window.dispatchEvent(new Event("pigeon-manage-access"));
      }
    }
    if (target?.id === "check-update") checkUpdate();
    if (target?.id === "open-releases") {
      if (native) native.postMessage({ openReleases: true });
      else
        window.open(
          "https://github.com/loushengtao/levacloud-gateway/releases/latest",
          "_blank",
          "noopener",
        );
    }
  });
  dialog.addEventListener("change", (e) => {
    if (e.target.dataset.pref)
      pigeonPreferences.set(e.target.dataset.pref, e.target.value);
  });
  tabbar.addEventListener("keydown", (e) => {
    if (!["ArrowLeft", "ArrowRight", "Home", "End"].includes(e.key)) return;
    e.preventDefault();
    const keys = Object.keys(tabs),
      i = keys.indexOf(tab);
    choose(
      e.key === "Home"
        ? keys[0]
        : e.key === "End"
          ? keys.at(-1)
          : keys[
              (i + (e.key === "ArrowLeft" ? -1 : 1) + keys.length) % keys.length
            ],
    );
  });
  search.oninput = render;
  document.addEventListener("keydown", (e) => {
    if ((e.metaKey || e.ctrlKey) && e.key === ",") {
      e.preventDefault();
      openSettings();
    }
    if (dialog.open && (e.metaKey || e.ctrlKey) && e.key === "f") {
      e.preventDefault();
      search.focus();
    }
  });
  window.addEventListener("pigeon-preferences-changed", () => {
    if (dialog.open) render();
  });
  if (separate) {
    document.documentElement.dataset.settingsPage = "yes";
    document.title = "Pigeon 设置";
    if (native) document.documentElement.dataset.nativeWindow = "yes";
    openSettings();
  }
})();
