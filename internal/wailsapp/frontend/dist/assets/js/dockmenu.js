import {call} from "./api.js";
import {icon} from "./icons.js";
import {applyStoredTheme, watchThemeChanges} from "./themes.js";

applyStoredTheme();
watchThemeChanges();

function label(state, ...keys) {
    if (!state || typeof state !== "object") return "";
    for (const key of keys) {
        const value = state[key];
        if (value != null && String(value).trim() !== "") {
            return String(value);
        }
    }
    return "";
}

function apply(state) {
    if (!state || typeof state !== "object") return;
    const fold = document.getElementById("dockMenuFold");
    const pin = document.getElementById("dockMenuPin");
    const through = document.getElementById("dockMenuThrough");
    const close = document.getElementById("dockMenuClose");
    setMenuItem(fold, label(state, "fold", "Fold"), state.folded ?? state.Folded ? "maximize" : "minimize", Boolean(state.folded ?? state.Folded), true);
    setMenuItem(pin, label(state, "pin", "Pin"), state.pinned ?? state.Pinned ? "pinOff" : "pin", Boolean(state.pinned ?? state.Pinned), true);
    setMenuItem(close, label(state, "close", "Close"), "close");
    if (through) {
        const show = Boolean(state.showThrough ?? state.ShowThrough);
        through.hidden = !show;
        if (show) {
            const active = Boolean(state.throughOn ?? state.ThroughOn);
            setMenuItem(through, label(state, "through", "Through"), active ? "pointerOff" : "pointer", active, true);
        }
    }
    if (!document.querySelector("#dockMenuRoot")?.contains(document.activeElement)) requestAnimationFrame(() => fold?.focus());
}

function setMenuItem(element, text, iconName, active = false, toggle = false) {
    if (!element) return;
    element.classList.toggle("active", active);
    if (toggle) element.setAttribute("aria-pressed", String(active));
    else element.removeAttribute("aria-pressed");
    element.innerHTML = `<span class="tray-menu-icon">${icon(iconName, 16)}</span><span class="tray-menu-label">${escapeHtml(text)}</span>${active ? `<span class="tray-menu-state" aria-hidden="true">✓</span>` : ""}`;
}

function escapeHtml(value) {
    return String(value ?? "").replace(/[&<>"']/g, (ch) => ({"&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"}[ch]));
}

window.shirashiDockMenuApply = apply;

async function pullState() {
    try {
        apply(await call("DockMenuState"));
    } catch {
        /* 启动竞态时忽略 */
    }
}

window.shirashiDockMenuPull = pullState;

document.getElementById("dockMenuFold")?.addEventListener("click", () => {
    void call("DockMenuToggleFold");
});
document.getElementById("dockMenuPin")?.addEventListener("click", () => {
    void call("DockMenuTogglePin");
});
document.getElementById("dockMenuThrough")?.addEventListener("click", () => {
    void call("DockMenuToggleThrough");
});
document.getElementById("dockMenuClose")?.addEventListener("click", () => {
    void call("DockMenuClose");
});

void pullState();

document.addEventListener("contextmenu", (event) => event.preventDefault());
document.addEventListener("keydown", (event) => navigateMenu(event));

function navigateMenu(event) {
    const items = [...document.querySelectorAll(".tray-menu-item:not([hidden])")];
    const index = Math.max(0, items.indexOf(document.activeElement));
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
        event.preventDefault();
        const step = event.key === "ArrowDown" ? 1 : -1;
        items[(index + step + items.length) % items.length]?.focus();
    }
    if (event.key === "Escape") void call("DockMenuHide");
}
