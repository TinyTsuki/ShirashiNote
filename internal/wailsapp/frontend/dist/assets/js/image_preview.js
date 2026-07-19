import {beginWindowDrag, bindWindowResizeHandles, call, installFirstClickBridge, windowResizeHandlesMarkup} from "./api.js";
import {icon} from "./icons.js";
import {applyStoredTheme} from "./themes.js";
import {installWebErrorReporting} from "./weblog.js";

const params = new URLSearchParams(location.search);
const source = params.get("src") || "";
const alt = params.get("alt") || "图片预览";
const PREVIEW_MODE_KEY = "shirashi.image-preview-mode.v1";
let scale = 1;
let rotation = 0;
let offsetX = 0;
let offsetY = 0;
let dragging = null;
let previewMode = localStorage.getItem(PREVIEW_MODE_KEY) === "light" ? "light" : "dark";
let fullscreen = false;
let fullscreenSyncTimer = 0;

installWebErrorReporting("image-preview");
installFirstClickBridge("image-preview");
applyStoredTheme();

document.querySelector("#imagePreviewApp").innerHTML = `
  <section class="window image-preview-window window-capture-target" data-window-capture-target>
    <header class="titlebar">
      <div class="titlebar-left" data-image-title-drag title="双击切换全屏">${icon("image", 16)}<div class="titlebar-title">${escapeHtml(alt || "图片预览")}</div></div>
      <div class="titlebar-actions window-controls">
        <button class="control-btn" data-action="preview-mode" type="button"></button>
        <button class="control-btn" data-action="fullscreen" type="button"></button>
        <button class="control-btn close" data-action="close" type="button" title="关闭">${icon("close", 12)}</button>
      </div>
    </header>
    <div class="image-preview-stage" data-image-stage>
      <img class="image-preview-media" data-image-media src="${escapeAttr(source)}" alt="${escapeAttr(alt)}" draggable="false"/>
      <div class="image-preview-loading">正在打开图片…</div>
    </div>
    <footer class="image-preview-toolbar">
      <div class="image-preview-tools">
        <button type="button" data-action="zoom-out" title="缩小">${icon("minus", 14)}</button>
        <button type="button" data-action="fit" title="适应窗口">适应</button>
        <button type="button" data-action="actual" title="实际大小">100%</button>
        <button type="button" data-action="zoom-in" title="放大">${icon("plus", 14)}</button>
        <button type="button" data-action="rotate" title="顺时针旋转">${icon("reset", 14)}</button>
      </div>
      <span class="image-preview-scale" data-scale-label>100%</span>
    </footer>
    ${windowResizeHandlesMarkup()}
  </section>`;

const stage = document.querySelector("[data-image-stage]");
const media = document.querySelector("[data-image-media]");
const titleDrag = document.querySelector("[data-image-title-drag]");

function setPreviewMode(mode) {
    previewMode = mode === "light" ? "light" : "dark";
    localStorage.setItem(PREVIEW_MODE_KEY, previewMode);
    document.documentElement.dataset.imagePreviewMode = previewMode;
    const button = document.querySelector('[data-action="preview-mode"]');
    if (button) {
        const nextDark = previewMode === "light";
        button.innerHTML = icon(nextDark ? "moon" : "sun", 13);
        button.title = nextDark ? "切换为暗色背景" : "切换为亮色背景";
        button.setAttribute("aria-label", button.title);
    }
}

function syncFullscreen(value) {
    fullscreen = Boolean(value);
    document.documentElement.classList.toggle("image-preview-fullscreen", fullscreen);
    const button = document.querySelector('[data-action="fullscreen"]');
    if (button) {
        button.innerHTML = icon(fullscreen ? "fullscreenExit" : "maximize", 13);
        button.title = fullscreen ? "退出全屏" : "全屏预览";
        button.setAttribute("aria-label", button.title);
    }
}

function updateTransform() {
    media.style.transform = `translate(${offsetX}px, ${offsetY}px) rotate(${rotation}deg) scale(${scale})`;
    document.querySelector("[data-scale-label]").textContent = `${Math.round(scale * 100)}%`;
}

function fitImage() {
    if (!media.naturalWidth || !media.naturalHeight) return;
    const quarterTurn = Math.abs(rotation / 90) % 2 === 1;
    const width = quarterTurn ? media.naturalHeight : media.naturalWidth;
    const height = quarterTurn ? media.naturalWidth : media.naturalHeight;
    scale = Math.min(1, (stage.clientWidth - 48) / width, (stage.clientHeight - 48) / height);
    offsetX = offsetY = 0;
    updateTransform();
}

function zoom(factor) {
    scale = Math.max(0.1, Math.min(8, scale * factor));
    updateTransform();
}

media.addEventListener("load", () => {
    stage.classList.add("loaded");
    fitImage();
});
media.addEventListener("error", () => {
    document.querySelector(".image-preview-loading").textContent = "图片无法加载";
});
stage.addEventListener("wheel", (event) => {
    event.preventDefault();
    zoom(event.deltaY < 0 ? 1.12 : 1 / 1.12);
}, {passive: false});
stage.addEventListener("pointerdown", (event) => {
    if (event.button !== 0) return;
    dragging = {id: event.pointerId, x: event.clientX, y: event.clientY, offsetX, offsetY};
    stage.setPointerCapture(event.pointerId);
    stage.classList.add("dragging");
});
stage.addEventListener("pointermove", (event) => {
    if (!dragging || dragging.id !== event.pointerId) return;
    offsetX = dragging.offsetX + event.clientX - dragging.x;
    offsetY = dragging.offsetY + event.clientY - dragging.y;
    updateTransform();
});
stage.addEventListener("pointerup", (event) => {
    if (dragging?.id !== event.pointerId) return;
    dragging = null;
    stage.releasePointerCapture(event.pointerId);
    stage.classList.remove("dragging");
});

document.querySelectorAll("[data-action]").forEach((button) => button.addEventListener("click", async () => {
    const action = button.dataset.action;
    if (action === "close") {
        syncFullscreen(false);
        return call("HideAuxWindow", "image-preview");
    }
    if (action === "fullscreen") return syncFullscreen(await call("ToggleImagePreviewFullscreen"));
    if (action === "preview-mode") return setPreviewMode(previewMode === "light" ? "dark" : "light");
    if (action === "zoom-in") zoom(1.2);
    if (action === "zoom-out") zoom(1 / 1.2);
    if (action === "fit") fitImage();
    if (action === "actual") { scale = 1; offsetX = offsetY = 0; updateTransform(); }
    if (action === "rotate") { rotation = (rotation + 90) % 360; fitImage(); }
}));
stage.addEventListener("dblclick", () => call("ToggleImagePreviewFullscreen").then(syncFullscreen).catch(() => {}));
let titlePointer = null;
titleDrag?.addEventListener("dblclick", (event) => {
    event.preventDefault();
    call("ToggleImagePreviewFullscreen").then(syncFullscreen).catch(() => {});
});
titleDrag?.addEventListener("pointerdown", (event) => {
    if (event.button !== 0) return;
    titlePointer = {id: event.pointerId, x: event.clientX, y: event.clientY, started: false};
    titleDrag.setPointerCapture?.(event.pointerId);
});
titleDrag?.addEventListener("pointermove", async (event) => {
    if (!titlePointer || titlePointer.id !== event.pointerId || titlePointer.started) return;
    if (Math.hypot(event.clientX - titlePointer.x, event.clientY - titlePointer.y) < 4) return;
    titlePointer.started = true;
    event.preventDefault();
    if (fullscreen) {
        const anchorPermille = Math.round(Math.max(0, Math.min(1, event.clientX / Math.max(1, innerWidth))) * 1000);
        syncFullscreen(await call(
            "ExitImagePreviewFullscreenAt",
            Math.round(event.screenX),
            Math.round(event.screenY),
            anchorPermille,
            Math.round(event.clientY),
        ).catch(() => false));
        await new Promise((resolve) => requestAnimationFrame(resolve));
    }
    await beginWindowDrag().catch(() => {});
});
const clearTitlePointer = (event) => {
    if (titlePointer?.id !== event.pointerId) return;
    titleDrag?.releasePointerCapture?.(event.pointerId);
    titlePointer = null;
};
titleDrag?.addEventListener("pointerup", clearTitlePointer);
titleDrag?.addEventListener("pointercancel", clearTitlePointer);
window.addEventListener("resize", () => {
    fitImage();
    window.clearTimeout(fullscreenSyncTimer);
    fullscreenSyncTimer = window.setTimeout(() => {
        call("IsImagePreviewFullscreen").then(syncFullscreen).catch(() => {});
    }, 80);
});
window.addEventListener("keydown", (event) => {
    if (event.key === "Escape") {
        if (fullscreen) call("ToggleImagePreviewFullscreen").then(syncFullscreen).catch(() => {});
        else call("HideAuxWindow", "image-preview");
    }
    if (event.key.toLowerCase() === "f") call("ToggleImagePreviewFullscreen").then(syncFullscreen).catch(() => {});
});
bindWindowResizeHandles(document, "image-preview");
setPreviewMode(previewMode);
call("IsImagePreviewFullscreen").then(syncFullscreen).catch(() => syncFullscreen(false));

function escapeHtml(value) {
    return String(value ?? "").replace(/[&<>"']/g, (character) => ({"&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"}[character]));
}
function escapeAttr(value) { return escapeHtml(value).replace(/`/g, "&#96;"); }
