import {call} from "./api.js";
import {icon} from "./icons.js";
import {applyStoredTheme, watchThemeChanges} from "./themes.js";

applyStoredTheme();
watchThemeChanges();

function apply(labels) {
    if (!labels || typeof labels !== "object") return;
    const open = document.getElementById("trayOpen");
    const float = document.getElementById("trayFloat");
    const through = document.getElementById("trayThrough");
    const quit = document.getElementById("trayQuit");
    setMenuItem(open, labels.open, "layout");
    setMenuItem(float, labels.float, "float", Boolean(labels.floatActive), true);
    setMenuItem(through, labels.through, labels.throughActive ? "pointerOff" : "pointer", Boolean(labels.throughActive), true);
    setMenuItem(quit, labels.quit, "close");
    if (!document.querySelector("#trayMenuRoot")?.contains(document.activeElement)) requestAnimationFrame(() => open?.focus());
}

function setMenuItem(element, label, iconName, active = false, toggle = false) {
    if (!element) return;
    element.classList.toggle("active", active);
    if (toggle) element.setAttribute("aria-pressed", String(active));
    else element.removeAttribute("aria-pressed");
    element.innerHTML = `<span class="tray-menu-icon">${icon(iconName, 16)}</span><span class="tray-menu-label">${escapeHtml(label)}</span>${active ? `<span class="tray-menu-state" aria-hidden="true">✓</span>` : ""}`;
}

function escapeHtml(value) {
    return String(value ?? "").replace(/[&<>"']/g, (ch) => ({"&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"}[ch]));
}

window.shirashiTrayMenuApply = apply;

async function pullState() {
    try {
        const st = await call("TrayMenuState");
        apply(st);
    } catch {
        /* 桌面外或启动竞态时忽略 */
    }
}

document.getElementById("trayOpen")?.addEventListener("click", () => {
    void call("TrayMenuOpenMain");
});
document.getElementById("trayFloat")?.addEventListener("click", () => {
    void call("TrayMenuToggleFloat");
});
document.getElementById("trayThrough")?.addEventListener("click", () => {
    void call("TrayMenuToggleThrough");
});
document.getElementById("trayQuit")?.addEventListener("click", () => {
    void call("TrayMenuQuit");
});

void pullState();

document.addEventListener("contextmenu", (event) => event.preventDefault());
document.addEventListener("keydown", (event) => navigateMenu(event, "TrayMenuHide"));

function navigateMenu(event, closeAction) {
    const items = [...document.querySelectorAll(".tray-menu-item:not([hidden])")];
    const index = Math.max(0, items.indexOf(document.activeElement));
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
        event.preventDefault();
        const step = event.key === "ArrowDown" ? 1 : -1;
        items[(index + step + items.length) % items.length]?.focus();
    }
    if (event.key === "Escape") void call(closeAction);
}
