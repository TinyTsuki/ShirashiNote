const WEEKDAYS = ["日", "一", "二", "三", "四", "五", "六"];

export function parseScheduleValue(value) {
    const time = String(value || "").match(/^(\d{2}):(\d{2})$/);
    if (time) return {hour: Number(time[1]), minute: Number(time[2]), timeOnly: true};
    const match = String(value || "").match(/^(\d{4})-(\d{2})-(\d{2})(?:T(\d{2}):(\d{2}))?/);
    if (!match) return null;
    return {
        year: Number(match[1]), month: Number(match[2]), day: Number(match[3]),
        hour: Number(match[4] || 0), minute: Number(match[5] || 0),
    };
}

export function scheduleDisplay(value, kind = "datetime-local", emptyLabel = "选择日期与时间") {
    const parsed = parseScheduleValue(value);
    if (!parsed) return emptyLabel;
    const pad = (part) => String(part).padStart(2, "0");
    if (kind === "time") return `${pad(parsed.hour)}:${pad(parsed.minute)}`;
    const date = `${parsed.year}/${pad(parsed.month)}/${pad(parsed.day)}`;
    return kind === "date" ? date : `${date} ${pad(parsed.hour)}:${pad(parsed.minute)}`;
}

export function calendarCells(year, month) {
    const first = new Date(year, month - 1, 1);
    const start = new Date(year, month - 1, 1 - first.getDay());
    return Array.from({length: 42}, (_, index) => {
        const date = new Date(start.getFullYear(), start.getMonth(), start.getDate() + index);
        return {
            year: date.getFullYear(), month: date.getMonth() + 1, day: date.getDate(),
            currentMonth: date.getMonth() + 1 === month,
        };
    });
}

export function scheduleValue(parts, kind = "datetime-local") {
    const pad = (part) => String(part).padStart(2, "0");
    if (kind === "time") return `${pad(parts.hour)}:${pad(parts.minute)}`;
    const date = `${parts.year}-${pad(parts.month)}-${pad(parts.day)}`;
    if (kind === "date") return date;
    return `${date}T${pad(parts.hour)}:${pad(parts.minute)}`;
}

export function refreshScheduleTrigger(target) {
    if (!target) return;
    const trigger = target.parentElement?.querySelector?.("[data-schedule-display]");
    if (!trigger) return;
    trigger.textContent = scheduleDisplay(target.value, target.dataset.scheduleKind, target.dataset.emptyLabel);
    trigger.closest(".schedule-picker-trigger")?.classList.toggle("empty", !target.value);
}

export function openSchedulePicker({target, t = (_key, fallback) => fallback}) {
    if (!target) return;
    document.querySelector(".schedule-picker-layer")?.remove();
    const now = new Date();
    const parsed = parseScheduleValue(target.value);
    const initial = {
        year: now.getFullYear(), month: now.getMonth() + 1, day: now.getDate(),
        hour: now.getHours(), minute: Math.floor(now.getMinutes() / 5) * 5,
        ...(parsed || {}),
    };
    const selected = {...initial};
    let viewYear = selected.year;
    let viewMonth = selected.month;
    const kind = target.dataset.scheduleKind || "datetime-local";
    const layer = document.createElement("div");
    layer.className = "schedule-picker-layer";
    const calendarMarkup = kind === "time" ? "" : `<div class="schedule-picker-nav">
        <button data-year-step="-1" type="button" aria-label="${escapeHTML(t("calendar.previous_year", "上一年"))}">«</button>
        <button data-month-step="-1" type="button" aria-label="${escapeHTML(t("calendar.previous_month", "上个月"))}">‹</button>
        <label class="schedule-picker-year"><input data-year-jump type="number" min="1900" max="2100" value="${viewYear}" aria-label="${escapeHTML(t("calendar.year", "年份"))}"/><span>${escapeHTML(t("calendar.year_suffix", "年"))}</span></label>
        <strong data-month-label></strong>
        <button data-month-step="1" type="button" aria-label="${escapeHTML(t("calendar.next_month", "下个月"))}">›</button>
        <button data-year-step="1" type="button" aria-label="${escapeHTML(t("calendar.next_year", "下一年"))}">»</button>
      </div><div class="schedule-picker-weekdays">${WEEKDAYS.map((day) => `<span>${day}</span>`).join("")}</div><div class="schedule-picker-days" data-schedule-days></div>`;
    layer.innerHTML = `<form class="schedule-picker-dialog${kind === "time" ? " time-only" : ""}">
      <header><div><strong>${escapeHTML(kind === "time" ? t("calendar.select_time", "选择时间") : t("solar.title", "选择公历日期"))}</strong><span>${escapeHTML(kind === "date" ? t("solar.date_hint", "选择日期") : kind === "time" ? t("calendar.time_hint", "按 24 小时制设置") : t("solar.datetime_hint", "选择日期与时间"))}</span></div><button data-schedule-close type="button" aria-label="${escapeHTML(t("window.close", "关闭"))}">×</button></header>
      ${calendarMarkup}
      ${kind === "date" ? "" : `<div class="schedule-picker-time"><span>${escapeHTML(t("calendar.time", "时间"))}</span><select name="hour" aria-label="${escapeHTML(t("calendar.hour", "小时"))}">${numberOptions(24, selected.hour)}</select><b>:</b><select name="minute" aria-label="${escapeHTML(t("calendar.minute", "分钟"))}">${minuteOptions(selected.minute)}</select></div>`}
      <footer><button class="schedule-clear-btn" data-schedule-clear type="button" ${target.value ? "" : "disabled"}>${escapeHTML(t("calendar.clear", "清除"))}</button><button class="outline-btn" data-schedule-today type="button">${escapeHTML(kind === "time" ? t("calendar.now", "现在") : t("calendar.today", "今天"))}</button><span></span><button class="cancel-btn" data-schedule-close type="button">${escapeHTML(t("settings.cancel", "取消"))}</button><button class="primary-btn" type="submit">${escapeHTML(t("calendar.apply", "应用"))}</button></footer>
    </form>`;
    (target.closest(".window") || document.body).appendChild(layer);

    const renderDays = () => {
        if (kind === "time") return;
        layer.querySelector("[data-month-label]").textContent = `${viewMonth} 月`;
        layer.querySelector("[data-year-jump]").value = viewYear;
        layer.querySelector("[data-schedule-days]").innerHTML = calendarCells(viewYear, viewMonth).map((cell) => {
            const selectedClass = cell.year === selected.year && cell.month === selected.month && cell.day === selected.day ? " selected" : "";
            return `<button class="${cell.currentMonth ? "" : "outside"}${selectedClass}" data-date="${cell.year}-${cell.month}-${cell.day}" type="button">${cell.day}</button>`;
        }).join("");
        layer.querySelectorAll("[data-date]").forEach((button) => button.addEventListener("click", () => {
            const [year, month, day] = button.dataset.date.split("-").map(Number);
            Object.assign(selected, {year, month, day});
            viewYear = year;
            viewMonth = month;
            renderDays();
        }));
    };
    const close = () => layer.remove();
    layer.querySelectorAll("[data-schedule-close]").forEach((button) => button.addEventListener("click", close));
    layer.addEventListener("click", (event) => { if (event.target === layer) close(); });
    layer.querySelectorAll("[data-month-step]").forEach((button) => button.addEventListener("click", () => {
        const next = new Date(viewYear, viewMonth - 1 + Number(button.dataset.monthStep), 1);
        viewYear = next.getFullYear();
        viewMonth = next.getMonth() + 1;
        renderDays();
    }));
    layer.querySelectorAll("[data-year-step]").forEach((button) => button.addEventListener("click", () => {
        viewYear = clamp(viewYear + Number(button.dataset.yearStep), 1900, 2100);
        renderDays();
    }));
    const jumpToYear = () => {
        viewYear = clamp(layer.querySelector("[data-year-jump]")?.value, 1900, 2100);
        renderDays();
    };
    layer.querySelector("[data-year-jump]")?.addEventListener("change", jumpToYear);
    layer.querySelector("[data-year-jump]")?.addEventListener("keydown", (event) => {
        if (event.key === "Enter") {
            event.preventDefault();
            jumpToYear();
        }
    });
    layer.querySelector("[data-schedule-clear]")?.addEventListener("click", () => {
        target.value = "";
        target.dispatchEvent(new Event("input", {bubbles: true}));
        target.dispatchEvent(new Event("change", {bubbles: true}));
        refreshScheduleTrigger(target);
        close();
    });
    layer.querySelector("[data-schedule-today]")?.addEventListener("click", () => {
        Object.assign(selected, {year: now.getFullYear(), month: now.getMonth() + 1, day: now.getDate()});
        if (kind === "time") {
            const hour = layer.querySelector('[name="hour"]');
            const minute = layer.querySelector('[name="minute"]');
            hour.value = now.getHours();
            minute.value = now.getMinutes();
            hour.dispatchEvent(new Event("change", {bubbles: true}));
            minute.dispatchEvent(new Event("change", {bubbles: true}));
            return;
        }
        viewYear = selected.year;
        viewMonth = selected.month;
        renderDays();
    });
    layer.querySelector("form")?.addEventListener("submit", (event) => {
        event.preventDefault();
        const form = new FormData(event.currentTarget);
        if (kind !== "date") {
            selected.hour = clamp(form.get("hour"), 0, 23);
            selected.minute = clamp(form.get("minute"), 0, 59);
        }
        target.value = scheduleValue(selected, kind);
        target.dispatchEvent(new Event("input", {bubbles: true}));
        target.dispatchEvent(new Event("change", {bubbles: true}));
        refreshScheduleTrigger(target);
        close();
    });
    renderDays();
}

export function bindSchedulePickers(root, {t}) {
    root.querySelectorAll("[data-solar-target]").forEach((button) => button.addEventListener("click", (event) => {
        event.preventDefault();
        const target = root.querySelector(`#${CSS.escape(button.dataset.solarTarget)}`);
        openSchedulePicker({target, t});
    }));
    root.querySelectorAll("[data-schedule-kind]").forEach((target) => {
        refreshScheduleTrigger(target);
        target.addEventListener("input", () => refreshScheduleTrigger(target));
        target.addEventListener("change", () => refreshScheduleTrigger(target));
    });
}

function clamp(value, min, max) {
    const number = Math.round(Number(value));
    return Math.max(min, Math.min(max, Number.isFinite(number) ? number : min));
}

function numberOptions(count, selected) {
    return Array.from({length: count}, (_, value) => `<option value="${value}" ${value === Number(selected) ? "selected" : ""}>${String(value).padStart(2, "0")}</option>`).join("");
}

function minuteOptions(selected) {
    return numberOptions(60, clamp(selected, 0, 59));
}

function escapeHTML(value) {
    return String(value ?? "").replace(/[&<>"']/g, (char) => ({"&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"}[char]));
}
