export function datePart(value) {
    const match = String(value || "").match(/^(\d{4}-\d{2}-\d{2})/);
    return match?.[1] || "";
}

export function mergeSolarDate(original, solarDate) {
    const suffix = String(original || "").match(/^\d{4}-\d{2}-\d{2}([T ].*)$/)?.[1] || "";
    return `${solarDate}${suffix}`;
}

export function openSolarPicker(target) {
    if (!target) return;
    try {
        if (typeof target.showPicker === "function") {
            target.showPicker();
            return;
        }
    } catch {
        // Older WebView runtimes may expose showPicker but reject the call.
    }
    target.focus?.();
}

export async function openLunarPicker({target, call, t = (_key, fallback) => fallback}) {
    if (!target || typeof call !== "function") return;
    document.querySelector(".lunar-picker-layer")?.remove();
    const initialDate = datePart(target.value) || localToday();
    let initial = null;
    try {
        initial = await call("SolarToLunar", initialDate);
    } catch {
        initial = {LunarYear: new Date().getFullYear(), LunarMonth: 1, LunarDay: 1, LeapMonth: false};
    }
    const year = Number(initial?.LunarYear ?? initial?.lunar_year ?? new Date().getFullYear());
    const month = Number(initial?.LunarMonth ?? initial?.lunar_month ?? 1);
    const day = Number(initial?.LunarDay ?? initial?.lunar_day ?? 1);
    const leap = Boolean(initial?.LeapMonth ?? initial?.leap_month);
    const layer = document.createElement("div");
    layer.className = "lunar-picker-layer";
    layer.innerHTML = `<form class="lunar-picker-dialog">
      <header><div><strong>${escapeHTML(t("lunar.title", "选择农历日期"))}</strong><span>${escapeHTML(t("lunar.hint", "确认后会换算为公历保存，原时间保持不变"))}</span></div><button data-lunar-close type="button" aria-label="${escapeHTML(t("window.close", "关闭"))}">×</button></header>
      <div class="lunar-picker-fields">
        <label><span>${escapeHTML(t("lunar.year", "农历年"))}</span><input name="year" type="number" min="1900" max="2100" value="${year}" required/></label>
        <label><span>${escapeHTML(t("lunar.month", "月份"))}</span><select name="month">${monthOptions(month)}</select></label>
        <label><span>${escapeHTML(t("lunar.day", "日期"))}</span><select name="day">${dayOptions(day)}</select></label>
      </div>
      <label class="lunar-leap"><input name="leap" type="checkbox" ${leap ? "checked" : ""}/><span>${escapeHTML(t("lunar.leap", "闰月"))}</span><small>${escapeHTML(t("lunar.leap_hint", "仅在该年存在对应闰月时启用"))}</small></label>
      <div class="lunar-picker-result" data-lunar-result>${escapeHTML(t("lunar.ready", "选择农历日期后换算"))}</div>
      <div class="lunar-picker-error" data-lunar-error></div>
      <footer><button class="cancel-btn" data-lunar-close type="button">${escapeHTML(t("settings.cancel", "取消"))}</button><button class="primary-btn" type="submit">${escapeHTML(t("lunar.apply", "换算并应用"))}</button></footer>
    </form>`;
    document.body.appendChild(layer);
    const close = () => layer.remove();
    layer.querySelectorAll("[data-lunar-close]").forEach((button) => button.addEventListener("click", close));
    layer.addEventListener("click", (event) => {
        if (event.target === layer) close();
    });
    layer.querySelector("form")?.addEventListener("submit", async (event) => {
        event.preventDefault();
        const form = new FormData(event.currentTarget);
        const error = layer.querySelector("[data-lunar-error]");
        error.textContent = "";
        try {
            const converted = await call("LunarToSolar", Number(form.get("year")), Number(form.get("month")), Number(form.get("day")), form.get("leap") === "on");
            const solarDate = converted?.SolarDate ?? converted?.solar_date;
            if (!solarDate) throw new Error(t("lunar.invalid", "该农历日期不存在"));
            target.value = mergeSolarDate(target.value, solarDate);
            target.dispatchEvent(new Event("input", {bubbles: true}));
            target.dispatchEvent(new Event("change", {bubbles: true}));
            close();
        } catch (reason) {
            error.textContent = reason?.message || t("lunar.invalid", "该农历日期不存在");
        }
    });
    layer.querySelector("input")?.focus();
}

export function bindLunarButtons(root, {call, t}) {
    root.querySelectorAll("[data-lunar-target]").forEach((button) => button.addEventListener("click", (event) => {
        event.preventDefault();
        const target = root.querySelector(`#${CSS.escape(button.dataset.lunarTarget)}`);
        openLunarPicker({target, call, t});
    }));
}

export function bindDatePickerButtons(root, {call, t}) {
    root.querySelectorAll("[data-solar-target]").forEach((button) => button.addEventListener("click", (event) => {
        event.preventDefault();
        const target = root.querySelector(`#${CSS.escape(button.dataset.solarTarget)}`);
        openSolarPicker(target);
    }));
    bindLunarButtons(root, {call, t});
}

function monthOptions(selected) {
    const names = ["正月", "二月", "三月", "四月", "五月", "六月", "七月", "八月", "九月", "十月", "冬月", "腊月"];
    return names.map((name, index) => `<option value="${index + 1}" ${selected === index + 1 ? "selected" : ""}>${name}</option>`).join("");
}

function dayOptions(selected) {
    return Array.from({length: 30}, (_, index) => `<option value="${index + 1}" ${selected === index + 1 ? "selected" : ""}>${index + 1}</option>`).join("");
}

function localToday() {
    const date = new Date();
    const pad = (value) => String(value).padStart(2, "0");
    return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

function escapeHTML(value) {
    return String(value ?? "").replace(/[&<>"']/g, (char) => ({"&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"}[char]));
}
