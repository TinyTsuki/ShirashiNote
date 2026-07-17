import {bindWindowSurface, call} from "./api.js";
import {t} from "./i18n.js";

let assistedWindowName = "";
let installed = false;
let revealMode = "click";
const EDGE_PEEK_LONG_PRESS_MS = 360;
let peekPress = null;
let peekDragActive = false;
let suppressPeekClickUntil = 0;
let peekMoveQueued = false;

export function edgePeekMarkup() {
    const label = revealLabel();
    return `<button class="edge-peek-tab" data-no-activate="true" type="button" aria-label="${label}" title="${label}">
      <span class="edge-peek-mascot" aria-hidden="true">
        <svg viewBox="0 0 24 24" focusable="false">
          <path class="edge-peek-leaf-back" d="M11.8 10.2C9.2 5.7 5.3 4.4 2.9 5.2c.1 4.1 2.8 7 7.3 7.1"/>
          <path class="edge-peek-leaf-front" d="M12.2 10.3c2-4.7 5.8-6.4 8.6-5.8.2 4.3-2.5 7.4-7.1 7.8"/>
          <path class="edge-peek-stem" d="M12 9.7v5"/>
          <path class="edge-peek-face" d="M7.7 17.1c1.1 2.2 7.5 2.2 8.6 0"/>
          <circle class="edge-peek-eye" cx="9.1" cy="16.1" r=".8"/>
          <circle class="edge-peek-eye" cx="14.9" cy="16.1" r=".8"/>
          <circle class="edge-peek-blush" cx="6.9" cy="17.5" r="1"/>
          <circle class="edge-peek-blush" cx="17.1" cy="17.5" r="1"/>
        </svg>
      </span>
      <span class="edge-peek-sparkle" aria-hidden="true"><svg viewBox="0 0 8 8" focusable="false"><path d="M4 0c.35 2.2 1.8 3.65 4 4-2.2.35-3.65 1.8-4 4C3.65 5.8 2.2 4.35 0 4 2.2 3.65 3.65 2.2 4 0Z"/></svg></span>
    </button>`;
}

export function installEdgeAssist(windowName) {
    assistedWindowName = String(windowName || "");
    bindWindowSurface(assistedWindowName);
    if (!installed) {
        installed = true;
        window.addEventListener("shirashi-edge-peek", (event) => applyEdgeState(event.detail));
        document.addEventListener("click", (event) => {
            if (!event.target.closest?.(".edge-peek-tab") || !assistedWindowName) return;
            event.preventDefault();
            if (performance.now() < suppressPeekClickUntil) return;
            call("RevealEdgeWindow", assistedWindowName).catch(() => {});
        });
        document.addEventListener("pointerdown", beginEdgePeekPress, true);
        document.addEventListener("pointermove", moveEdgePeekPress, true);
        document.addEventListener("pointerup", finishEdgePeekPress, true);
        document.addEventListener("pointercancel", finishEdgePeekPress, true);
        document.addEventListener("pointerover", (event) => {
            if (revealMode !== "hover" || !assistedWindowName) return;
            const tab = event.target.closest?.(".edge-peek-tab");
            if (!tab || (event.relatedTarget && tab.contains(event.relatedTarget))) return;
            call("RevealEdgeWindow", assistedWindowName).catch(() => {});
        });
        window.addEventListener("shirashi-settings-change", refreshEdgeState);
    }
    refreshEdgeState();
}

function beginEdgePeekPress(event) {
    const tab = event.target.closest?.(".edge-peek-tab");
    if (!tab || event.button !== 0 || revealMode !== "click" || !assistedWindowName) return;
    clearPeekPress();
    const token = Symbol("edge-peek-press");
    peekPress = {pointerId: event.pointerId, startX: event.screenX, startY: event.screenY, tab, token, timer: 0};
    tab.setPointerCapture?.(event.pointerId);
    peekPress.timer = setTimeout(async () => {
        if (!peekPress || peekPress.token !== token) return;
        const started = await call("BeginEdgePeekDrag", assistedWindowName).catch(() => false);
        if (!started || !peekPress || peekPress.token !== token) return;
        peekDragActive = true;
        tab.classList.add("dragging");
    }, EDGE_PEEK_LONG_PRESS_MS);
}

function moveEdgePeekPress(event) {
    if (!peekPress || event.pointerId !== peekPress.pointerId) return;
    const distance = Math.hypot(event.screenX - peekPress.startX, event.screenY - peekPress.startY);
    if (!peekDragActive && distance > 8) {
        clearTimeout(peekPress.timer);
        peekPress.timer = 0;
        return;
    }
    if (!peekDragActive) return;
    event.preventDefault();
    event.stopPropagation();
    if (peekMoveQueued) return;
    peekMoveQueued = true;
    requestAnimationFrame(() => {
        peekMoveQueued = false;
        if (peekDragActive && assistedWindowName) call("MoveEdgePeekDrag", assistedWindowName).catch(() => {});
    });
}

function finishEdgePeekPress(event) {
    if (!peekPress || event.pointerId !== peekPress.pointerId) return;
    const tab = peekPress.tab;
    clearTimeout(peekPress.timer);
    tab.releasePointerCapture?.(event.pointerId);
    tab.classList.remove("dragging");
    peekPress = null;
    if (!peekDragActive) return;
    event.preventDefault();
    event.stopPropagation();
    peekDragActive = false;
    suppressPeekClickUntil = performance.now() + 800;
    call("EndEdgePeekDrag", assistedWindowName).catch(() => {});
}

function clearPeekPress() {
    if (!peekPress) return;
    clearTimeout(peekPress.timer);
    peekPress.tab?.classList.remove("dragging");
    peekPress = null;
}

function applyEdgeState(state) {
    const hidden = Boolean(state?.Hidden ?? state?.hidden);
    const edge = String(state?.Edge ?? state?.edge ?? "");
    revealMode = normalizeRevealMode(state?.RevealMode ?? state?.reveal_mode);
    document.documentElement.classList.toggle("edge-peek-active", hidden && Boolean(edge));
    if (hidden && edge) document.documentElement.dataset.edgePeek = edge;
    else delete document.documentElement.dataset.edgePeek;
    const tab = document.querySelector(".edge-peek-tab");
    if (tab) {
        const label = revealLabel();
        tab.title = label;
        tab.setAttribute("aria-label", label);
    }
}

function refreshEdgeState() {
    if (!assistedWindowName) return;
    call("WindowAssistState", assistedWindowName).then(applyEdgeState).catch(() => {});
}

function normalizeRevealMode(value) {
    return String(value || "").trim().toLowerCase() === "hover" ? "hover" : "click";
}

function revealLabel() {
    return revealMode === "hover"
        ? t("edge_peek.reveal_hover", "悬停呼出窗口")
        : t("edge_peek.reveal_click", "点击呼出窗口");
}
