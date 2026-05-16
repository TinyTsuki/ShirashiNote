import {call, callWithTimeout, deadlineStatus, fmtDate, installFirstClickBridge, priorityName} from "./api.js";
import {icon} from "./icons.js";
import {applyI18n, langOptions, t} from "./i18n.js";
import {applyStoredTheme, currentThemeId, setThemeId, themes, watchThemeChanges} from "./themes.js";
import {installWebErrorReporting} from "./weblog.js";

window.__shirashiBootStarted = true;
installWebErrorReporting("main");
installFirstClickBridge("main");

const state = {
    todos: [],
    settings: {},
    settingsDraft: null,
    i18n: {},
    active: "all",
    themeId: currentThemeId(),
    holidays: [
        ["spring_festival", "Spring Festival", "holiday", true],
        ["qingming", "Qingming", "holiday", true],
        ["mid_autumn", "Mid-Autumn Festival", "holiday", true],
        ["lichun", "Start of Spring", "solar", true],
        ["jingzhe", "Awakening of Insects", "solar", false],
        ["dongzhi", "Winter Solstice", "solar", true],
    ],
};

const navTop = [
    ["all", "All todos", "list"],
    ["today", "Today", "calendar"],
    ["upcoming", "Next 7 days", "calendar"],
    ["done", "Completed", "clock"],
    ["holidays", "Subscriptions", "gift"],
];

const navBottom = [
    ["float", "Overlay", "layout"],
    ["themes", "Themes", "palette"],
    ["settings", "Settings", "settings"],
];

function render(options = {}) {
    const scroll = document.querySelector(".scroll-area");
    const scrollTop = options.preserveScroll ? (scroll?.scrollTop || 0) : 0;
    applyStoredTheme();
    applyI18n(state.i18n);
    state.themeId = currentThemeId();
    document.querySelector("#app").innerHTML = `
    <section class="window main-window">
      ${titlebar()}
      <div class="body-grid">
        <aside class="sidebar">
          <button class="create-btn" data-action="new">${icon("plus", 20)} ${t("main.add_todo", "New todo")}</button>
          <div class="sidebar-scroll">
            <nav class="nav">${navTop.map(navButton).join("")}</nav>
            <nav class="nav nav-bottom">${navBottom.map(navButton).join("")}</nav>
          </div>
        </aside>
        <section class="content">
          <header class="content-head">
            <h1 class="page-title">${pageTitle()}</h1>
            <div class="head-actions">${headActions()}</div>
          </header>
          <div class="scroll-area">${activeView()}</div>
        </section>
      </div>
      <div class="resize-edge resize-edge-right"></div>
    </section>
  `;
    bindEvents();
    if (options.preserveScroll) {
        const nextScroll = document.querySelector(".scroll-area");
        if (nextScroll) nextScroll.scrollTop = scrollTop;
    }
}

function titlebar() {
    return `<header class="titlebar">
    <div class="brand"><span class="brand-mark">${icon("archive", 11)}</span><span class="brand-text">SHIRASHI</span></div>
    <div class="titlebar-title">${t("app.title", "ShirashiNote")}</div>
    <div class="window-controls">
      <button class="control-btn" data-main-window="minimise" title="${t("window.minimise", "Minimise")}">${icon("minimize", 12)}</button>
      <button class="control-btn" data-main-window="maximise" title="${t("window.maximise", "Maximise")}">${icon("maximize", 12)}</button>
      <button class="control-btn close" data-main-window="close" data-skip-activate="true" title="${t("window.close", "Close")}">${icon("close", 12)}</button>
    </div>
  </header>`;
}

function pageTitle() {
    return {
        all: t("main.nav.all", "All todos"),
        today: t("main.nav.today", "Today"),
        upcoming: t("main.nav.upcoming", "Next 7 days"),
        done: t("main.nav.done", "Completed"),
        holidays: t("main.nav.holidays", "Subscriptions"),
        themes: t("main.nav.themes", "Themes"),
        settings: t("main.nav.settings", "Settings"),
    }[state.active] || t("main.nav.all", "All todos");
}

function navButton([id, label, iconName]) {
    return `<button class="nav-btn ${state.active === id ? "active" : ""}" data-nav="${id}">${icon(iconName, 16)} ${t(`main.nav.${id}`, label)}</button>`;
}

function headActions() {
    if (state.active === "themes") return `<button class="outline-btn" data-action="custom-theme">${icon("plus", 14)} ${t("theme.custom", "Custom theme")}</button>`;
    if (state.active === "all") return `<button class="text-btn" data-action="export">${t("nav.export", "Export")}</button><button class="text-btn" data-action="import">${t("nav.import", "Import")}</button>`;
    if (state.active === "settings") return settingActionButtons();
    return "";
}

function activeView() {
    if (state.active === "themes") return themeView();
    if (state.active === "holidays") return holidayView();
    if (state.active === "settings") return settingsView();
    return listView();
}

function filteredTodos() {
    if (state.active === "done") return state.todos.filter((todo) => todo.Done);
    if (state.active === "today") return state.todos.filter((todo) => {
        if (todo.Done) return false;
        const span = scheduleSpan(todo);
        return span.hasDate && span.startDay <= 0 && span.endDay >= 0;
    });
    if (state.active === "upcoming") return state.todos.filter((todo) => {
        if (todo.Done) return false;
        const span = scheduleSpan(todo);
        return span.hasDate && span.endDay >= 0 && span.startDay <= 7;
    });
    return state.todos.filter((todo) => !todo.Done);
}

function scheduleSpan(todo) {
    const now = new Date();
    const today = new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime();
    const due = dayValue(todo.DueAt);
    const end = dayValue(todo.EndAt);
    if (due === null && end === null) return {hasDate: false, startDay: 9999, endDay: 9999};
    const start = due ?? end;
    const finish = end ?? due;
    return {
        hasDate: true,
        startDay: Math.round((start - today) / 86400000),
        endDay: Math.round((finish - today) / 86400000),
    };
}

function dayValue(value) {
    if (!value) return null;
    const d = new Date(value);
    if (Number.isNaN(d.getTime())) return null;
    return new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
}

function listView() {
    const rows = filteredTodos();
    if (!rows.length) {
        return `<div class="empty-state">${icon("archive", 64)}<strong>${t("main.empty.title", "No todos yet")}</strong><span>${t("main.empty.hint", "Use the new todo button to start recording tasks.")}</span></div>`;
    }
    const grouped = new Map();
    rows.forEach((todo) => {
        const label = groupTitle(todo);
        if (!grouped.has(label)) grouped.set(label, []);
        grouped.get(label).push(todo);
    });
    return Array.from(grouped.entries()).map(([label, todos]) => `
    <section class="timeline-group">
      <h2 class="group-label">${label}</h2>
      <div class="todo-list">${todos.map(todoCard).join("")}</div>
    </section>
  `).join("");
}

function groupTitle(todo) {
    const value = todo.EndAt || todo.DueAt;
    if (!value) return t("todo.no_date", "No date");
    const d = new Date(value);
    if (Number.isNaN(d.getTime())) return t("todo.no_date", "No date");
    const today = new Date();
    const start = new Date(today.getFullYear(), today.getMonth(), today.getDate()).getTime();
    const day = new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
    const delta = Math.round((day - start) / 86400000);
    if (delta === 0) return t("date.today", "Today");
    if (delta === 1) return t("date.tomorrow", "Tomorrow");
    if (delta === -1) return t("date.yesterday", "Yesterday");
    return d.toLocaleDateString(langCode(), {month: "short", day: "numeric"});
}

function todoCard(todo) {
    const status = deadlineStatus(todo, t);
    const style = `--item-color:${todo.ItemColor || "#0d9488"};${todo.ListBgColor ? `background:${todo.ListBgColor};` : ""}`;
    return `<article class="todo-card ${todo.Done ? "done" : ""}" style="${style}">
    <div class="todo-main">
      <button class="check-btn ${todo.Done ? "done" : ""}" data-action="toggle" data-id="${todo.ID}" title="${todo.Done ? t("todo.restore", "Restore") : t("todo.complete", "Complete")}">${icon(todo.Done ? "check" : "circle", 18)}</button>
      <div class="todo-copy">
        <div class="todo-title"><strong>${escapeHtml(todo.Title)}</strong>${priorityBadge(todo.Priority)}</div>
        <div class="todo-detail">${escapeHtml(todo.Detail || scheduleText(todo))}</div>
      </div>
    </div>
    <div class="todo-tools">
      ${status ? `<span class="deadline ${status.kind === "overdue" ? "overdue" : ""}" title="${escapeHtml(status.text)}">${status.kind === "overdue" ? icon("warn", 15) : escapeHtml(status.text)}</span>` : ""}
      <button class="icon-only" data-action="edit" data-id="${todo.ID}" title="${t("todo.edit", "Edit")}">${icon("edit", 15)}</button>
      <button class="icon-only" data-action="delete" data-id="${todo.ID}" title="${t("todo.delete", "Delete")}">${icon("trash", 15)}</button>
    </div>
  </article>`;
}

function scheduleText(todo) {
    if (todo.DueAt && todo.EndAt) return `${fmtDate(todo.DueAt, todo.AllDay, langCode())} - ${fmtDate(todo.EndAt, todo.AllDay, langCode())}`;
    if (todo.EndAt) return `${t("todo.ends", "Ends")} ${fmtDate(todo.EndAt, todo.AllDay, langCode())}`;
    if (todo.DueAt) return `${t("todo.starts", "Starts")} ${fmtDate(todo.DueAt, todo.AllDay, langCode())}`;
    return t("todo.no_date", "No date");
}

function priorityBadge(priority) {
    if (Number(priority) < 2) return "";
    return `<span class="deadline">${priorityName(priority)}</span>`;
}

function themeView() {
    return `<section class="panel">
    <div class="section-title">${t("theme.library", "Theme library")}</div>
    <div class="theme-grid">
      ${Object.values(themes).map((theme) => `<button class="theme-card ${state.themeId === theme.id ? "active" : ""}" data-theme="${theme.id}" style="--theme-bg:${theme.bg};--theme-text:${theme.text};--theme-accent:${theme.accent}">
        <span class="theme-dot">${icon(theme.dark ? "moon" : "sun", 18)}</span>
        <span><span class="theme-name">${theme.name}</span><span class="theme-accent">ACCENT: ${theme.accent}</span></span>
      </button>`).join("")}
    </div>
  </section>`;
}

function holidayView() {
    const section = (type, title, iconName) => `<section class="sub-section">
    <h2 class="section-title">${icon(iconName, 18)} ${title}</h2>
    <div class="subscription-grid">
      ${state.holidays.filter((h) => h[2] === type).map((h) => `<div class="sub-card"><strong>${t(`holiday.name.${h[0]}`, h[1])}</strong><button class="switch ${h[3] ? "on" : ""}" data-holiday="${h[0]}"><span></span></button></div>`).join("")}
    </div>
  </section>`;
    return `<section class="panel">${section("holiday", t("holiday.traditional", "Traditional and public holidays"), "gift")}${section("solar", t("holiday.solar_terms", "Solar terms"), "sun")}</section>`;
}

function settingsView() {
    const st = ensureSettingsDraft();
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
    return `<section class="panel">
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
      <div class="setting-line muted-title" style="font-size:12px;padding-top:0"><span>${t("settings.overlay_limit_hint", "0 = all open tasks; positive = max count.")}</span></div>
    </div>
  </section>`;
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

function ensureSettingsDraft() {
    if (!state.settingsDraft) state.settingsDraft = cloneSettings(state.settings);
    return state.settingsDraft;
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

function updateSettingsDraftFromForm() {
    const base = ensureSettingsDraft();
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
    state.settingsDraft = {
        ...base,
        Autostart: Boolean(document.querySelector("#autostart")?.checked),
        NotifyDesktop: Boolean(document.querySelector("#notify")?.checked),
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
    return state.settingsDraft;
}

function bindEvents() {
    document.querySelectorAll("[data-main-window]").forEach((btn) => {
        btn.addEventListener("click", handleMainWindowAction);
        btn.addEventListener("shirashi-direct-click", handleMainWindowAction);
    });
    document.querySelectorAll("[data-nav]").forEach((btn) => btn.addEventListener("click", () => {
        const id = btn.dataset.nav;
        if (id === "float") return call("OpenTaskDock");
        state.active = id;
        if (id === "settings") state.settingsDraft = cloneSettings(state.settings);
        render();
    }));
    document.querySelectorAll("[data-theme]").forEach((btn) => btn.addEventListener("click", () => {
        state.themeId = btn.dataset.theme;
        setThemeId(state.themeId);
        render();
    }));
    document.querySelectorAll("[data-holiday]").forEach((btn) => btn.addEventListener("click", () => {
        const item = state.holidays.find((h) => h[0] === btn.dataset.holiday);
        item[3] = !item[3];
        render();
    }));
    document.querySelectorAll("[data-action]").forEach((el) => el.addEventListener("click", handleAction));
    document.querySelector("#autostart")?.addEventListener("change", updateSettingsDraftFromForm);
    document.querySelector("#notify")?.addEventListener("change", updateSettingsDraftFromForm);
    document.querySelector("#uiLanguage")?.addEventListener("change", updateSettingsDraftFromForm);
    document.querySelector("#closeAction")?.addEventListener("change", updateSettingsDraftFromForm);
    document.querySelector("#logLevel")?.addEventListener("change", updateSettingsDraftFromForm);
    document.querySelector("#windowMode")?.addEventListener("change", updateSettingsDraftFromForm);
    document.querySelector("#overlayListLimit")?.addEventListener("change", updateSettingsDraftFromForm);
    document.querySelector("#overlayThroughButtonEnabled")?.addEventListener("change", updateSettingsDraftFromForm);
    document.querySelectorAll("[data-settings-action]").forEach((btn) => btn.addEventListener("click", handleSettingsAction));
    document.querySelectorAll(".range-line input").forEach((input) => input.addEventListener("input", () => {
        const label = input.parentElement?.querySelector("strong");
        if (label) label.textContent = `${Math.round((Number(input.value) / 255) * 100)}%`;
        updateSettingsDraftFromForm();
    }));
    document.querySelector(".titlebar")?.addEventListener("dblclick", (event) => {
        if (event.target.closest("button")) return;
        toggleMainMaximise();
    });
}

async function handleSettingsAction(event) {
    const action = event.currentTarget.dataset.settingsAction;
    if (action === "cancel") {
        state.settingsDraft = cloneSettings(state.settings);
        render({preserveScroll: true});
        return;
    }
    if (action === "reset") {
        state.settingsDraft = {...ensureSettingsDraft(), ...visibleSettingsDefaults()};
        render({preserveScroll: true});
        return;
    }
    if (action === "save") {
        await saveSettings();
        render({preserveScroll: true});
    }
}

async function handleMainWindowAction(event) {
    event.preventDefault?.();
    const action = event.currentTarget.dataset.mainWindow;
    if (action === "minimise") await call("MinimiseMain");
    if (action === "maximise") await toggleMainMaximise();
    if (action === "close") {
        let result = "ask";
        try {
            result = await call("HandleMainClose");
        } catch (err) {
            showToast(t("app.action_failed", "Action failed"));
            return;
        }
        if (result === "ask") showCloseChoice();
    }
}

function renderBoot(message = t("app.loading", "Loading…")) {
    applyStoredTheme();
    document.querySelector("#app").innerHTML = `
    <section class="window main-window boot-window">
      ${titlebar()}
      <div class="boot-state">
        <div class="boot-mark">${icon("archive", 34)}</div>
        <strong>${escapeHtml(message)}</strong>
      </div>
    </section>
  `;
    bindBootControls();
}

function renderBootError(err) {
    applyStoredTheme();
    const message = err?.message || String(err || "Unknown error");
    call("LogWebError", "main", `boot load failed: ${message}`, err?.stack || "").catch(() => {
    });
    document.querySelector("#app").innerHTML = `
    <section class="window main-window boot-window">
      ${titlebar()}
      <div class="boot-state error">
        <div class="boot-mark">${icon("warn", 34)}</div>
        <strong>${t("app.load_failed", "Load failed")}</strong>
        <span>${escapeHtml(message)}</span>
        <button class="outline-btn" data-boot-retry data-no-activate="true">${t("app.retry", "Retry")}</button>
      </div>
    </section>
  `;
    bindBootControls();
    const retry = (event) => {
        event?.preventDefault?.();
        event?.stopPropagation?.();
        call("LogWebError", "main", "boot retry clicked", "").catch(() => {
        });
        location.reload();
    };
    const retryButton = document.querySelector("[data-boot-retry]");
    retryButton?.addEventListener("pointerdown", retry, true);
    retryButton?.addEventListener("click", retry);
}

function bindBootControls() {
    document.querySelectorAll("[data-main-window]").forEach((btn) => {
        btn.addEventListener("click", handleMainWindowAction);
        btn.addEventListener("shirashi-direct-click", handleMainWindowAction);
    });
}

async function toggleMainMaximise() {
    const maximized = await call("ToggleMaximiseMain");
    document.querySelector(".main-window")?.classList.toggle("maximized", Boolean(maximized));
    await call("RefreshWindowHitArea", "main");
}

function showCloseChoice() {
    const remembered = Boolean(state.settings?.CloseRemember || state.settings?.close_remember);
    const action = settingValue(state.settings, "CloseAction", "close_action", "ask");
    if (remembered && action === "tray") {
        call("HideMain");
        return;
    }
    if (remembered && action === "quit") {
        call("QuitApp");
        return;
    }
    if (document.querySelector(".close-choice")) return;
    const layer = document.createElement("div");
    layer.className = "close-choice";
    layer.innerHTML = `
    <div class="close-dialog">
      <strong>${t("close.title", "Close Shirashi?")}</strong>
      <p>${t("close.message", "Exit the app, or minimise it to the tray and keep receiving reminders.")}</p>
      <label class="remember-choice"><input class="check-input" type="checkbox" id="rememberCloseChoice"/>${t("close.remember", "Remember my choice")}</label>
      <div class="close-dialog-actions">
        <button class="cancel-btn" data-close-choice="cancel" type="button">${t("settings.cancel", "Cancel")}</button>
        <button class="outline-btn" data-close-choice="tray" data-skip-activate="true" type="button">${t("close.tray", "Minimise to tray")}</button>
        <button class="danger-btn" data-close-choice="quit" data-skip-activate="true" type="button">${t("close.quit", "Exit app")}</button>
      </div>
    </div>
  `;
    document.body.appendChild(layer);
    const choose = async (nextAction) => {
        const remember = Boolean(layer.querySelector("#rememberCloseChoice")?.checked);
        layer.remove();
        try {
            state.settings = await call("ApplyMainCloseChoice", nextAction, remember);
        } catch (err) {
            if (nextAction === "tray") await call("HideMain");
            if (nextAction === "quit") await call("QuitApp");
        }
    };
    layer.querySelector("[data-close-choice='cancel']").addEventListener("click", () => layer.remove());
    layer.querySelector("[data-close-choice='tray']").addEventListener("click", () => choose("tray"));
    layer.querySelector("[data-close-choice='quit']").addEventListener("click", () => choose("quit"));
    layer.addEventListener("click", (event) => {
        if (event.target === layer) layer.remove();
    });
}

async function handleAction(event) {
    const action = event.currentTarget.dataset.action;
    const id = Number(event.currentTarget.dataset.id || 0);
    if (action === "new") await call("OpenEditor", 0);
    if (action === "toggle") {
        const todo = state.todos.find((item) => item.ID === id);
        const wasDone = Boolean(todo?.Done);
        await call("ToggleDone", id, !wasDone);
        showToast(wasDone ? t("todo.restore_toast", "Todo restored") : t("todo.done_toast", "Todo completed"));
        await load();
    }
    if (action === "edit") await call("OpenEditor", id);
    if (action === "delete") {
        const ok = await showConfirm(t("todo.delete_title", "Delete todo?"), t("todo.delete_message", "This todo will be removed from the current list."));
        if (ok) {
            await call("DeleteTodo", id);
            showToast(t("todo.delete_toast", "Todo deleted"));
            await load();
        }
    }
    if (action === "export") await call("ExportBackup");
    if (action === "import") await call("ImportBackup").then(applyState);
    if (action === "custom-theme") showToast(t("theme.custom_pending", "Custom theme packs will be available later."));
}

function showToast(message) {
    let toast = document.querySelector(".app-toast");
    if (!toast) {
        toast = document.createElement("div");
        toast.className = "app-toast";
        document.body.appendChild(toast);
    }
    toast.textContent = message;
    toast.classList.add("show");
    clearTimeout(showToast.timer);
    showToast.timer = setTimeout(() => toast.classList.remove("show"), 1600);
}

function showConfirm(title, message) {
    return new Promise((resolve) => {
        const layer = document.createElement("div");
        layer.className = "confirm-choice";
        layer.innerHTML = `
      <div class="confirm-dialog">
        <strong>${escapeHtml(title)}</strong>
        <p>${escapeHtml(message)}</p>
        <div class="close-dialog-actions">
          <button class="cancel-btn" data-confirm="cancel" type="button">${t("settings.cancel", "Cancel")}</button>
          <button class="danger-btn" data-confirm="ok" type="button">${t("todo.delete", "Delete")}</button>
        </div>
      </div>
    `;
        document.body.appendChild(layer);
        const done = (value) => {
            layer.remove();
            resolve(value);
        };
        layer.querySelector("[data-confirm='cancel']").addEventListener("click", () => done(false));
        layer.querySelector("[data-confirm='ok']").addEventListener("click", () => done(true));
        layer.addEventListener("click", (event) => {
            if (event.target === layer) done(false);
        });
    });
}

async function saveSettings() {
    const draft = updateSettingsDraftFromForm();
    state.settings = await call("SaveSettings", {
        ...state.settings,
        ...draft,
    });
    const fresh = await call("State");
    state.i18n = fresh.I18N || fresh.i18n || state.i18n;
    state.settings = fresh.Settings || state.settings;
    state.settingsDraft = cloneSettings(state.settings);
}

function applyState(next, options = {}) {
    state.todos = next.Todos || next.todos || [];
    state.settings = next.Settings || {};
    state.i18n = next.I18N || next.i18n || {};
    if (!options.keepSettingsDraft) state.settingsDraft = cloneSettings(state.settings);
    render({preserveScroll: options.preserveScroll});
}

async function load(options = {}) {
    applyState(await callWithTimeout("State", 9000), options);
    call("RefreshWindowHitArea", "main").catch(() => {
    });
}

function langCode() {
    const value = settingValue(state.settings, "UILanguage", "ui_language", "auto");
    if (value === "zh") return "zh-CN";
    if (value === "en") return "en-US";
    return navigator.language || "en-US";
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
window.addEventListener("focus", () => {
    if (state.active === "settings") return;
    load({preserveScroll: true}).catch(() => {
    });
});
watchThemeChanges(() => render());
renderBoot();
load().catch(renderBootError);
