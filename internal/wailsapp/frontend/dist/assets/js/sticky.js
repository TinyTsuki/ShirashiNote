import {
    bindWindowResizeHandles,
    call,
    deadlineStatus,
    fmtDate,
    installFirstClickBridge,
    windowResizeHandlesMarkup,
} from "./api.js";
import {icon} from "./icons.js";
import {edgePeekMarkup, installEdgeAssist} from "./edge_assist.js";
import {applyI18n, t} from "./i18n.js";
import {bindMarkdownImagePreview, renderMarkdownBlock, renderMarkdownInline} from "./markdown.mjs";
import {applyStoredTheme, watchThemeChanges} from "./themes.js";
import {stickyContentModel} from "./view_state.mjs";
import {installWebErrorReporting} from "./weblog.js";

const todoID = Number(new URLSearchParams(location.search).get("id") || 0);
let todo = null;
let i18n = {};
let recurringTasks = [];

document.documentElement.classList.add("sticky-root");
installWebErrorReporting("sticky");
installFirstClickBridge(`sticky-${todoID}`);
installEdgeAssist(`sticky-${todoID}`);
bindMarkdownImagePreview(document);

function value(source, pascal, snake, fallback = "") {
    return source?.[pascal] ?? source?.[snake] ?? fallback;
}

function isDone() {
    return Boolean(value(todo, "Done", "done", false));
}

function render() {
    applyStoredTheme();
    applyI18n(i18n);
    const content = stickyContentModel(todo, t("todo.untitled", "未命名待办"));
    const status = deadlineStatus(todo || {}, t);
    const due = value(todo, "EndAt", "end_at") || value(todo, "DueAt", "due_at");
    const sourceID = Number(value(todo, "SourceRecurringID", "source_recurring_id", 0));
    const source = recurringTasks.find((item) => Number(item.ID ?? item.id) === sourceID);
    const holidayKey = String(value(todo, "SourceHolidayKey", "source_holiday_key", ""));
    const holidayDate = String(value(todo, "SourceHolidayDate", "source_holiday_date", ""));
    const holidayName = value(todo, "SourceHolidayName", "source_holiday_name", t("holiday.source", "节日订阅"));
    document.querySelector("#stickyApp").innerHTML = `
      <section class="window sticky-window window-capture-target ${isDone() ? "done" : ""}" data-window-capture-target>
        <header class="sticky-titlebar" data-window-drag-safe title="${t("sticky.drag_hint", "可拖动标题栏移动便签")}">
          <span class="sticky-brand">${icon("pin", 13)} <span class="sticky-caption markdown-inline">${renderMarkdownInline(content.title)}</span></span>
          <div class="sticky-controls">
            <button class="control-btn" data-sticky-action="edit" type="button" title="${t("todo.edit", "编辑")}">${icon("edit", 13)}</button>
            <button class="control-btn" data-sticky-action="close" type="button" title="${t("dialog.close", "关闭")}">${icon("close", 13)}</button>
          </div>
        </header>
        <div class="sticky-content ${content.titleOnly ? "title-only" : ""}">
          ${content.titleOnly
        ? `<div class="sticky-title-only markdown-inline">${renderMarkdownInline(content.body)}</div>`
        : `<div class="sticky-detail markdown-block">${renderMarkdownBlock(content.body)}</div>`}
        </div>
        <footer class="sticky-footer">
          <div class="sticky-meta">
            ${due ? `<span>${icon("calendar", 12)} ${fmtDate(due)}</span>` : ""}
            ${status ? `<span class="sticky-status ${status.kind}">${status.text}</span>` : ""}
            ${sourceID > 0 ? `<button class="todo-badge repeat sticky-source-tag" data-sticky-action="source" type="button">${icon("repeat", 12)} ${escapeHtml(source?.Title ?? source?.title ?? t("recurring.source", "循环任务"))}</button>` : ""}
            ${holidayKey && holidayDate ? `<button class="todo-badge holiday sticky-source-tag" data-sticky-action="holiday-source" type="button">${icon("gift", 12)} ${escapeHtml(holidayName)}</button>` : ""}
          </div>
          <button class="sticky-done-btn ${isDone() ? "done" : ""}" data-sticky-action="toggle" type="button">
            ${icon("check", 12)} ${isDone() ? t("todo.restore", "恢复") : t("todo.complete", "完成")}
          </button>
        </footer>
        ${windowResizeHandlesMarkup()}
        ${edgePeekMarkup()}
      </section>`;
    document.querySelectorAll("[data-sticky-action]").forEach((button) => {
        button.addEventListener("click", handleAction);
    });
    bindWindowResizeHandles(document, `sticky-${todoID}`);
}

async function refresh() {
    if (!todoID) return;
    try {
        todo = await call("GetTodo", todoID);
        render();
    } catch {
        await call("CloseTodoSticky", todoID);
    }
}

async function handleAction(event) {
    const action = event.currentTarget.dataset.stickyAction;
    if (action === "close") await call("CloseTodoSticky", todoID);
    if (action === "edit") await call("OpenEditor", todoID, 0);
    if (action === "source") await call("OpenMainRecurring", Number(value(todo, "SourceRecurringID", "source_recurring_id", 0)));
    if (action === "holiday-source") await call("OpenMainHoliday", String(value(todo, "SourceHolidayKey", "source_holiday_key", "")), String(value(todo, "SourceHolidayDate", "source_holiday_date", "")));
    if (action === "toggle") {
        if (isDone()) await call("ToggleDone", todoID, false);
        else if (!await call("ConfirmCompleteTodo", todoID)) return;
        await refresh();
    }
}

async function boot() {
    applyStoredTheme();
    try {
        const [locale, templates] = await Promise.all([call("LocaleBundle"), call("ListRecurringTasks")]);
        i18n = locale || {};
        recurringTasks = templates || [];
    } catch {
        i18n = {};
    }
    await refresh();
}

window.addEventListener("shirashi-todos-change", refresh);
window.addEventListener("shirashi-settings-change", boot);
window.addEventListener("keydown", (event) => {
    if (event.key === "Escape") call("CloseTodoSticky", todoID);
});
window.addEventListener("contextmenu", (event) => event.preventDefault());
watchThemeChanges(render);
boot();

function escapeHtml(value) {
    return String(value ?? "").replace(/[&<>"']/g, (ch) => ({"&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"}[ch]));
}
