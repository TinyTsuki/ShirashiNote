import {call} from "./api.js";
import {icon} from "./icons.js";

let assistedWindowName = "";
let installed = false;

export function edgePeekMarkup() {
    return `<button class="edge-peek-tab" type="button" aria-label="呼出窗口" title="呼出窗口">
      <span class="edge-peek-leaf">${icon("leaf", 19)}</span>
      <span class="edge-peek-sparkle">${icon("sparkles", 11)}</span>
    </button>`;
}

export function installEdgeAssist(windowName) {
    assistedWindowName = String(windowName || "");
    if (!installed) {
        installed = true;
        window.addEventListener("shirashi-edge-peek", (event) => applyEdgeState(event.detail));
        document.addEventListener("pointerenter", (event) => {
            if (event.target.closest?.(".edge-peek-tab") && assistedWindowName) {
                call("RevealEdgeWindow", assistedWindowName).catch(() => {});
            }
        }, true);
    }
    call("WindowAssistState", assistedWindowName).then(applyEdgeState).catch(() => {});
}

function applyEdgeState(state) {
    const hidden = Boolean(state?.Hidden ?? state?.hidden);
    const edge = String(state?.Edge ?? state?.edge ?? "");
    document.documentElement.classList.toggle("edge-peek-active", hidden && Boolean(edge));
    if (hidden && edge) document.documentElement.dataset.edgePeek = edge;
    else delete document.documentElement.dataset.edgePeek;
}
