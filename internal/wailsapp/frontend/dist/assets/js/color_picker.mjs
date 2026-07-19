import {icon} from "./icons.js";

export const CUSTOM_COLOR_STORAGE_KEY = "shirashi.todo.custom_colors.v1";

function defaultStorage() {
    try {
        return globalThis.localStorage;
    } catch {
        return undefined;
    }
}

export function normalizeHexColor(value, fallback = "#EC407A") {
    const text = String(value || "").trim();
    if (/^#[0-9a-f]{6}(?:[0-9a-f]{2})?$/i.test(text)) return text.toUpperCase();
    if (/^#[0-9a-f]{3}(?:[0-9a-f])?$/i.test(text)) {
        return `#${text.slice(1).split("").map((part) => part + part).join("")}`.toUpperCase();
    }
    const safeFallback = String(fallback || "").trim();
    return /^#[0-9a-f]{6}(?:[0-9a-f]{2})?$/i.test(safeFallback) ? safeFallback.toUpperCase() : "#EC407A";
}

export function opaqueHexColor(value) {
    return normalizeHexColor(value).slice(0, 7);
}

export function colorAlphaPercent(value) {
    const color = normalizeHexColor(value);
    if (color.length !== 9) return 100;
    return Math.round(parseInt(color.slice(7, 9), 16) * 100 / 255);
}

export function withColorAlpha(value, percent) {
    const rgb = opaqueHexColor(value);
    const normalized = Math.max(0, Math.min(100, Math.round(Number(percent) || 0)));
    if (normalized >= 100) return rgb;
    const alpha = Math.round(normalized * 255 / 100).toString(16).padStart(2, "0").toUpperCase();
    return `${rgb}${alpha}`;
}

export function normalizeCustomColors(values, presets = []) {
    const presetSet = new Set(presets.map(normalizeHexColor));
    const seen = new Set();
    const colors = [];
    for (const value of Array.isArray(values) ? values : []) {
        const text = String(value || "").trim();
        if (!/^#(?:[0-9a-f]{3}|[0-9a-f]{4}|[0-9a-f]{6}|[0-9a-f]{8})$/i.test(text)) continue;
        const color = normalizeHexColor(text);
        if (presetSet.has(color) || seen.has(color)) continue;
        seen.add(color);
        colors.push(color);
    }
    return colors;
}

export function loadCustomColors(storage = defaultStorage(), presets = []) {
    try {
        return normalizeCustomColors(JSON.parse(storage?.getItem(CUSTOM_COLOR_STORAGE_KEY) || "[]"), presets);
    } catch {
        return [];
    }
}

export function storeCustomColors(colors, storage = defaultStorage(), presets = []) {
    const normalized = normalizeCustomColors(colors, presets);
    try {
        storage?.setItem(CUSTOM_COLOR_STORAGE_KEY, JSON.stringify(normalized));
    } catch {
        // 存储不可用时仍允许当前窗口继续选色。
    }
    return normalized;
}

function paletteMarkup(customColors, presets, current, translate) {
    const custom = customColors.map((color) => `<span class="color-swatch color-swatch-custom" data-custom-swatch="${color}"><button type="button" class="color-dot ${color === current ? "active" : ""}" data-color-choice="${color}" data-custom-color="${color}" style="--color:${color}" title="${color}" aria-label="${color}"></button><button type="button" class="color-dot-delete" data-color-delete="${color}" title="${translate("editor.color_delete_custom", "删除自定义颜色")}" aria-label="${translate("editor.color_delete_custom_named", "删除自定义颜色 {color}").replace("{color}", color)}">${icon("close", 8)}</button></span>`).join("");
    const builtIn = presets.map((color) => `<button type="button" class="color-dot ${color === current ? "active" : ""}" data-color-choice="${color}" data-color-preset="${color}" style="--color:${color}" title="${color}" aria-label="${color}"></button>`).join("");
    return `${custom}${builtIn}<button type="button" class="color-dot color-dot-custom" data-color-custom-trigger title="${translate("editor.color_custom", "自定义颜色")}" aria-label="${translate("editor.color_custom", "自定义颜色")}" aria-expanded="false"><span aria-hidden="true"></span></button>`;
}

export function colorPickerMarkup({value, colors, translate, customColors}) {
    const current = normalizeHexColor(value);
    const presets = colors.map(normalizeHexColor);
    const stored = normalizeCustomColors(customColors ?? loadCustomColors(defaultStorage(), presets), presets);
    return `<div class="color-picker" data-color-picker data-color-value="${current}">
      <div class="color-picker-palette" data-color-picker-palette role="listbox" aria-label="${translate("editor.color_presets", "预设颜色")}">${paletteMarkup(stored, presets, current, translate)}</div>
      <div class="color-picker-custom-panel" data-color-custom-panel hidden>
        <span class="color-picker-custom-preview" style="--color:${current}" aria-hidden="true"></span>
        <span class="color-picker-value">${current}</span>
        <label class="color-picker-native">${icon("palette", 15)}<span>${translate("editor.color_open_custom", "打开调色盘")}</span><input data-color-native type="color" value="${opaqueHexColor(current)}"/></label>
        <label class="color-picker-alpha"><span>${translate("editor.color_alpha", "不透明度")}</span><input data-color-alpha type="range" min="0" max="100" step="1" value="${colorAlphaPercent(current)}"/><output data-color-alpha-value>${colorAlphaPercent(current)}%</output></label>
        <button class="color-picker-confirm" data-color-custom-confirm type="button">${icon("check", 14)}<span>${translate("dialog.confirm", "确定")}</span></button>
      </div>
    </div>`;
}

export function bindColorPicker(root, {onChange, translate = (_key, fallback) => fallback}) {
    const picker = root?.querySelector?.("[data-color-picker]");
    if (!picker) return;
    const palette = picker.querySelector("[data-color-picker-palette]");
    const customPanel = picker.querySelector("[data-color-custom-panel]");
    const nativeInput = picker.querySelector("[data-color-native]");
    const alphaInput = picker.querySelector("[data-color-alpha]");
    const confirmButton = picker.querySelector("[data-color-custom-confirm]");
    const presets = Array.from(palette.querySelectorAll("[data-color-preset]"), (button) => button.dataset.colorPreset);
    const storage = defaultStorage();
    let customColors = loadCustomColors(storage, presets);
    let pendingColor = normalizeHexColor(picker.dataset.colorValue);

    const updateCustomPreview = (color) => {
        pendingColor = normalizeHexColor(color, pendingColor);
        const label = picker.querySelector(".color-picker-value");
        if (label) label.textContent = pendingColor;
        picker.querySelector(".color-picker-custom-preview")?.style.setProperty("--color", pendingColor);
        if (nativeInput) nativeInput.value = opaqueHexColor(pendingColor);
        if (alphaInput) alphaInput.value = String(colorAlphaPercent(pendingColor));
        const alphaValue = picker.querySelector("[data-color-alpha-value]");
        if (alphaValue) alphaValue.textContent = `${colorAlphaPercent(pendingColor)}%`;
    };
    const setCustomOpen = (open) => {
        customPanel.hidden = !open;
        const trigger = picker.querySelector("[data-color-custom-trigger]");
        trigger?.setAttribute("aria-expanded", String(open));
        picker.classList.toggle("custom-open", open);
        if (open) {
            updateCustomPreview(picker.dataset.colorValue);
            requestAnimationFrame(() => customPanel.scrollIntoView({block: "nearest"}));
        }
    };
    const renderPalette = () => {
        const current = normalizeHexColor(picker.dataset.colorValue);
        palette.innerHTML = paletteMarkup(customColors, presets, current, translate);
        palette.querySelectorAll("[data-color-choice]").forEach((button) => button.addEventListener("click", () => {
            apply(button.dataset.colorChoice);
            setCustomOpen(false);
        }));
        palette.querySelectorAll("[data-color-delete]").forEach((button) => button.addEventListener("click", () => {
            const deleted = normalizeHexColor(button.dataset.colorDelete);
            customColors = storeCustomColors(customColors.filter((color) => color !== deleted), storage, presets);
            if (normalizeHexColor(picker.dataset.colorValue) === deleted) {
                apply(customColors[0] || presets[0] || "#EC407A");
            } else {
                renderPalette();
            }
        }));
        palette.querySelector("[data-color-custom-trigger]")?.addEventListener("click", () => setCustomOpen(customPanel.hidden));
    };
    const apply = (value) => {
        const color = normalizeHexColor(value, picker.dataset.colorValue || "#EC407A");
        picker.dataset.colorValue = color;
        updateCustomPreview(color);
        renderPalette();
        onChange?.(color);
    };

    nativeInput?.addEventListener("input", () => updateCustomPreview(withColorAlpha(nativeInput.value, colorAlphaPercent(pendingColor))));
    alphaInput?.addEventListener("input", () => updateCustomPreview(withColorAlpha(pendingColor, alphaInput.value)));
    confirmButton?.addEventListener("click", () => {
        const color = normalizeHexColor(pendingColor);
        if (!presets.includes(color)) {
            customColors = storeCustomColors([color, ...customColors.filter((item) => item !== color)], storage, presets);
        }
        apply(color);
        setCustomOpen(false);
    });
    const onStorage = (event) => {
        if (event.key !== CUSTOM_COLOR_STORAGE_KEY) return;
        if (!picker.isConnected) {
            window.removeEventListener("storage", onStorage);
            return;
        }
        customColors = loadCustomColors(storage, presets);
        renderPalette();
    };
    window.addEventListener("storage", onStorage);
    renderPalette();
}
