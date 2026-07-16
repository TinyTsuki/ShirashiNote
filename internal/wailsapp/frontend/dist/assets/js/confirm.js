import {bindWindowSurface, call, installFirstClickBridge} from "./api.js";
import {icon} from "./icons.js";
import {applyStoredTheme} from "./themes.js";

installFirstClickBridge("confirm");

let bootSeq = 0;
let finished = false;

function parseConfirmId() {
    const raw = new URLSearchParams(location.search).get("id");
    if (!raw || !/^\d+$/.test(raw)) {
        return 0;
    }
    const id = Number.parseInt(raw, 10);
    return Number.isSafeInteger(id) && id > 0 ? id : 0;
}

const confirmId = parseConfirmId();

function escapeHtml(value) {
    return String(value ?? "").replace(/[&<>"']/g, (ch) => ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#39;",
    }[ch]));
}

function render(payload) {
    applyStoredTheme();
    const dangerous = Boolean(payload.OkDanger || payload.ok_danger);
    const okClass = dangerous ? "danger" : "primary";
    const title = payload.Title ?? payload.title ?? "";
    const message = payload.Message ?? payload.message ?? "";
    const okLabel = payload.OkLabel ?? payload.ok_label ?? "OK";
    const cancelLabel = payload.CancelLabel ?? payload.cancel_label ?? "Cancel";
    document.querySelector("#confirmApp").innerHTML = `
      <section class="window editor-window confirm-dialog confirm-window-card window-capture-target ${dangerous ? "danger" : ""}" role="dialog" aria-modal="true" aria-labelledby="confirmTitle" aria-describedby="confirmMessage" data-window-capture-target>
        <header class="confirm-dialog-head">
          <span class="confirm-dialog-icon">${icon(dangerous ? "warn" : "checkCircle", 19)}</span>
          <strong id="confirmTitle">${escapeHtml(title)}</strong>
        </header>
        <p id="confirmMessage">${escapeHtml(message)}</p>
        <footer class="confirm-dialog-actions">
          <button class="confirm-action secondary" data-choice="cancel" type="button">${escapeHtml(cancelLabel)}</button>
          <button class="confirm-action ${okClass}" data-choice="ok" type="button">${icon("check", 14)} ${escapeHtml(okLabel)}</button>
        </footer>
      </section>
  `;
    document.querySelector("[data-choice='cancel']")?.addEventListener("click", () => finish(false));
    document.querySelector("[data-choice='ok']")?.addEventListener("click", () => finish(true));
    bindWindowSurface(`confirm-${confirmId}`);
    requestAnimationFrame(() => document.querySelector("[data-choice='cancel']")?.focus());
    document.addEventListener("keydown", (event) => {
        if (event.key === "Escape") {
            finish(false);
        }
    });
}

function renderError(message) {
    applyStoredTheme();
    document.querySelector("#confirmApp").innerHTML = `
      <section class="window editor-window confirm-dialog confirm-window-card window-capture-target" data-window-capture-target>
        <header class="confirm-dialog-head"><span class="confirm-dialog-icon">${icon("warn", 19)}</span><strong>Error</strong></header>
        <p>${escapeHtml(message)}</p>
        <footer class="confirm-dialog-actions"><button class="confirm-action secondary" data-choice="cancel" type="button">OK</button></footer>
      </section>
  `;
    document.querySelector("[data-choice='cancel']")?.addEventListener("click", () => finish(false));
    bindWindowSurface(`confirm-${confirmId}`);
}

async function finish(ok) {
    if (finished || !confirmId) {
        return;
    }
    finished = true;
    document.querySelectorAll("[data-choice]").forEach((btn) => {
        btn.disabled = true;
    });
    try {
        await call("FinishConfirm", confirmId, ok);
    } catch {
        // Window may already be closing.
    }
}

async function boot() {
    const seq = ++bootSeq;
    if (!confirmId) {
        renderError("Invalid confirm id");
        return;
    }
    try {
        const payload = await call("GetConfirmPayload", confirmId);
        if (seq !== bootSeq) {
            return;
        }
        render(payload);
        await call("ConfirmReady", confirmId);
    } catch (err) {
        if (seq !== bootSeq) {
            return;
        }
        renderError(err?.message || "Load failed");
    }
}

document.addEventListener("contextmenu", (event) => event.preventDefault());
boot();
