const service = "vanilla.xin/shirashi/internal/wailsapp.App";
let runtimePromise = null;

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

export function windowAction(name) {
    return loadRuntime().then(({Window}) => Window?.[name]?.());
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

    document.addEventListener("pointerdown", (event) => {
        if (event.button > 1) return;
        const target = event.target?.closest?.(interactiveSelector);
        if (!target || target.disabled) return;
        if (target.dataset.noActivate === "true") return;

        event.preventDefault();
        event.stopImmediatePropagation();
        suppressedTarget = target;
        suppressUntil = performance.now() + 800;
        const fireClick = () => {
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
        Promise.race([
            call("ActivateWindow", windowName).catch(() => {
            }),
            new Promise((resolve) => setTimeout(resolve, 40)),
        ]).finally(() => {
            setTimeout(fireClick, target.dataset.skipActivate ? 120 : 50);
        });
    }, true);

    document.addEventListener("click", (event) => {
        if (syntheticClick) return;
        const target = event.target?.closest?.(interactiveSelector);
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

export function toLocalInput(value, dateOnly = false) {
    if (!value) return "";
    const d = new Date(value);
    if (Number.isNaN(d.getTime())) return "";
    const pad = (n) => String(n).padStart(2, "0");
    const date = `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
    return dateOnly ? date : `${date}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

export function dateInputToLocal(value) {
    if (!value) return "";
    return `${value}T00:00`;
}

export function priorityName(priority) {
    return ["LOW", "NORMAL", "HIGH", "URGENT"][Math.max(0, Math.min(3, Number(priority) || 0))];
}

export function priorityLabel(priority) {
    return ["Low", "Normal", "High", "Urgent"][Math.max(0, Math.min(3, Number(priority) || 0))];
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
    const value = todo.EndAt || todo.DueAt;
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
    const value = todo.EndAt || todo.DueAt;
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
    return {
        ID: Number(todo.ID ?? todo.id ?? 0),
        ParentID: parentId,
        parent_id: parentId,
        Title: todo.Title ?? todo.title ?? "",
        Detail: todo.Detail ?? todo.detail ?? "",
        Priority: Number(todo.Priority ?? todo.priority ?? 1),
        Done: Boolean(todo.Done ?? todo.done),
        DueAt: todo.DueAt ?? todo.due_at ?? "",
        EndAt: todo.EndAt ?? todo.end_at ?? "",
        AllDay: Boolean(todo.AllDay ?? todo.all_day),
        ItemColor: todo.ItemColor ?? todo.item_color ?? "",
        ListBgColor: todo.ListBgColor ?? todo.list_bg_color ?? "",
        Recur: todo.Recur ?? todo.recurrence ?? "",
        RecurEnd: todo.RecurEnd ?? todo.recur_end ?? "never",
        RecurUntil: todo.RecurUntil ?? todo.recur_until ?? "",
        RecurTimesLeft: Number(todo.RecurTimesLeft ?? todo.recur_times_left ?? 0),
        ReminderKind: todo.ReminderKind ?? todo.reminder_kind ?? "before_start",
        ReminderOffsetMins: Number(todo.ReminderOffsetMins ?? todo.reminder_offset_mins ?? 15),
        ReminderDesktop: todo.ReminderDesktop ?? todo.reminder_desktop ?? true,
        ReminderDialog: todo.ReminderDialog ?? todo.reminder_dialog ?? false,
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
        ReminderKind: "before_start",
        ReminderOffsetMins: 15,
        ReminderDesktop: true,
        ReminderDialog: false,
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
        ReminderOffsetMins: 15
    },
    {
        ID: 2,
        Title: "Design SQLite schema",
        Detail: "Core model",
        Priority: 2,
        Done: false,
        EndAt: new Date(Date.now() + 86400000).toISOString(),
        ItemColor: "#6366f1"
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

const mockSettings = {
    Autostart: true,
    NotifyDesktop: true,
    ThemeSeason: "auto",
    ThemeVariant: "auto",
    UILanguage: "auto",
    WindowMode: "normal",
    LogLevel: "auto",
    OverlayAlpha: 220,
    OverlayTextAlpha: 255,
    OverlayListLimit: 0,
    OverlayShowDetail: true,
    OverlayThroughButtonEnabled: true,
    CloseAction: "ask",
    CloseRemember: false,
};

async function mockCall(fullName, ...args) {
    const name = fullName.split(".").pop();
    if (name === "State" || name === "ImportBackup") return {Todos: mockTodos, Settings: mockSettings, I18N: {}};
    if (name === "GetTodo") return mockTodos.find((todo) => todo.ID === args[0]);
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
    if (name === "SaveTodo") {
        const todo = {...args[0], ID: args[0].ID || Date.now()};
        const index = mockTodos.findIndex((item) => item.ID === todo.ID);
        if (index >= 0) mockTodos[index] = todo;
        else mockTodos.unshift(todo);
        return todo;
    }
    if (name === "SaveSettings") return Object.assign(mockSettings, args[0]);
    if (name === "LogWebError") {
        console.warn("[shirashi web mock]", args[0], args[1], args[2]);
        return null;
    }
    return null;
}
