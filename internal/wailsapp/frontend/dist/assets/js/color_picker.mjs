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
    return `<div class="color-picker" data-color-picker data-color-value="${current}">
      <button class="color-picker-trigger" data-color-picker-trigger type="button" aria-expanded="false">
        <span class="color-picker-current" style="--color:${current}" aria-hidden="true"></span>
        <span class="color-picker-value">${current}</span>
        <span class="color-picker-chevron">${icon("chevronRight", 14)}</span>
      </button>
      <div class="color-picker-popover" data-color-picker-popover hidden>
        <div class="color-picker-palette" role="listbox" aria-label="${translate("editor.color_presets", "预设颜色")}">
          ${colors.map((color) => `<button type="button" class="color-dot ${normalizeHexColor(color) === current ? "active" : ""}" data-color-choice="${normalizeHexColor(color)}" style="--color:${normalizeHexColor(color)}" title="${normalizeHexColor(color)}" aria-label="${normalizeHexColor(color)}"></button>`).join("")}
        </div>
        <div class="color-picker-actions">
          <label class="color-picker-native">${icon("palette", 15)}<span>${translate("editor.color_custom", "自定义")}</span><input data-color-native type="color" value="${current}"/></label>
          <button class="color-picker-eyedropper" data-color-eyedropper type="button">${icon("pointer", 15)}<span>${translate("editor.color_pick_screen", "屏幕取色")}</span></button>
        </div>
        <div class="color-picker-hint" data-color-picker-hint></div>
      </div>
    </div>`;
}

export function bindColorPicker(root, {onChange, translate}) {
    const picker = root?.querySelector?.("[data-color-picker]");
    if (!picker) return;
    const trigger = picker.querySelector("[data-color-picker-trigger]");
    const popover = picker.querySelector("[data-color-picker-popover]");
    const nativeInput = picker.querySelector("[data-color-native]");
    const eyedropper = picker.querySelector("[data-color-eyedropper]");
    const hint = picker.querySelector("[data-color-picker-hint]");
    const setOpen = (open) => {
        popover.hidden = !open;
        trigger.setAttribute("aria-expanded", String(open));
        picker.classList.toggle("open", open);
    };
    const apply = (value) => {
        const color = normalizeHexColor(value, picker.dataset.colorValue || "#EC407A");
        picker.dataset.colorValue = color;
        picker.querySelector(".color-picker-current")?.style.setProperty("--color", color);
        const label = picker.querySelector(".color-picker-value");
        if (label) label.textContent = color;
        if (nativeInput) nativeInput.value = color;
        picker.querySelectorAll("[data-color-choice]").forEach((button) => button.classList.toggle("active", button.dataset.colorChoice === color));
        onChange?.(color);
    };
    trigger?.addEventListener("click", () => setOpen(popover.hidden));
    picker.querySelectorAll("[data-color-choice]").forEach((button) => button.addEventListener("click", () => apply(button.dataset.colorChoice)));
    nativeInput?.addEventListener("input", () => apply(nativeInput.value));
    if (typeof window.EyeDropper !== "function") {
        eyedropper.disabled = true;
        eyedropper.title = translate("editor.color_pick_unavailable", "当前系统不支持屏幕取色，可使用自定义颜色");
    } else {
        eyedropper?.addEventListener("click", async () => {
            hint.textContent = translate("editor.color_pick_wait", "请在屏幕上选择颜色…");
            try {
                const result = await new window.EyeDropper().open();
                apply(result.sRGBHex);
                setOpen(false);
            } catch (error) {
                if (error?.name !== "AbortError") hint.textContent = translate("editor.color_pick_failed", "屏幕取色失败");
            } finally {
                if (!popover.hidden) hint.textContent = "";
            }
        });
    }
}
