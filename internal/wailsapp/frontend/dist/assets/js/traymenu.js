import {call} from "./api.js";
import {bindMenuKeyboard, focusFirstMenuItem, scheduleMenuMeasurement, setMenuItem} from "./menu.mjs";
import {applyStoredTheme, watchThemeChanges} from "./themes.js";

const menuRoot = document.getElementById("trayMenuRoot");

applyStoredTheme();
watchThemeChanges(() => scheduleMenuMeasurement(menuRoot, call, "TrayMenuResize"));

function apply(labels) {
    if (!labels || typeof labels !== "object") return;
    setMenuItem(document.getElementById("trayOpen"), labels.open, "layout");
    setMenuItem(document.getElementById("trayFloat"), labels.float, "float", Boolean(labels.floatActive), true);
    setMenuItem(document.getElementById("trayThrough"), labels.through, labels.throughActive ? "pointerOff" : "pointer", Boolean(labels.throughActive), true);
    setMenuItem(document.getElementById("trayQuit"), labels.quit, "close");
    focusFirstMenuItem(menuRoot);
    scheduleMenuMeasurement(menuRoot, call, "TrayMenuResize");
}

window.shirashiTrayMenuApply = apply;

async function pullState() {
    try {
        apply(await call("TrayMenuState"));
    } catch {
        // 桌面外或启动竞态时忽略。
    }
}

document.getElementById("trayOpen")?.addEventListener("click", () => void call("TrayMenuOpenMain"));
document.getElementById("trayFloat")?.addEventListener("click", () => void call("TrayMenuToggleFloat"));
document.getElementById("trayThrough")?.addEventListener("click", () => void call("TrayMenuToggleThrough"));
document.getElementById("trayQuit")?.addEventListener("click", () => void call("TrayMenuQuit"));
document.addEventListener("contextmenu", (event) => event.preventDefault());
bindMenuKeyboard(menuRoot, call, "TrayMenuHide");

void pullState();
