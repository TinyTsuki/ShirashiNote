export const ACCESSIBILITY_STORAGE_KEY = "shirashi.accessibility";

function clampNumber(value, min, max, fallback) {
    const number = Math.round(Number(value));
    if (!Number.isFinite(number) || number <= 0) return fallback;
    return Math.max(min, Math.min(max, number));
}

export function normalizeAccessibility(value = {}) {
    return {
        uiScale: clampNumber(value.uiScale ?? value.UIScale ?? value.ui_scale, 75, 160, 100),
        fontSize: clampNumber(value.fontSize ?? value.UIFontSize ?? value.ui_font_size, 11, 20, 13),
    };
}

export function accessibilityViewportPercent(uiScale) {
    const normalized = normalizeAccessibility({uiScale}).uiScale;
    return Number((10000 / normalized).toFixed(4));
}

export function accessibilityLayoutMode(viewportWidth, uiScale) {
    const normalized = normalizeAccessibility({uiScale}).uiScale;
    const logicalWidth = Math.max(0, Number(viewportWidth) || 0) * 100 / normalized;
    if (logicalWidth < 560) return "narrow";
    if (logicalWidth < 860) return "compact";
    return "wide";
}

export function shouldRebuildSettingsForAppearanceChange(reason) {
    return reason !== "accessibility";
}

export function readAccessibility(storage = globalThis.localStorage) {
    if (!storage) return normalizeAccessibility();
    try {
        return normalizeAccessibility(JSON.parse(storage.getItem(ACCESSIBILITY_STORAGE_KEY) || "{}"));
    } catch {
        return normalizeAccessibility();
    }
}

export function writeAccessibility(value, storage = globalThis.localStorage) {
    const normalized = normalizeAccessibility(value);
    storage?.setItem(ACCESSIBILITY_STORAGE_KEY, JSON.stringify(normalized));
    return normalized;
}

export function applyAccessibility(value = readAccessibility(), root = globalThis.document?.documentElement) {
    const normalized = normalizeAccessibility(value);
    if (!root) return normalized;
    const viewportPercent = accessibilityViewportPercent(normalized.uiScale);
    root.style.zoom = String(normalized.uiScale / 100);
    root.style.removeProperty("width");
    root.style.removeProperty("height");
    root.style.setProperty("--ui-viewport-height", `${viewportPercent}vh`);
    root.style.setProperty("--ui-viewport-width", `${viewportPercent}vw`);
    root.style.setProperty("--base-font-size", `${normalized.fontSize}px`);
    root.style.setProperty("--content-font-scale", String(normalized.fontSize / 13));
    root.dataset.uiLayout = accessibilityLayoutMode(globalThis.innerWidth, normalized.uiScale);
    return normalized;
}

export function syncAccessibilityFromSettings(settings, storage = globalThis.localStorage, root = globalThis.document?.documentElement) {
    const previous = readAccessibility(storage);
    const normalized = writeAccessibility(settings, storage);
    applyAccessibility(normalized, root);
    if (previous.uiScale === normalized.uiScale && previous.fontSize === normalized.fontSize) return normalized;
    globalThis.window?.dispatchEvent?.(new CustomEvent("shirashi-accessibility", {detail: normalized}));
    try {
        new BroadcastChannel("shirashi-accessibility").postMessage(normalized);
    } catch {
        // Cross-window sync is best effort on older WebView runtimes.
    }
    return normalized;
}

if (globalThis.window && !globalThis.window.__shirashiAccessibilityResizeBound) {
    globalThis.window.__shirashiAccessibilityResizeBound = true;
    let resizeFrame = 0;
    globalThis.window.addEventListener("resize", () => {
        cancelAnimationFrame(resizeFrame);
        resizeFrame = requestAnimationFrame(() => applyAccessibility(readAccessibility()));
    });
}
