import {call} from "./api.js";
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
    if (fold) fold.textContent = label(state, "fold", "Fold");
    if (pin) pin.textContent = label(state, "pin", "Pin");
    if (close) close.textContent = label(state, "close", "Close");
    if (through) {
        const show = Boolean(state.showThrough ?? state.ShowThrough);
        through.hidden = !show;
        if (show) {
            through.textContent = label(state, "through", "Through");
        }
    }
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
