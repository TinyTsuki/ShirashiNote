import {
    bindWindowResizeHandles,
    call,
    deadlineStatus,
    fmtDate,
    installFirstClickBridge,
    windowResizeHandlesMarkup,
} from "./api.js";
import {icon} from "./icons.js";
import {applyI18n, t} from "./i18n.js";
import {renderMarkdownBlock, renderMarkdownInline} from "./markdown.mjs";
import {applyStoredTheme, watchThemeChanges} from "./themes.js";
import {installWebErrorReporting} from "./weblog.js";

const todoID = Number(new URLSearchParams(location.search).get("id") || 0);
let todo = null;
let i18n = {};

document.documentElement.classList.add("sticky-root");
installWebErrorReporting("sticky");
installFirstClickBridge(`sticky-${todoID}`);

function value(source, pascal, snake, fallback = "") {
    return source?.[pascal] ?? source?.[snake] ?? fallback;
}

function isDone() {
    return Boolean(value(todo, "Done", "done", false));
}

function render() {
    applyStoredTheme();
    applyI18n(i18n);
    const title = String(value(todo, "Title", "title", "")).trim();
    const detail = String(value(todo, "Detail", "detail", "")).trim();
    const status = deadlineStatus(todo || {}, t);
    const due = value(todo, "EndAt", "end_at") || value(todo, "DueAt", "due_at");
    document.querySelector("#stickyApp").innerHTML = `
      <section class="sticky-window ${isDone() ? "done" : ""}">
        <header class="sticky-titlebar" title="${t("sticky.drag_hint", "可拖动标题栏移动便签")}">
          <span class="sticky-brand">${icon("pin", 13)} ${t("sticky.window_title", "待办便签")}</span>
          <div class="sticky-controls">
            <button class="control-btn" data-sticky-action="edit" type="button" title="${t("todo.edit", "编辑")}">${icon("edit", 13)}</button>
            <button class="control-btn" data-sticky-action="close" type="button" title="${t("dialog.close", "关闭")}">${icon("close", 13)}</button>
          </div>
        </header>
        <div class="sticky-content">
          <div class="sticky-heading markdown-inline">${title ? renderMarkdownInline(title) : t("todo.untitled", "未命名待办")}</div>
          ${detail ? `<div class="sticky-detail markdown-block">${renderMarkdownBlock(detail)}</div>` : ""}
        </div>
        <footer class="sticky-footer">
          <div class="sticky-meta">
            ${due ? `<span>${icon("calendar", 12)} ${fmtDate(due)}</span>` : ""}
            ${status ? `<span class="sticky-status ${status.kind}">${status.text}</span>` : ""}
          </div>
          <button class="sticky-done-btn ${isDone() ? "done" : ""}" data-sticky-action="toggle" type="button">
            ${isDone() ? "✓ " + t("todo.restore", "恢复") : icon("circle", 12) + " " + t("todo.complete", "完成")}
          </button>
        </footer>
        ${windowResizeHandlesMarkup()}
      </section>`;
    document.querySelectorAll("[data-sticky-action]").forEach((button) => {
        button.addEventListener("click", handleAction);
    });
    bindWindowResizeHandles(document);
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
    if (action === "toggle") {
        if (isDone()) await call("ToggleDone", todoID, false);
        else if (!await call("ConfirmCompleteTodo", todoID)) return;
        await refresh();
    }
}

async function boot() {
    applyStoredTheme();
    try {
        const state = await call("State");
        i18n = state?.I18N ?? state?.i18n ?? {};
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
