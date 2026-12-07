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
    models: "自定义模型",
    quota: "额度",
    updates: "版本更新",
  };
  let tab = Object.hasOwn(tabs, params.get("tab"))
    ? params.get("tab")
    : "general";
  let updateState = "";
  let checking = false;
  let updating = false;
  let availableUpdateTag = "";
  let customModels = [];
  let modelDraft = { id: "", label: "", apiKey: "", baseUrl: "" };
  let editingModelId = null;
  let modelBusy = false;
  let modelStatus = "";
  let modelStatusError = false;
  function esc(str) {
    return String(str ?? "").replace(
      /[&<>"']/g,
      (ch) =>
        ({
          "&": "&amp;",
          "<": "&lt;",
          ">": "&gt;",
          '"': "&quot;",
          "'": "&#39;",
        })[ch],
    );
  }
  async function loadCustomModels() {
    if (!window.pigeonLive) return;
    try {
      const st = await window.pigeonLive.api("state");
      customModels = Array.isArray(st?.customModels) ? st.customModels : [];
      if (dialog.open && tab === "models") render();
    } catch {
      /* Ignore transient state fetch errors. */
    }
  }
  function renderModelsSection() {
    const editing = editingModelId != null;
    const rowsHtml = customModels.length
      ? customModels
          .map((m) => {
            const sameLabel = !m.label || m.label === m.id;
            const host = m.baseUrl || "Levacloud 默认 (levacloud.cc/sub2api)";
            return (
              '<div class="cm-row">' +
              '<div class="cm-info">' +
              '<div class="cm-title"><strong>' +
              esc(m.label || m.id) +
              "</strong>" +
              (sameLabel ? "" : '<span class="cm-id">' + esc(m.id) + "</span>") +
              "</div>" +
              '<div class="cm-meta">Key: ' +
              esc(m.keyHint || "已配置") +
              " · 地址: " +
              esc(host) +
              "</div>" +
              "</div>" +
              '<div class="cm-buttons">' +
              '<button type="button" class="utility-button" data-edit-model="' +
              esc(m.id) +
              '" ' +
              (modelBusy ? "disabled" : "") +
              ">编辑</button>" +
              '<button type="button" class="utility-button cm-danger" data-delete-model="' +
              esc(m.id) +
              '" ' +
              (modelBusy ? "disabled" : "") +
              ">删除</button>" +
              "</div>" +
              "</div>"
            );
          })
          .join("")
      : '<p class="cm-empty">尚未添加自定义模型。Pro / Max / Ultra 套餐模型会自动加载；如需额外添加 Qwen、Gemini 或独立 Key 模型，可在上方填写保存。</p>';

    return (
      '<section aria-label="自定义模型">' +
      '<div class="setting-list">' +
      '<div id="cm-form" class="cm-form">' +
      '<div class="cm-grid">' +
      '<div class="cm-field">' +
      '<label for="cm-id">模型 ID</label>' +
      '<input id="cm-id" name="id" type="text" autocomplete="off" autocapitalize="none" spellcheck="false" placeholder="例如 Qwen4-35B-A3B-BF16" value="' +
      esc(modelDraft.id) +
      '" ' +
      (editing || modelBusy ? "disabled" : "") +
      " />" +
      "</div>" +
      '<div class="cm-field">' +
      '<label for="cm-label">显示名称（选填）</label>' +
      '<input id="cm-label" name="label" type="text" autocomplete="off" placeholder="留空则显示模型 ID" value="' +
      esc(modelDraft.label) +
      '" ' +
      (modelBusy ? "disabled" : "") +
      " />" +
      "</div>" +
      '<div class="cm-field">' +
      '<label for="cm-key">API Key</label>' +
      '<input id="cm-key" name="apiKey" type="password" autocomplete="off" autocapitalize="none" spellcheck="false" placeholder="' +
      (editing ? "留空则保持原 Key 不变" : "粘贴该模型对应的 API Key") +
      '" value="' +
      esc(modelDraft.apiKey) +
      '" ' +
      (modelBusy ? "disabled" : "") +
      " />" +
      "</div>" +
      '<div class="cm-field">' +
      '<label for="cm-base">接口地址（选填）</label>' +
      '<input id="cm-base" name="baseUrl" type="text" autocomplete="off" autocapitalize="none" spellcheck="false" placeholder="默认 https://levacloud.cc/sub2api" value="' +
      esc(modelDraft.baseUrl) +
      '" ' +
      (modelBusy ? "disabled" : "") +
      " />" +
      "</div>" +
      "</div>" +
      '<div class="cm-actions">' +
      '<p id="cm-status" class="cm-status" role="status" data-error="' +
      (modelStatusError ? "yes" : "no") +
      '">' +
      esc(modelStatus) +
      "</p>" +
      '<div class="cm-buttons">' +
      (editing
        ? '<button type="button" id="cm-cancel" class="utility-button" ' +
          (modelBusy ? "disabled" : "") +
          ">取消编辑</button>"
        : "") +
      '<button type="button" id="cm-save" class="cm-primary" ' +
      (modelBusy ? "disabled" : "") +
      ">" +
      (modelBusy ? "保存中…" : editing ? "保存修改" : "添加模型") +
      "</button>" +
      "</div>" +
      "</div>" +
      "</div>" +
      "</div>" +
      "<h3>已添加的自定义模型（" +
      customModels.length +
      "）</h3>" +
      '<div class="setting-list">' +
      rowsHtml +
      "</div>" +
      '<p class="cm-hint">保存后重新打开 Claude Desktop 或重新运行 pigeon claude，即可在模型菜单中选择；请求这些模型时会自动使用对应的 Key 与接口地址转发。</p>' +
      "</section>"
    );
  }
  async function saveCustomModel() {
    if (modelBusy) return;
    const idVal = document.getElementById("cm-id")?.value ?? modelDraft.id;
    const labelVal =
      document.getElementById("cm-label")?.value ?? modelDraft.label;
    const keyVal =
      document.getElementById("cm-key")?.value ?? modelDraft.apiKey;
    const baseVal =
      document.getElementById("cm-base")?.value ?? modelDraft.baseUrl;
    modelDraft = {
      id: idVal,
      label: labelVal,
      apiKey: keyVal,
      baseUrl: baseVal,
    };
    const payload = {
      id: (editingModelId ?? idVal).trim(),
      label: labelVal.trim(),
      apiKey: keyVal.trim(),
      baseUrl: baseVal.trim(),
    };
    if (!payload.id) {
      modelStatus = "请输入模型 ID。";
      modelStatusError = true;
      render();
      return;
    }
    if (!editingModelId && !payload.apiKey) {
      modelStatus = "请输入该模型对应的 API Key。";
      modelStatusError = true;
      render();
      return;
    }
    modelBusy = true;
    modelStatus = "";
    modelStatusError = false;
    render();
    try {
      if (window.pigeonLive) {
        const res = await window.pigeonLive.api(
          "custom-models",
          "POST",
          payload,
        );
        customModels = Array.isArray(res?.customModels) ? res.customModels : [];
      } else {
        const next = {
          id: payload.id,
          label: payload.label || payload.id,
          baseUrl: payload.baseUrl,
          keyHint: payload.apiKey ? "预览已配置" : "已配置",
        };
        const idx = customModels.findIndex((m) => m.id === next.id);
        if (idx >= 0) customModels[idx] = next;
        else customModels.push(next);
      }
      editingModelId = null;
      modelDraft = { id: "", label: "", apiKey: "", baseUrl: "" };
      modelStatus = "已保存。重新打开客户端即可在模型列表中选择。";
      modelStatusError = false;
    } catch (err) {
      modelStatus = err.message || "保存失败";
      modelStatusError = true;
    } finally {
      modelBusy = false;
      render();
    }
  }
  async function deleteCustomModel(id) {
    if (modelBusy || !id) return;
    modelBusy = true;
    modelStatus = "";
    modelStatusError = false;
    render();
    try {
      if (window.pigeonLive) {
        const res = await window.pigeonLive.api("custom-models", "DELETE", {
          id,
        });
        customModels = Array.isArray(res?.customModels) ? res.customModels : [];
      } else {
        customModels = customModels.filter((m) => m.id !== id);
      }
      if (editingModelId === id) {
        editingModelId = null;
        modelDraft = { id: "", label: "", apiKey: "", baseUrl: "" };
      }
      modelStatus = "已移除自定义模型 " + id + "。";
      modelStatusError = false;
    } catch (err) {
      modelStatus = err.message || "删除失败";
      modelStatusError = true;
    } finally {
      modelBusy = false;
      render();
    }
  }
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
          '<div class="cm-buttons">' +
            (window.pigeonLive && availableUpdateTag
              ? '<button type="button" id="apply-update" class="cm-primary" ' +
                (updating || checking ? "disabled" : "") +
                ">" +
                (updating
                  ? "正在下载更新…"
                  : "下载并重启更新 " + esc(availableUpdateTag)) +
                "</button>"
              : "") +
            '<button type="button" id="check-update" class="utility-button" ' +
            (checking || updating ? "disabled" : "") +
            ">" +
            (checking ? "正在检查…" : "检查更新") +
            "</button>" +
            "</div>",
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
      if (id === "models") {
        if (
          !query ||
          "自定义模型custommodelkeyapikey接口地址".includes(query) ||
          customModels.some((m) =>
            (m.id + " " + m.label + " " + (m.baseUrl || ""))
              .toLowerCase()
              .includes(query),
          )
        ) {
          groups.push(
            (query ? "<h3>" + tabs[id] + "</h3>" : "") + renderModelsSection(),
          );
        }
        continue;
      }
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
    if (checking || updating) return;
    checking = true;
    updateState = "";
    availableUpdateTag = "";
    render();
    try {
      if (window.pigeonLive) {
        const result = await window.pigeonLive.api("update");
        if (result.newer) {
          availableUpdateTag = result.tag || "";
          updateState = "发现新版 " + result.tag + "，点击「下载并重启更新」即可自动完成升级。";
        } else {
          updateState = "已是最新版本（" + installed.version + "）。";
        }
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
    document.getElementById(availableUpdateTag ? "apply-update" : "check-update")?.focus();
  }
  async function applyUpdate() {
    if (updating || checking || !window.pigeonLive) return;
    updating = true;
    updateState = "正在下载并校验安装包，请稍候…";
    render();
    try {
      const result = await window.pigeonLive.api("update/apply", "POST");
      updateState =
        "已准备好 " +
        (result?.tag || availableUpdateTag || "新版") +
        "，Pigeon 正在自动重启…";
      render();
    } catch (err) {
      updating = false;
      updateState = err.message || "自动更新失败，可点击「GitHub 发布页 ↗」手动下载。";
      render();
      document.getElementById("apply-update")?.focus();
    }
  }
  function choose(id) {
    tab = id;
    search.value = "";
    if (id === "models") loadCustomModels();
    render();
    document.getElementById("tab-" + id)?.focus();
  }
  function openSettings() {
    if (native && !separate) {
      native.postMessage({ openSettings: true });
      return;
    }
    loadCustomModels();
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
    if (target?.id === "apply-update") applyUpdate();
    if (target?.id === "cm-save") saveCustomModel();
    if (target?.id === "cm-cancel") {
      editingModelId = null;
      modelDraft = { id: "", label: "", apiKey: "", baseUrl: "" };
      modelStatus = "";
      modelStatusError = false;
      render();
    }
    if (target?.dataset.editModel) {
      const found = customModels.find((m) => m.id === target.dataset.editModel);
      if (found) {
        editingModelId = found.id;
        modelDraft = {
          id: found.id,
          label: found.label === found.id ? "" : found.label || "",
          apiKey: "",
          baseUrl: found.baseUrl || "",
        };
        modelStatus = "";
        modelStatusError = false;
        render();
        document.getElementById("cm-label")?.focus();
      }
    }
    if (target?.dataset.deleteModel) {
      deleteCustomModel(target.dataset.deleteModel);
    }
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
  dialog.addEventListener("input", (e) => {
    if (e.target.closest("#cm-form") && e.target.name in modelDraft) {
      modelDraft[e.target.name] = e.target.value;
    }
  });
  dialog.addEventListener("keydown", (e) => {
    if (e.key === "Enter" && e.target.closest("#cm-form") && e.target.tagName === "INPUT") {
      e.preventDefault();
      saveCustomModel();
    }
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
  window.addEventListener("pigeon-show", () => {
    if (separate) loadCustomModels();
  });
  if (separate) {
    document.documentElement.dataset.settingsPage = "yes";
    document.title = "Pigeon 设置";
    if (native) document.documentElement.dataset.nativeWindow = "yes";
    openSettings();
  }
})();
