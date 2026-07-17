import {call} from "./api.js";
import {bindMenuKeyboard, focusFirstMenuItem, label, scheduleMenuMeasurement, setMenuItem} from "./menu.mjs";
import {applyStoredTheme, watchThemeChanges} from "./themes.js";

const menuRoot = document.getElementById("dockMenuRoot");

applyStoredTheme();
watchThemeChanges(() => scheduleMenuMeasurement(menuRoot, call, "DockMenuResize"));

function apply(state) {
    if (!state || typeof state !== "object") return;
    const fold = document.getElementById("dockMenuFold");
    const through = document.getElementById("dockMenuThrough");
    const folded = Boolean(state.folded ?? state.Folded);
    const pinned = Boolean(state.pinned ?? state.Pinned);
    setMenuItem(document.getElementById("dockMenuExpandAll"), label(state, "expandAll", "Expand all content"), "unfold");
    setMenuItem(document.getElementById("dockMenuCollapseAll"), label(state, "collapseAll", "Collapse all content"), "fold");
    setMenuItem(fold, label(state, "fold", "Fold"), folded ? "maximize" : "minimize", folded, true);
    setMenuItem(document.getElementById("dockMenuPin"), label(state, "pin", "Pin"), pinned ? "pinOff" : "pin", pinned, true);
    setMenuItem(document.getElementById("dockMenuClose"), label(state, "close", "Close"), "close");
    const showThrough = Boolean(state.showThrough ?? state.ShowThrough);
    through.hidden = !showThrough;
    if (showThrough) {
        const active = Boolean(state.throughOn ?? state.ThroughOn);
        setMenuItem(through, label(state, "through", "Through"), active ? "pointerOff" : "pointer", active, true);
    }
    focusFirstMenuItem(menuRoot);
    scheduleMenuMeasurement(menuRoot, call, "DockMenuResize");
}

window.shirashiDockMenuApply = apply;

async function pullState() {
    try {
        apply(await call("DockMenuState"));
    } catch {
        // 桌面外或启动竞态时忽略。
    }
}

window.shirashiDockMenuPull = pullState;

document.getElementById("dockMenuFold")?.addEventListener("click", () => void call("DockMenuToggleFold"));
document.getElementById("dockMenuExpandAll")?.addEventListener("click", () => void call("DockMenuExpandAll"));
document.getElementById("dockMenuCollapseAll")?.addEventListener("click", () => void call("DockMenuCollapseAll"));
document.getElementById("dockMenuPin")?.addEventListener("click", () => void call("DockMenuTogglePin"));
document.getElementById("dockMenuThrough")?.addEventListener("click", () => void call("DockMenuToggleThrough"));
document.getElementById("dockMenuClose")?.addEventListener("click", () => void call("DockMenuClose"));
document.addEventListener("contextmenu", (event) => event.preventDefault());
bindMenuKeyboard(menuRoot, call, "DockMenuHide");

void pullState();
