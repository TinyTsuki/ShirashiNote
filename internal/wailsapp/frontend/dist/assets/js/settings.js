import {
    bindWindowResizeHandles,
    call,
    callWithTimeout,
    confirmDialog,
    installFirstClickBridge,
    windowResizeHandlesMarkup,
} from "./api.js";
import {emojiIcon, icon} from "./icons.js";
import {applyI18n, langOptions, t} from "./i18n.js";
import {normalizeAccessibility, shouldRebuildSettingsForAppearanceChange, syncAccessibilityFromSettings} from "./accessibility.mjs";
import {applyStoredTheme, watchThemeChanges} from "./themes.js";
import {installWebErrorReporting} from "./weblog.js";
import {
    isSystemNotificationBlocked,
    normalizeSystemNotificationStatus,
    systemNotificationMessage,
} from "./notification_status.mjs";

let settings = {};
let i18n = {};
let activeTab = "general";
let saving = false;
let saveQueued = false;
let saveState = "saved";
let rangeSaveTimer = 0;
let systemNotificationStatus = {state: "checking"};
let pathState = {};
let tabScrollPosition = {left: 0, top: 0};
let settingsLoadSequence = 0;
installWebErrorReporting("settings");
installFirstClickBridge("settings");

const tabs = [
    ["general", "⚙️", "常规设置"],
    ["windows", "🪟", "窗口行为"],
    ["appearance", "🎨", "外观设置"],
    ["notifications", "🔔", "通知提醒"],
    ["accessibility", "♿", "显示辅助"],
    ["storage", "🗄️", "数据存储"],
    ["system", "🔌", "日志诊断"],
];

function render(options = {}) {
    const scroll = document.querySelector(".settings-tab-panel");
    const scrollTop = options.preserveScroll ? (scroll?.scrollTop || 0) : 0;
    rememberTabScrollPosition();
    applyStoredTheme();
    applyI18n(i18n);
    document.querySelector("#settingsApp").innerHTML = `
    <section class="window editor-window settings-window window-capture-target" data-window-capture-target>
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
          ${tabs.map(([id, glyph, label]) => `<button class="settings-tab-btn ${activeTab === id ? "active" : ""}" data-settings-tab="${id}" type="button">${emojiIcon(glyph, 16)} ${t(`settings.tab.${id}`, label)}</button>`).join("")}
        </div>
        <div class="settings-tab-panel">${tabContent()}</div>
      </div>
      <footer class="settings-footer">
        <span class="settings-save-state" data-save-state="${saveState}">${saveStateText()}</span>
      </footer>
      ${windowResizeHandlesMarkup()}
    </section>
  `;
    bindEvents();
    bindWindowResizeHandles(document, "settings");
    restoreTabScrollPosition();
    if (options.preserveScroll) {
        const nextScroll = document.querySelector(".settings-tab-panel");
        if (nextScroll) nextScroll.scrollTop = scrollTop;
    }
    call("RefreshWindowHitArea", "settings").catch(() => {
    });
}

function tabContent() {
    if (activeTab === "windows") return windowsTab();
    if (activeTab === "appearance") return appearanceTab();
    if (activeTab === "notifications") return notificationsTab();
    if (activeTab === "accessibility") return accessibilityTab();
    if (activeTab === "storage") return storageTab();
    if (activeTab === "system") return systemTab();
    return generalTab();
}

function generalTab() {
    const uiLanguage = settingValue(settings, "UILanguage", "ui_language", "auto");
    const closeAction = settingValue(settings, "CloseAction", "close_action", "ask");
    const autostart = Boolean(settingValue(settings, "Autostart", "autostart", false));
    const showDailyQuote = settingValue(settings, "ShowDailyQuote", "show_daily_quote", true) !== false;
    return `<div class="settings-list">
      <section class="setting-card"><header><strong>${t("settings.general_interface", "界面与启动")}</strong><span>${t("settings.general_interface_hint", "调整语言以及应用如何随系统启动。")}</span></header>
      <div class="setting-line"><span>${t("settings.ui_lang", "默认语言 (Language)")}</span><select id="uiLanguage">${langOptions(uiLanguage)}</select></div>
      <label class="setting-toggle"><input class="check-input" type="checkbox" id="autostart" ${autostart ? "checked" : ""}/><span><strong>${t("settings.autostart", "Launch at login")}</strong><small>${t("settings.autostart_hint", "登录系统后自动启动白芷笺")}</small></span></label></section>
      <section class="setting-card"><header><strong>${t("settings.behavior_group", "窗口行为")}</strong><span>${t("settings.behavior_group_hint", "设置主窗口关闭按钮的默认动作。")}</span></header><div class="setting-line"><span>${t("close.behavior", "Close button behavior")}</span><select id="closeAction">
        <option value="ask" ${closeAction === "ask" ? "selected" : ""}>${t("close.ask_each_time", "Ask every time")}</option>
        <option value="tray" ${closeAction === "tray" ? "selected" : ""}>${t("close.default_tray", "Minimise to tray")}</option>
        <option value="quit" ${closeAction === "quit" ? "selected" : ""}>${t("close.default_quit", "Exit app")}</option>
      </select></div></section>
      <section class="setting-card"><header><strong>${t("settings.main_content", "主界面")}</strong></header>
      <label class="setting-toggle"><input class="check-input" type="checkbox" id="showDailyQuote" ${showDailyQuote ? "checked" : ""}/><span><strong>${t("settings.show_daily_quote", "显示每日一言")}</strong></span></label></section>
      <div class="setting-line settings-reset-line">
        <button class="settings-reset-btn" data-settings-action="reset" type="button">${icon("reset", 14)} ${t("settings.reset", "Reset")}</button>
        <div class="muted-title" style="font-size:11px;margin-top:8px">${t("settings.reset_hint", "恢复语言、自启、每日一言与关闭行为等常规设置为默认值。")}</div>
      </div>
    </div>`;
}

function appearanceTab() {
    const overlayAlpha = normalizeOpacityPercent(settingValue(settings, "OverlayAlpha", "overlay_alpha", 86));
    const textAlpha = normalizeOpacityPercent(settingValue(settings, "OverlayTextAlpha", "overlay_text_alpha", 100));
    const buttonBgAlpha = normalizeOpacityPercent(settingValue(settings, "OverlayButtonBgAlpha", "overlay_button_bg_alpha", 72));
    const blurStrength = normalizeBlurStrength(settingValue(settings, "OverlayBlurStrength", "overlay_blur_strength", 14));
    const backdropMode = settingValue(settings, "OverlayBackdropMode", "overlay_backdrop_mode", "normal");
    return `<div class="settings-list"><section class="setting-card"><header><strong>${t("settings.overlay_appearance", "浮窗外观")}</strong><span>${t("settings.overlay_appearance_hint", "调整待办浮窗的透明度与模糊效果。")}</span></header>
      <div class="setting-line range-line"><span>${t("settings.overlay_alpha", "Overlay opacity")}</span><input id="overlayAlpha" type="range" min="1" max="100" value="${overlayAlpha}"/><strong>${overlayAlpha}%</strong></div>
      <div class="setting-line"><span>${t("settings.overlay_backdrop_mode", "Translucent mode")}</span><select id="overlayBackdropMode">
        <option value="normal" ${backdropMode === "normal" ? "selected" : ""}>${t("settings.overlay_backdrop.normal", "Normal")}</option>
        <option value="blur" ${backdropMode === "blur" ? "selected" : ""}>${t("settings.overlay_backdrop.blur", "Gaussian blur")}</option>
        <option value="acrylic" ${backdropMode === "acrylic" ? "selected" : ""}>${t("settings.overlay_backdrop.acrylic", "Acrylic blur")}</option>
      </select></div>
      <div class="setting-line range-line"><span>${t("settings.overlay_blur_strength", "Blur strength")}</span><input id="overlayBlurStrength" type="range" min="4" max="32" value="${blurStrength}"/><strong>${blurStrength}px</strong></div>
      <div class="setting-line range-line"><span>${t("settings.overlay_button_bg_alpha", "Button background opacity")}</span><input id="overlayButtonBgAlpha" type="range" min="1" max="100" value="${buttonBgAlpha}"/><strong>${buttonBgAlpha}%</strong></div>
      <div class="setting-line range-line"><span>${t("settings.overlay_text_alpha", "Text opacity")}</span><input id="overlayTextAlpha" type="range" min="1" max="100" value="${textAlpha}"/><strong>${textAlpha}%</strong></div>
      </section></div>`;
}

function windowsTab() {
    const windowMode = settingValue(settings, "WindowMode", "window_mode", "normal");
    const overlayThroughButtonEnabled = Boolean(settingValue(settings, "OverlayThroughButtonEnabled", "overlay_through_button_enabled", true));
    const windowSnapEnabled = Boolean(settingValue(settings, "WindowSnapEnabled", "window_snap_enabled", true));
    const dockEdgeAutoHideEnabled = Boolean(settingValue(settings, "DockEdgeAutoHideEnabled", "dock_edge_auto_hide_enabled", false));
    const stickyEdgeAutoHideEnabled = Boolean(settingValue(settings, "StickyEdgeAutoHideEnabled", "sticky_edge_auto_hide_enabled", true));
    const edgeRevealMode = normalizeEdgeRevealMode(settingValue(settings, "EdgeRevealMode", "edge_reveal_mode", "click"));
    const edgeRevealDisabled = !windowSnapEnabled || (!dockEdgeAutoHideEnabled && !stickyEdgeAutoHideEnabled);
    const overlayListLimitVal = (() => {
        const v = Math.floor(Number(settings.OverlayListLimit ?? settings.overlay_list_limit ?? 0));
        if (!Number.isFinite(v) || v < 0) return 0;
        return Math.min(500, v);
    })();
    return `<div class="settings-list"><section class="setting-card"><header><strong>${t("settings.overlay_behavior", "浮窗行为")}</strong><span>${t("settings.overlay_behavior_hint", "控制窗口层级、条目数量和点击穿透入口。")}</span></header><div class="setting-line"><span>${t("settings.overlay_mode", "Overlay layer")}</span><select id="windowMode">
        <option value="topmost" ${windowMode === "topmost" ? "selected" : ""}>${t("settings.mode.top", "Always on top")}</option>
        <option value="normal" ${windowMode === "normal" ? "selected" : ""}>${t("settings.mode.normal", "Normal")}</option>
        <option value="desktop" ${windowMode === "desktop" ? "selected" : ""}>${t("settings.mode.desktop", "Desktop")}</option>
      </select></div>
      <div class="setting-line"><span>${t("settings.overlay_limit", "Overlay item limit")}</span><input id="overlayListLimit" type="number" min="0" max="500" step="1" value="${overlayListLimitVal}"/></div>
      <label class="setting-toggle"><input class="check-input" type="checkbox" id="overlayThroughButtonEnabled" ${overlayThroughButtonEnabled ? "checked" : ""}/><span><strong>${t("settings.overlay_through_button", "Show click-through toggle button in overlay title bar")}</strong></span></label>
      <div class="setting-line muted-title" style="font-size:11px;padding-top:0"><span>${t("settings.overlay_limit_hint", "0 = all open tasks.")}</span></div>
      </section><section class="setting-card"><header><strong>${t("settings.window_assist_group", "贴边与自动隐藏")}</strong><span>${t("settings.window_assist_group_hint", "分别控制浮窗和便签贴到屏幕边缘后的行为。")}</span></header>
      <label class="setting-toggle"><input class="check-input" type="checkbox" id="windowSnapEnabled" ${windowSnapEnabled ? "checked" : ""}/><span><strong>${t("settings.window_snap", "窗口自动贴边")}</strong><small>${t("settings.window_snap_hint", "便签与浮窗可吸附屏幕边缘、中心线和其他窗口边缘。")}</small></span></label>
      <label class="setting-toggle"><input class="check-input" type="checkbox" id="dockEdgeAutoHideEnabled" ${dockEdgeAutoHideEnabled ? "checked" : ""} ${windowSnapEnabled ? "" : "disabled"}/><span><strong>${t("settings.dock_edge_auto_hide", "浮窗贴边后自动隐藏")}</strong><small>${t("settings.dock_edge_auto_hide_hint", "浮窗仅在贴到屏幕最外沿时收起。")}</small></span></label>
      <label class="setting-toggle"><input class="check-input" type="checkbox" id="stickyEdgeAutoHideEnabled" ${stickyEdgeAutoHideEnabled ? "checked" : ""} ${windowSnapEnabled ? "" : "disabled"}/><span><strong>${t("settings.sticky_edge_auto_hide", "便签贴边后自动隐藏")}</strong><small>${t("settings.sticky_edge_auto_hide_hint", "便签仅在贴到屏幕最外沿时收起。")}</small></span></label>
      <div class="setting-line"><span>${t("settings.edge_reveal_mode", "隐藏后呼出方式")}</span><select id="edgeRevealMode" ${edgeRevealDisabled ? "disabled" : ""}>
        <option value="click" ${edgeRevealMode === "click" ? "selected" : ""}>${t("settings.edge_reveal_mode.click", "点击胶囊")}</option>
        <option value="hover" ${edgeRevealMode === "hover" ? "selected" : ""}>${t("settings.edge_reveal_mode.hover", "悬停胶囊")}</option>
      </select></div>
    </section></div>`;
}

function notificationsTab() {
    const notifyDesktop = settingValue(settings, "NotifyDesktop", "notify_desktop", true) !== false;
    return `<div class="settings-list"><section class="setting-card"><header><strong>${t("settings.notification_group", "系统通知")}</strong><span>${t("settings.notification_group_hint", "控制系统通知并验证当前 Windows 通知通道。")}</span></header>
      <label class="setting-toggle"><input class="check-input" type="checkbox" id="notify" ${notifyDesktop ? "checked" : ""}/><span><strong>${t("settings.notify_desktop", "系统通知")}</strong><small>${t("settings.notify_desktop_hint", "待办或节日到点后发送系统通知")}</small></span></label>
      <div data-system-notification-status>${systemNotificationStatusMarkup()}</div>
      <div class="setting-line notification-test-line"><div><strong>${t("settings.notification_test", "测试系统通知")}</strong><span>${t("settings.notification_test_hint", "发送一条测试通知，用于检查 Windows 通知链路。")}</span></div><div class="notification-test-actions"><button class="settings-secondary-btn" data-settings-action="test-notification" type="button">${t("settings.notification_test_button", "发送测试通知")}</button><span class="notification-test-status" aria-live="polite"></span></div></div>
    </section></div>`;
}

function accessibilityTab() {
    const preferences = normalizeAccessibility(settings);
    return `<div class="settings-list">
      <section class="setting-card"><header><strong>${t("settings.accessibility_display", "显示与阅读")}</strong><span>${t("settings.accessibility_display_hint", "界面缩放影响所有控件，字体大小只调整文字基准。")}</span></header>
        <div class="setting-line range-line"><span>${t("settings.ui_scale", "界面缩放")}</span><input id="uiScale" type="range" min="75" max="160" step="5" value="${preferences.uiScale}"/><strong>${preferences.uiScale}%</strong></div>
        <div class="setting-line range-line"><span>${t("settings.font_size", "字体大小")}</span><input id="uiFontSize" type="range" min="11" max="20" step="1" value="${preferences.fontSize}"/><strong>${preferences.fontSize}px</strong></div>
      </section>
      <div class="setting-line settings-reset-line"><button class="settings-reset-btn" data-settings-action="reset-accessibility" type="button">${icon("reset", 14)} ${t("settings.accessibility_reset", "恢复辅助功能默认值")}</button></div>
    </div>`;
}

function storageTab() {
    const dataDir = pathState.DataDir ?? pathState.data_dir ?? "";
    const pendingDataDir = pathState.PendingDataDir ?? pathState.pending_data_dir ?? "";
    const migrationError = pathState.MigrationError ?? pathState.migration_error ?? "";
    return `<div class="settings-list"><section class="setting-card settings-storage-card"><header><strong>${t("settings.storage_group", "数据与存储")}</strong><span>${t("settings.storage_group_hint", "更改数据路径后，将在下次启动时迁移，原目录会保留。")}</span></header>
      <div class="settings-path-row"><div><strong>${t("settings.data_directory", "数据存储路径")}</strong><code title="${escapeHtml(dataDir)}">${escapeHtml(dataDir)}</code></div><div class="settings-path-actions"><button class="settings-secondary-btn" data-settings-action="choose-data-directory" type="button">${icon("folder", 13)} ${t("settings.choose_directory", "更改路径")}</button><button class="settings-secondary-btn" data-settings-action="open-data-directory" type="button">${icon("folder", 13)} ${t("settings.open_data_directory", "打开路径")}</button></div></div>
      ${pendingDataDir ? `<div class="settings-path-pending"><strong>${t("settings.restart_pending", "等待应用重启")}</strong><span>${t("settings.restart_pending_hint", "下次启动时迁移至：")}<code>${escapeHtml(pendingDataDir)}</code></span><button class="settings-secondary-btn" data-settings-action="restart-app" type="button">${t("settings.restart_now", "立即重启")}</button></div>` : ""}
      ${migrationError ? `<div class="settings-path-error">${t("settings.migration_failed", "上次迁移未完成：")}${escapeHtml(migrationError)}</div>` : ""}
      <small class="settings-action-status" aria-live="polite"></small>
    </section></div>`;
}

function systemTab() {
    const logLevel = settingValue(settings, "LogLevel", "log_level", "info");
    const logRetentionDays = Math.max(1, Math.min(3650, Number(settingValue(settings, "LogRetentionDays", "log_retention_days", 14)) || 14));
    const logDir = pathState.LogDir ?? pathState.log_dir ?? "";
    return `<div class="settings-list"><section class="setting-card settings-log-card"><header><strong>${t("settings.logs_group", "日志与诊断")}</strong><span>${t("settings.logs_group_hint", "仅在排查问题时需要提高日志级别。")}</span></header>
      <div class="settings-path-row"><div><strong>${t("settings.log_directory", "日志存储路径")}</strong><code title="${escapeHtml(logDir)}">${escapeHtml(logDir)}</code></div><div class="settings-path-actions"><button class="settings-secondary-btn" data-settings-action="choose-log-directory" type="button">${icon("folder", 13)} ${t("settings.choose_directory", "更改路径")}</button><button class="settings-secondary-btn" data-settings-action="open-log-directory" type="button">${icon("folder", 13)} ${t("settings.open_log_directory", "打开路径")}</button></div></div>
      <div class="setting-line"><span>${t("settings.log_level", "日志级别")}</span><select id="logLevel">
        <option value="off" ${logLevel === "off" ? "selected" : ""}>off</option>
        <option value="auto" ${logLevel === "auto" ? "selected" : ""}>auto</option>
        <option value="debug" ${logLevel === "debug" ? "selected" : ""}>debug</option>
        <option value="info" ${logLevel === "info" ? "selected" : ""}>info</option>
        <option value="warn" ${logLevel === "warn" ? "selected" : ""}>warn</option>
        <option value="error" ${logLevel === "error" ? "selected" : ""}>error</option>
      </select></div>
      <div class="setting-line"><span>${t("settings.log_retention_days", "Log retention")}</span><input id="logRetentionDays" type="number" min="1" max="3650" step="1" value="${logRetentionDays}"/></div>
      <small class="settings-action-status" aria-live="polite"></small>
    </section></div>`;
}

function bindEvents() {
    document.querySelectorAll("[data-window]").forEach((btn) => btn.addEventListener("click", () => call("HideAuxWindow", "settings")));
    document.querySelectorAll("[data-settings-tab]").forEach((btn) => btn.addEventListener("click", () => {
        rememberTabScrollPosition();
        activeTab = btn.dataset.settingsTab;
        render({preserveScroll: false});
    }));
    bindTabScroller();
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
    document.querySelector("#windowSnapEnabled")?.addEventListener("change", (event) => {
        document.querySelectorAll("#dockEdgeAutoHideEnabled, #stickyEdgeAutoHideEnabled").forEach((autoHide) => {
            autoHide.disabled = !event.currentTarget.checked;
        });
        syncEdgeRevealModeControl();
        persistFromForm();
    });
    document.querySelectorAll("#dockEdgeAutoHideEnabled, #stickyEdgeAutoHideEnabled").forEach((autoHide) => {
        autoHide.addEventListener("change", () => {
            syncEdgeRevealModeControl();
            persistFromForm();
        });
    });
    document.querySelector("#edgeRevealMode")?.addEventListener("change", persistFromForm);
    document.querySelector("#showDailyQuote")?.addEventListener("change", persistFromForm);
    document.querySelector("[data-settings-action='test-notification']")?.addEventListener("click", testSystemNotification);
    document.querySelector("[data-settings-action='open-data-directory']")?.addEventListener("click", openDataDirectory);
    document.querySelector("[data-settings-action='open-log-directory']")?.addEventListener("click", openLogDirectory);
    document.querySelector("[data-settings-action='choose-data-directory']")?.addEventListener("click", chooseDataDirectory);
    document.querySelector("[data-settings-action='choose-log-directory']")?.addEventListener("click", chooseLogDirectory);
    document.querySelector("[data-settings-action='restart-app']")?.addEventListener("click", restartApp);
    bindSystemNotificationStatusAction();
    document.querySelector("[data-settings-action='reset']")?.addEventListener("click", resetGeneralSettings);
    document.querySelector("[data-settings-action='reset-accessibility']")?.addEventListener("click", resetAccessibilitySettings);
    document.querySelectorAll(".range-line input").forEach((input) => input.addEventListener("input", (event) => {
        updateRangeLabel(event);
        if (["uiScale", "uiFontSize"].includes(event.currentTarget.id)) {
            syncAccessibilityFromSettings(collectFormSettings());
        }
        scheduleRangeSave();
    }));
    document.querySelectorAll(".range-line input").forEach((input) => input.addEventListener("change", flushRangeSave));
}

function syncEdgeRevealModeControl() {
    const control = document.querySelector("#edgeRevealMode");
    if (!control) return;
    const snapEnabled = Boolean(document.querySelector("#windowSnapEnabled")?.checked);
    const autoHideEnabled = Boolean(document.querySelector("#dockEdgeAutoHideEnabled")?.checked)
        || Boolean(document.querySelector("#stickyEdgeAutoHideEnabled")?.checked);
    control.disabled = !snapEnabled || !autoHideEnabled;
    const customControl = control.closest(".custom-select")?.querySelector(".custom-select-control");
    if (customControl) customControl.disabled = control.disabled;
}

function rememberTabScrollPosition() {
    const tabs = document.querySelector(".settings-tabs");
    if (!tabs) return;
    tabScrollPosition = {left: tabs.scrollLeft, top: tabs.scrollTop};
}

function restoreTabScrollPosition() {
    const tabs = document.querySelector(".settings-tabs");
    if (!tabs) return;
    tabs.scrollLeft = tabScrollPosition.left;
    tabs.scrollTop = tabScrollPosition.top;
}

function bindTabScroller() {
    const tabs = document.querySelector(".settings-tabs");
    if (!tabs) return;
    tabs.addEventListener("scroll", rememberTabScrollPosition, {passive: true});
    tabs.addEventListener("wheel", (event) => {
        if (tabs.scrollWidth <= tabs.clientWidth + 1) return;
        const delta = Math.abs(event.deltaX) > Math.abs(event.deltaY) ? event.deltaX : event.deltaY;
        if (!delta) return;
        const previous = tabs.scrollLeft;
        tabs.scrollLeft += delta;
        rememberTabScrollPosition();
        if (tabs.scrollLeft !== previous) event.preventDefault();
    }, {passive: false});
}

async function openLogDirectory(event) {
    const button = event.currentTarget;
    const status = button.closest(".setting-card")?.querySelector(".settings-action-status");
    button.disabled = true;
    if (status) status.textContent = "";
    try {
        await call("OpenLogDirectory");
    } catch (error) {
        if (status) status.textContent = t("settings.open_log_directory_failed", "无法打开日志路径");
        console.error("open log directory failed", error);
    } finally {
        button.disabled = false;
    }
}

async function openDataDirectory(event) {
    const button = event.currentTarget;
    const status = button.closest(".settings-storage-card")?.querySelector(".settings-action-status");
    button.disabled = true;
    if (status) status.textContent = "";
    try {
        await call("OpenDataDirectory");
    } catch (error) {
        if (status) status.textContent = t("settings.open_data_directory_failed", "无法打开数据路径");
        console.error("open data directory failed", error);
    } finally {
        button.disabled = false;
    }
}

async function chooseDataDirectory(event) {
    const button = event.currentTarget;
    const previous = pathState.PendingDataDir ?? pathState.pending_data_dir ?? "";
    button.disabled = true;
    try {
        const next = await call("ChooseDataDirectory");
        const pending = next.PendingDataDir ?? next.pending_data_dir ?? "";
        pathState = next;
        render({preserveScroll: true});
        if (!pending || pending === previous) return;
        const restart = await confirmDialog({
            title: t("settings.data_restart_title", "数据路径将在重启后生效"),
            message: t("settings.data_restart_message", "已记录新的数据路径。立即重启会开始迁移；选择“现在不”后，本次仍使用原路径，并在下次启动时自动迁移。"),
            okLabel: t("settings.restart_now", "立即重启"),
            cancelLabel: t("settings.not_now", "现在不"),
        });
        if (restart) await call("RestartApp");
    } catch (error) {
        pathState = await call("StoragePathState").catch(() => pathState);
        render({preserveScroll: true});
        const status = document.querySelector(".settings-storage-card .settings-action-status");
        if (status) status.textContent = String(error?.message || error || t("settings.path_change_failed", "路径修改失败"));
    }
}

async function chooseLogDirectory(event) {
    const button = event.currentTarget;
    button.disabled = true;
    try {
        pathState = await call("ChooseLogDirectory");
        render({preserveScroll: true});
    } catch (error) {
        button.disabled = false;
        const status = document.querySelector(".settings-log-card .settings-action-status");
        if (status) status.textContent = String(error?.message || error || t("settings.path_change_failed", "路径修改失败"));
    }
}

async function restartApp(event) {
    event.currentTarget.disabled = true;
    try {
        await call("RestartApp");
    } catch (error) {
        event.currentTarget.disabled = false;
        const status = document.querySelector(".settings-storage-card .settings-action-status");
        if (status) status.textContent = String(error?.message || error || t("settings.restart_failed", "无法重启应用"));
    }
}

function saveStateText() {
    if (saveState === "saving") return t("settings.saving", "正在保存…");
    if (saveState === "error") return t("settings.save_failed", "保存失败，请重试");
    return t("settings.saved", "已自动保存");
}

function setSaveState(next) {
    saveState = next;
    const element = document.querySelector(".settings-save-state");
    if (!element) return;
    element.dataset.saveState = next;
    element.textContent = saveStateText();
}

function scheduleRangeSave() {
    clearTimeout(rangeSaveTimer);
    rangeSaveTimer = setTimeout(() => persistFromForm(), 240);
}

function flushRangeSave() {
    clearTimeout(rangeSaveTimer);
    rangeSaveTimer = 0;
    persistFromForm();
}

async function testSystemNotification(event) {
    const button = event.currentTarget;
    const status = document.querySelector(".notification-test-status");
    button.disabled = true;
    if (status) status.textContent = t("settings.notification_checking", "正在检查系统设置…");
    try {
        const current = await refreshSystemNotificationStatus();
        if (isSystemNotificationBlocked(current)) {
            if (status) status.textContent = t("settings.notification_test_blocked", "Windows 当前已阻止系统通知");
            return;
        }
        if (status) status.textContent = t("settings.notification_testing", "Sending…");
        await callWithTimeout("TestNotification", 5000);
        if (status) status.textContent = t("settings.notification_test_sent", "Test notification submitted");
    } catch (error) {
        if (status) status.textContent = t("settings.notification_test_failed", "Failed; check the logs");
        console.error("test system notification failed", error);
    } finally {
        button.disabled = false;
    }
}

function systemNotificationStatusMarkup() {
    const message = systemNotificationMessage(systemNotificationStatus, t);
    if (!message) return "";
    return `<div class="notification-system-status" role="status">
      <span class="notification-system-status-icon">${icon("warn", 16)}</span>
      <span class="notification-system-status-copy"><strong>${message.title}</strong><small>${message.detail}</small></span>
      <button class="settings-secondary-btn" data-settings-action="open-notification-settings" type="button">${icon("settings", 13)} ${t("settings.notification_open_settings", "打开通知设置")}</button>
    </div>`;
}

function updateSystemNotificationStatus() {
    const container = document.querySelector("[data-system-notification-status]");
    if (!container) return;
    container.innerHTML = systemNotificationStatusMarkup();
    bindSystemNotificationStatusAction();
}

function bindSystemNotificationStatusAction() {
    document.querySelector("[data-settings-action='open-notification-settings']")?.addEventListener("click", openSystemNotificationSettings, {once: true});
}

async function refreshSystemNotificationStatus() {
    try {
        systemNotificationStatus = normalizeSystemNotificationStatus(await callWithTimeout("GetSystemNotificationStatus", 5000));
    } catch (error) {
        systemNotificationStatus = {state: "unknown"};
        console.error("check system notification status failed", error);
    }
    updateSystemNotificationStatus();
    return systemNotificationStatus;
}

async function openSystemNotificationSettings(event) {
    const button = event.currentTarget;
    button.disabled = true;
    try {
        await callWithTimeout("OpenSystemNotificationSettings", 5000);
    } catch (error) {
        const status = document.querySelector(".notification-test-status");
        if (status) status.textContent = t("settings.notification_open_failed", "无法打开 Windows 通知设置");
        console.error("open system notification settings failed", error);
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
        UILanguage: "auto",
        ui_language: "auto",
        CloseAction: "ask",
        close_action: "ask",
        CloseRemember: false,
        close_remember: false,
        ShowDailyQuote: true,
        show_daily_quote: true,
    };
}

function updateRangeLabel(event) {
    const input = event.currentTarget || event;
    const label = input.parentElement?.querySelector("strong");
    if (label) label.textContent = ["overlayBlurStrength", "uiFontSize"].includes(input.id) ? `${Math.round(Number(input.value))}px` : `${Math.round(Number(input.value))}%`;
}

function collectFormSettings() {
    const accessibility = normalizeAccessibility({
        uiScale: document.querySelector("#uiScale")?.value ?? settingValue(settings, "UIScale", "ui_scale", 100),
        fontSize: document.querySelector("#uiFontSize")?.value ?? settingValue(settings, "UIFontSize", "ui_font_size", 13),
    });
    const overlayAlpha = normalizeOpacityPercent(document.querySelector("#overlayAlpha")?.value || settingValue(settings, "OverlayAlpha", "overlay_alpha", 86));
    const overlayTextAlpha = normalizeOpacityPercent(document.querySelector("#overlayTextAlpha")?.value || settingValue(settings, "OverlayTextAlpha", "overlay_text_alpha", 100));
    const overlayButtonBgAlpha = normalizeOpacityPercent(document.querySelector("#overlayButtonBgAlpha")?.value || settingValue(settings, "OverlayButtonBgAlpha", "overlay_button_bg_alpha", 72));
    const overlayBlurStrength = normalizeBlurStrength(document.querySelector("#overlayBlurStrength")?.value || settingValue(settings, "OverlayBlurStrength", "overlay_blur_strength", 14));
    const overlayBackdropMode = document.querySelector("#overlayBackdropMode")?.value || settingValue(settings, "OverlayBackdropMode", "overlay_backdrop_mode", "normal");
    const windowMode = document.querySelector("#windowMode")?.value || settingValue(settings, "WindowMode", "window_mode", "normal");
    const uiLanguage = document.querySelector("#uiLanguage")?.value || settingValue(settings, "UILanguage", "ui_language", "auto");
    const closeAction = document.querySelector("#closeAction")?.value || settingValue(settings, "CloseAction", "close_action", "ask");
    const logLevel = document.querySelector("#logLevel")?.value || settingValue(settings, "LogLevel", "log_level", "info");
    let logRetentionDays = Math.floor(Number(document.querySelector("#logRetentionDays")?.value ?? settingValue(settings, "LogRetentionDays", "log_retention_days", 14)));
    if (!Number.isFinite(logRetentionDays) || logRetentionDays <= 0) logRetentionDays = 14;
    logRetentionDays = Math.min(3650, logRetentionDays);
    let overlayListLimit = Math.floor(Number(document.querySelector("#overlayListLimit")?.value ?? settingValue(settings, "OverlayListLimit", "overlay_list_limit", 0)));
    if (!Number.isFinite(overlayListLimit) || overlayListLimit < 0) overlayListLimit = 0;
    overlayListLimit = Math.min(500, overlayListLimit);
    const overlayThroughButtonEnabled = document.querySelector("#overlayThroughButtonEnabled")
        ? Boolean(document.querySelector("#overlayThroughButtonEnabled").checked)
        : Boolean(settingValue(settings, "OverlayThroughButtonEnabled", "overlay_through_button_enabled", true));
    const windowSnapEnabled = document.querySelector("#windowSnapEnabled")
        ? Boolean(document.querySelector("#windowSnapEnabled").checked)
        : Boolean(settingValue(settings, "WindowSnapEnabled", "window_snap_enabled", true));
    const dockEdgeAutoHideEnabled = document.querySelector("#dockEdgeAutoHideEnabled")
        ? Boolean(document.querySelector("#dockEdgeAutoHideEnabled").checked)
        : Boolean(settingValue(settings, "DockEdgeAutoHideEnabled", "dock_edge_auto_hide_enabled", false));
    const stickyEdgeAutoHideEnabled = document.querySelector("#stickyEdgeAutoHideEnabled")
        ? Boolean(document.querySelector("#stickyEdgeAutoHideEnabled").checked)
        : Boolean(settingValue(settings, "StickyEdgeAutoHideEnabled", "sticky_edge_auto_hide_enabled", true));
    const edgeRevealMode = normalizeEdgeRevealMode(
        document.querySelector("#edgeRevealMode")?.value
        || settingValue(settings, "EdgeRevealMode", "edge_reveal_mode", "click"),
    );
    return {
        ...settings,
        Autostart: document.querySelector("#autostart") ? Boolean(document.querySelector("#autostart").checked) : Boolean(settingValue(settings, "Autostart", "autostart", false)),
        autostart: document.querySelector("#autostart") ? Boolean(document.querySelector("#autostart").checked) : Boolean(settingValue(settings, "Autostart", "autostart", false)),
        NotifyDesktop: document.querySelector("#notify") ? Boolean(document.querySelector("#notify").checked) : settingValue(settings, "NotifyDesktop", "notify_desktop", true) !== false,
        notify_desktop: document.querySelector("#notify") ? Boolean(document.querySelector("#notify").checked) : settingValue(settings, "NotifyDesktop", "notify_desktop", true) !== false,
        UILanguage: uiLanguage,
        ui_language: uiLanguage,
        UIScale: accessibility.uiScale,
        ui_scale: accessibility.uiScale,
        UIFontSize: accessibility.fontSize,
        ui_font_size: accessibility.fontSize,
        ShowDailyQuote: document.querySelector("#showDailyQuote") ? Boolean(document.querySelector("#showDailyQuote").checked) : settingValue(settings, "ShowDailyQuote", "show_daily_quote", true) !== false,
        show_daily_quote: document.querySelector("#showDailyQuote") ? Boolean(document.querySelector("#showDailyQuote").checked) : settingValue(settings, "ShowDailyQuote", "show_daily_quote", true) !== false,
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
        WindowSnapEnabled: windowSnapEnabled,
        window_snap_enabled: windowSnapEnabled,
        DockEdgeAutoHideEnabled: dockEdgeAutoHideEnabled,
        dock_edge_auto_hide_enabled: dockEdgeAutoHideEnabled,
        StickyEdgeAutoHideEnabled: stickyEdgeAutoHideEnabled,
        sticky_edge_auto_hide_enabled: stickyEdgeAutoHideEnabled,
        EdgeRevealMode: edgeRevealMode,
        edge_reveal_mode: edgeRevealMode,
        EdgeAutoHideEnabled: false,
        edge_auto_hide_enabled: false,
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
    setSaveState("saving");
    const previousLanguage = settingValue(settings, "UILanguage", "ui_language", "auto");
    let shouldRender = false;
    try {
        do {
            saveQueued = false;
            const next = collectFormSettings();
            settings = await call("SaveSettings", next);
            syncAccessibilityFromSettings(settings);
            i18n = await call("LocaleBundle");
            applyI18n(i18n);
        } while (saveQueued);
        setSaveState("saved");
    } catch (error) {
        setSaveState("error");
        console.error("save settings failed", error);
    } finally {
        saving = false;
    }
    shouldRender = previousLanguage !== settingValue(settings, "UILanguage", "ui_language", "auto");
    if (shouldRender) render({preserveScroll: true});
}

function normalizeEdgeRevealMode(value) {
    return String(value || "").trim().toLowerCase() === "hover" ? "hover" : "click";
}

async function resetAccessibilitySettings() {
    settings = {...settings, UIScale: 100, ui_scale: 100, UIFontSize: 13, ui_font_size: 13};
    syncAccessibilityFromSettings(settings);
    render({preserveScroll: true});
    await persistFromForm();
    render({preserveScroll: true});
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

async function reloadSettingsViewState({preserveScroll = false} = {}) {
    const sequence = ++settingsLoadSequence;
    try {
        const state = await callWithTimeout("SettingsViewState", 5000);
        if (sequence !== settingsLoadSequence) return;
        settings = state.Settings || {};
        pathState = state.Paths || state.paths || await call("StoragePathState").catch(() => ({}));
        syncAccessibilityFromSettings(settings);
        i18n = state.I18N || state.i18n || {};
        render({preserveScroll});
        refreshSystemNotificationStatus();
    } catch {
        if (sequence !== settingsLoadSequence) return;
        render({preserveScroll});
        refreshSystemNotificationStatus();
    }
}

document.addEventListener("contextmenu", (event) => event.preventDefault());
watchThemeChanges((_themeID, reason) => {
    if (shouldRebuildSettingsForAppearanceChange(reason)) render({preserveScroll: true});
});
window.addEventListener("focus", () => {
    if (activeTab === "notifications") refreshSystemNotificationStatus();
});
window.addEventListener("shirashi-reload-settings", () => reloadSettingsViewState({preserveScroll: true}));
render();
reloadSettingsViewState();
