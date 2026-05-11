import {
    blankTodo,
    call,
    callWithTimeout,
    dateInputToLocal,
    installFirstClickBridge,
    priorityName,
    toLocalInput,
    windowAction
} from "./api.js";
import {icon} from "./icons.js";
import {applyI18n, t} from "./i18n.js";
import {applyStoredTheme, watchThemeChanges} from "./themes.js";
import {installWebErrorReporting} from "./weblog.js";

installWebErrorReporting("editor");
installFirstClickBridge("editor");

const panels = new Set();
let todo = blankTodo();
let i18n = {};

function editorIdFromURL() {
    return Number(new URLSearchParams(location.search).get("id") || 0);
}

function renderBootEditor() {
    applyStoredTheme();
    applyI18n(i18n);
    document.querySelector("#editorApp").innerHTML = `
    <section class="window editor-window">
      <header class="titlebar">
        <div class="brand"><span class="brand-mark">${icon("archive", 11)}</span><span class="brand-text">SHIRASHI</span></div>
        <div class="titlebar-title">${t("editor.window_title", "Todo editor")}</div>
        <div class="window-controls">
          <button class="control-btn" data-window="Minimise" type="button" title="${t("window.minimise", "Minimise")}">${icon("minimize", 12)}</button>
          <button class="control-btn close" data-window="Close" type="button" title="${t("window.close", "Close")}">${icon("close", 12)}</button>
        </div>
      </header>
      <div class="editor-body editor-scroll boot-state"><strong>${escapeHtml(t("app.loading", "Loading…"))}</strong></div>
    </section>
  `;
    document.querySelectorAll("[data-window]").forEach((btn) => btn.addEventListener("click", () => windowAction(btn.dataset.window)));
}

function render() {
    applyStoredTheme();
    applyI18n(i18n);
    document.querySelector("#editorApp").innerHTML = `
    <section class="window editor-window">
      ${titlebar()}
      <form class="editor-modal editor-standalone" id="editorForm">
        <div class="editor-body editor-scroll">
          <input class="title-input" id="title" maxlength="120" required placeholder="${t("editor.title_ph", "What to do")}" value="${escapeAttr(todo.Title)}" />
          <textarea class="detail-input" id="detail" placeholder="${t("editor.detail_ph", "Notes (optional)")}">${escapeHtml(todo.Detail || "")}</textarea>
          <div class="quick-tools">
            ${toolButton("date", "calendar", t("editor.date_range", "Date range"))}
            ${toolButton("notice", "bell", t("editor.remind", "Reminder"))}
            ${toolButton("priority", "flag", t("editor.priority", "Priority"))}
            ${toolButton("color", "palette", t("editor.color", "Color"))}
          </div>
          <div class="editor-panels">${Array.from(panels).map(panelMarkup).join("")}</div>
        </div>
        <footer class="editor-actions">
          <button type="button" class="cancel-btn" data-action="close">${t("editor.cancel", "Cancel")}</button>
          <button type="submit" class="primary-btn">${todo.ID ? t("editor.save_task", "Save task") : t("editor.create_task", "Create task")}</button>
        </footer>
      </form>
    </section>
  `;
    bindEvents();
    call("RefreshWindowHitArea", "editor").catch(() => {
    });
}

function titlebar() {
    return `<header class="titlebar">
    <div class="brand"><span class="brand-mark">${icon("archive", 11)}</span><span class="brand-text">SHIRASHI</span></div>
    <div class="titlebar-title">${todo.ID ? t("editor.edit_title", "Edit todo") : t("editor.new_title", "New todo")}</div>
    <div class="window-controls">
      <button class="control-btn" data-window="Minimise" type="button" title="${t("window.minimise", "Minimise")}">${icon("minimize", 12)}</button>
      <button class="control-btn close" data-window="Close" type="button" title="${t("window.close", "Close")}">${icon("close", 12)}</button>
    </div>
  </header>`;
}

function toolButton(panel, iconName, title) {
    return `<button type="button" class="tool-chip ${panels.has(panel) ? "active" : ""}" data-panel="${panel}" title="${title}">${icon(iconName, 18)}</button>`;
}

function panelMarkup(panel) {
    if (panel === "date") return `<div class="editor-panel">
    <div class="panel-caption">${icon("calendar", 12)} ${t("editor.date_range_settings", "Date range")}</div>
    <div class="date-grid">
      <label class="field"><span>${t("editor.start_time", "Starts")}</span><input id="dueAt" type="date" lang="en-CA" placeholder="yyyy-mm-dd" value="${toLocalInput(todo.DueAt, true)}"/></label>
      <label class="field"><span>${t("editor.end_time", "Ends")}</span><input id="endAt" type="date" lang="en-CA" placeholder="yyyy-mm-dd" value="${toLocalInput(todo.EndAt, true)}"/></label>
    </div>
  </div>`;
    if (panel === "notice") return `<div class="editor-panel">
    <div class="panel-caption">${icon("bell", 12)} ${t("editor.remind", "Reminder")}</div>
    <div class="notice-line">${t("editor.remind_at", "At")}<select id="reminderKind">
      <option value="before_start">${t("editor.remind.before_start", "Before start")}</option>
      <option value="after_start">${t("editor.remind.after_start", "After start")}</option>
      <option value="before_end">${t("editor.remind.before_end", "Before end")}</option>
      <option value="after_end">${t("editor.remind.after_end", "After end")}</option>
    </select><input id="reminderOffset" type="number" min="0" max="10080" value="${todo.ReminderOffsetMins || 15}"/><select id="reminderUnit"><option value="mins">${t("time.minutes", "minutes")}</option><option value="hours">${t("time.hours", "hours")}</option><option value="days">${t("time.days", "days")}</option></select><span>${t("editor.remind_send", "send reminder")}</span></div>
  </div>`;
    if (panel === "priority") return `<div class="editor-panel">
    <div class="panel-caption">${icon("flag", 12)} ${t("editor.priority", "Priority")}</div>
    <div class="priority-row">${[0, 1, 2, 3].map((p) => `<button type="button" class="priority-btn ${Number(todo.Priority) === p ? "active" : ""}" data-priority="${p}">${priorityName(p)}</button>`).join("")}</div>
  </div>`;
    if (panel === "color") return `<div class="editor-panel">
    <div class="panel-caption">${icon("palette", 12)} ${t("editor.color", "Color")}</div>
    <div class="color-row">${["#0d9488", "#6366f1", "#f59e0b", "#e11d48", "#a855f7"].map((c) => `<button type="button" class="color-dot ${todo.ItemColor === c ? "active" : ""}" data-color="${c}" style="--color:${c}"></button>`).join("")}</div>
  </div>`;
    return "";
}

function bindEvents() {
    document.querySelectorAll("[data-window]").forEach((btn) => btn.addEventListener("click", () => windowAction(btn.dataset.window)));
    document.querySelectorAll("[data-panel]").forEach((btn) => btn.addEventListener("click", () => {
        syncFields();
        if (panels.has(btn.dataset.panel)) panels.delete(btn.dataset.panel);
        else panels.add(btn.dataset.panel);
        render();
    }));
    document.querySelectorAll("[data-priority]").forEach((btn) => btn.addEventListener("click", () => {
        todo.Priority = Number(btn.dataset.priority);
        render();
    }));
    document.querySelectorAll("[data-color]").forEach((btn) => btn.addEventListener("click", () => {
        todo.ItemColor = btn.dataset.color;
        render();
    }));
    document.querySelector("#reminderKind") && (document.querySelector("#reminderKind").value = todo.ReminderKind || "before_start");
    document.querySelector("#editorForm").addEventListener("submit", save);
    document.querySelector("[data-action='close']").addEventListener("click", () => windowAction("Close"));
}

function syncFields() {
    todo.Title = document.querySelector("#title")?.value || "";
    todo.Detail = document.querySelector("#detail")?.value || "";
    const due = document.querySelector("#dueAt")?.value;
    const end = document.querySelector("#endAt")?.value;
    const kind = document.querySelector("#reminderKind")?.value;
    const offset = document.querySelector("#reminderOffset")?.value;
    if (due !== undefined) todo.DueAt = dateInputToLocal(due);
    if (end !== undefined) todo.EndAt = dateInputToLocal(end);
    if (kind !== undefined) todo.ReminderKind = kind;
    if (offset !== undefined) todo.ReminderOffsetMins = Number(offset || 0);
}

async function save(event) {
    event.preventDefault();
    syncFields();
    await call("SaveTodo", todo);
    await windowAction("Close");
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

function escapeAttr(value) {
    return escapeHtml(value).replace(/`/g, "&#96;");
}

async function bootstrapEditor() {
    const state = await callWithTimeout("State", 12000);
    i18n = state.I18N || state.i18n || {};
    applyI18n(i18n);
    const id = editorIdFromURL();
    todo = blankTodo();
    panels.clear();
    if (id > 0) {
        const next = await callWithTimeout("GetTodo", 12000, id);
        todo = {...todo, ...next};
        if (todo.DueAt || todo.EndAt) panels.add("date");
        if (todo.ReminderKind && todo.ReminderKind !== "none") panels.add("notice");
        panels.add("priority");
    }
    render();
}

document.addEventListener("contextmenu", (event) => event.preventDefault());
watchThemeChanges(() => {
    if (document.querySelector("#editorForm")) render();
    else renderBootEditor();
});

renderBootEditor();
bootstrapEditor().catch(() => renderBootEditor());
