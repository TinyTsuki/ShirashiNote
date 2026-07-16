import {icon} from "./icons.js";

export function normalizeHexColor(value, fallback = "#EC407A") {
    const text = String(value || "").trim();
    if (/^#[0-9a-f]{6}$/i.test(text)) return text.toUpperCase();
    if (/^#[0-9a-f]{3}$/i.test(text)) {
        return `#${text.slice(1).split("").map((part) => part + part).join("")}`.toUpperCase();
    }
    return fallback.toUpperCase();
}

export function colorPickerMarkup({value, colors, translate}) {
    const current = normalizeHexColor(value);
    const presets = colors.map(normalizeHexColor);
    const custom = !presets.includes(current);
    return `<div class="color-picker ${custom ? "custom" : ""}" data-color-picker data-color-value="${current}">
      <div class="color-picker-palette" role="listbox" aria-label="${translate("editor.color_presets", "预设颜色")}">
        ${presets.map((color) => `<button type="button" class="color-dot ${color === current ? "active" : ""}" data-color-choice="${color}" style="--color:${color}" title="${color}" aria-label="${color}"></button>`).join("")}
        <button type="button" class="color-dot color-dot-custom ${custom ? "active" : ""}" data-color-custom-trigger title="${translate("editor.color_custom", "自定义颜色")}" aria-label="${translate("editor.color_custom", "自定义颜色")}" aria-expanded="false"><span aria-hidden="true"></span></button>
      </div>
      <div class="color-picker-custom-panel" data-color-custom-panel hidden>
        <span class="color-picker-custom-preview" style="--color:${current}" aria-hidden="true"></span>
        <span class="color-picker-value">${current}</span>
        <label class="color-picker-native">${icon("palette", 15)}<span>${translate("editor.color_open_custom", "打开调色盘")}</span><input data-color-native type="color" value="${current}"/></label>
      </div>
    </div>`;
}

export function bindColorPicker(root, {onChange}) {
    const picker = root?.querySelector?.("[data-color-picker]");
    if (!picker) return;
    const customTrigger = picker.querySelector("[data-color-custom-trigger]");
    const customPanel = picker.querySelector("[data-color-custom-panel]");
    const nativeInput = picker.querySelector("[data-color-native]");
    const presetValues = Array.from(picker.querySelectorAll("[data-color-choice]"), (button) => button.dataset.colorChoice);
    const setCustomOpen = (open) => {
        customPanel.hidden = !open;
        customTrigger.setAttribute("aria-expanded", String(open));
        picker.classList.toggle("custom-open", open);
        if (open) requestAnimationFrame(() => customPanel.scrollIntoView({block: "nearest"}));
    };
    const apply = (value) => {
        const color = normalizeHexColor(value, picker.dataset.colorValue || "#EC407A");
        const custom = !presetValues.includes(color);
        picker.dataset.colorValue = color;
        picker.classList.toggle("custom", custom);
        const label = picker.querySelector(".color-picker-value");
        if (label) label.textContent = color;
        picker.querySelector(".color-picker-custom-preview")?.style.setProperty("--color", color);
        if (nativeInput) nativeInput.value = color;
        picker.querySelectorAll("[data-color-choice]").forEach((button) => button.classList.toggle("active", button.dataset.colorChoice === color));
        customTrigger.classList.toggle("active", custom);
        onChange?.(color);
    };
    picker.querySelectorAll("[data-color-choice]").forEach((button) => button.addEventListener("click", () => {
        apply(button.dataset.colorChoice);
        setCustomOpen(false);
    }));
    customTrigger?.addEventListener("click", () => setCustomOpen(customPanel.hidden));
    nativeInput?.addEventListener("input", () => apply(nativeInput.value));
}
