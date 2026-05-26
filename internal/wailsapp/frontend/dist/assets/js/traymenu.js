import {call} from "./api.js";
import {applyStoredTheme, watchThemeChanges} from "./themes.js";

applyStoredTheme();
watchThemeChanges();

function apply(labels) {
    if (!labels || typeof labels !== "object") return;
    const open = document.getElementById("trayOpen");
    const float = document.getElementById("trayFloat");
    const through = document.getElementById("trayThrough");
    const quit = document.getElementById("trayQuit");
    if (open) open.textContent = labels.open ?? "";
    if (float) float.textContent = labels.float ?? "";
    if (through) through.textContent = labels.through ?? "";
    if (quit) quit.textContent = labels.quit ?? "";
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
