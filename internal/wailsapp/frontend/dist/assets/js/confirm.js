import {call, installFirstClickBridge} from "./api.js";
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
    const okClass = payload.OkDanger || payload.ok_danger ? "danger-btn" : "primary-btn";
    const title = payload.Title ?? payload.title ?? "";
    const message = payload.Message ?? payload.message ?? "";
    const okLabel = payload.OkLabel ?? payload.ok_label ?? "OK";
    const cancelLabel = payload.CancelLabel ?? payload.cancel_label ?? "Cancel";
    document.querySelector("#confirmApp").innerHTML = `
    <section class="window confirm-window">
      <article class="confirm-dialog confirm-window-card">
        <strong>${escapeHtml(title)}</strong>
        <p>${escapeHtml(message)}</p>
        <div class="close-dialog-actions">
          <button class="cancel-btn" data-choice="cancel" type="button">${escapeHtml(cancelLabel)}</button>
          <button class="${okClass}" data-choice="ok" type="button">${escapeHtml(okLabel)}</button>
        </div>
      </article>
    </section>
  `;
    document.querySelector("[data-choice='cancel']")?.addEventListener("click", () => finish(false));
    document.querySelector("[data-choice='ok']")?.addEventListener("click", () => finish(true));
    document.addEventListener("keydown", (event) => {
        if (event.key === "Escape") {
            finish(false);
        }
    });
}

function renderError(message) {
    document.querySelector("#confirmApp").innerHTML = `
    <section class="window confirm-window">
      <article class="confirm-dialog confirm-window-card">
        <strong>Error</strong>
        <p>${escapeHtml(message)}</p>
        <div class="close-dialog-actions">
          <button class="cancel-btn" data-choice="cancel" type="button">OK</button>
        </div>
      </article>
    </section>
  `;
    document.querySelector("[data-choice='cancel']")?.addEventListener("click", () => finish(false));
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
    } catch (err) {
        if (seq !== bootSeq) {
            return;
        }
        renderError(err?.message || "Load failed");
    }
}

document.addEventListener("contextmenu", (event) => event.preventDefault());
boot();
