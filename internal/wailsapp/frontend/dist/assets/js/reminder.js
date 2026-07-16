import {bindWindowSurface, call, installFirstClickBridge, windowAction} from "./api.js";
import {icon} from "./icons.js";
import {applyI18n, t} from "./i18n.js";
import {renderMarkdownInline} from "./markdown.mjs";
import {reminderCountdown} from "./reminder_timer.mjs";
import {applyStoredTheme, watchThemeChanges} from "./themes.js";

const AUTO_CLOSE_MS = 15000;
const payload = readParams();
let i18n = {};
let deadline = Date.now() + AUTO_CLOSE_MS;
let pausedAt = 0;
let closed = false;

installFirstClickBridge("reminder");

function readParams() {
    const search = new URLSearchParams(location.search);
    return {
        title: search.get("title") || "Shirashi Reminder",
        body: search.get("body") || "",
        todoID: Number(search.get("todo") || 0),
    };
}

function render() {
    applyStoredTheme();
    applyI18n(i18n);
    const timeText = new Intl.DateTimeFormat(undefined, {hour: "2-digit", minute: "2-digit"}).format(new Date());
    document.querySelector("#reminderApp").innerHTML = `
        <article class="reminder-card window-capture-target" data-window-capture-target>
          <div class="reminder-progress" aria-hidden="true"><span></span></div>
          <header class="reminder-head">
            <div class="reminder-app-label"><span class="reminder-mark">${icon("bell", 15)}</span><span>${t("reminder.label", "白芷笺提醒")}</span><time>${timeText}</time></div>
            <button class="reminder-icon-close" type="button" data-action="dismiss" title="${t("window.close", "关闭")}">${icon("close", 12)}</button>
          </header>
          <div class="reminder-copy">
            <strong class="markdown-inline">${renderMarkdownInline(payload.title)}</strong>
            ${payload.body ? `<div class="markdown-inline">${renderMarkdownInline(payload.body)}</div>` : ""}
          </div>
          <footer class="reminder-footer">
            <span class="reminder-countdown" aria-live="polite"></span>
            <div class="reminder-actions">
              <button class="reminder-close" type="button" data-action="dismiss">${t("reminder.dismiss", "知道了")}</button>
              <button class="reminder-open" type="button" data-action="open-main" data-todo-id="${payload.todoID}">${t("reminder.view", "查看待办")}</button>
            </div>
          </footer>
        </article>`;
    document.querySelectorAll("[data-action='dismiss']").forEach((button) => button.addEventListener("click", dismiss));
    document.querySelector("[data-action='open-main']")?.addEventListener("click", openMain);
    const card = document.querySelector(".reminder-card");
    card?.addEventListener("pointerenter", pauseCountdown);
    card?.addEventListener("pointerleave", resumeCountdown);
    bindWindowSurface("reminder");
    updateCountdown();
}

function pauseCountdown() {
    if (!pausedAt) pausedAt = Date.now();
}

function resumeCountdown() {
    if (!pausedAt) return;
    deadline += Date.now() - pausedAt;
    pausedAt = 0;
}

function updateCountdown() {
    const now = pausedAt || Date.now();
    const state = reminderCountdown(now, deadline, AUTO_CLOSE_MS);
    const progress = document.querySelector(".reminder-progress span");
    if (progress) progress.style.transform = `scaleX(${state.progress})`;
    const label = document.querySelector(".reminder-countdown");
    if (label) label.textContent = t("reminder.auto_close", "{n} 秒后自动关闭").replace("{n}", String(state.seconds));
    if (!pausedAt && state.remainingMs === 0) closeWindow();
}

async function openMain(event) {
    const todoID = Number(event.currentTarget?.dataset?.todoId || 0);
    if (todoID > 0) await call("OpenMainTodo", todoID).catch(() => call("OpenMain").catch(() => {}));
    else await call("OpenMain").catch(() => {});
    await closeWindow();
}

async function dismiss(event) {
    event?.preventDefault();
    event?.stopPropagation();
    await closeWindow();
}

async function closeWindow() {
    if (closed) return;
    closed = true;
    await windowAction("Close").catch(() => {});
}

async function boot() {
    render();
    try {
        const state = await call("State");
        i18n = state?.I18N ?? state?.i18n ?? {};
        render();
    } catch {
        // 提醒内容优先显示；启动竞态时继续使用内置文案。
    }
}

document.addEventListener("contextmenu", (event) => event.preventDefault());
document.addEventListener("keydown", (event) => {
    if (event.key === "Escape") void closeWindow();
});
watchThemeChanges(render);
setInterval(updateCountdown, 100);
boot();
