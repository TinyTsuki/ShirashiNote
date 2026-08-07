const service = "vanilla.xin/shirashi/internal/wailsapp.App";
let runtimePromise = null;

if (typeof document !== "undefined") {
    document.addEventListener("contextmenu", (event) => event.preventDefault());
}

function loadRuntime() {
    if (runtimePromise) return runtimePromise;
    if (window.wails?.Call) {
        runtimePromise = Promise.resolve(window.wails);
        return runtimePromise;
    }
    runtimePromise = withTimeout(import(`/wails/runtime.js?ts=${Date.now()}`), 5000, "Wails runtime load timeout")
        .then((mod) => {
            if (mod?.Call) return mod;
            if (window.wails?.Call) return window.wails;
            throw new Error("Wails runtime loaded without Call API");
        })
        .catch((err) => {
            if (isDesktopRuntime()) throw err;
            return mockRuntime;
        });
    return runtimePromise;
}

export function isDesktopRuntime() {
    return location.protocol === "wails:" || Boolean(window.chrome?.webview);
}

const mockRuntime = {
    Call: {ByName: mockCall},
    Window: {
        Close: async () => {
        },
        Minimise: async () => {
        },
        ToggleMaximise: async () => {
        },
    },
};

export function withTimeout(promise, ms, label = "Operation timeout") {
    let timer = 0;
    let timedOut = false;
    return Promise.race([
        promise,
        new Promise((_, reject) => {
            timer = setTimeout(() => {
                timedOut = true;
                try {
                    promise?.cancel?.(new Error(label));
                } catch {
                    // Best-effort cancellation for Wails cancellable promises.
                }
                reject(new Error(label));
            }, ms);
        }),
    ]).finally(() => {
        clearTimeout(timer);
        if (timedOut) {
            try {
                promise?.cancel?.(new Error(label));
            } catch {
                // The promise may already be settled.
            }
        }
    });
}

export function call(name, ...args) {
    return loadRuntime().then(({Call}) => Call.ByName(`${service}.${name}`, ...args));
}

export function callWithTimeout(name, ms, ...args) {
    return withTimeout(call(name, ...args), ms, `${name} timeout`);
}

export function bindF5Refresh(refresh, target = window) {
    const handler = (event) => {
        if (event.key !== "F5" || event.defaultPrevented) return;
        event.preventDefault();
        Promise.resolve(refresh?.()).catch(() => {});
    };
    target.addEventListener("keydown", handler);
    return () => target.removeEventListener("keydown", handler);
}

export function windowAction(name) {
    return loadRuntime().then(({Window}) => Window?.[name]?.());
}

export function beginWindowDrag() {
    return loadRuntime().then(() => window._wails?.invoke?.("wails:drag"));
}

export function windowResizeHandlesMarkup() {
    return `<div class="resize-edge resize-edge-top" data-resize-edge="n-resize"></div>
      <div class="resize-edge resize-edge-right" data-resize-edge="e-resize"></div>
      <div class="resize-edge resize-edge-bottom" data-resize-edge="s-resize"></div>
      <div class="resize-edge resize-edge-left" data-resize-edge="w-resize"></div>
      <div class="resize-edge resize-corner resize-corner-top-left" data-resize-edge="nw-resize"></div>
      <div class="resize-edge resize-corner resize-corner-top-right" data-resize-edge="ne-resize"></div>
      <div class="resize-edge resize-corner resize-corner-bottom-right" data-resize-edge="se-resize"></div>
      <div class="resize-edge resize-corner resize-corner-bottom-left" data-resize-edge="sw-resize"></div>`;
}

const windowSurfaceRoots = new Map();
let windowSurfaceResizeBound = false;
let windowSurfaceFrame = 0;

export function bindWindowResizeHandles(root = document, windowName = "") {
    root.querySelectorAll("[data-resize-edge]").forEach((handle) => {
        if (handle.dataset.resizeBound === "true") return;
        handle.dataset.resizeBound = "true";
        handle.addEventListener("pointerdown", (event) => {
            if (event.button !== 0) return;
            event.preventDefault();
            event.stopImmediatePropagation();
            const edge = handle.dataset.resizeEdge;
            loadRuntime().then(() => window._wails?.invoke?.(`wails:resize:${edge}`)).catch(() => {
            });
        }, true);
    });
    disableRuntimeOuterResize();
    if (windowName) bindWindowSurface(windowName, root);
}

export function bindWindowSurface(windowName, root = document) {
    const name = String(windowName || "").trim();
    if (!name) return;
    windowSurfaceRoots.set(name, root);
	refreshStorageRestartBadge(root);
    scheduleWindowSurfaceReport();
    if (windowSurfaceResizeBound) return;
    windowSurfaceResizeBound = true;
    window.addEventListener("resize", scheduleWindowSurfaceReport, {passive: true});
}

export async function refreshStorageRestartBadge(root = document) {
    try {
        applyStorageRestartBadge(await call("StoragePathState"), root);
    } catch {
        applyStorageRestartBadge(null, root);
    }
}

export function applyStorageRestartBadge(pathState, root = document) {
    root.querySelectorAll?.(".storage-restart-badge").forEach((item) => item.remove());
    if (!Boolean(pathState?.RestartPending ?? pathState?.restart_pending)) return;
    const host = root.querySelector?.(".titlebar-left, .sticky-titlebar, .dock-title-brand");
    if (!host) return;
    const badge = document.createElement("span");
    badge.className = "storage-restart-badge";
    badge.textContent = "待重启";
    badge.title = "数据路径将在下次启动时迁移并生效";
    badge.setAttribute("aria-label", badge.title);
    host.append(badge);
}

globalThis.window?.addEventListener?.("shirashi-storage-path-change", () => refreshStorageRestartBadge(document));

function scheduleWindowSurfaceReport() {
    if (windowSurfaceFrame) cancelAnimationFrame(windowSurfaceFrame);
    windowSurfaceFrame = requestAnimationFrame(() => {
        windowSurfaceFrame = 0;
        windowSurfaceRoots.forEach((root, name) => reportWindowSurface(name, root));
    });
}

function reportWindowSurface(name, root) {
    const target = root?.querySelector?.("[data-window-capture-target]");
    if (!target) return;
    const rect = target.getBoundingClientRect();
    const left = Math.max(0, Math.round(rect.left));
    const top = Math.max(0, Math.round(rect.top));
    const right = Math.max(0, Math.round(window.innerWidth - rect.right));
    const bottom = Math.max(0, Math.round(window.innerHeight - rect.bottom));
    call("UpdateWindowSurfaceInsets", name, left, top, right, bottom).catch(() => {});
}

function disableRuntimeOuterResize() {
    loadRuntime().then(() => {
        const disable = () => window._wails?.setResizable?.(false);
        disable();
        requestAnimationFrame(disable);
        setTimeout(disable, 80);
        setTimeout(disable, 250);
    }).catch(() => {
    });
}

export function resetRuntime() {
    runtimePromise = null;
}

export function installFirstClickBridge(windowName) {
    const interactiveSelector = "button,a,[data-action],[data-dock-action],[data-window],[data-nav],[data-panel],[data-priority],[data-color],[data-main-window],[data-settings-action]";
    const directSelector = "[data-main-window]";
    let syntheticClick = false;
    let suppressedTarget = null;
    let suppressUntil = 0;
    let pending = null;
    let guardPending = null;
    const canceledClicks = new WeakMap();

    const fireSyntheticClick = (target) => {
        syntheticClick = true;
        try {
            if (target.matches?.(directSelector)) {
                target.dispatchEvent(new CustomEvent("shirashi-direct-click", {bubbles: true}));
            } else {
                target.click();
            }
        } finally {
            syntheticClick = false;
        }
    };

    const isPointerStillOnTarget = (event, target) => {
        const rect = target.getBoundingClientRect?.();
        if (!rect || event.clientX < rect.left || event.clientX > rect.right || event.clientY < rect.top || event.clientY > rect.bottom) {
            return false;
        }
        const hit = document.elementFromPoint(event.clientX, event.clientY);
        if (!hit) return false;
        const current = hit.closest?.(interactiveSelector);
        return current === target || target.contains(hit);
    };

    const finishPending = (event) => {
        if (guardPending && event.pointerId === guardPending.pointerId) {
            const target = guardPending.target;
            guardPending = null;
            if (!isPointerStillOnTarget(event, target)) {
                canceledClicks.set(target, performance.now() + 800);
            }
        }
        if (!pending || event.pointerId !== pending.pointerId) return;
        event.preventDefault();
        event.stopImmediatePropagation();
        const target = pending.target;
        target.releasePointerCapture?.(event.pointerId);
        const shouldFire = isPointerStillOnTarget(event, target) && !target.disabled;
        const activation = pending.activation;
        pending = null;
        if (!shouldFire) {
            canceledClicks.set(target, performance.now() + 800);
            return;
        }
        activation.finally(() => {
            if (!target.isConnected || target.disabled) return;
            suppressedTarget = target;
            suppressUntil = performance.now() + 800;
            fireSyntheticClick(target);
        });
    };

    const cancelPending = (event) => {
        if (guardPending && (event.pointerId === undefined || event.pointerId === guardPending.pointerId)) {
            canceledClicks.set(guardPending.target, performance.now() + 800);
            guardPending = null;
        }
        if (!pending || (event.pointerId !== undefined && event.pointerId !== pending.pointerId)) return;
        canceledClicks.set(pending.target, performance.now() + 800);
        pending = null;
        suppressedTarget = null;
        suppressUntil = 0;
    };

    document.addEventListener("pointerdown", (event) => {
        if (event.button > 1) return;
        const target = event.target?.closest?.(interactiveSelector);
        if (!target || target.disabled) return;
        if (target.dataset.noActivate === "true") {
            guardPending = {pointerId: event.pointerId, target};
            return;
        }

        event.preventDefault();
        event.stopImmediatePropagation();
        suppressedTarget = target;
        suppressUntil = performance.now() + 800;
        pending = {
            pointerId: event.pointerId,
            target,
            activation: Promise.race([
                call("ActivateWindow", windowName).catch(() => {
                }),
                new Promise((resolve) => setTimeout(resolve, 40)),
            ]).then(() => new Promise((resolve) => setTimeout(resolve, target.dataset.skipActivate ? 80 : 0))),
        };
        target.setPointerCapture?.(event.pointerId);
    }, true);

    document.addEventListener("pointerup", finishPending, true);
    document.addEventListener("pointercancel", cancelPending, true);

    document.addEventListener("click", (event) => {
        if (syntheticClick) return;
        const target = event.target?.closest?.(interactiveSelector);
        if (target && performance.now() < (canceledClicks.get(target) || 0)) {
            event.preventDefault();
            event.stopImmediatePropagation();
            canceledClicks.delete(target);
            return;
        }
        if (target && target === suppressedTarget && performance.now() < suppressUntil) {
            event.preventDefault();
            event.stopImmediatePropagation();
            suppressedTarget = null;
            suppressUntil = 0;
        }
    }, true);
}

export function fmtDate(value, allDay = false, locale = navigator.language || "en-US") {
    if (!value) return "No time";
    const d = new Date(value);
    if (Number.isNaN(d.getTime())) return "No time";
    if (allDay) return d.toLocaleDateString(locale, {month: "long", day: "numeric"});
    return d.toLocaleString(locale, {
        month: "2-digit",
        day: "2-digit",
        hour: "2-digit",
        minute: "2-digit",
    });
}

export const SCHEDULE_DATE_HINT = "yyyy-MM-dd";
export const SCHEDULE_DATETIME_HINT = "yyyy-MM-dd HH:mm";

/** 编辑页待办标记色板 */
export const TODO_MARK_COLORS = [
    "#54BAB9", "#F7A4A4", "#B1D0E0", "#FAF4E3", "#E8F9FD",
    "#EC407A", "#6366F1", "#F59E0B", "#1565C0",
    "#9CCC65", "#FFB74D", "#BA68C8", "#4DB6AC",
    "#FF8A65", "#78909C", "#A1887F", "#9575CD", "#4FC3F7",
];

function scheduleDatePart(raw) {
    const text = String(raw ?? "").trim();
    const match = text.match(/^(\d{4}-\d{2}-\d{2})/);
    return match ? match[1] : "";
}

function isLocalScheduleText(raw) {
    return /^\d{4}-\d{2}-\d{2}(?:[T ]\d{2}:\d{2}(?::\d{2}(?:\.\d{1,9})?)?)?$/.test(String(raw ?? "").trim());
}

/** 将已存时刻格式化为输入框展示文本 */
export function formatScheduleDisplay(value, allDay = false) {
    const raw = coerceScheduleInstant(value);
    if (!raw) return "";
    const date = scheduleDatePart(raw);
    if (!date) return "";
    if (allDay) return date;
    const dateOnlyMatch = isLocalScheduleText(raw) ? raw.match(/^(\d{4}-\d{2}-\d{2})$/) : null;
    if (dateOnlyMatch) return `${dateOnlyMatch[1]} 00:00`;
    const localMatch = isLocalScheduleText(raw) ? raw.match(/^(\d{4}-\d{2}-\d{2})[T ](\d{2}):(\d{2})/) : null;
    if (localMatch) {
        return `${localMatch[1]} ${localMatch[2]}:${localMatch[3]}`;
    }
    const d = new Date(raw);
    if (Number.isNaN(d.getTime())) return date;
    const pad = (n) => String(n).padStart(2, "0");
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function coerceScheduleInstant(value) {
    if (value == null || value === "") return "";
    if (typeof value === "object") {
        if (typeof value.Time === "string") return value.Time.trim();
        if (typeof value.time === "string") return value.time.trim();
    }
    return String(value).trim();
}

function firstScheduleValue(...values) {
    for (const value of values) {
        if (value == null) continue;
        if (typeof value === "string" && value.trim() === "") continue;
        return value;
    }
    return "";
}

export function toLocalInput(value, dateOnly = false) {
    const raw = coerceScheduleInstant(value);
    if (!raw) return "";
    if (dateOnly) {
        if (isLocalScheduleText(raw)) return scheduleDatePart(raw);
        const d = new Date(raw);
        if (Number.isNaN(d.getTime())) return "";
        const pad = (n) => String(n).padStart(2, "0");
        return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
    }
    const dateOnlyMatch = isLocalScheduleText(raw) ? raw.match(/^(\d{4}-\d{2}-\d{2})$/) : null;
    if (dateOnlyMatch) return `${dateOnlyMatch[1]}T00:00`;
    const localMatch = isLocalScheduleText(raw) ? raw.match(/^(\d{4}-\d{2}-\d{2})[T ](\d{2}):(\d{2})/) : null;
    if (localMatch) {
        return `${localMatch[1]}T${localMatch[2]}:${localMatch[3]}`;
    }
    const d = new Date(raw);
    if (Number.isNaN(d.getTime())) return "";
    const pad = (n) => String(n).padStart(2, "0");
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

/** 将日期/日期时间控件值转为后端可解析的本地字符串；part 为 start|end */
export function fromScheduleInput(value, allDay = false, part = "start") {
    let raw = String(value ?? "").trim();
    if (!raw) return "";
    raw = raw.replace(/^(\d{4}-\d{2}-\d{2})\s+(\d{1,2}):(\d{2})/, (_, d, h, m) => {
        return `${d}T${h.padStart(2, "0")}:${m}`;
    });
    if (allDay) {
        const date = scheduleDatePart(raw);
        if (!date) return "";
        return part === "end" ? `${date}T23:59:59.999` : `${date}T00:00:00.000`;
    }
    const match = raw.match(/^(\d{4}-\d{2}-\d{2})[T ](\d{2}):(\d{2})/);
    if (match) return `${match[1]}T${match[2]}:${match[3]}`;
    return raw;
}

/** 全天任务：开始 00:00:00.000，结束 23:59:59.999 */
export function normalizeAllDaySchedule(target) {
    const dueDate = scheduleDatePart(todoDueAt(target));
    const endDate = scheduleDatePart(todoEndAt(target)) || dueDate;
    if (dueDate) target.DueAt = `${dueDate}T00:00:00.000`;
    if (endDate) target.EndAt = `${endDate}T23:59:59.999`;
}

/** 根据已存时刻推断全天任务（兼容未写入 AllDay 的历史数据） */
export function inferAllDayFromSchedule(target) {
    if (todoAllDay(target)) {
        normalizeAllDaySchedule(target);
        return;
    }
    const due = coerceScheduleInstant(todoDueAt(target));
    const end = coerceScheduleInstant(todoEndAt(target));
    if (!due && !end) return;
    const startAllDay = !due || /T00:00:00\.000/.test(due);
    const endAllDay = !end || /T23:59:59\.999/.test(end);
    if (startAllDay && endAllDay && scheduleDatePart(due || end)) {
        target.AllDay = true;
        normalizeAllDaySchedule(target);
    }
}

/** 日期/时间文本输入（空值时框内显示 yyyy-MM-dd HH:mm 占位） */
export function scheduleFieldMarkup(id, value, allDay, lunarLabel = "农历", solarLabel = "公历") {
    const type = allDay ? "date" : "datetime-local";
    const hint = allDay ? SCHEDULE_DATE_HINT : SCHEDULE_DATETIME_HINT;
    const valueText = toLocalInput(value, allDay);
    const safe = valueText.replace(/&/g, "&amp;").replace(/"/g, "&quot;");
    return `<span class="lunar-date-field"><span class="schedule-control"><input id="${id}" type="hidden" class="schedule-input" data-schedule-kind="${type}" data-empty-label="${hint}" value="${safe}"/><button class="schedule-picker-trigger solar-date-button${valueText ? "" : " empty"}" data-solar-target="${id}" type="button" title="${solarLabel}"><span data-schedule-display>${hint}</span><span class="schedule-picker-icon" aria-hidden="true"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M7 3v3M17 3v3M4 9h16M5 5h14a1 1 0 0 1 1 1v13a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1Z"/></svg></span></button></span><button class="lunar-date-button" data-lunar-target="${id}" type="button"><span class="lunar-mode-icon" aria-hidden="true"><svg viewBox="0 0 24 24"><path d="M20 15.5A8.5 8.5 0 0 1 8.5 4 8.5 8.5 0 1 0 20 15.5Z"/></svg></span>${lunarLabel}</button></span>`;
}

/** @deprecated 使用 fromScheduleInput */
export function dateInputToLocal(value) {
    return fromScheduleInput(value, true);
}

/** 统一后端 JSON（due_at/end_at）与表单字段（DueAt/EndAt） */
export function normalizeTodoFields(todo) {
    if (!todo || typeof todo !== "object") return todo;
    todo.DueAt = firstScheduleValue(todo.DueAt, todo.due_at);
    todo.EndAt = firstScheduleValue(todo.EndAt, todo.end_at);
    todo.AllDay = Boolean(todo.AllDay || todo.all_day);
    todo.ReminderKind = todo.ReminderKind ?? todo.reminder_kind ?? "none";
    todo.ReminderOffsetMins = Number(todo.ReminderOffsetMins ?? todo.reminder_offset_mins ?? 0);
    todo.ReminderDesktop = todo.ReminderDesktop ?? todo.reminder_desktop ?? true;
    todo.ReminderDialog = todo.ReminderDialog ?? todo.reminder_dialog ?? false;
    todo.ReminderRules = normalizeReminderRules(todo);
    return todo;
}

export function normalizeReminderRules(todo) {
    const raw = todo?.ReminderRules ?? todo?.reminder_rules ?? [];
    const rules = Array.isArray(raw) ? raw.map((rule) => ({
        ID: Number(rule.ID ?? rule.id ?? 0),
        id: Number(rule.ID ?? rule.id ?? 0),
        TodoID: Number(rule.TodoID ?? rule.todo_id ?? 0),
        todo_id: Number(rule.TodoID ?? rule.todo_id ?? 0),
        Kind: rule.Kind ?? rule.kind ?? "none",
        kind: rule.Kind ?? rule.kind ?? "none",
        OffsetMins: Number(rule.OffsetMins ?? rule.offset_mins ?? 0),
        offset_mins: Number(rule.OffsetMins ?? rule.offset_mins ?? 0),
        Desktop: rule.Desktop ?? rule.desktop ?? true,
        desktop: rule.Desktop ?? rule.desktop ?? true,
        Dialog: rule.Dialog ?? rule.dialog ?? false,
        dialog: rule.Dialog ?? rule.dialog ?? false,
        Enabled: rule.Enabled ?? rule.enabled ?? true,
        enabled: rule.Enabled ?? rule.enabled ?? true,
        FiredAt: firstScheduleValue(rule.FiredAt, rule.fired_at),
        fired_at: firstScheduleValue(rule.FiredAt, rule.fired_at),
        NextAt: firstScheduleValue(rule.NextAt, rule.next_at),
        next_at: firstScheduleValue(rule.NextAt, rule.next_at),
    })).filter((rule) => rule.Kind && rule.Kind !== "none") : [];
    if (!rules.length) {
        const kind = todo?.ReminderKind ?? todo?.reminder_kind ?? "none";
        if (kind && kind !== "none") {
            const offset = Number(todo?.ReminderOffsetMins ?? todo?.reminder_offset_mins ?? 0);
            const desktop = todo?.ReminderDesktop ?? todo?.reminder_desktop ?? true;
            const dialog = todo?.ReminderDialog ?? todo?.reminder_dialog ?? false;
            rules.push({
                ID: 0,
                id: 0,
                TodoID: Number(todo?.ID ?? todo?.id ?? 0),
                todo_id: Number(todo?.ID ?? todo?.id ?? 0),
                Kind: kind,
                kind,
                OffsetMins: offset,
                offset_mins: offset,
                Desktop: desktop,
                desktop,
                Dialog: dialog,
                dialog,
                Enabled: true,
                enabled: true,
                FiredAt: "",
                fired_at: "",
                NextAt: firstScheduleValue(todo?.NextReminderAt, todo?.next_reminder_at),
                next_at: firstScheduleValue(todo?.NextReminderAt, todo?.next_reminder_at),
            });
        }
    }
    if (todo && rules[0]) {
        todo.ReminderKind = rules[0].Kind;
        todo.ReminderOffsetMins = Number(rules[0].OffsetMins || 0);
        todo.ReminderDesktop = rules[0].Desktop;
        todo.ReminderDialog = rules[0].Dialog;
    } else if (todo) {
        todo.ReminderKind = "none";
        todo.ReminderOffsetMins = 0;
    }
    return rules;
}

export function todoAllDay(todo) {
    return Boolean(todo?.AllDay || todo?.all_day);
}

export function todoDueAt(todo) {
    return firstScheduleValue(todo?.DueAt, todo?.due_at);
}

export function todoEndAt(todo) {
    return firstScheduleValue(todo?.EndAt, todo?.end_at);
}

export function priorityName(priority) {
    return ["LOW", "NORMAL", "HIGH", "URGENT"][Math.max(0, Math.min(3, Number(priority) || 0))];
}

export function priorityLabel(priority) {
    return ["Low", "Normal", "High", "Urgent"][Math.max(0, Math.min(3, Number(priority) || 0))];
}

/** 编辑页优先级按钮文案（走 i18n，避免显示 LOW/NORMAL 大写英文） */
export function priorityDisplayLabel(priority, translate) {
    const tfn = typeof translate === "function" ? translate : (_, fallback) => fallback;
    const idx = Math.max(0, Math.min(3, Number(priority) || 0));
    const keys = ["priority.low", "priority.normal", "priority.high", "priority.urgent"];
    const fallbacks = ["低", "普通", "高", "紧急"];
    return tfn(keys[idx], fallbacks[idx]);
}

function formatOverdueDuration(days, hours, mins, tr) {
    const parts = [];
    if (days) parts.push(`${days}${tr("todo.unit.days", "d")}`);
    if (hours) parts.push(`${hours}${tr("todo.unit.hours", "h")}`);
    if (mins || parts.length === 0) parts.push(`${mins}${tr("todo.unit.mins", "m")}`);
    return parts.join(" ");
}

function fallbackTr(key, fallback, ...args) {
    let text = fallback || key;
    args.forEach((value) => {
        text = text.replace(/%[ds]/, String(value));
    });
    return text;
}

export function deadlineStatus(todo, translate) {
    const tr = translate || fallbackTr;
    const value = todoEndAt(todo) || todoDueAt(todo);
    if (!value || todo.Done) return null;
    const end = new Date(value).getTime();
    if (Number.isNaN(end)) return null;
    const diff = end - Date.now();
    const abs = Math.abs(diff);
    const days = Math.floor(abs / 86400000);
    const hours = Math.floor((abs % 86400000) / 3600000);
    const mins = Math.max(0, Math.floor((abs % 3600000) / 60000));
    if (diff < 0) {
        const parts = formatOverdueDuration(days, hours, mins, tr);
        return {kind: "overdue", text: tr("todo.deadline.overdue", "Overdue %s", parts)};
    }
    if (days > 0) return {kind: "countdown", text: tr("todo.deadline.countdown_days", "%dd", days)};
    if (hours > 0) return {kind: "countdown", text: tr("todo.deadline.countdown_hours", "%dh", hours)};
    return {kind: "countdown", text: tr("todo.deadline.countdown_mins", "%dm", mins)};
}

export function groupLabel(todo) {
    const value = todoEndAt(todo) || todoDueAt(todo);
    if (!value) return "No date";
    const d = new Date(value);
    const today = new Date();
    const start = new Date(today.getFullYear(), today.getMonth(), today.getDate()).getTime();
    const day = new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
    const delta = Math.round((day - start) / 86400000);
    if (delta === 0) return "Today";
    if (delta === 1) return "Tomorrow";
    if (delta === -1) return "Yesterday";
    return d.toLocaleDateString(undefined, {month: "short", day: "numeric"});
}

function escapeDialogHtml(value) {
    return String(value ?? "").replace(/[&<>"']/g, (ch) => ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#39;",
    }[ch]));
}

/** 完成待办确认文案（含待办标题） */
export function todoCompleteConfirmMessage(t, todoTitle, openSubs) {
    const name = String(todoTitle ?? "").trim();
    let message = name
        ? t("todo.complete_message_named", "确认将「{name}」标记为已完成吗？").replace("{name}", name)
        : t("todo.complete_message", "确认将此待办标记为已完成吗？");
    if (openSubs > 0) {
        message += ` ${t("todo.complete_subs_open", "其下还有 {n} 个子项未完成。").replace("{n}", String(openSubs))}`;
    }
    return message;
}

/** 删除待办确认文案（含待办标题） */
export function todoDeleteConfirmMessage(t, todoTitle, hasChildren) {
    const name = String(todoTitle ?? "").trim();
    let message = name
        ? t("todo.delete_message_named", "确认删除「{name}」？删除后将无法在当前列表中恢复。").replace("{name}", name)
        : t("todo.delete_message", "删除后将无法在当前列表中恢复。");
    if (hasChildren) {
        message += ` ${t("todo.delete_message_children", "将同时删除其下所有子待办，且无法恢复。")}`;
    }
    return message;
}

/** 独立确认子窗口；okClass 为 danger-btn 时使用危险按钮样式 */
export async function confirmDialog({title, message, okLabel = "OK", cancelLabel = "Cancel", okClass = "primary-btn"}) {
    if (!isDesktopRuntime()) {
        return window.confirm(message || title);
    }
    try {
        return Boolean(await call("ShowConfirm", {
            Title: title,
            Message: message,
            OkLabel: okLabel,
            CancelLabel: cancelLabel,
            OkDanger: okClass === "danger-btn",
        }));
    } catch {
        return false;
    }
}

/** 与后端 SaveTodo(TodoInput) 字段对齐，避免编辑子项时丢失 parent_id */
export function todoSavePayload(todo) {
    const parentId = Number(todo.ParentID ?? todo.parent_id ?? 0);
    if (todoAllDay(todo)) {
        normalizeAllDaySchedule(todo);
    }
    const dueAt = String(todoDueAt(todo) ?? "");
    const endAt = String(todoEndAt(todo) ?? "");
    const reminderRules = normalizeReminderRules(todo);
    const firstRule = reminderRules[0];
    return {
        ID: Number(todo.ID ?? todo.id ?? 0),
        ParentID: parentId,
        parent_id: parentId,
        Title: todo.Title ?? todo.title ?? "",
        Detail: todo.Detail ?? todo.detail ?? "",
        Priority: Number(todo.Priority ?? todo.priority ?? 1),
        Done: Boolean(todo.Done ?? todo.done),
        DueAt: dueAt,
        due_at: dueAt,
        EndAt: endAt,
        end_at: endAt,
        AllDay: todoAllDay(todo),
        all_day: todoAllDay(todo),
        ItemColor: todo.ItemColor ?? todo.item_color ?? "",
        ListBgColor: todo.ListBgColor ?? todo.list_bg_color ?? "",
        Recur: todo.Recur ?? todo.recurrence ?? "",
        RecurEnd: todo.RecurEnd ?? todo.recur_end ?? "never",
        RecurUntil: todo.RecurUntil ?? todo.recur_until ?? "",
        RecurTimesLeft: Number(todo.RecurTimesLeft ?? todo.recur_times_left ?? 0),
        ReminderKind: firstRule?.Kind ?? "none",
        ReminderOffsetMins: Number(firstRule?.OffsetMins ?? 0),
        ReminderDesktop: firstRule?.Desktop ?? true,
        ReminderDialog: firstRule?.Dialog ?? false,
        ReminderRules: reminderRules,
        reminder_rules: reminderRules.map((rule) => ({
            id: Number(rule.ID ?? rule.id ?? 0),
            todo_id: Number(rule.TodoID ?? rule.todo_id ?? 0),
            kind: rule.Kind,
            offset_mins: Number(rule.OffsetMins ?? 0),
            desktop: rule.Desktop ?? true,
            dialog: rule.Dialog ?? false,
            enabled: rule.Enabled ?? true,
            fired_at: firstScheduleValue(rule.FiredAt, rule.fired_at),
        })),
    };
}

export function blankTodo() {
    return {
        ID: 0,
        ParentID: 0,
        Title: "",
        Detail: "",
        Priority: 1,
        Done: false,
        DueAt: "",
        EndAt: "",
        AllDay: false,
        ItemColor: "#EC407A",
        ListBgColor: "",
        Recur: "",
        RecurEnd: "never",
        RecurUntil: "",
        RecurTimesLeft: 0,
        ReminderKind: "none",
        ReminderOffsetMins: 15,
        ReminderDesktop: true,
        ReminderDialog: false,
        ReminderRules: [],
    };
}

let mockTodos = [
    {
        ID: 1,
        Title: "Finish Wails v3 shell",
        Detail: "Main and renderer IPC",
        Priority: 3,
        Done: false,
        DueAt: new Date().toISOString(),
        EndAt: new Date(Date.now() + 45 * 60000).toISOString(),
        ItemColor: "#EC407A",
        ReminderKind: "before_start",
        ReminderOffsetMins: 15,
        SourceRecurringID: 1
    },
    {
        ID: 2,
        Title: "Design SQLite schema",
        Detail: "Core model",
        Priority: 2,
        Done: false,
        EndAt: new Date(Date.now() + 86400000).toISOString(),
        ItemColor: "#6366f1",
        SourceHolidayKey: "solar_term:立春",
        SourceHolidayDate: `${new Date().getFullYear()}-02-04`,
        SourceHolidayName: "立春"
    },
    {
        ID: 3,
        Title: "Prepare weekly update",
        Detail: "Summarise progress",
        Priority: 1,
        Done: false,
        EndAt: new Date(Date.now() + 86400000).toISOString(),
        ItemColor: "#f59e0b"
    },
    {
        ID: 4,
        Title: "Fix overlay layout bug",
        Detail: "Responsive card width",
        Priority: 3,
        Done: false,
        EndAt: new Date(Date.now() - 3600000).toISOString(),
        ItemColor: "#1565C0"
    },
];

let mockRecurringTasks = [{
    ID: 1,
    Title: "Daily review",
    Detail: "Capture progress and the next **priority**.",
    Priority: 1,
    Enabled: true,
    StartAt: new Date(Date.now() + 3600000).toISOString(),
    Recurrence: "daily",
    RecurEnd: "never",
    Occurrences: 3,
    NextRunAt: new Date(Date.now() + 3600000).toISOString(),
}];

const mockSettings = {
    Autostart: true,
    NotifyDesktop: true,
    ThemeSeason: "auto",
    ThemeVariant: "auto",
    UILanguage: "auto",
    UIScale: 100,
    UIFontSize: 13,
    ShowDailyQuote: true,
    WindowMode: "normal",
    LogLevel: "info",
    LogRetentionDays: 14,
    OverlayAlpha: 86,
    OverlayTextAlpha: 100,
    OverlayBackdropMode: "normal",
    OverlayButtonBgAlpha: 72,
    OverlayBlurStrength: 14,
    OverlayListLimit: 0,
    OverlayShowDetail: true,
    OverlayThroughButtonEnabled: true,
    WindowSnapEnabled: true,
    DockEdgeAutoHideEnabled: false,
    StickyEdgeAutoHideEnabled: true,
    EdgeRevealMode: "click",
    CloseAction: "ask",
    CloseRemember: false,
};

const mockHolidaySubscriptions = {
    public_holidays: true,
    traditional_festivals: true,
    solar_terms: true,
    solar_festivals: true,
};
const mockHolidaySettings = new Map();

function mockHolidayState(year) {
    return {
        Year: year,
        Subscriptions: {...mockHolidaySubscriptions},
        PublicSource: "remote",
        Events: [
            {EventKey: "solar_term:立春", OccurrenceKey: `solar_term:立春@${year}-02-04`, Date: `${year}-02-04`, Name: "立春", Kind: "solar_term", Lunar: "腊月十七"},
            {EventKey: "traditional_festival:春节", OccurrenceKey: `traditional_festival:春节@${year}-02-17`, Date: `${year}-02-17`, Name: "春节", Kind: "traditional_festival", Lunar: "正月初一"},
            {EventKey: "public_holiday:春节", OccurrenceKey: `public_holiday:春节@${year}-02-17`, Date: `${year}-02-17`, Name: "春节", Kind: "public_holiday", Holiday: true, Lunar: "正月初一"},
            {EventKey: "adjusted_workday:春节", OccurrenceKey: `adjusted_workday:春节@${year}-02-22`, Date: `${year}-02-22`, Name: "春节", Kind: "adjusted_workday", Workday: true, Lunar: "正月初六"},
        ].filter((event) => {
            if (event.Kind === "public_holiday" || event.Kind === "adjusted_workday") return mockHolidaySubscriptions.public_holidays;
            if (event.Kind === "traditional_festival") return mockHolidaySubscriptions.traditional_festivals;
            if (event.Kind === "solar_term") return mockHolidaySubscriptions.solar_terms;
            return mockHolidaySubscriptions.solar_festivals;
        }).map((event) => {
            const setting = mockHolidaySettings.get(event.EventKey);
            return {
                ...event,
                ReminderEnabled: Boolean(setting?.Enabled),
                ReminderRules: setting?.Rules || [],
                ReminderYearMode: setting?.YearMode || "all",
                ReminderYearStart: setting?.YearStart || 0,
                ReminderYearCount: setting?.YearCount || 0,
                ReminderYears: setting?.Years || [],
            };
        }),
    };
}

async function mockCall(fullName, ...args) {
    const name = fullName.split(".").pop();
    if (name === "State" || name === "ImportBackup") return {Todos: mockTodos, RecurringTasks: mockRecurringTasks, Settings: mockSettings, I18N: {}};
    if (name === "SettingsViewState") return {Settings: mockSettings, I18N: {}};
    if (name === "LocaleBundle") return {};
    if (name === "ListRecurringTasks") return mockRecurringTasks;
    if (name === "HideAuxWindow") return null;
    if (name === "IsMainMaximised") return false;
    if (name === "HolidayState") return mockHolidayState(Number(args[0]) || new Date().getFullYear());
    if (name === "HolidaySeries") {
        const key = String(args[0] || "");
        if (!key.startsWith("traditional_festival:")) return [];
        const startYear = Number(args[1]) || new Date().getFullYear();
        return Array.from({length: Math.max(1, Math.min(5, Number(args[2]) || 5))}, (_, index) => ({
            EventKey: key,
            Date: `${startYear + index}-02-17`,
            Name: key.split(":").slice(1).join(":"),
            Kind: "traditional_festival",
            Lunar: "正月初一",
        }));
    }
    if (name === "SetHolidaySubscription") {
        mockHolidaySubscriptions[args[0]] = Boolean(args[1]);
        return null;
    }
    if (name === "SaveHolidayReminderSettings") {
        for (const setting of args[0] || []) mockHolidaySettings.set(setting.EventKey, structuredClone(setting));
        return null;
    }
    if (name === "SolarToLunar") return {SolarDate: args[0], LunarYear: Number(String(args[0]).slice(0, 4)) || 2026, LunarMonth: 6, LunarDay: 2, LeapMonth: false, LunarText: "六月初二"};
    if (name === "LunarToSolar") {
        const pad = (value) => String(Math.max(1, Math.min(28, Number(value) || 1))).padStart(2, "0");
        return {SolarDate: `${args[0]}-${pad(args[1])}-${pad(args[2])}`, LunarYear: args[0], LunarMonth: args[1], LunarDay: args[2], LeapMonth: Boolean(args[3])};
    }
    if (name === "TrayMenuState") return {open: "Open main window", float: "Disable overlay", through: "Enable click-through", quit: "Exit", floatActive: true, throughActive: false};
    if (name === "DockMenuState") return {fold: "Collapse", pin: "Unpin", through: "Enable click-through", close: "Close overlay", showThrough: true, folded: false, pinned: true, throughOn: false};
    if (name === "WindowAssistState") return {Hidden: false, Edge: "", RevealMode: mockSettings.EdgeRevealMode || "click"};
    if (name === "RevealEdgeWindow" || name === "ScheduleEdgeWindowHide" || name === "UpdateWindowSurfaceInsets") return null;
    if (name === "GetTodo") return mockTodos.find((todo) => todo.ID === args[0]);
    if (name === "GetRecurringTask") return mockRecurringTasks.find((item) => item.ID === args[0]);
    if (name === "PreviewRecurringTask") {
        const item = mockRecurringTasks.find((entry) => entry.ID === Number(args[0]));
        if (!item) return [];
        const count = Math.max(1, Math.min(12, Number(args[1]) || 5));
        const first = new Date(item.NextRunAt || item.StartAt || Date.now());
        return Array.from({length: count}, (_, index) => {
            const runAt = new Date(first);
            runAt.setDate(runAt.getDate() + index);
            return {RunAt: runAt.toISOString(), StartAt: runAt.toISOString()};
        });
    }
    if (name === "SetRecurringTaskEnabled") {
        const item = mockRecurringTasks.find((entry) => entry.ID === args[0]);
        if (item) item.Enabled = Boolean(args[1]);
        return null;
    }
    if (name === "DeleteRecurringTask") {
        mockRecurringTasks = mockRecurringTasks.filter((item) => item.ID !== args[0]);
        return null;
    }
    if (name === "SaveRecurringTask") {
        const recurring = {...args[0], ID: args[0].ID || Date.now(), Occurrences: 0, NextRunAt: args[0].StartAt};
        const index = mockRecurringTasks.findIndex((item) => item.ID === recurring.ID);
        if (index >= 0) mockRecurringTasks[index] = recurring;
        else mockRecurringTasks.unshift(recurring);
        return recurring;
    }
    if (name === "ToggleDone") {
        const todo = mockTodos.find((item) => item.ID === args[0]);
        if (todo) todo.Done = args[1];
        return todo;
    }
    if (name === "ConfirmCompleteTodo") {
        const todo = mockTodos.find((item) => item.ID === args[0]);
        if (!todo || todo.Done) return false;
        const p = {Message: "Mark as completed?"};
        if (!window.confirm(p.Message)) return false;
        todo.Done = true;
        mockTodos.filter((item) => (item.ParentID ?? item.parent_id) === todo.ID).forEach((child) => {
            child.Done = true;
        });
        return true;
    }
    if (name === "DeleteTodo") {
        mockTodos = mockTodos.filter((todo) => todo.ID !== args[0]);
        return null;
    }
    if (name === "ShowConfirm") {
        const p = args[0] || {};
        return Boolean(window.confirm(p.Message || p.message || p.Title || p.title));
    }
    if (name === "GetConfirmPayload") {
        return {
            Title: "确认操作",
            Message: "请确认是否继续执行当前操作。",
            OkLabel: "确认",
            CancelLabel: "取消",
            OkDanger: false,
        };
    }
    if (name === "ConfirmReady" || name === "FinishConfirm") return null;
    if (name === "SaveTodo") {
        const todo = {...args[0], ID: args[0].ID || Date.now()};
        const index = mockTodos.findIndex((item) => item.ID === todo.ID);
        if (index >= 0) mockTodos[index] = todo;
        else mockTodos.unshift(todo);
        return todo;
    }
    if (name === "SetTodoParent") {
        const id = Number(args[0] || 0);
        const parentID = Math.max(0, Number(args[1] || 0));
        const todo = mockTodos.find((item) => item.ID === id);
        if (!todo) throw new Error("todo not found");
        if (parentID === id) throw new Error("invalid parent");
        if (parentID > 0) {
            const parent = mockTodos.find((item) => item.ID === parentID);
            if (!parent) throw new Error("parent todo not found");
            if ((parent.ParentID ?? parent.parent_id ?? 0) !== 0) throw new Error("subtasks can only attach to a top-level todo");
            if (mockTodos.some((item) => (item.ParentID ?? item.parent_id) === id)) {
                throw new Error("cannot nest a todo that has subtasks");
            }
        }
        todo.ParentID = parentID;
        todo.parent_id = parentID;
        return todo;
    }
    if (name === "SaveSettings") return Object.assign(mockSettings, args[0]);
    if (name === "LogWebError") {
        console.warn("[shirashi web mock]", args[0], args[1], args[2]);
        return null;
    }
    return null;
}
