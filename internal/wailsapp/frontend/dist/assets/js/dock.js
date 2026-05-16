import {call, callWithTimeout, deadlineStatus, fmtDate, installFirstClickBridge} from "./api.js";
import {icon} from "./icons.js";
import {applyI18n, t} from "./i18n.js";
import {applyStoredTheme, watchThemeChanges} from "./themes.js";
import {installWebErrorReporting} from "./weblog.js";

document.documentElement.classList.add("dock-root");
installWebErrorReporting("dock");
installFirstClickBridge("taskdock");

let folded = false;
let todos = [];
let settings = {};
let i18n = {};
let dockPinned = false;
let toastTimer = 0;

function renderBoot(message = t("app.loading", "Loading…")) {
    applyStoredTheme();
    applyI18n(i18n);
    document.querySelector("#dockApp").innerHTML = `
    <section class="dock-window" style="--dock-alpha:.92;--dock-text-alpha:1;">
      <header class="dock-title">
        <div class="brand"><span class="brand-mark"></span><span class="brand-text">${escapeHtml(t("dock.float_title", "Shirashi · Overlay"))}</span></div>
      </header>
      <div class="dock-list"><div class="empty-state">${icon("archive", 42)}<strong>${escapeHtml(message)}</strong></div></div>
    </section>
  `;
}

function render() {
    applyStoredTheme();
    applyI18n(i18n);
    const limit = overlayListLimit(settings);
    const openTodos = todos.filter((todo) => !isTodoDone(todo));
    const sorted = [...openTodos].sort(compareDockTodos);
    const rows = limit > 0 ? sorted.slice(0, limit) : sorted;
    const pendingCount = openTodos.length;
    const clickThrough = Boolean(settingValue(settings, "ClickThrough", "click_through", false));
    const throughButtonEnabled = Boolean(settingValue(settings, "OverlayThroughButtonEnabled", "overlay_through_button_enabled", true));
    const alpha = Math.max(40, Math.min(255, Number(settingValue(settings, "OverlayAlpha", "overlay_alpha", 220)))) / 255;
    const textAlpha = Math.max(40, Math.min(255, Number(settingValue(settings, "OverlayTextAlpha", "overlay_text_alpha", 255)))) / 255;
    document.querySelector("#dockApp").innerHTML = `
    <section class="dock-window ${folded ? "folded" : ""}" style="--dock-alpha:${alpha};--dock-text-alpha:${textAlpha};">
      <header class="dock-title" title="${t("dock.float_title", "Shirashi · Overlay")}">
        <div class="brand"><span class="brand-mark"></span><span class="brand-text">${escapeHtml(t("dock.float_title", "Shirashi · Overlay"))} \u00B7 ${pendingCount}</span></div>
        <div class="window-controls">
          <button class="control-btn" id="foldBtn" ${clickThrough ? "disabled" : ""} title="${folded ? t("dock.fold_expand_tip", "Expand") : t("dock.fold_collapse_tip", "Collapse")}">${icon(folded ? "calendar" : "minimize", 14)}</button>
          <button class="control-btn ${dockPinned ? "active" : ""}" id="pinBtn" ${clickThrough ? "disabled" : ""} title="${dockPinned ? t("dock.unpin", "Unpin") : t("dock.pin", "Pin on top")}">${icon(dockPinned ? "pinOff" : "pin", 12)}</button>
          ${throughButtonEnabled ? `<button class="control-btn ${clickThrough ? "active" : ""}" id="throughBtn" title="${clickThrough ? t("tray.through_disable", "Disable click-through") : t("tray.through_enable", "Enable click-through")}">${icon(clickThrough ? "pointerOff" : "pointer", 12)}</button>` : ""}
        </div>
      </header>
      ${folded ? "" : `<div class="dock-list">${rows.length ? rows.map(todoCard).join("") : `<div class="empty-state">${icon("archive", 42)}<strong>${t("dock.empty_open", "No open tasks")}</strong></div>`}</div>`}
      <div class="dock-toast" id="dockToast"></div>
      <div class="resize-edge resize-edge-right"></div>
    </section>
  `;
    document.querySelector("#foldBtn").addEventListener("click", () => {
        folded = !folded;
        render();
        call("SetTaskDockFolded", folded).catch(() => {
        });
    });
    document.querySelector("#pinBtn").addEventListener("click", async () => {
        dockPinned = await call("ToggleTaskDockPinned");
        render();
    });
    document.querySelector("#throughBtn")?.addEventListener("click", async () => {
        const enabled = await call("ToggleFloatingClickThrough");
        settings.ClickThrough = enabled;
        settings.click_through = enabled;
        render();
    });
    document.querySelectorAll("[data-dock-action]").forEach((btn) => btn.addEventListener("click", handleDockAction));
}

function settingValue(source, pascalKey, snakeKey, fallback) {
    const value = source?.[pascalKey] ?? source?.[snakeKey];
    return value === undefined || value === null || value === "" ? fallback : value;
}

/** 后端 bool 与 JSON 可能为 Done / done */
function isTodoDone(todo) {
    const d = todo.Done ?? todo.done;
    if (d === true || d === 1 || d === "1" || d === "true") return true;
    if (d === false || d === 0 || d === "0" || d === "false") return false;
    return Boolean(d);
}

function todoDeadlineMs(todo) {
    const raw = todo.EndAt ?? todo.DueAt ?? todo.end_at ?? todo.due_at;
    if (!raw) return null;
    const ms = new Date(raw).getTime();
    return Number.isNaN(ms) ? null : ms;
}

/** 优先级降序；同级内：逾期优先，再按截止升序（越紧迫越靠上）；无日期靠后 */
function compareDockTodos(a, b) {
    const pa = Number(a.Priority ?? a.priority ?? 1);
    const pb = Number(b.Priority ?? b.priority ?? 1);
    if (pb !== pa) return pb - pa;
    const da = todoDeadlineMs(a);
    const db = todoDeadlineMs(b);
    const now = Date.now();
    if (da == null && db == null) return 0;
    if (da == null) return 1;
    if (db == null) return -1;
    const aOver = da < now;
    const bOver = db < now;
    if (aOver && !bOver) return -1;
    if (!aOver && bOver) return 1;
    return da - db;
}

/** 0=不限制；1–500=上限（与后端 Normalize 一致） */
function overlayListLimit(settings) {
    const raw = settings?.OverlayListLimit ?? settings?.overlay_list_limit;
    if (raw === undefined || raw === null || raw === "") return 0;
    const n = Math.floor(Number(raw));
    if (!Number.isFinite(n) || n < 0) return 0;
    if (n === 0) return 0;
    return Math.min(500, n);
}

function todoCard(todo) {
    const status = deadlineStatus(todo, t);
    const title = todo.Title ?? todo.title ?? "";
    return `<article class="todo-card" style="--item-color:${todo.ItemColor || todo.item_color || "#0d9488"};${todo.ListBgColor || todo.list_bg_color ? `background:${todo.ListBgColor || todo.list_bg_color};` : ""}">
    <div class="todo-main">
      <button class="check-btn" data-dock-action="toggle" data-id="${todo.ID ?? todo.id}" title="${t("todo.complete", "Complete")}">${icon("circle", 18)}</button>
      <div class="todo-copy">
        <div class="todo-title"><strong>${escapeHtml(title)}</strong></div>
        <div class="todo-detail">${escapeHtml(todo.Detail || todo.detail || scheduleText(todo))}</div>
      </div>
    </div>
    <div class="todo-tools">${status?.kind === "overdue" ? `<span class="deadline overdue" title="${escapeHtml(status.text)}">${icon("warn", 15)}</span>` : ""}</div>
  </article>`;
}

async function handleDockAction(event) {
    if (settingValue(settings, "ClickThrough", "click_through", false)) return;
    const action = event.currentTarget.dataset.dockAction;
    const id = Number(event.currentTarget.dataset.id || 0);
    const todo = todos.find((item) => (item.ID ?? item.id) === id);
    if (!todo) return;
    if (action === "toggle") {
        await call("ToggleDone", id, true);
        showToast(t("todo.done_toast", "Todo completed"));
        await reloadState();
    }
}

function scheduleText(todo) {
    const due = todo.DueAt ?? todo.due_at;
    const end = todo.EndAt ?? todo.end_at;
    const allDay = todo.AllDay ?? todo.all_day;
    if (due && end) return `${fmtDate(due, allDay)} - ${fmtDate(end, allDay)}`;
    if (end) return `${t("todo.ends", "Ends")} ${fmtDate(end, allDay)}`;
    if (due) return `${t("todo.starts", "Starts")} ${fmtDate(due, allDay)}`;
    return t("todo.no_date", "No date");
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

function showToast(message) {
    const toast = document.querySelector("#dockToast");
    if (!toast) return;
    toast.textContent = message;
    toast.classList.add("show");
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => toast.classList.remove("show"), 1600);
}

async function reloadState() {
    let lastErr = null;
    for (let attempt = 0; attempt < 3; attempt++) {
        try {
            const state = await callWithTimeout("State", 12000);
            todos = state.Todos || state.todos || [];
            settings = state.Settings || {};
            i18n = state.I18N || state.i18n || {};
            dockPinned = Boolean(state.DockPinned ?? state.dockPinned ?? (settingValue(settings, "WindowMode", "window_mode", "normal") === "topmost"));
            render();
            setTimeout(() => call("RefreshWindowHitArea", "taskdock").catch(() => {
            }), 0);
            return;
        } catch (err) {
            lastErr = err;
            await new Promise((r) => setTimeout(r, 240 * (attempt + 1)));
        }
    }
    applyI18n(i18n);
    renderBoot(lastErr?.message || t("app.load_failed", "Load failed"));
}

document.addEventListener("contextmenu", (event) => event.preventDefault());
window.shirashiDockToast = showToast;
window.addEventListener("resize", () => call("RefreshWindowHitArea", "taskdock").catch(() => {
}));
window.addEventListener("shirashi-settings-change", () => reloadState().catch(() => {
}));
watchThemeChanges(() => render());
renderBoot();
reloadState().catch((err) => {
    renderBoot(err?.message || "Load failed");
});
