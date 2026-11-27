// Shared by the menu panel and its independent settings window.
const pigeonPreferences = (() => {
  const catalog = [
    ["claude-opus-5-5", "Opus 5.5"],
    ["claude-fable-5-2", "Fable 5.2"],
    ["claude-sonnet-5-5", "Sonnet 5.5"],
    ["claude-fable-5", "Fable 5"],
  ];
  const accents = [
    ["blue", "蓝色", "#3266dc", "#93acfa"],
    ["indigo", "靛蓝", "#5b4cce", "#a79afa"],
    ["teal", "青色", "#007c82", "#54c5ba"],
    ["green", "绿色", "#198347", "#6bcc9b"],
    ["orange", "橙色", "#b55300", "#f3a768"],
    ["pink", "粉色", "#bf2878", "#ee92bf"],
    ["gray", "石墨", "#53575f", "#babdc7"],
  ];
  const ids = catalog.map(([id]) => id);
  const values = {
    appearance: ["system", "light", "dark"],
    contrast: ["off", "on"],
    accent: accents.map(([id]) => id),
    patterns: ["off", "on"],
    motion: ["system", "reduced"],
    scale: ["100", "110", "125"],
    quotaMode: ["preset", "custom"],
    quotaWindow: ["all", "five", "week"],
    quotaMetric: ["remaining", "used"],
    resetTime: ["on", "off"],
    modelMode: ["preset", "custom"],
    desktopModel: ids,
    cliModel: ids,
  };
  const defaults = Object.fromEntries(
    Object.entries(values).map(([key, options]) => [key, options[0]]),
  );
  defaults.desktopModel = "claude-fable-5-2";
  defaults.cliModel = "claude-sonnet-5-5";
  const storageKey = "pigeon-preview-preferences-v1";
  const native = window.webkit?.messageHandlers?.panel;
  const media = matchMedia("(prefers-color-scheme: dark)");
  let previewTheme = new URLSearchParams(location.search).get("theme");
  function clean(raw) {
    return Object.fromEntries(
      Object.keys(defaults).map((k) => [
        k,
        values[k].includes(raw?.[k]) ? raw[k] : defaults[k],
      ]),
    );
  }
  function initial() {
    if (native || window.pigeonLive) return window.pigeonSavedPreferences;
    try {
      return JSON.parse(localStorage.getItem(storageKey));
    } catch {
      return null;
    }
  }
  let state = clean(initial());
  function apply() {
    const root = document.documentElement;
    const explicit =
      state.appearance === "system" ? previewTheme : state.appearance;
    const dark = explicit === "dark" || (explicit !== "light" && media.matches);
    root.dataset.theme = dark ? "dark" : "light";
    root.dataset.contrast = state.contrast;
    root.dataset.patterns = state.patterns;
    root.dataset.motion = state.motion;
    const accent = accents.find(([key]) => key === state.accent);
    root.style.setProperty("--accent", accent[dark ? 3 : 2]);
    root.style.setProperty("--pigeon-scale", String(Number(state.scale) / 100));
    if (window.pigeonLive && native)
      native.postMessage({ appearance: state.appearance });
    window.dispatchEvent(new Event("pigeon-preferences-changed"));
  }
  function set(key, value) {
    if (!values[key]?.includes(value)) return;
    if (key === "appearance") previewTheme = null;
    state = { ...state, [key]: value };
    if (window.pigeonLive) window.pigeonLive.savePreferences({ ...state });
    else if (native) native.postMessage({ preferences: state });
    else
      try {
        localStorage.setItem(storageKey, JSON.stringify(state));
      } catch {
        /* Available for this session. */
      }
    apply();
  }
  // Only the settings window writes native preferences. AppKit relays them to the panel.
  window.pigeonReceivePreferences = (raw) => {
    state = clean(raw);
    previewTheme = null;
    apply();
  };
  window.addEventListener("storage", (e) => {
    if (e.key === storageKey || e.key === null) {
      state = clean(initial());
      previewTheme = null;
      apply();
    }
  });
  media.addEventListener("change", apply);
  apply();
  return {
    current: () => ({ ...state }),
    set,
    catalog,
    accents,
    defaults: Object.freeze(defaults),
  };
})();
