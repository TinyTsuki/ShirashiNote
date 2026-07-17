import {
    bindWindowResizeHandles,
    call,
    fromScheduleInput,
    installFirstClickBridge,
    normalizeReminderRules,
    priorityDisplayLabel,
    scheduleFieldMarkup,
    TODO_MARK_COLORS,
    windowResizeHandlesMarkup,
} from "./api.js";
import {emojiIcon, icon} from "./icons.js";
import {applyI18n, t} from "./i18n.js";
import {bindMarkdownImagePaste, bindMarkdownImagePreview, renderMarkdownBlock, renderMarkdownInline} from "./markdown.mjs";
import {bindDatePickerButtons} from "./lunar_picker.mjs";
import {applyStoredTheme, watchThemeChanges} from "./themes.js";
import {detailEditorHeightStyle, normalizeDetailEditorHeight} from "./view_state.mjs";
import {installWebErrorReporting} from "./weblog.js";
import {bindColorPicker, colorPickerMarkup} from "./color_picker.mjs";
import {recurringErrorMessage} from "./recurring_errors.mjs";
import {
    defaultReminderRule,
    readReminderRulesFromDOM,
    reminderRuleMarkup,
} from "./reminder_editor.mjs";

installWebErrorReporting("recurring-editor");
installFirstClickBridge("recurring-editor");
bindMarkdownImagePreview(document);

const editorID = Number(new URLSearchParams(location.search).get("id") || 0);
const panels = new Set();
let item = blankRecurringTask();
let i18n = {};
let contentTab = "edit";
let detailEditorHeight = 80;
let errorText = "";

function blankRecurringTask() {
    const start = new Date(Date.now() + 3600000);
    start.setMinutes(0, 0, 0);
    const isoWeekday = start.getDay() === 0 ? 7 : start.getDay();
    return {
        ID: 0, Title: "", Detail: "", Priority: 1, Enabled: true,
        AnchorAt: start.toISOString(), EffectiveStartAt: "", EffectiveEndAt: "",
        TaskStartOffsetMins: null, TaskEndOffsetMins: null, AllDay: false,
        ItemColor: "#EC407A", ListBgColor: "", Recurrence: "daily",
        RunTime: `${String(start.getHours()).padStart(2, "0")}:00`, RunWeekday: isoWeekday,
        RunMonth: start.getMonth() + 1, RunDay: start.getDate(),
        RecurEnd: "never", RecurUntil: "", MaxOccurrences: 0,
        ReminderRules: [],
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

function currentReminderRules() {
    const rules = normalizeReminderRules(item);
    item.ReminderRules = rules;
    return rules;
}

function render(options = {}) {
    const scroll = document.querySelector(".editor-scroll");
    const scrollTop = options.preserveScroll ? (scroll?.scrollTop || 0) : 0;
    if (!options.skipSync) syncFields();
    applyStoredTheme();
    applyI18n(i18n);
    document.querySelector("#recurringEditorApp").innerHTML = `
      <section class="window editor-window recurring-editor-window window-capture-target ${editorID ? "" : "editor-new"}" data-window-capture-target>
        ${titlebar()}
        <form class="editor-modal editor-standalone" id="recurringForm">
          <div class="editor-scroll"><div class="editor-body">
            <div class="editor-content-tabs" role="tablist" aria-label="${t("editor.markdown_mode", "Markdown mode")}">
              <button type="button" role="tab" class="editor-content-tab ${contentTab === "edit" ? "active" : ""}" data-content-tab="edit" aria-selected="${contentTab === "edit"}">${t("editor.markdown_edit", "编辑")}</button>
              <button type="button" role="tab" class="editor-content-tab ${contentTab === "preview" ? "active" : ""}" data-content-tab="preview" aria-selected="${contentTab === "preview"}">${t("editor.markdown_preview", "预览")}</button>
            </div>
            ${contentTab === "edit" ? markdownInputs() : markdownPreview()}
            ${recurringConfigMarkup()}
            ${recurringEffectiveRangeMarkup()}
            <div class="quick-tools">
              ${toolButton("date", "calendar", t("editor.date_range", "日期范围"))}
              ${toolButton("notice", "bell", t("editor.remind", "提醒"))}
              ${toolButton("priority", "flag", t("editor.priority", "优先级"))}
              ${toolButton("color", "palette", t("editor.color", "标记颜色"))}
            </div>
            <div class="editor-panels">${Array.from(panels).map(panelMarkup).join("")}</div>
            ${errorText ? `<div class="form-error">${escapeHtml(errorText)}</div>` : ""}
          </div></div>
          <footer class="editor-actions"><button class="cancel-btn" data-window="Close" type="button">${t("editor.cancel", "取消")}</button><button class="primary-btn" type="submit">${editorID ? t("editor.save_task", "保存任务") : t("editor.create_task", "创建任务")}</button></footer>
        </form>
        ${windowResizeHandlesMarkup()}
      </section>`;
    bindEvents();
    bindWindowResizeHandles(document, "recurring-editor");
    call("RefreshWindowHitArea", "recurring-editor").catch(() => {});
    if (options.preserveScroll) {
        requestAnimationFrame(() => {
            const nextScroll = document.querySelector(".editor-scroll");
            if (nextScroll) nextScroll.scrollTop = scrollTop;
        });
    }
}

function titlebar() {
    return `<header class="titlebar"><div class="titlebar-left">${icon("repeat", 16)}<div class="titlebar-title">${editorID ? t("recurring.edit", "编辑循环任务") : t("recurring.add", "新建循环任务")}</div></div><div class="titlebar-actions window-controls"><button class="control-btn close" data-window="Close" type="button" title="${t("window.close", "Close")}">${icon("close", 12)}</button></div></header>`;
}

function markdownInputs() {
    return `<div class="editor-markdown-source" role="tabpanel"><input class="title-input" id="recurringTitle" maxlength="120" required placeholder="${t("editor.title_ph", "准备做什么？")}" value="${escapeAttr(value("Title", "title"))}"/><textarea class="detail-input" id="recurringDetail" style="${detailEditorHeightStyle(detailEditorHeight)}" placeholder="${t("editor.detail_ph", "备注（可选）")}">${escapeHtml(value("Detail", "detail"))}</textarea><div class="editor-markdown-hint">${t("editor.markdown_hint", "支持 Markdown：标题、表格、任务列表、分隔线、高亮、引用、代码与链接")}</div></div>`;
}

function markdownPreview() {
    const title = String(value("Title", "title")).trim();
    const detail = String(value("Detail", "detail")).trim();
    return `<div class="editor-markdown-preview" role="tabpanel"><h2 class="markdown-inline">${title ? renderMarkdownInline(title) : escapeHtml(t("editor.markdown_empty_title", "未填写标题"))}</h2><div class="markdown-block">${detail ? renderMarkdownBlock(detail) : `<p class="editor-preview-empty">${escapeHtml(t("editor.markdown_empty_detail", "暂无内容预览"))}</p>`}</div></div>`;
}

function recurringConfigMarkup() {
    const recurrence = recurrenceParts();
    return `<section class="recurring-cycle-card recurring-cycle-inline"><div class="recurring-cycle-head"><span>${icon("repeat", 16)}</span><div><strong>${t("recurring.cycle_title", "循环规则")}</strong><small>${t("recurring.cycle_hint", "设置任务的生成频率与循环点")}</small></div><label class="recurring-enabled"><input id="recurringEnabled" type="checkbox" ${value("Enabled", "enabled", true) ? "checked" : ""}/><span>${t("recurring.enabled", "启用")}</span></label></div><div class="recurring-cycle-grid"><label>${t("recurring.frequency", "频率")}<select id="recurrencePreset"><option value="daily" ${recurrence.preset === "daily" ? "selected" : ""}>${t("recur.daily", "每日")}</option><option value="weekly" ${recurrence.preset === "weekly" ? "selected" : ""}>${t("recur.weekly", "每周")}</option><option value="monthly" ${recurrence.preset === "monthly" ? "selected" : ""}>${t("recur.monthly", "每月")}</option><option value="yearly" ${recurrence.preset === "yearly" ? "selected" : ""}>${t("recur.yearly", "每年")}</option><option value="custom" ${recurrence.preset === "custom" ? "selected" : ""}>${t("recur.custom", "自定义")}</option></select></label>${recurrence.preset === "custom" ? `<label>${t("recurring.interval", "间隔")}<span class="recurring-inline-fields"><input id="recurrenceCount" type="number" min="1" max="99" value="${recurrence.count}"/><select id="recurrenceUnit"><option value="day" ${recurrence.unit === "day" ? "selected" : ""}>${t("recur.unit.day", "天")}</option><option value="week" ${recurrence.unit === "week" ? "selected" : ""}>${t("recur.unit.week", "周")}</option><option value="month" ${recurrence.unit === "month" ? "selected" : ""}>${t("recur.unit.month", "月")}</option><option value="year" ${recurrence.unit === "year" ? "selected" : ""}>${t("recur.unit.year", "年")}</option></select></span></label>` : ""}</div>${recurringPointMarkup()}</section>`;
}

function recurringEffectiveRangeMarkup() {
    const maxOccurrences = Math.max(0, Number(value("MaxOccurrences", "max_occurrences", 0)) || 0);
    return `<section class="recurring-cycle-card recurring-effective-card"><div class="recurring-effective-head"><span>${icon("calendar", 15)}</span><div><strong>${t("recurring.effective_range", "循环有效期")}</strong><small>${t("recurring.effective_range_hint", "留空表示永久有效；仅在有效期内创建任务。")}</small></div></div><div class="date-grid"><label class="field"><span>${t("editor.start_time", "开始")}</span>${scheduleFieldMarkup("recurringEffectiveStart", value("EffectiveStartAt", "effective_start_at"), false, t("lunar.button", "农历"), t("solar.button", "公历"))}</label><label class="field"><span>${t("editor.end_time", "结束")}</span>${scheduleFieldMarkup("recurringEffectiveEnd", value("EffectiveEndAt", "effective_end_at"), false, t("lunar.button", "农历"), t("solar.button", "公历"))}</label></div><label class="recurring-count-limit"><input id="recurringCountEnabled" type="checkbox" ${maxOccurrences > 0 ? "checked" : ""}/><span>${t("recurring.count_limit", "限制生成次数")}</span><input id="recurringMaxOccurrences" type="number" min="1" max="9999" value="${maxOccurrences || 1}" ${maxOccurrences > 0 ? "" : "disabled"}/><b>${t("recurring.times", "次")}</b></label></section>`;
}

function recurringUnit() {
    const recurrence = recurrenceParts();
    if (recurrence.preset === "custom") return recurrence.unit;
    return {daily: "day", weekly: "week", monthly: "month", yearly: "year"}[recurrence.preset] || "day";
}

function recurringPointMarkup() {
    const unit = recurringUnit();
    const runTime = escapeAttr(value("RunTime", "run_time", "09:00") || "09:00");
    const runWeekday = Number(value("RunWeekday", "run_weekday", 1)) || 1;
    const runMonth = Number(value("RunMonth", "run_month", 1)) || 1;
    const runDay = Number(value("RunDay", "run_day", 1)) || 1;
    const timeField = `<label class="recurring-point-field"><span>${t("recurring.point.time", "时间")}</span><input id="recurringRunTime" type="time" step="60" required value="${runTime}"/></label>`;
    let calendarFields = "";
    if (unit === "week") {
        const weekdays = ["周一", "周二", "周三", "周四", "周五", "周六", "周日"];
        calendarFields = `<label class="recurring-point-field"><span>${t("recurring.point.weekday", "星期")}</span><select id="recurringRunWeekday">${weekdays.map((label, index) => `<option value="${index + 1}" ${runWeekday === index + 1 ? "selected" : ""}>${t(`recurring.weekday.${index + 1}`, label)}</option>`).join("")}</select></label>`;
    } else if (unit === "month") {
        calendarFields = `<label class="recurring-point-field"><span>${t("recurring.point.day", "日期")}</span><span class="recurring-number-unit"><input id="recurringRunDay" type="number" min="1" max="31" required value="${runDay}"/><b>${t("recurring.point.day_suffix", "日")}</b></span></label>`;
    } else if (unit === "year") {
        calendarFields = `<label class="recurring-point-field"><span>${t("recurring.point.month", "月份")}</span><select id="recurringRunMonth">${Array.from({length: 12}, (_, index) => `<option value="${index + 1}" ${runMonth === index + 1 ? "selected" : ""}>${index + 1}${t("holiday.month_unit", "月")}</option>`).join("")}</select></label><label class="recurring-point-field"><span>${t("recurring.point.day", "日期")}</span><span class="recurring-number-unit"><input id="recurringRunDay" type="number" min="1" max="31" required value="${runDay}"/><b>${t("recurring.point.day_suffix", "日")}</b></span></label>`;
    }
    return `<div class="recurring-point-card"><div class="recurring-point-head"><span>${icon("clock", 14)}</span><div><strong>${t("recurring.point.title", "循环点")}</strong><small>${t("recurring.point.hint", "到达循环点时创建待办；相对时段以实际创建时刻为基准")}</small></div></div><div class="recurring-point-grid">${calendarFields}${timeField}</div></div>`;
}

function toolButton(panel, iconName, title) {
    return `<button type="button" class="tool-chip ${panels.has(panel) ? "active" : ""}" data-panel="${panel}" title="${title}">${icon(iconName, 18)}</button>`;
}

function priorityIcon(priority) {
    return ["🧊", "💧", "🔥", "☠️"][Math.max(0, Math.min(3, Number(priority) || 0))];
}

function priorityButtonMarkup(priority) {
    const active = Number(value("Priority", "priority", 1)) === priority ? "active" : "";
    return `<button type="button" class="priority-btn ${active}" data-priority="${priority}"><span class="priority-btn-icon">${emojiIcon(priorityIcon(priority), 16)}</span><span>${escapeHtml(priorityDisplayLabel(priority, t))}</span></button>`;
}

function panelMarkup(panel) {
    if (panel === "date") {
        const allDay = Boolean(value("AllDay", "all_day", false));
        return `<div class="editor-panel recurring-relative-panel"><div class="panel-caption panel-caption-row"><span class="panel-caption-label">${icon("calendar", 12)} ${t("recurring.task_range", "生成任务的相对时段")}</span><label class="editor-all-day"><span>${t("todo.all_day", "全天任务")}</span><button type="button" class="switch ${allDay ? "on" : ""}" data-all-day-toggle data-no-activate="true" aria-pressed="${allDay}"><span></span></button></label></div><div class="reminder-panel-hint">${t("recurring.task_range_hint", "以普通待办实际创建时间为基准，可分别设置开始和结束偏移。")}</div><div class="recurring-relative-grid">${relativeOffsetMarkup("Start", t("editor.start_time", "开始"), value("TaskStartOffsetMins", "task_start_offset_mins", null))}${relativeOffsetMarkup("End", t("editor.end_time", "结束"), value("TaskEndOffsetMins", "task_end_offset_mins", null))}</div></div>`;
    }
    if (panel === "notice") {
        const rules = currentReminderRules();
        if (!rules.length) {
            rules.push(defaultReminderRule());
            item.ReminderRules = rules;
        }
        return `<div class="editor-panel"><div class="panel-caption panel-caption-row"><span class="panel-caption-label">${icon("bell", 12)} ${t("editor.remind", "提醒")}</span><button type="button" class="notice-add-btn" data-reminder-add>${icon("plus", 12)} ${t("editor.remind_add", "添加")}</button></div><div class="reminder-panel-hint">${t("recurring.remind_hint", "每次生成普通待办时，都会按该次任务的时间重新计算这些提醒。")}</div><div class="notice-rules">${rules.map((rule, index) => reminderRuleMarkup(rule, index, t)).join("")}</div></div>`;
    }
    if (panel === "priority") return `<div class="editor-panel"><div class="panel-caption">${icon("flag", 12)} ${t("editor.priority", "优先级")}</div><div class="priority-row">${[0, 1, 2, 3].map(priorityButtonMarkup).join("")}</div></div>`;
    if (panel === "color") return `<div class="editor-panel"><div class="panel-caption">${icon("palette", 12)} ${t("editor.color", "标记颜色")}</div>${colorPickerMarkup({value: value("ItemColor", "item_color", "#EC407A"), colors: TODO_MARK_COLORS, translate: t})}</div>`;
    return "";
}

function relativeOffsetMarkup(suffix, label, rawValue) {
    const enabled = rawValue !== null && rawValue !== undefined && rawValue !== "";
    const valueMins = Number(rawValue || 0);
    const absolute = Math.abs(valueMins);
    const days = Math.floor(absolute / 1440);
    const hours = Math.floor((absolute % 1440) / 60);
    const minutes = absolute % 60;
    return `<div class="recurring-relative-row ${enabled ? "enabled" : ""}"><label class="recurring-relative-enable"><input id="recurringTask${suffix}Enabled" type="checkbox" ${enabled ? "checked" : ""}/><span>${label}</span></label><select id="recurringTask${suffix}Direction" ${enabled ? "" : "disabled"}><option value="after" ${valueMins >= 0 ? "selected" : ""}>${t("recurring.offset_after", "创建后")}</option><option value="before" ${valueMins < 0 ? "selected" : ""}>${t("recurring.offset_before", "创建前")}</option></select><span class="recurring-offset-units"><label><input id="recurringTask${suffix}Days" type="number" min="0" max="3650" value="${days}" ${enabled ? "" : "disabled"}/><b>${t("recur.unit.day", "天")}</b></label><label><input id="recurringTask${suffix}Hours" type="number" min="0" max="23" value="${hours}" ${enabled ? "" : "disabled"}/><b>${t("recurring.hour", "小时")}</b></label><label><input id="recurringTask${suffix}Minutes" type="number" min="0" max="59" value="${minutes}" ${enabled ? "" : "disabled"}/><b>${t("recurring.minute", "分钟")}</b></label></span></div>`;
}

function readRelativeOffset(suffix) {
    if (!document.querySelector(`#recurringTask${suffix}Enabled`)?.checked) return null;
    const days = Math.max(0, Number(document.querySelector(`#recurringTask${suffix}Days`)?.value || 0));
    const hours = Math.max(0, Number(document.querySelector(`#recurringTask${suffix}Hours`)?.value || 0));
    const minutes = Math.max(0, Number(document.querySelector(`#recurringTask${suffix}Minutes`)?.value || 0));
    const direction = document.querySelector(`#recurringTask${suffix}Direction`)?.value === "before" ? -1 : 1;
    return direction * (days * 1440 + hours * 60 + minutes);
}

function syncFields() {
    if (!document.querySelector("#recurringForm")) return;
    const titleInput = document.querySelector("#recurringTitle");
    const detailInput = document.querySelector("#recurringDetail");
    if (titleInput) item.Title = titleInput.value || "";
    if (detailInput) {
        item.Detail = detailInput.value || "";
        detailEditorHeight = normalizeDetailEditorHeight(detailInput.getBoundingClientRect().height);
    }
    item.Enabled = Boolean(document.querySelector("#recurringEnabled")?.checked);
    const effectiveStart = document.querySelector("#recurringEffectiveStart")?.value;
    const effectiveEnd = document.querySelector("#recurringEffectiveEnd")?.value;
    if (effectiveStart !== undefined) item.EffectiveStartAt = effectiveStart;
    if (effectiveEnd !== undefined) item.EffectiveEndAt = effectiveEnd;
	if (document.querySelector("#recurringTaskStartEnabled")) item.TaskStartOffsetMins = readRelativeOffset("Start");
	if (document.querySelector("#recurringTaskEndEnabled")) item.TaskEndOffsetMins = readRelativeOffset("End");
    const preset = document.querySelector("#recurrencePreset")?.value;
    if (preset) item.Recurrence = preset === "custom" ? `custom:${document.querySelector("#recurrenceUnit")?.value || "day"}:${Math.max(1, Number(document.querySelector("#recurrenceCount")?.value || 1))}` : preset;
    const runTime = document.querySelector("#recurringRunTime")?.value;
    if (runTime !== undefined) item.RunTime = runTime;
    const runWeekday = document.querySelector("#recurringRunWeekday")?.value;
    if (runWeekday !== undefined) item.RunWeekday = Number(runWeekday);
    const runMonth = document.querySelector("#recurringRunMonth")?.value;
    if (runMonth !== undefined) item.RunMonth = Number(runMonth);
    const runDay = document.querySelector("#recurringRunDay")?.value;
    if (runDay !== undefined) item.RunDay = Number(runDay);
    const countEnabled = document.querySelector("#recurringCountEnabled")?.checked;
    if (countEnabled !== undefined) {
		item.RecurEnd = countEnabled ? "count" : "never";
		item.MaxOccurrences = countEnabled ? Math.max(1, Number(document.querySelector("#recurringMaxOccurrences")?.value || 1)) : 0;
	}
    if (document.querySelector(".notice-rule")) item.ReminderRules = readReminderRulesFromDOM(document, currentReminderRules(), 0);
}

function bindEvents() {
    document.querySelectorAll("[data-window]").forEach((button) => button.addEventListener("click", () => call("HideAuxWindow", "recurring-editor")));
    document.querySelectorAll("[data-content-tab]").forEach((button) => button.addEventListener("click", () => {
        if (button.dataset.contentTab === contentTab) return;
        syncFields();
        contentTab = button.dataset.contentTab;
        render({skipSync: true, preserveScroll: true});
    }));
    document.querySelectorAll("[data-panel]").forEach((button) => button.addEventListener("click", () => {
        syncFields();
        if (panels.has(button.dataset.panel)) {
            panels.delete(button.dataset.panel);
            if (button.dataset.panel === "notice") item.ReminderRules = [];
        } else {
            panels.add(button.dataset.panel);
            if (button.dataset.panel === "notice" && !currentReminderRules().length) {
                item.ReminderRules = [defaultReminderRule()];
            }
        }
        render({skipSync: true, preserveScroll: true});
    }));
    document.querySelector("#recurrencePreset")?.addEventListener("change", () => {
        syncFields();
        render({skipSync: true, preserveScroll: true});
    });
    document.querySelector("#recurrenceUnit")?.addEventListener("change", () => {
        syncFields();
        render({skipSync: true, preserveScroll: true});
    });
    document.querySelectorAll("#recurringCountEnabled,#recurringTaskStartEnabled,#recurringTaskEndEnabled").forEach((control) => control.addEventListener("change", () => {
        syncFields();
        render({skipSync: true, preserveScroll: true});
    }));
    document.querySelectorAll("[data-priority]").forEach((button) => button.addEventListener("click", () => {
        syncFields();
        item.Priority = Number(button.dataset.priority);
        render({skipSync: true, preserveScroll: true});
    }));
    document.querySelector("[data-all-day-toggle]")?.addEventListener("click", (event) => {
        event.preventDefault();
        syncFields();
        item.AllDay = !Boolean(value("AllDay", "all_day", false));
        render({skipSync: true, preserveScroll: true});
    });
    document.querySelector("[data-reminder-add]")?.addEventListener("click", () => {
        syncFields();
        item.ReminderRules = currentReminderRules();
        item.ReminderRules.push(defaultReminderRule());
        render({skipSync: true, preserveScroll: true});
    });
    document.querySelectorAll("[data-reminder-remove]").forEach((button) => button.addEventListener("click", () => removeReminderRule(Number(button.dataset.reminderRemove))));
    document.querySelectorAll("[data-reminder-enable]").forEach((input) => input.addEventListener("change", () => {
        syncFields();
        render({skipSync: true, preserveScroll: true});
    }));
    bindColorPicker(document, {onChange: (color) => { item.ItemColor = color; }});
    document.querySelector("#recurringForm")?.addEventListener("submit", save);
    bindMarkdownImagePaste(document.querySelector("#recurringDetail"), {todoID: 0});
    bindDatePickerButtons(document, {call, t});
}

function removeReminderRule(index) {
    item.ReminderRules = readReminderRulesFromDOM(document, currentReminderRules(), 0, index);
    if (!item.ReminderRules.length) panels.delete("notice");
    render({skipSync: true, preserveScroll: true});
}

async function save(event) {
    event.preventDefault();
    syncFields();
    if (!String(item.Title || "").trim()) {
        contentTab = "edit";
        render({skipSync: true, preserveScroll: true});
        const input = document.querySelector("#recurringTitle");
        input?.setCustomValidity(t("editor.title_required", "标题不能为空"));
        input?.reportValidity();
        input?.addEventListener("input", () => input.setCustomValidity(""), {once: true});
        return;
    }
    const allDay = Boolean(value("AllDay", "all_day", false));
    const payload = {
        ID: Number(value("ID", "id", 0)), Title: item.Title, Detail: item.Detail,
        Priority: Number(item.Priority), Enabled: Boolean(item.Enabled), AllDay: allDay,
        AnchorAt: value("AnchorAt", "anchor_at", "") || value("StartAt", "start_at", ""),
        EffectiveStartAt: fromScheduleInput(item.EffectiveStartAt, false, "start"), EffectiveEndAt: fromScheduleInput(item.EffectiveEndAt, false, "end"),
        TaskStartOffsetMins: item.TaskStartOffsetMins, TaskEndOffsetMins: item.TaskEndOffsetMins,
        ItemColor: item.ItemColor, ListBgColor: item.ListBgColor || "", Recurrence: String(item.Recurrence || "daily"),
        RunTime: String(item.RunTime || ""), RunWeekday: Number(item.RunWeekday || 0),
        RunMonth: Number(item.RunMonth || 0), RunDay: Number(item.RunDay || 0),
        RecurEnd: Number(item.MaxOccurrences || 0) > 0 ? "count" : "never", RecurUntil: "",
        MaxOccurrences: Number(item.MaxOccurrences || 0), ReminderRules: currentReminderRules(),
    };
    try {
        await call("SaveRecurringTask", payload);
        await call("HideAuxWindow", "recurring-editor");
    } catch (error) {
        errorText = recurringErrorMessage(error, t);
        render({skipSync: true, preserveScroll: true});
    }
}

async function boot() {
    applyStoredTheme();
    item = blankRecurringTask();
    panels.clear();
    contentTab = "edit";
    detailEditorHeight = 80;
    errorText = "";
    try {
        const [locale, existing] = await Promise.all([
            call("LocaleBundle"),
            editorID ? call("GetRecurringTask", editorID) : Promise.resolve(null),
        ]);
        i18n = locale || {};
        if (existing) {
            item = {...blankRecurringTask(), ...existing};
            panels.add("date");
            if (currentReminderRules().length) panels.add("notice");
            panels.add("priority");
        }
    } catch (error) {
        errorText = error?.message || String(error);
    }
    render({skipSync: true});
}

function escapeHtml(value) {
    return String(value ?? "").replace(/[&<>"']/g, (character) => ({"&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"}[character]));
}

function escapeAttr(value) {
    return escapeHtml(value).replace(/`/g, "&#96;");
}

document.addEventListener("contextmenu", (event) => event.preventDefault());
window.addEventListener("shirashi-reload-editor", boot);
watchThemeChanges(() => render({preserveScroll: true}));
boot();
