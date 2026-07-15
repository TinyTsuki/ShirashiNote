import {icon} from "./icons.js";

export function label(state, ...keys) {
    if (!state || typeof state !== "object") return "";
    for (const key of keys) {
        const value = state[key];
        if (value != null && String(value).trim() !== "") return String(value);
    }
    return "";
}

export function setMenuItem(element, text, iconName, active = false, toggle = false) {
    if (!element) return;
    element.classList.toggle("active", active);
    if (toggle) element.setAttribute("aria-pressed", String(active));
    else element.removeAttribute("aria-pressed");
    element.innerHTML = `<span class="tray-menu-icon">${icon(iconName, 15)}</span><span class="tray-menu-label">${escapeHtml(text)}</span>${active ? `<span class="tray-menu-state" aria-hidden="true">${icon("check", 13)}</span>` : ""}`;
}

export function menuFocusIndex(itemCount, currentIndex, key) {
    if (itemCount <= 0) return -1;
    if (key === "Home") return 0;
    if (key === "End") return itemCount - 1;
    const current = currentIndex >= 0 ? currentIndex : (key === "ArrowUp" ? 0 : -1);
    const step = key === "ArrowUp" ? -1 : 1;
    return (current + step + itemCount) % itemCount;
}

export function bindMenuKeyboard(root, invoke, closeAction) {
    document.addEventListener("keydown", (event) => {
        const items = [...root.querySelectorAll(".tray-menu-item:not([hidden])")];
        if (["ArrowDown", "ArrowUp", "Home", "End"].includes(event.key)) {
            event.preventDefault();
            const next = menuFocusIndex(items.length, items.indexOf(document.activeElement), event.key);
            items[next]?.focus();
        }
        if (event.key === "Escape") void invoke(closeAction);
    });
}

export function focusFirstMenuItem(root) {
    if (root.contains(document.activeElement)) return;
    requestAnimationFrame(() => root.querySelector(".tray-menu-item:not([hidden])")?.focus());
}

export function measuredMenuSize(rect, padding) {
    return {
        width: Math.ceil(Number(rect.width) + Number(padding.left) + Number(padding.right)),
        height: Math.ceil(Number(rect.height) + Number(padding.top) + Number(padding.bottom)),
    };
}

export function todoContextExpansionActions({
    detailToggleVisible = false,
    detailExpanded = false,
    hasChildren = false,
    childrenCollapsed = false,
} = {}) {
    return {
        detail: detailToggleVisible ? (detailExpanded ? "collapse" : "expand") : "",
        children: hasChildren ? (childrenCollapsed ? "expand" : "collapse") : "",
    };
}

export function scheduleMenuMeasurement(root, invoke, resizeAction) {
    requestAnimationFrame(() => requestAnimationFrame(() => {
        const style = getComputedStyle(document.body);
        const bounds = root.getBoundingClientRect();
        const size = measuredMenuSize(
            {width: Math.max(root.scrollWidth, bounds.width), height: Math.max(root.scrollHeight, bounds.height)},
            {
                left: parseFloat(style.paddingLeft) || 0,
                right: parseFloat(style.paddingRight) || 0,
                top: parseFloat(style.paddingTop) || 0,
                bottom: parseFloat(style.paddingBottom) || 0,
            },
        );
        void invoke(resizeAction, size.width, size.height);
    }));
}

function escapeHtml(value) {
    return String(value ?? "").replace(/[&<>"']/g, (ch) => ({"&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"})[ch]);
}
