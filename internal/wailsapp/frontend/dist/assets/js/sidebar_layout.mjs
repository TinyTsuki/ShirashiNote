export const SIDEBAR_DEFAULT_WIDTH = 192;
export const SIDEBAR_MIN_WIDTH = 164;
export const SIDEBAR_MAX_WIDTH = 340;
export const SIDEBAR_COLLAPSED_WIDTH = 62;
export const SIDEBAR_WIDTH_KEY = "shirashi.main-sidebar-width.v1";
export const SIDEBAR_COLLAPSED_KEY = "shirashi.main-sidebar-collapsed.v1";

export function normalizeSidebarWidth(value) {
    if (value === null || value === undefined || value === "") return SIDEBAR_DEFAULT_WIDTH;
    const width = Math.round(Number(value));
    if (!Number.isFinite(width)) return SIDEBAR_DEFAULT_WIDTH;
    return Math.max(SIDEBAR_MIN_WIDTH, Math.min(SIDEBAR_MAX_WIDTH, width));
}

export function readSidebarLayout(storage = globalThis.localStorage) {
    let width = SIDEBAR_DEFAULT_WIDTH;
    let collapsed = false;
    try {
        width = normalizeSidebarWidth(storage?.getItem?.(SIDEBAR_WIDTH_KEY));
        collapsed = storage?.getItem?.(SIDEBAR_COLLAPSED_KEY) === "true";
    } catch {
        // Privacy modes may deny storage; the in-memory defaults still work.
    }
    return {width, collapsed};
}

export function writeSidebarLayout(layout, storage = globalThis.localStorage) {
    const normalized = {
        width: normalizeSidebarWidth(layout?.width),
        collapsed: Boolean(layout?.collapsed),
    };
    try {
        storage?.setItem?.(SIDEBAR_WIDTH_KEY, String(normalized.width));
        storage?.setItem?.(SIDEBAR_COLLAPSED_KEY, String(normalized.collapsed));
    } catch {
        // Keep the current session usable even when persistence is unavailable.
    }
    return normalized;
}
