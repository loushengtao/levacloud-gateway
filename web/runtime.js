"use strict";
window.pigeonLive = (() => {
  const token = window.pigeonSession || location.hash.slice(1);
  delete window.pigeonSession;
  if (location.hash)
    history.replaceState(null, "", location.pathname + location.search);
  document.documentElement.dataset.live = "yes";
  window.pigeonBridge =
    window.pigeonPlatform === "windows"
      ? window.chrome?.webview
      : window.webkit?.messageHandlers?.panel;
  if (window.pigeonBridge) document.documentElement.dataset.native = "yes";
  if (window.pigeonPlatform === "windows") {
    document.documentElement.dataset.platform = "windows";
    document.getElementById("settings-toggle").title = "Pigeon 设置 (Ctrl+,)";
  }
  window.pigeonBundleVersion ||= { version: "1.2.11", build: 14 };
  let chain = Promise.resolve(),
    pending = 0,
    committed = null;
  async function api(path, method = "GET", data) {
    const response = await fetch("/console/" + path, {
      method,
      headers: {
        Authorization: "Bearer " + token,
        "Content-Type": "application/json",
      },
      body: data === undefined ? undefined : JSON.stringify(data),
      cache: "no-store",
    });
    if (response.status === 204) return;
    const json = await response.json();
    if (!response.ok) throw Error(json.error?.message || "无法连接本机网关");
    return json;
  }
  function loadPreferences(prefs) {
    if (pending) return;
    const value = JSON.stringify(prefs || {});
    if (value === committed) return;
    committed = value;
    window.pigeonReceivePreferences(prefs);
  }
  function savePreferences(prefs) {
    pending++;
    chain = chain.then(async () => {
      try {
        await api("preferences", "POST", prefs);
        committed = JSON.stringify(prefs);
        if (window.pigeonPlatform === "windows")
          window.pigeonBridge?.postMessage({ preferencesSaved: true });
        document.getElementById("save-status").textContent = "";
      } catch (e) {
        if (pending === 1)
          window.pigeonReceivePreferences(JSON.parse(committed || "{}"));
        document.getElementById("save-status").textContent = e.message;
      } finally {
        pending--;
      }
    });
  }
  return { api, loadPreferences, savePreferences };
})();
