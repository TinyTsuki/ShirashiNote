import {call, callWithTimeout, installFirstClickBridge, windowAction} from "./api.js";
import {icon} from "./icons.js";
import {applyI18n, langOptions, t} from "./i18n.js";
import {applyStoredTheme, watchThemeChanges} from "./themes.js";
import {installWebErrorReporting} from "./weblog.js";

let settings = {};
let draft = null;
let i18n = {};
installWebErrorReporting("settings");
installFirstClickBridge("settings");

function render(options = {}) {
    const scroll = document.querySelector(".scroll-area");
    const scrollTop = options.preserveScroll ? (scroll?.scrollTop || 0) : 0;
    applyStoredTheme();
    applyI18n(i18n);
    const st = ensureDraft();
    const overlayAlpha = settingValue(st, "OverlayAlpha", "overlay_alpha", 220);
    const textAlpha = settingValue(st, "OverlayTextAlpha", "overlay_text_alpha", 255);
    const windowMode = settingValue(st, "WindowMode", "window_mode", "normal");
    const uiLanguage = settingValue(st, "UILanguage", "ui_language", "auto");
    const closeAction = settingValue(st, "CloseAction", "close_action", "ask");
    const logLevel = settingValue(st, "LogLevel", "log_level", "auto");
    const overlayThroughButtonEnabled = Boolean(settingValue(st, "OverlayThroughButtonEnabled", "overlay_through_button_enabled", true));
    const overlayListLimitVal = (() => {
        const v = Math.floor(Number(st.OverlayListLimit ?? st.overlay_list_limit ?? 0));
        if (!Number.isFinite(v) || v < 0) return 0;
        return Math.min(500, v);
    })();
    document.querySelector("#settingsApp").innerHTML = `
    <section class="window editor-window">
      <header class="titlebar">
        <div class="brand"><span class="brand-mark">${icon("archive", 11)}</span><span class="brand-text">SHIRASHI</span></div>
        <div class="titlebar-title">${t("settings.title", "Settings")}</div>
        <div class="window-controls">
          <button class="control-btn" data-window="Minimise" title="${t("window.minimise", "Minimise")}">${icon("minimize", 12)}</button>
          <button class="control-btn close" data-window="Close" title="${t("window.close", "Close")}">${icon("close", 12)}</button>
        </div>
      </header>
      <div class="scroll-area">
        <section class="panel">
          <header class="panel-head">
            <h1 class="page-title">${t("settings.title", "Settings")}</h1>
            ${settingActionButtons()}
          </header>
          <div class="section-title muted-title">${t("settings.group_basic", "General")}</div>
          <div class="settings-list">
            <div class="setting-line"><input class="check-input" type="checkbox" id="autostart" ${st.Autostart ? "checked" : ""}/><label for="autostart">${t("settings.autostart", "Launch at login")}</label></div>
            <div class="setting-line"><input class="check-input" type="checkbox" id="notify" ${st.NotifyDesktop !== false ? "checked" : ""}/><label for="notify">${t("settings.notify_desktop", "System notifications")}</label></div>
            <div class="setting-line"><span>${t("settings.ui_lang", "Language")}</span><select id="uiLanguage">${langOptions(uiLanguage)}</select></div>
            <div class="setting-line"><span>${t("close.behavior", "Close button behavior")}</span><select id="closeAction">
              <option value="ask" ${closeAction === "ask" ? "selected" : ""}>${t("close.ask_each_time", "Ask every time")}</option>
              <option value="tray" ${closeAction === "tray" ? "selected" : ""}>${t("close.default_tray", "Minimise to tray")}</option>
              <option value="quit" ${closeAction === "quit" ? "selected" : ""}>${t("close.default_quit", "Exit app")}</option>
            </select></div>
            <div class="setting-line"><span>${t("settings.log_level", "Log level")}</span><select id="logLevel">
              <option value="off" ${logLevel === "off" ? "selected" : ""}>off</option>
              <option value="auto" ${logLevel === "auto" ? "selected" : ""}>auto</option>
              <option value="debug" ${logLevel === "debug" ? "selected" : ""}>debug</option>
              <option value="info" ${logLevel === "info" ? "selected" : ""}>info</option>
              <option value="warn" ${logLevel === "warn" ? "selected" : ""}>warn</option>
              <option value="error" ${logLevel === "error" ? "selected" : ""}>error</option>
            </select></div>
          </div>
          <div class="section-title muted-title">${t("settings.group_overlay", "Overlay")}</div>
          <div class="settings-list">
            <div class="setting-line range-line"><span>${t("settings.overlay_alpha", "Overlay opacity")}</span><input id="overlayAlpha" type="range" min="40" max="255" value="${overlayAlpha}"/><strong>${Math.round((overlayAlpha / 255) * 100)}%</strong></div>
            <div class="setting-line range-line"><span>${t("settings.overlay_text_alpha", "Text opacity")}</span><input id="overlayTextAlpha" type="range" min="40" max="255" value="${textAlpha}"/><strong>${Math.round((textAlpha / 255) * 100)}%</strong></div>
            <div class="setting-line"><span>${t("settings.overlay_mode", "Overlay layer")}</span><select id="windowMode">
              <option value="topmost" ${windowMode === "topmost" ? "selected" : ""}>${t("settings.mode.top", "Always on top")}</option>
              <option value="normal" ${windowMode === "normal" ? "selected" : ""}>${t("settings.mode.normal", "Normal")}</option>
              <option value="desktop" ${windowMode === "desktop" ? "selected" : ""}>${t("settings.mode.desktop", "Desktop")}</option>
            </select></div>
            <div class="setting-line"><span>${t("settings.overlay_limit", "Overlay item limit")}</span><input id="overlayListLimit" type="number" min="0" max="500" step="1" value="${overlayListLimitVal}"/></div>
            <div class="setting-line"><input class="check-input" type="checkbox" id="overlayThroughButtonEnabled" ${overlayThroughButtonEnabled ? "checked" : ""}/><label for="overlayThroughButtonEnabled">${t("settings.overlay_through_button", "Show click-through toggle button in overlay title bar")}</label></div>
            <div class="setting-line muted-title" style="font-size:12px;padding-top:0"><span>${t("settings.overlay_limit_hint", "0 = all open tasks.")}</span></div>
          </div>
        </section>
      </div>
    </section>
  `;
    bindEvents();
    if (options.preserveScroll) {
        const nextScroll = document.querySelector(".scroll-area");
        if (nextScroll) nextScroll.scrollTop = scrollTop;
    }
    call("RefreshWindowHitArea", "settings").catch(() => {
    });
}

function bindEvents() {
    document.querySelectorAll("[data-window]").forEach((btn) => btn.addEventListener("click", () => windowAction(btn.dataset.window)));
    document.querySelector("#autostart").addEventListener("change", updateDraftFromForm);
    document.querySelector("#notify").addEventListener("change", updateDraftFromForm);
    document.querySelector("#uiLanguage").addEventListener("change", updateDraftFromForm);
    document.querySelector("#closeAction").addEventListener("change", updateDraftFromForm);
    document.querySelector("#logLevel").addEventListener("change", updateDraftFromForm);
    document.querySelector("#windowMode").addEventListener("change", updateDraftFromForm);
    document.querySelector("#overlayListLimit")?.addEventListener("change", updateDraftFromForm);
    document.querySelector("#overlayThroughButtonEnabled")?.addEventListener("change", updateDraftFromForm);
    document.querySelectorAll("[data-settings-action]").forEach((btn) => btn.addEventListener("click", handleSettingsAction));
    document.querySelectorAll(".range-line input").forEach((input) => input.addEventListener("input", (event) => {
        updateRangeLabel(event);
        updateDraftFromForm();
    }));
}

function settingActionButtons() {
    return `<div class="setting-actions title-actions">
    <button class="icon-only" data-settings-action="save" title="${t("settings.save", "Save")}">${icon("check", 16)}</button>
    <button class="icon-only" data-settings-action="cancel" title="${t("settings.cancel", "Cancel")}">${icon("close", 16)}</button>
    <button class="icon-only" data-settings-action="reset" title="${t("settings.reset", "Reset")}">${icon("reset", 16)}</button>
  </div>`;
}

function settingValue(source, pascalKey, snakeKey, fallback) {
    const value = source?.[pascalKey] ?? source?.[snakeKey];
    return value === undefined || value === null || value === "" ? fallback : value;
}

function cloneSettings(source) {
    return {...(source || {})};
}

function ensureDraft() {
    if (!draft) draft = cloneSettings(settings);
    return draft;
}

function visibleSettingsDefaults() {
    return {
        Autostart: false,
        NotifyDesktop: true,
        UILanguage: "auto",
        ui_language: "auto",
        OverlayAlpha: 220,
        overlay_alpha: 220,
        OverlayTextAlpha: 255,
        overlay_text_alpha: 255,
        WindowMode: "normal",
        window_mode: "normal",
        CloseAction: "ask",
        close_action: "ask",
        CloseRemember: false,
        close_remember: false,
        LogLevel: "auto",
        log_level: "auto",
        OverlayListLimit: 0,
        overlay_list_limit: 0,
        OverlayThroughButtonEnabled: true,
        overlay_through_button_enabled: true,
    };
}

function updateRangeLabel(event) {
    const input = event.currentTarget || event;
    const label = input.parentElement?.querySelector("strong");
    if (label) label.textContent = `${Math.round((Number(input.value) / 255) * 100)}%`;
}

function updateDraftFromForm() {
    const base = ensureDraft();
    const overlayAlpha = Number(document.querySelector("#overlayAlpha")?.value || settingValue(base, "OverlayAlpha", "overlay_alpha", 220));
    const overlayTextAlpha = Number(document.querySelector("#overlayTextAlpha")?.value || settingValue(base, "OverlayTextAlpha", "overlay_text_alpha", 255));
    const windowMode = document.querySelector("#windowMode")?.value || settingValue(base, "WindowMode", "window_mode", "normal");
    const uiLanguage = document.querySelector("#uiLanguage")?.value || settingValue(base, "UILanguage", "ui_language", "auto");
    const closeAction = document.querySelector("#closeAction")?.value || settingValue(base, "CloseAction", "close_action", "ask");
    const logLevel = document.querySelector("#logLevel")?.value || settingValue(base, "LogLevel", "log_level", "auto");
    let overlayListLimit = Math.floor(Number(document.querySelector("#overlayListLimit")?.value ?? ""));
    if (!Number.isFinite(overlayListLimit) || overlayListLimit < 0) overlayListLimit = 0;
    overlayListLimit = Math.min(500, overlayListLimit);
    const overlayThroughButtonEnabled = Boolean(document.querySelector("#overlayThroughButtonEnabled")?.checked);
    draft = {
        ...base,
        Autostart: document.querySelector("#autostart").checked,
        NotifyDesktop: document.querySelector("#notify").checked,
        UILanguage: uiLanguage,
        ui_language: uiLanguage,
        OverlayAlpha: overlayAlpha,
        overlay_alpha: overlayAlpha,
        OverlayTextAlpha: overlayTextAlpha,
        overlay_text_alpha: overlayTextAlpha,
        WindowMode: windowMode,
        window_mode: windowMode,
        CloseAction: closeAction,
        close_action: closeAction,
        CloseRemember: closeAction !== "ask",
        close_remember: closeAction !== "ask",
        LogLevel: logLevel,
        log_level: logLevel,
        OverlayListLimit: overlayListLimit,
        overlay_list_limit: overlayListLimit,
        OverlayThroughButtonEnabled: overlayThroughButtonEnabled,
        overlay_through_button_enabled: overlayThroughButtonEnabled,
    };
    return draft;
}

async function handleSettingsAction(event) {
    const action = event.currentTarget.dataset.settingsAction;
    if (action === "cancel") {
        draft = cloneSettings(settings);
        render({preserveScroll: true});
        return;
    }
    if (action === "reset") {
        draft = {...ensureDraft(), ...visibleSettingsDefaults()};
        render({preserveScroll: true});
        return;
    }
    if (action === "save") {
        await save();
        render({preserveScroll: true});
    }
}

async function save() {
    const next = updateDraftFromForm();
    settings = await call("SaveSettings", {...settings, ...next});
    const fresh = await call("State");
    settings = fresh.Settings || settings;
    draft = cloneSettings(settings);
    i18n = fresh.I18N || fresh.i18n || i18n;
}

document.addEventListener("contextmenu", (event) => event.preventDefault());
watchThemeChanges(() => render({preserveScroll: true}));
render();
callWithTimeout("State", 9000).then((state) => {
    settings = state.Settings || {};
    draft = cloneSettings(settings);
    i18n = state.I18N || state.i18n || {};
    render();
}).catch(() => render());
