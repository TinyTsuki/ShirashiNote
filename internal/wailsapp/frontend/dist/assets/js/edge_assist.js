import {bindWindowSurface, call} from "./api.js";

let assistedWindowName = "";
let installed = false;

export function edgePeekMarkup() {
    return `<button class="edge-peek-tab" type="button" aria-label="呼出窗口" title="呼出窗口">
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
            call("RevealEdgeWindow", assistedWindowName).catch(() => {});
        });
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
