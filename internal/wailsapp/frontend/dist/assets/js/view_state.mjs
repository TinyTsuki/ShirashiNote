const DEFAULT_DETAIL_EDITOR_HEIGHT = 80;
const MIN_DETAIL_EDITOR_HEIGHT = 76;
const MAX_DETAIL_EDITOR_HEIGHT = 1600;

export function normalizeDetailEditorHeight(value) {
    const height = Number(value);
    if (!Number.isFinite(height)) return DEFAULT_DETAIL_EDITOR_HEIGHT;
    return Math.min(MAX_DETAIL_EDITOR_HEIGHT, Math.max(MIN_DETAIL_EDITOR_HEIGHT, Math.round(height)));
}

export function detailEditorHeightStyle(value) {
    return `height:${normalizeDetailEditorHeight(value)}px`;
}

export function stickyContentModel(todo, untitled = "Untitled") {
    const title = String(todo?.Title ?? todo?.title ?? "").trim() || untitled;
    const detail = String(todo?.Detail ?? todo?.detail ?? "").trim();
    return {
        title,
        body: detail || title,
        titleOnly: !detail,
    };
}

export function detailNeedsToggle(scrollHeight, clientHeight) {
    return Number(scrollHeight) - Number(clientHeight) > 1;
}

export function localDayKey(value = new Date()) {
    const date = value instanceof Date ? value : new Date(value);
    const year = date.getFullYear();
    const month = String(date.getMonth() + 1).padStart(2, "0");
    const day = String(date.getDate()).padStart(2, "0");
    return `${year}-${month}-${day}`;
}

export function shouldRebuildForDay(previousDayKey, now = new Date()) {
    return previousDayKey !== localDayKey(now);
}

export function restoreInputFocus(root, selector) {
    const input = root?.querySelector?.(selector);
    if (!input) return false;
    input.focus?.();
    input.setSelectionRange?.(String(input.value || "").length, String(input.value || "").length);
    return true;
}

export function restoreScrollTop(scroller, scrollTop) {
    if (!scroller) return false;
    scroller.scrollTop = Math.max(0, Number(scrollTop) || 0);
    return true;
}

export function scrollRestoreValue(currentScrollTop, pendingScrollTop, preserve) {
    if (!preserve) return 0;
    if (pendingScrollTop !== null && pendingScrollTop !== undefined) {
        return Math.max(0, Number(pendingScrollTop) || 0);
    }
    return Math.max(0, Number(currentScrollTop) || 0);
}
