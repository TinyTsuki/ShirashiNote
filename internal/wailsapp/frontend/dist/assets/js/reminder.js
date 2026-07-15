import {call, installFirstClickBridge, windowAction} from "./api.js";
import {icon} from "./icons.js";
import {applyStoredTheme, watchThemeChanges} from "./themes.js";
import {renderMarkdownInline} from "./markdown.mjs";

installFirstClickBridge("reminder");

function params() {
    const search = new URLSearchParams(location.search);
    return {
        title: search.get("title") || "Shirashi Reminder",
        body: search.get("body") || "",
        todoID: Number(search.get("todo") || 0),
    };
}

function escapeHtml(value) {
    return String(value ?? "").replace(/[&<>"']/g, (ch) => ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#39;",
    }[ch]));
}

function render() {
    const {title, body, todoID} = params();
    applyStoredTheme();
    document.querySelector("#reminderApp").innerHTML = `
    <section class="reminder-window">
      <article class="reminder-card">
        <div class="reminder-mark">${icon("bell", 18)}</div>
        <div class="reminder-copy">
          <strong class="markdown-inline">${renderMarkdownInline(title)}</strong>
          <span class="markdown-inline">${renderMarkdownInline(body)}</span>
        </div>
        <div class="reminder-actions">
          <button class="reminder-open" type="button" data-action="open-main" data-todo-id="${todoID}">查看待办</button>
          <button class="reminder-close" type="button" data-action="dismiss">知道啦</button>
        </div>
      </article>
    </section>
  `;
    document.querySelector("[data-action='open-main']")?.addEventListener("click", openMain);
    document.querySelector("[data-action='dismiss']")?.addEventListener("click", dismiss);
}

async function openMain(event) {
    const todoID = Number(event.currentTarget?.dataset?.todoId || 0);
    if (todoID > 0) await call("OpenMainTodo", todoID).catch(() => call("OpenMain").catch(() => {}));
    else await call("OpenMain").catch(() => {});
    await windowAction("Close").catch(() => {});
}

async function dismiss(event) {
    event.preventDefault();
    event.stopPropagation();
    await windowAction("Close").catch(() => {});
}

document.addEventListener("contextmenu", (event) => event.preventDefault());
document.addEventListener("keydown", (event) => {
    if (event.key === "Escape") {
        void windowAction("Close");
    }
});
watchThemeChanges(render);
render();
