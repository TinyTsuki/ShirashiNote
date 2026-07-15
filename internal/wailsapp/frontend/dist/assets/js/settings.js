import {
    bindWindowResizeHandles,
    call,
    callWithTimeout,
    confirmDialog,
    installFirstClickBridge,
    windowAction,
    windowResizeHandlesMarkup,
} from "./api.js";
import {icon} from "./icons.js";
import {applyI18n, langOptions, t} from "./i18n.js";
import {applyStoredTheme, watchThemeChanges} from "./themes.js";
import {installWebErrorReporting} from "./weblog.js";

let settings = {};
let i18n = {};
let activeTab = "general";
let saving = false;
let saveQueued = false;
installWebErrorReporting("settings");
installFirstClickBridge("settings");

const tabs = [
    ["general", "⚙️", "General"],
    ["overlay", "🪟", "Overlay"],
    ["system", "🔌", "Logs"],
];

function render(options = {}) {
    const scroll = document.querySelector(".settings-tab-panel");
    const scrollTop = options.preserveScroll ? (scroll?.scrollTop || 0) : 0;
    applyStoredTheme();
    applyI18n(i18n);
    document.querySelector("#settingsApp").innerHTML = `
    <section class="window editor-window settings-window">
      <header class="titlebar">
        <div class="titlebar-left">
          ${icon("settings", 16)}
          <div class="titlebar-title">${t("settings.title", "设置中心")}</div>
        </div>
        <div class="titlebar-actions window-controls">
          <button class="control-btn close" data-window="Close" title="${t("window.close", "Close")}">${icon("close", 12)}</button>
        </div>
      </header>
      <div class="settings-layout">
        <div class="settings-tabs">
          ${tabs.map(([id, emoji, label]) => `<button class="settings-tab-btn ${activeTab === id ? "active" : ""}" data-settings-tab="${id}" type="button">${emoji} ${t(`settings.tab.${id}`, label)}</button>`).join("")}
        </div>
        <div class="settings-tab-panel">${tabContent()}</div>
      </div>
      <footer class="settings-footer">
        <span>${t("settings.footer", "底层架构: Go + SQLite + Wails v3")}</span>
      </footer>
      ${windowResizeHandlesMarkup()}
    </section>
  `;
    bindEvents();
    bindWindowResizeHandles();
    if (options.preserveScroll) {
        const nextScroll = document.querySelector(".settings-tab-panel");
        if (nextScroll) nextScroll.scrollTop = scrollTop;
    }
    call("RefreshWindowHitArea", "settings").catch(() => {
    });
}

function tabContent() {
    if (activeTab === "overlay") return overlayTab();
    if (activeTab === "system") return systemTab();
    return generalTab();
}

function generalTab() {
    const uiLanguage = settingValue(settings, "UILanguage", "ui_language", "auto");
    const closeAction = settingValue(settings, "CloseAction", "close_action", "ask");
    const autostart = Boolean(settingValue(settings, "Autostart", "autostart", false));
    const notifyDesktop = settingValue(settings, "NotifyDesktop", "notify_desktop", true) !== false;
    return `<div class="settings-list">
      <span class="setting-group-title">${t("settings.ui_lang", "默认语言 (Language)")}</span>
      <div class="setting-line"><select id="uiLanguage">${langOptions(uiLanguage)}</select></div>
      <div class="setting-line"><input class="check-input" type="checkbox" id="autostart" ${autostart ? "checked" : ""}/><label for="autostart">${t("settings.autostart", "Launch at login")}</label></div>
      <div class="setting-line"><input class="check-input" type="checkbox" id="notify" ${notifyDesktop ? "checked" : ""}/><label for="notify">${t("settings.notify_desktop", "System notifications")}</label></div>
      <div class="setting-line notification-test-line">
        <span>${t("settings.notification_test_hint", "Send a test notification to check the Windows notification path.")}</span>
        <div class="notification-test-actions">
          <button class="settings-secondary-btn" data-settings-action="test-notification" type="button">${t("settings.notification_test", "Test system notification")}</button>
          <span class="notification-test-status" aria-live="polite"></span>
        </div>
      </div>
      <div class="setting-line"><span>${t("close.behavior", "Close button behavior")}</span><select id="closeAction">
        <option value="ask" ${closeAction === "ask" ? "selected" : ""}>${t("close.ask_each_time", "Ask every time")}</option>
        <option value="tray" ${closeAction === "tray" ? "selected" : ""}>${t("close.default_tray", "Minimise to tray")}</option>
        <option value="quit" ${closeAction === "quit" ? "selected" : ""}>${t("close.default_quit", "Exit app")}</option>
      </select></div>
      <div class="setting-line settings-reset-line">
        <button class="settings-reset-btn" data-settings-action="reset" type="button">${icon("reset", 14)} ${t("settings.reset", "Reset")}</button>
        <div class="muted-title" style="font-size:11px;margin-top:8px">${t("settings.reset_hint", "恢复语言、自启、通知与关闭行为等常规设置为默认值。")}</div>
      </div>
    </div>`;
}

function overlayTab() {
    const overlayAlpha = normalizeOpacityPercent(settingValue(settings, "OverlayAlpha", "overlay_alpha", 86));
    const textAlpha = normalizeOpacityPercent(settingValue(settings, "OverlayTextAlpha", "overlay_text_alpha", 100));
    const buttonBgAlpha = normalizeOpacityPercent(settingValue(settings, "OverlayButtonBgAlpha", "overlay_button_bg_alpha", 72));
    const blurStrength = normalizeBlurStrength(settingValue(settings, "OverlayBlurStrength", "overlay_blur_strength", 14));
    const backdropMode = settingValue(settings, "OverlayBackdropMode", "overlay_backdrop_mode", "normal");
    const windowMode = settingValue(settings, "WindowMode", "window_mode", "normal");
    const overlayThroughButtonEnabled = Boolean(settingValue(settings, "OverlayThroughButtonEnabled", "overlay_through_button_enabled", true));
    const overlayListLimitVal = (() => {
        const v = Math.floor(Number(settings.OverlayListLimit ?? settings.overlay_list_limit ?? 0));
        if (!Number.isFinite(v) || v < 0) return 0;
        return Math.min(500, v);
    })();
    return `<div class="settings-list">
      <div class="setting-line range-line"><span>${t("settings.overlay_alpha", "Overlay opacity")}</span><input id="overlayAlpha" type="range" min="1" max="100" value="${overlayAlpha}"/><strong>${overlayAlpha}%</strong></div>
      <div class="setting-line"><span>${t("settings.overlay_backdrop_mode", "Translucent mode")}</span><select id="overlayBackdropMode">
        <option value="normal" ${backdropMode === "normal" ? "selected" : ""}>${t("settings.overlay_backdrop.normal", "Normal")}</option>
        <option value="blur" ${backdropMode === "blur" ? "selected" : ""}>${t("settings.overlay_backdrop.blur", "Gaussian blur")}</option>
        <option value="acrylic" ${backdropMode === "acrylic" ? "selected" : ""}>${t("settings.overlay_backdrop.acrylic", "Acrylic blur")}</option>
      </select></div>
      <div class="setting-line range-line"><span>${t("settings.overlay_blur_strength", "Blur strength")}</span><input id="overlayBlurStrength" type="range" min="4" max="32" value="${blurStrength}"/><strong>${blurStrength}px</strong></div>
      <div class="setting-line range-line"><span>${t("settings.overlay_button_bg_alpha", "Button background opacity")}</span><input id="overlayButtonBgAlpha" type="range" min="1" max="100" value="${buttonBgAlpha}"/><strong>${buttonBgAlpha}%</strong></div>
      <div class="setting-line range-line"><span>${t("settings.overlay_text_alpha", "Text opacity")}</span><input id="overlayTextAlpha" type="range" min="1" max="100" value="${textAlpha}"/><strong>${textAlpha}%</strong></div>
      <div class="setting-line"><span>${t("settings.overlay_mode", "Overlay layer")}</span><select id="windowMode">
        <option value="topmost" ${windowMode === "topmost" ? "selected" : ""}>${t("settings.mode.top", "Always on top")}</option>
        <option value="normal" ${windowMode === "normal" ? "selected" : ""}>${t("settings.mode.normal", "Normal")}</option>
        <option value="desktop" ${windowMode === "desktop" ? "selected" : ""}>${t("settings.mode.desktop", "Desktop")}</option>
      </select></div>
      <div class="setting-line"><span>${t("settings.overlay_limit", "Overlay item limit")}</span><input id="overlayListLimit" type="number" min="0" max="500" step="1" value="${overlayListLimitVal}"/></div>
      <div class="setting-line"><input class="check-input" type="checkbox" id="overlayThroughButtonEnabled" ${overlayThroughButtonEnabled ? "checked" : ""}/><label for="overlayThroughButtonEnabled">${t("settings.overlay_through_button", "Show click-through toggle button in overlay title bar")}</label></div>
      <div class="setting-line muted-title" style="font-size:11px;padding-top:0"><span>${t("settings.overlay_limit_hint", "0 = all open tasks.")}</span></div>
    </div>`;
}

function systemTab() {
    const logLevel = settingValue(settings, "LogLevel", "log_level", "auto");
    const logRetentionDays = Math.max(1, Math.min(3650, Number(settingValue(settings, "LogRetentionDays", "log_retention_days", 14)) || 14));
    return `<div class="settings-list">
      <span class="setting-group-title">${t("settings.log_level", "SQLite 日志调试级别")}</span>
      <div class="setting-line"><select id="logLevel">
        <option value="off" ${logLevel === "off" ? "selected" : ""}>off</option>
        <option value="auto" ${logLevel === "auto" ? "selected" : ""}>auto</option>
        <option value="debug" ${logLevel === "debug" ? "selected" : ""}>debug</option>
        <option value="info" ${logLevel === "info" ? "selected" : ""}>info</option>
        <option value="warn" ${logLevel === "warn" ? "selected" : ""}>warn</option>
        <option value="error" ${logLevel === "error" ? "selected" : ""}>error</option>
      </select></div>
      <div class="setting-line"><span>${t("settings.log_retention_days", "Log retention")}</span><input id="logRetentionDays" type="number" min="1" max="3650" step="1" value="${logRetentionDays}"/></div>
      <div class="setting-line muted-title" style="font-size:11px;padding-top:0"><span>${t("settings.log_hint", "日志能极佳地定位任务提醒偏移问题。")}</span></div>
    </div>`;
}

function bindEvents() {
    document.querySelectorAll("[data-window]").forEach((btn) => btn.addEventListener("click", () => windowAction(btn.dataset.window)));
    document.querySelectorAll("[data-settings-tab]").forEach((btn) => btn.addEventListener("click", () => {
        activeTab = btn.dataset.settingsTab;
        render({preserveScroll: false});
    }));
    document.querySelector("#autostart")?.addEventListener("change", persistFromForm);
    document.querySelector("#notify")?.addEventListener("change", persistFromForm);
    document.querySelector("#uiLanguage")?.addEventListener("change", persistFromForm);
    document.querySelector("#closeAction")?.addEventListener("change", persistFromForm);
    document.querySelector("#logLevel")?.addEventListener("change", persistFromForm);
    document.querySelector("#logRetentionDays")?.addEventListener("change", persistFromForm);
    document.querySelector("#windowMode")?.addEventListener("change", persistFromForm);
    document.querySelector("#overlayBackdropMode")?.addEventListener("change", persistFromForm);
    document.querySelector("#overlayListLimit")?.addEventListener("change", persistFromForm);
    document.querySelector("#overlayThroughButtonEnabled")?.addEventListener("change", persistFromForm);
    document.querySelector("[data-settings-action='test-notification']")?.addEventListener("click", testSystemNotification);
    document.querySelector("[data-settings-action='reset']")?.addEventListener("click", resetGeneralSettings);
    document.querySelectorAll(".range-line input").forEach((input) => input.addEventListener("input", (event) => {
        updateRangeLabel(event);
        persistFromForm();
    }));
}

async function testSystemNotification(event) {
    const button = event.currentTarget;
    const status = document.querySelector(".notification-test-status");
    button.disabled = true;
    if (status) status.textContent = t("settings.notification_testing", "Sending…");
    try {
        await callWithTimeout("TestNotification", 5000);
        if (status) status.textContent = t("settings.notification_test_sent", "Test notification submitted");
    } catch (error) {
        if (status) status.textContent = t("settings.notification_test_failed", "Failed; check the logs");
        console.error("test system notification failed", error);
    } finally {
        button.disabled = false;
    }
}

function settingValue(source, pascalKey, snakeKey, fallback) {
    const value = source?.[pascalKey] ?? source?.[snakeKey];
    return value === undefined || value === null || value === "" ? fallback : value;
}

function visibleSettingsDefaults() {
    return {
        Autostart: false,
        NotifyDesktop: true,
        UILanguage: "auto",
        ui_language: "auto",
        CloseAction: "ask",
        close_action: "ask",
        CloseRemember: false,
        close_remember: false,
    };
}

function updateRangeLabel(event) {
    const input = event.currentTarget || event;
    const label = input.parentElement?.querySelector("strong");
    if (label) label.textContent = input.id === "overlayBlurStrength" ? `${Math.round(Number(input.value))}px` : `${Math.round(Number(input.value))}%`;
}

function collectFormSettings() {
    const overlayAlpha = normalizeOpacityPercent(document.querySelector("#overlayAlpha")?.value || settingValue(settings, "OverlayAlpha", "overlay_alpha", 86));
    const overlayTextAlpha = normalizeOpacityPercent(document.querySelector("#overlayTextAlpha")?.value || settingValue(settings, "OverlayTextAlpha", "overlay_text_alpha", 100));
    const overlayButtonBgAlpha = normalizeOpacityPercent(document.querySelector("#overlayButtonBgAlpha")?.value || settingValue(settings, "OverlayButtonBgAlpha", "overlay_button_bg_alpha", 72));
    const overlayBlurStrength = normalizeBlurStrength(document.querySelector("#overlayBlurStrength")?.value || settingValue(settings, "OverlayBlurStrength", "overlay_blur_strength", 14));
    const overlayBackdropMode = document.querySelector("#overlayBackdropMode")?.value || settingValue(settings, "OverlayBackdropMode", "overlay_backdrop_mode", "normal");
    const windowMode = document.querySelector("#windowMode")?.value || settingValue(settings, "WindowMode", "window_mode", "normal");
    const uiLanguage = document.querySelector("#uiLanguage")?.value || settingValue(settings, "UILanguage", "ui_language", "auto");
    const closeAction = document.querySelector("#closeAction")?.value || settingValue(settings, "CloseAction", "close_action", "ask");
    const logLevel = document.querySelector("#logLevel")?.value || settingValue(settings, "LogLevel", "log_level", "auto");
    let logRetentionDays = Math.floor(Number(document.querySelector("#logRetentionDays")?.value ?? settingValue(settings, "LogRetentionDays", "log_retention_days", 14)));
    if (!Number.isFinite(logRetentionDays) || logRetentionDays <= 0) logRetentionDays = 14;
    logRetentionDays = Math.min(3650, logRetentionDays);
    let overlayListLimit = Math.floor(Number(document.querySelector("#overlayListLimit")?.value ?? settingValue(settings, "OverlayListLimit", "overlay_list_limit", 0)));
    if (!Number.isFinite(overlayListLimit) || overlayListLimit < 0) overlayListLimit = 0;
    overlayListLimit = Math.min(500, overlayListLimit);
    const overlayThroughButtonEnabled = document.querySelector("#overlayThroughButtonEnabled")
        ? Boolean(document.querySelector("#overlayThroughButtonEnabled").checked)
        : Boolean(settingValue(settings, "OverlayThroughButtonEnabled", "overlay_through_button_enabled", true));
    return {
        ...settings,
        Autostart: document.querySelector("#autostart") ? Boolean(document.querySelector("#autostart").checked) : Boolean(settingValue(settings, "Autostart", "autostart", false)),
        autostart: document.querySelector("#autostart") ? Boolean(document.querySelector("#autostart").checked) : Boolean(settingValue(settings, "Autostart", "autostart", false)),
        NotifyDesktop: document.querySelector("#notify") ? Boolean(document.querySelector("#notify").checked) : settingValue(settings, "NotifyDesktop", "notify_desktop", true) !== false,
        notify_desktop: document.querySelector("#notify") ? Boolean(document.querySelector("#notify").checked) : settingValue(settings, "NotifyDesktop", "notify_desktop", true) !== false,
        UILanguage: uiLanguage,
        ui_language: uiLanguage,
        OverlayAlpha: overlayAlpha,
        overlay_alpha: overlayAlpha,
        OverlayTextAlpha: overlayTextAlpha,
        overlay_text_alpha: overlayTextAlpha,
        OverlayBackdropMode: overlayBackdropMode,
        overlay_backdrop_mode: overlayBackdropMode,
        OverlayButtonBgAlpha: overlayButtonBgAlpha,
        overlay_button_bg_alpha: overlayButtonBgAlpha,
        OverlayBlurStrength: overlayBlurStrength,
        overlay_blur_strength: overlayBlurStrength,
        WindowMode: windowMode,
        window_mode: windowMode,
        CloseAction: closeAction,
        close_action: closeAction,
        CloseRemember: closeAction !== "ask",
        close_remember: closeAction !== "ask",
        LogLevel: logLevel,
        log_level: logLevel,
        LogRetentionDays: logRetentionDays,
        log_retention_days: logRetentionDays,
        OverlayListLimit: overlayListLimit,
        overlay_list_limit: overlayListLimit,
        OverlayThroughButtonEnabled: overlayThroughButtonEnabled,
        overlay_through_button_enabled: overlayThroughButtonEnabled,
    };
}

function normalizeOpacityPercent(value) {
    let n = Math.round(Number(value));
    if (!Number.isFinite(n)) return 100;
    if (n > 100) n = Math.round((n / 255) * 100);
    return Math.max(1, Math.min(100, n));
}

function normalizeBlurStrength(value) {
    let n = Math.round(Number(value));
    if (!Number.isFinite(n)) return 14;
    return Math.max(4, Math.min(32, n));
}

async function persistFromForm() {
    if (saving) {
        saveQueued = true;
        return;
    }
    saving = true;
    const previousLanguage = settingValue(settings, "UILanguage", "ui_language", "auto");
    let shouldRender = false;
    try {
        do {
            saveQueued = false;
            const next = collectFormSettings();
            settings = await call("SaveSettings", next);
            const fresh = await call("State");
            settings = fresh.Settings || settings;
            i18n = fresh.I18N || fresh.i18n || i18n;
            applyI18n(i18n);
        } while (saveQueued);
    } finally {
        saving = false;
    }
    shouldRender = previousLanguage !== settingValue(settings, "UILanguage", "ui_language", "auto");
    if (shouldRender) render({preserveScroll: true});
}

async function resetGeneralSettings() {
    const ok = await confirmDialog({
        title: t("settings.reset_title", "恢复默认设置？"),
        message: t("settings.reset_confirm", "将常规偏好恢复为默认值，浮窗与日志设置不受影响。"),
        okLabel: t("settings.reset", "重置"),
        cancelLabel: t("settings.cancel", "取消"),
        okClass: "danger-btn",
    });
    if (!ok) return;
    settings = {...settings, ...visibleSettingsDefaults()};
    await persistFromForm();
    render({preserveScroll: true});
}

function escapeHtml(value) {
    return String(value ?? "").replace(/[&<>"']/g, (ch) => ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#39;"
    }[ch]));
}

document.addEventListener("contextmenu", (event) => event.preventDefault());
watchThemeChanges(() => render({preserveScroll: true}));
render();
callWithTimeout("State", 9000).then((state) => {
    settings = state.Settings || {};
    i18n = state.I18N || state.i18n || {};
    render();
}).catch(() => render());
