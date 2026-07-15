import {
    bindWindowResizeHandles,
    call,
    fromScheduleInput,
    installFirstClickBridge,
    toLocalInput,
    windowResizeHandlesMarkup,
} from "./api.js";
import {icon} from "./icons.js";
import {applyI18n, t} from "./i18n.js";
import {renderMarkdownBlock, renderMarkdownInline} from "./markdown.mjs";
import {bindDatePickerButtons} from "./lunar_picker.mjs";
import {applyStoredTheme, watchThemeChanges} from "./themes.js";
import {installWebErrorReporting} from "./weblog.js";

installWebErrorReporting("recurring-editor");
installFirstClickBridge("recurring-editor");

const editorID = Number(new URLSearchParams(location.search).get("id") || 0);
let item = blankRecurringTask();
let i18n = {};
let contentTab = "edit";
let errorText = "";

function blankRecurringTask() {
    const start = new Date(Date.now() + 3600000);
    start.setMinutes(0, 0, 0);
    return {
        ID: 0, Title: "", Detail: "", Priority: 1, Enabled: true,
        StartAt: start.toISOString(), EndAt: "", AllDay: false,
        ItemColor: "#EC407A", ListBgColor: "", Recurrence: "daily",
        RecurEnd: "never", RecurUntil: "", MaxOccurrences: 1,
    };
}

function value(pascal, snake, fallback = "") {
    return item?.[pascal] ?? item?.[snake] ?? fallback;
}

function recurrenceParts() {
    const raw = String(value("Recurrence", "recurrence", "daily"));
    if (!raw.startsWith("custom:")) return {preset: raw, unit: "day", count: 2};
    const [, unit = "day", count = "2"] = raw.split(":");
    return {preset: "custom", unit, count: Math.max(1, Number(count) || 2)};
}

function render(options = {}) {
    if (!options.skipSync) syncFields();
    applyStoredTheme();
    applyI18n(i18n);
    const recurrence = recurrenceParts();
    const allDay = Boolean(value("AllDay", "all_day", false));
    const endMode = value("RecurEnd", "recur_end", "never") || "never";
    document.querySelector("#recurringEditorApp").innerHTML = `
      <section class="window editor-window recurring-editor-window window-capture-target" data-window-capture-target>
        <header class="titlebar">
          <div class="titlebar-left">${icon("repeat", 16)}<div class="titlebar-title">${editorID ? t("recurring.edit", "编辑循环任务") : t("recurring.add", "新建循环任务")}</div></div>
          <div class="window-controls"><button class="control-btn close" data-window="Close" type="button">${icon("close", 12)}</button></div>
        </header>
        <form id="recurringForm" class="editor-body editor-scroll recurring-editor-body">
          <section class="recurring-intro"><div class="recurring-intro-icon">${icon("repeat", 22)}</div><div><strong>${t("recurring.design_title", "先设循环，再自动生成待办")}</strong><span>${t("recurring.design_hint", "循环模板本身不会出现在全部待办中；每到循环点才创建一条普通待办。")}</span></div><label class="recurring-enabled"><input id="recurringEnabled" type="checkbox" ${value("Enabled", "enabled", true) ? "checked" : ""}/><span>${t("recurring.enabled", "启用")}</span></label></section>

          <section class="editor-section"><label class="field-label" for="recurringTitle">${t("editor.title", "标题")}</label><input id="recurringTitle" class="text-input recurring-title-input" value="${escapeAttr(value("Title", "title"))}" placeholder="${t("editor.title_ph", "准备做什么？")}" required/></section>

          <section class="editor-section"><div class="editor-content-tabs"><button class="editor-content-tab ${contentTab === "edit" ? "active" : ""}" data-content-tab="edit" type="button">${t("editor.markdown.edit", "编辑")}</button><button class="editor-content-tab ${contentTab === "preview" ? "active" : ""}" data-content-tab="preview" type="button">${t("editor.markdown.preview", "预览")}</button><span class="editor-markdown-hint">Markdown</span></div>${contentTab === "edit" ? `<textarea id="recurringDetail" class="text-area" placeholder="${t("editor.detail_ph", "备注（可选）")}">${escapeHtml(value("Detail", "detail"))}</textarea>` : recurringPreview()}</section>

          <section class="recurring-cycle-card"><div class="recurring-cycle-head"><span>${icon("clock", 16)}</span><div><strong>${t("recurring.cycle_title", "循环规则")}</strong><small>${t("recurring.cycle_hint", "这一组设置决定何时生成下一条待办")}</small></div></div><div class="recurring-cycle-grid"><label>${t("recurring.frequency", "频率")}<select id="recurrencePreset"><option value="daily" ${recurrence.preset === "daily" ? "selected" : ""}>${t("recur.daily", "每日")}</option><option value="weekly" ${recurrence.preset === "weekly" ? "selected" : ""}>${t("recur.weekly", "每周")}</option><option value="monthly" ${recurrence.preset === "monthly" ? "selected" : ""}>${t("recur.monthly", "每月")}</option><option value="yearly" ${recurrence.preset === "yearly" ? "selected" : ""}>${t("recur.yearly", "每年")}</option><option value="custom" ${recurrence.preset === "custom" ? "selected" : ""}>${t("recur.custom", "自定义")}</option></select></label>${recurrence.preset === "custom" ? `<label>${t("recurring.interval", "间隔")}<span class="recurring-inline-fields"><input id="recurrenceCount" type="number" min="1" max="99" value="${recurrence.count}"/><select id="recurrenceUnit"><option value="day" ${recurrence.unit === "day" ? "selected" : ""}>${t("recur.unit.day", "天")}</option><option value="week" ${recurrence.unit === "week" ? "selected" : ""}>${t("recur.unit.week", "周")}</option><option value="month" ${recurrence.unit === "month" ? "selected" : ""}>${t("recur.unit.month", "月")}</option><option value="year" ${recurrence.unit === "year" ? "selected" : ""}>${t("recur.unit.year", "年")}</option></select></span></label>` : ""}</div></section>

          <section class="editor-section"><div class="editor-section-head"><strong>${t("editor.schedule", "日期与时间")}</strong><label class="compact-check"><input id="recurringAllDay" type="checkbox" ${allDay ? "checked" : ""}/><span>${t("editor.all_day", "全天")}</span></label></div><div class="two-col"><label>${t("editor.start", "开始")}${lunarInput("recurringStart", allDay ? "date" : "datetime-local", toLocalInput(value("StartAt", "start_at"), allDay), true)}</label><label>${t("editor.end", "结束")}${lunarInput("recurringEnd", allDay ? "date" : "datetime-local", toLocalInput(value("EndAt", "end_at"), allDay))}</label></div></section>

          <section class="editor-section"><strong>${t("recurring.end_title", "循环何时结束")}</strong><div class="recurring-end-options">${endOption("never", endMode, t("recurring.end_never", "一直循环"))}${endOption("until", endMode, t("recurring.end_until", "到指定日期"))}${endOption("count", endMode, t("recurring.end_count", "生成指定次数"))}</div>${endMode === "until" ? lunarInput("recurringUntil", "date", toLocalInput(value("RecurUntil", "recur_until"), true)) : ""}${endMode === "count" ? `<label class="recurring-count-field"><input id="recurringMaxOccurrences" type="number" min="1" max="9999" value="${Number(value("MaxOccurrences", "max_occurrences", 1)) || 1}"/><span>${t("recurring.times", "次")}</span></label>` : ""}</section>

          <section class="editor-section two-col"><label>${t("todo.priority", "优先级")}<select id="recurringPriority"><option value="0" ${Number(value("Priority", "priority", 1)) === 0 ? "selected" : ""}>${t("priority.low", "低")}</option><option value="1" ${Number(value("Priority", "priority", 1)) === 1 ? "selected" : ""}>${t("priority.normal", "普通")}</option><option value="2" ${Number(value("Priority", "priority", 1)) === 2 ? "selected" : ""}>${t("priority.high", "高")}</option><option value="3" ${Number(value("Priority", "priority", 1)) === 3 ? "selected" : ""}>${t("priority.urgent", "紧急")}</option></select></label><label>${t("editor.item_color", "标记颜色")}<input id="recurringColor" type="color" value="${escapeAttr(value("ItemColor", "item_color", "#EC407A") || "#EC407A")}"/></label></section>
          ${errorText ? `<div class="form-error">${escapeHtml(errorText)}</div>` : ""}
          <footer class="editor-actions"><button class="cancel-btn" data-window="Close" type="button">${t("settings.cancel", "取消")}</button><button class="primary-btn" type="submit">${t("settings.save", "保存")}</button></footer>
        </form>${windowResizeHandlesMarkup()}
      </section>`;
    bindEvents();
}

function endOption(value, selected, label) {
    return `<label class="recurring-end-option ${selected === value ? "active" : ""}"><input type="radio" name="recurringEndMode" value="${value}" ${selected === value ? "checked" : ""}/><span>${label}</span></label>`;
}

function lunarInput(id, type, inputValue, required = false) {
    const hint = type === "date" ? "yyyy-MM-dd" : "yyyy-MM-dd HH:mm";
    return `<span class="lunar-date-field"><span class="schedule-control"><input id="${id}" type="hidden" data-schedule-kind="${type}" data-empty-label="${hint}" data-required="${required ? "true" : "false"}" value="${escapeAttr(inputValue)}"/><button class="schedule-picker-trigger solar-date-button${inputValue ? "" : " empty"}" data-solar-target="${id}" type="button"><span data-schedule-display>${hint}</span><span class="schedule-picker-icon" aria-hidden="true"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M7 3v3M17 3v3M4 9h16M5 5h14a1 1 0 0 1 1 1v13a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1Z"/></svg></span></button></span><button class="lunar-date-button" data-lunar-target="${id}" type="button"><span class="lunar-mode-icon" aria-hidden="true"><svg viewBox="0 0 24 24"><path d="M20 15.5A8.5 8.5 0 0 1 8.5 4 8.5 8.5 0 1 0 20 15.5Z"/></svg></span>${t("lunar.button", "农历")}</button></span>`;
}

function recurringPreview() {
    const title = String(value("Title", "title")).trim();
    const detail = String(value("Detail", "detail")).trim();
    return `<div class="editor-markdown-preview"><h2 class="markdown-inline">${title ? renderMarkdownInline(title) : t("editor.title_ph", "准备做什么？")}</h2><div class="markdown-block">${detail ? renderMarkdownBlock(detail) : `<p>${t("editor.detail_ph", "备注（可选）")}</p>`}</div></div>`;
}

function syncFields() {
    const form = document.querySelector("#recurringForm");
    if (!form) return;
    item.Title = document.querySelector("#recurringTitle")?.value ?? item.Title;
    item.Detail = document.querySelector("#recurringDetail")?.value ?? item.Detail;
    item.Enabled = Boolean(document.querySelector("#recurringEnabled")?.checked);
    item.AllDay = Boolean(document.querySelector("#recurringAllDay")?.checked);
    item.StartAt = document.querySelector("#recurringStart")?.value || item.StartAt;
    item.EndAt = document.querySelector("#recurringEnd")?.value || "";
    item.Priority = Number(document.querySelector("#recurringPriority")?.value ?? item.Priority);
    item.ItemColor = document.querySelector("#recurringColor")?.value || item.ItemColor;
    const preset = document.querySelector("#recurrencePreset")?.value;
    if (preset) item.Recurrence = preset === "custom" ? `custom:${document.querySelector("#recurrenceUnit")?.value || "day"}:${Math.max(1, Number(document.querySelector("#recurrenceCount")?.value || 1))}` : preset;
    item.RecurEnd = document.querySelector('input[name="recurringEndMode"]:checked')?.value || item.RecurEnd;
    item.RecurUntil = document.querySelector("#recurringUntil")?.value || "";
    item.MaxOccurrences = Number(document.querySelector("#recurringMaxOccurrences")?.value || item.MaxOccurrences || 1);
}

function bindEvents() {
    document.querySelectorAll("[data-window]").forEach((button) => button.addEventListener("click", () => call("HideAuxWindow", "recurring-editor")));
    document.querySelectorAll("[data-content-tab]").forEach((button) => button.addEventListener("click", () => { syncFields(); contentTab = button.dataset.contentTab; render({skipSync: true}); }));
    document.querySelector("#recurrencePreset")?.addEventListener("change", () => { syncFields(); render({skipSync: true}); });
    document.querySelector("#recurringAllDay")?.addEventListener("change", () => { syncFields(); render({skipSync: true}); });
    document.querySelectorAll('input[name="recurringEndMode"]').forEach((radio) => radio.addEventListener("change", () => { syncFields(); render({skipSync: true}); }));
    document.querySelector("#recurringForm")?.addEventListener("submit", save);
    bindDatePickerButtons(document, {call, t});
    bindWindowResizeHandles(document);
}

async function save(event) {
    event.preventDefault();
    syncFields();
    if (!String(item.StartAt || "").trim()) {
        errorText = t("recurring.start_required", "请选择循环开始时间");
        render({skipSync: true});
        return;
    }
    const allDay = Boolean(item.AllDay);
    const recurrence = String(item.Recurrence || "daily");
    const payload = {
        ID: Number(value("ID", "id", 0)), Title: item.Title, Detail: item.Detail,
        Priority: Number(item.Priority), Enabled: Boolean(item.Enabled), AllDay: allDay,
        StartAt: fromScheduleInput(item.StartAt, allDay, "start"), EndAt: fromScheduleInput(item.EndAt, allDay, "end"),
        ItemColor: item.ItemColor, ListBgColor: item.ListBgColor || "", Recurrence: recurrence,
        RecurEnd: item.RecurEnd || "never", RecurUntil: item.RecurUntil || "",
        MaxOccurrences: Number(item.MaxOccurrences || 0),
    };
    try {
        await call("SaveRecurringTask", payload);
        await call("HideAuxWindow", "recurring-editor");
    } catch (error) {
        errorText = error?.message || String(error);
        render({skipSync: true});
    }
}

async function boot() {
    applyStoredTheme();
    item = blankRecurringTask();
    contentTab = "edit";
    errorText = "";
    try {
        const [locale, existing] = await Promise.all([
            call("LocaleBundle"),
            editorID ? call("GetRecurringTask", editorID) : Promise.resolve(null),
        ]);
        i18n = locale || {};
        if (existing) item = existing;
    } catch (error) {
        errorText = error?.message || String(error);
    }
    render({skipSync: true});
}

function escapeHtml(value) {
    return String(value ?? "").replace(/[&<>"']/g, (ch) => ({"&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"}[ch]));
}

function escapeAttr(value) {
    return escapeHtml(value).replace(/`/g, "&#96;");
}

document.addEventListener("contextmenu", (event) => event.preventDefault());
window.addEventListener("shirashi-reload-editor", boot);
watchThemeChanges(() => render());
boot();
