import {
    blankTodo,
    bindWindowResizeHandles,
    call,
    callWithTimeout,
    fromScheduleInput,
    inferAllDayFromSchedule,
    installFirstClickBridge,
    normalizeAllDaySchedule,
    normalizeReminderRules,
    normalizeTodoFields,
    priorityDisplayLabel,
    scheduleFieldMarkup,
    TODO_MARK_COLORS,
    todoAllDay,
    todoDueAt,
    todoEndAt,
    todoSavePayload,
    windowResizeHandlesMarkup,
} from "./api.js";
import {icon} from "./icons.js";
import {applyI18n, t} from "./i18n.js";
import {renderMarkdownBlock, renderMarkdownInline} from "./markdown.mjs";
import {bindDatePickerButtons} from "./lunar_picker.mjs";
import {applyStoredTheme, watchThemeChanges} from "./themes.js";
import {detailEditorHeightStyle, normalizeDetailEditorHeight} from "./view_state.mjs";
import {installWebErrorReporting} from "./weblog.js";

installWebErrorReporting("editor");
installFirstClickBridge("editor");

const panels = new Set();
let todo = blankTodo();
let i18n = {};
let parentTitle = "";
let contentTab = "edit";
let detailEditorHeight = 80;

function editorIdFromURL() {
    return Number(new URLSearchParams(location.search).get("id") || 0);
}

function editorParentFromURL() {
    return Number(new URLSearchParams(location.search).get("parent") || 0);
}

function renderBootEditor() {
    applyStoredTheme();
    applyI18n(i18n);
    document.querySelector("#editorApp").innerHTML = `
    <section class="window editor-window window-capture-target ${todo.ID ? "" : "editor-new"}" data-window-capture-target>
      <header class="titlebar">
        <div class="titlebar-left">
          ${icon("note", 16)}
          <div class="titlebar-title">${editorWindowTitle()}</div>
        </div>
        <div class="titlebar-actions window-controls">
          <button class="control-btn close" data-window="Close" type="button" title="${t("window.close", "Close")}">${icon("close", 12)}</button>
        </div>
      </header>
      <div class="editor-scroll"><div class="editor-body boot-state"><strong>${escapeHtml(t("app.loading", "Loading…"))}</strong></div></div>
    </section>
  `;
    document.querySelectorAll("[data-window]").forEach((btn) => btn.addEventListener("click", () => call("HideAuxWindow", "editor")));
}

function render(options = {}) {
    const scroll = document.querySelector(".editor-scroll");
    const scrollTop = options.preserveScroll ? (scroll?.scrollTop || 0) : 0;
    if (!options.skipSync && document.querySelector("#editorForm")) {
        syncFields();
    }
    applyStoredTheme();
    applyI18n(i18n);
    document.querySelector("#editorApp").innerHTML = `
    <section class="window editor-window window-capture-target ${todo.ID ? "" : "editor-new"}" data-window-capture-target>
      ${titlebar()}
      <form class="editor-modal editor-standalone" id="editorForm">
        <div class="editor-scroll"><div class="editor-body">
          ${parentTitle ? `<div class="editor-parent-hint">${escapeHtml(t("editor.parent_hint", "隶属于：{title}").replace("{title}", parentTitle))}</div>` : ""}
          <div class="editor-content-tabs" role="tablist" aria-label="${t("editor.markdown_mode", "Markdown mode")}">
            <button type="button" role="tab" class="editor-content-tab ${contentTab === "edit" ? "active" : ""}" data-content-tab="edit" aria-selected="${contentTab === "edit"}">${t("editor.markdown_edit", "编辑")}</button>
            <button type="button" role="tab" class="editor-content-tab ${contentTab === "preview" ? "active" : ""}" data-content-tab="preview" aria-selected="${contentTab === "preview"}">${t("editor.markdown_preview", "预览")}</button>
          </div>
          ${contentTab === "edit" ? editorMarkdownInputs() : editorMarkdownPreview()}
          <div class="quick-tools">
            ${toolButton("date", "calendar", t("editor.date_range", "Date range"))}
            ${toolButton("notice", "bell", t("editor.remind", "Reminder"))}
            ${toolButton("priority", "flag", t("editor.priority", "Priority"))}
            ${toolButton("color", "palette", t("editor.color", "Color"))}
          </div>
          <div class="editor-panels">${Array.from(panels).map(panelMarkup).join("")}</div>
        </div></div>
        <footer class="editor-actions">
          <button type="button" class="cancel-btn" data-action="close">${t("editor.cancel", "Cancel")}</button>
          <button type="submit" class="primary-btn">${todo.ID ? t("editor.save_task", "Save task") : t("editor.create_task", "Create task")}</button>
        </footer>
      </form>
      ${windowResizeHandlesMarkup()}
    </section>
  `;
    bindEvents();
    bindWindowResizeHandles();
    call("RefreshWindowHitArea", "editor").catch(() => {
    });
    if (options.preserveScroll) {
        const nextScroll = document.querySelector(".editor-scroll");
        if (nextScroll) {
            requestAnimationFrame(() => {
                nextScroll.scrollTop = scrollTop;
            });
        }
    }
}

function editorMarkdownInputs() {
    return `<div class="editor-markdown-source" role="tabpanel">
      <input class="title-input" id="title" maxlength="120" required placeholder="${t("editor.title_ph", "What to do")}" value="${escapeAttr(todo.Title)}" />
      <textarea class="detail-input" id="detail" style="${detailEditorHeightStyle(detailEditorHeight)}" placeholder="${t("editor.detail_ph", "Notes (optional)")}">${escapeHtml(todo.Detail || "")}</textarea>
      <div class="editor-markdown-hint">${t("editor.markdown_hint", "支持 Markdown：标题、表格、任务列表、分隔线、高亮、引用、代码与链接")}</div>
    </div>`;
}

function editorMarkdownPreview() {
    const title = String(todo.Title || "").trim();
    const detail = String(todo.Detail || "").trim();
    return `<div class="editor-markdown-preview" role="tabpanel">
      <h2 class="markdown-inline">${title ? renderMarkdownInline(title) : escapeHtml(t("editor.markdown_empty_title", "未填写标题"))}</h2>
      <div class="markdown-block">${detail ? renderMarkdownBlock(detail) : `<p class="editor-preview-empty">${escapeHtml(t("editor.markdown_empty_detail", "暂无内容预览"))}</p>`}</div>
    </div>`;
}

function editorWindowTitle() {
    if (todo.ID) return t("editor.edit_title", "编辑白芷笺详情");
    if (todo.ParentID) return t("editor.sub_new_title", "新增子待办");
    return t("editor.new_title", "记下一笔新白芷笺");
}

function titlebar() {
    return `<header class="titlebar">
    <div class="titlebar-left">
      ${icon("note", 16)}
      <div class="titlebar-title">${editorWindowTitle()}</div>
    </div>
    <div class="titlebar-actions window-controls">
      <button class="control-btn close" data-window="Close" type="button" title="${t("window.close", "Close")}">${icon("close", 12)}</button>
    </div>
  </header>`;
}

function toolButton(panel, iconName, title) {
    return `<button type="button" class="tool-chip ${panels.has(panel) ? "active" : ""}" data-panel="${panel}" title="${title}">${icon(iconName, 18)}</button>`;
}

function priorityIcon(priority) {
    return ["snowflake", "droplet", "flame", "skull"][Math.max(0, Math.min(3, Number(priority) || 0))];
}

function priorityButtonMarkup(priority) {
    const label = escapeHtml(priorityDisplayLabel(priority, t));
    const active = Number(todo.Priority) === priority ? "active" : "";
    return `<button type="button" class="priority-btn ${active}" data-priority="${priority}"><span class="priority-btn-icon">${icon(priorityIcon(priority), 16)}</span><span>${label}</span></button>`;
}

function reminderOffsetParts(mins) {
    const value = Math.max(0, Number(mins) || 0);
    if (value > 0 && value % 1440 === 0) return {value: value / 1440, unit: "days"};
    if (value > 0 && value % 60 === 0) return {value: value / 60, unit: "hours"};
    return {value, unit: "mins"};
}

function reminderOffsetMins(value, unit) {
    const n = Math.max(0, Number(value) || 0);
    if (unit === "days") return n * 1440;
    if (unit === "hours") return n * 60;
    return n;
}

function defaultReminderRule() {
    return {
        ID: 0,
        TodoID: Number(todo.ID ?? todo.id ?? 0),
        Kind: "before_start",
        OffsetMins: 15,
        Desktop: true,
        Dialog: true,
        Enabled: true,
        FiredAt: "",
    };
}

function currentReminderRules() {
    const rules = normalizeReminderRules(todo);
    todo.ReminderRules = rules;
    return rules;
}

function reminderRuleMarkup(rule, index) {
    const offset = reminderOffsetParts(rule.OffsetMins);
    const desktop = rule.Desktop !== false;
    const dialog = Boolean(rule.Dialog);
    const enabled = rule.Enabled !== false;
    const fired = Boolean(rule.FiredAt || rule.fired_at);
    const status = fired && !enabled
        ? t("editor.remind_auto_closed", "已提醒并自动关闭")
        : enabled
            ? t("editor.remind_enabled", "已启用")
            : t("editor.remind_disabled", "已关闭");
    const disabled = enabled ? "" : "disabled";
    return `<div class="notice-rule ${enabled ? "enabled" : "disabled"}" data-reminder-index="${index}">
      <div class="reminder-rule-head">
        <label class="reminder-enable-control">
          <input class="reminder-enabled" data-reminder-enable="${index}" type="checkbox" ${enabled ? "checked" : ""}/>
          <span class="reminder-switch-track"><span></span></span>
          <span class="reminder-state-badge ${fired && !enabled ? "fired" : ""}">${status}</span>
        </label>
        <button type="button" class="notice-remove-btn" data-reminder-remove="${index}" title="${t("editor.remind_remove", "Remove")}">${icon("close", 12)}</button>
      </div>
      <div class="reminder-rule-time">
      <select class="reminder-kind" aria-label="${t("editor.remind", "Reminder")}" ${disabled}>
        <option value="before_start" ${rule.Kind === "before_start" ? "selected" : ""}>${t("editor.remind.before_start", "Before start")}</option>
        <option value="after_start" ${rule.Kind === "after_start" ? "selected" : ""}>${t("editor.remind.after_start", "After start")}</option>
        <option value="before_end" ${rule.Kind === "before_end" ? "selected" : ""}>${t("editor.remind.before_end", "Before end")}</option>
        <option value="after_end" ${rule.Kind === "after_end" ? "selected" : ""}>${t("editor.remind.after_end", "After end")}</option>
      </select>
      <input class="reminder-offset" type="number" min="0" max="10080" value="${offset.value || 0}" aria-label="${t("editor.remind_offset", "Offset")}" ${disabled}/>
      <select class="reminder-unit" aria-label="${t("editor.remind_unit", "Unit")}" ${disabled}>
        <option value="mins" ${offset.unit === "mins" ? "selected" : ""}>${t("time.minutes", "minutes")}</option>
        <option value="hours" ${offset.unit === "hours" ? "selected" : ""}>${t("time.hours", "hours")}</option>
        <option value="days" ${offset.unit === "days" ? "selected" : ""}>${t("time.days", "days")}</option>
      </select>
      <span class="reminder-rule-phrase">${t("editor.remind_send", "send reminder")}</span>
      </div>
      <div class="reminder-rule-foot">
      <span>${t("editor.remind_via", "Reminder method")}</span>
      <div class="reminder-channels" aria-label="${t("editor.remind_via", "Reminder method")}">
        <label><input class="reminder-desktop" type="checkbox" ${desktop ? "checked" : ""} ${disabled}/><span>${t("editor.remind_system", "系统")}</span></label>
        <label><input class="reminder-dialog" type="checkbox" ${dialog ? "checked" : ""} ${disabled}/><span>${t("editor.remind_popup", "弹窗")}</span></label>
      </div>
      </div>
    </div>`;
}

function panelMarkup(panel) {
    if (panel === "date") {
        const allDay = todoAllDay(todo);
        return `<div class="editor-panel">
    <div class="panel-caption panel-caption-row">
      <span class="panel-caption-label">${icon("calendar", 12)} ${t("editor.date_range_settings", "Date range")}</span>
      <label class="editor-all-day">
        <span>${t("todo.all_day", "全天任务")}</span>
        <button type="button" class="switch ${allDay ? "on" : ""}" data-all-day-toggle data-no-activate="true" aria-pressed="${allDay ? "true" : "false"}"><span></span></button>
      </label>
    </div>
    <div class="date-grid">
      <label class="field"><span>${t("editor.start_time", "Starts")}</span>${scheduleFieldMarkup("dueAt", todoDueAt(todo), allDay, t("lunar.button", "农历"), t("solar.button", "公历"))}</label>
      <label class="field"><span>${t("editor.end_time", "Ends")}</span>${scheduleFieldMarkup("endAt", todoEndAt(todo), allDay, t("lunar.button", "农历"), t("solar.button", "公历"))}</label>
    </div>
  </div>`;
    }
    if (panel === "notice") {
        const rules = currentReminderRules();
        if (!rules.length) {
            rules.push(defaultReminderRule());
            todo.ReminderRules = rules;
        }
        return `<div class="editor-panel">
    <div class="panel-caption panel-caption-row">
      <span class="panel-caption-label">${icon("bell", 12)} ${t("editor.remind", "Reminder")}</span>
      <button type="button" class="notice-add-btn" data-reminder-add>${icon("plus", 12)} ${t("editor.remind_add", "Add")}</button>
    </div>
    <div class="reminder-panel-hint">${t("editor.remind_auto_close_hint", "提醒送达后会保留记录，并自动关闭开关。")}</div>
    <div class="notice-rules">${rules.map(reminderRuleMarkup).join("")}</div>
  </div>`;
    }
    if (panel === "priority") return `<div class="editor-panel">
    <div class="panel-caption">${icon("flag", 12)} ${t("editor.priority", "Priority")}</div>
    <div class="priority-row">${[0, 1, 2, 3].map(priorityButtonMarkup).join("")}</div>
  </div>`;
    if (panel === "color") return `<div class="editor-panel">
    <div class="panel-caption">${icon("palette", 12)} ${t("editor.color", "Color")}</div>
    <div class="color-row">${TODO_MARK_COLORS.map((c) => `<button type="button" class="color-dot ${todo.ItemColor === c ? "active" : ""}" data-color="${c}" style="--color:${c}" title="${c}"></button>`).join("")}</div>
  </div>`;
    return "";
}

function bindEvents() {
    document.querySelectorAll("[data-window]").forEach((btn) => btn.addEventListener("click", () => call("HideAuxWindow", "editor")));
    document.querySelectorAll("[data-panel]").forEach((btn) => btn.addEventListener("click", () => {
        syncFields();
        if (panels.has(btn.dataset.panel)) {
            panels.delete(btn.dataset.panel);
            if (btn.dataset.panel === "notice") {
                todo.ReminderKind = "none";
                todo.ReminderRules = [];
            }
        } else {
            panels.add(btn.dataset.panel);
            if (btn.dataset.panel === "notice" && (!todo.ReminderKind || todo.ReminderKind === "none")) {
                todo.ReminderKind = "before_start";
                todo.ReminderRules = [defaultReminderRule()];
            }
        }
        render({preserveScroll: true, skipSync: true});
    }));
    document.querySelectorAll("[data-priority]").forEach((btn) => btn.addEventListener("click", () => {
        todo.Priority = Number(btn.dataset.priority);
        render({preserveScroll: true});
    }));
    document.querySelectorAll("[data-color]").forEach((btn) => btn.addEventListener("click", () => {
        todo.ItemColor = btn.dataset.color;
        render({preserveScroll: true});
    }));
    document.querySelector("[data-all-day-toggle]")?.addEventListener("click", (event) => {
        event.preventDefault();
        syncFields();
        todo.AllDay = !todoAllDay(todo);
        if (todo.AllDay) {
            normalizeAllDaySchedule(todo);
        }
        render({preserveScroll: true});
    });
    document.querySelector("#dueAt")?.addEventListener("change", onScheduleFieldChange);
    document.querySelector("#endAt")?.addEventListener("change", onScheduleFieldChange);
    document.querySelector("#dueAt")?.addEventListener("input", onScheduleFieldInput);
    document.querySelector("#endAt")?.addEventListener("input", onScheduleFieldInput);
    bindDatePickerButtons(document, {call, t});
    bindReminderAction(document.querySelector("[data-reminder-add]"), addReminderRule);
    document.querySelectorAll("[data-reminder-remove]").forEach((btn) => bindReminderAction(btn, () => removeReminderRule(Number(btn.dataset.reminderRemove))));
    document.querySelectorAll("[data-reminder-enable]").forEach((input) => input.addEventListener("change", () => {
        syncBaseFields();
        todo.ReminderRules = readReminderRulesFromDOM();
        render({preserveScroll: true, skipSync: true});
    }));
    document.querySelectorAll("[data-content-tab]").forEach((btn) => btn.addEventListener("click", () => {
        if (btn.dataset.contentTab === contentTab) return;
        if (contentTab === "edit") syncFields();
        contentTab = btn.dataset.contentTab;
        render({preserveScroll: true, skipSync: true});
    }));
    document.querySelector("#editorForm").addEventListener("submit", save);
    document.querySelector("[data-action='close']").addEventListener("click", () => call("HideAuxWindow", "editor"));
}

function bindReminderAction(element, fn) {
    if (!element) return;
    element.addEventListener("click", (event) => {
        event.preventDefault();
        fn();
    });
}

function addReminderRule() {
    syncFields();
    todo.ReminderRules = currentReminderRules();
    todo.ReminderRules.push(defaultReminderRule());
    render({preserveScroll: true, skipSync: true});
}

function removeReminderRule(index) {
    syncBaseFields();
    todo.ReminderRules = readReminderRulesFromDOM(index);
    if (!todo.ReminderRules.length) {
        todo.ReminderKind = "none";
        panels.delete("notice");
    } else {
        todo.ReminderKind = todo.ReminderRules[0].Kind;
        todo.ReminderOffsetMins = todo.ReminderRules[0].OffsetMins;
    }
    render({preserveScroll: true, skipSync: true});
}

function updateSchedulePlaceholder(event) {
    const input = event.currentTarget || event;
    input?.closest?.(".schedule-control")?.classList.toggle("empty", !input.value);
}

function onScheduleFieldInput(event) {
    updateSchedulePlaceholder(event);
    if (todoAllDay(todo)) {
        syncFields();
        normalizeAllDaySchedule(todo);
    }
}

function onScheduleFieldChange() {
    syncFields();
    updateSchedulePlaceholder(document.querySelector("#dueAt"));
    updateSchedulePlaceholder(document.querySelector("#endAt"));
    if (todoAllDay(todo)) {
        normalizeAllDaySchedule(todo);
    }
}

function syncFields() {
    syncBaseFields();
    const ruleEls = Array.from(document.querySelectorAll(".notice-rule"));
    if (ruleEls.length) {
        todo.ReminderRules = readReminderRulesFromDOM();
        if (todo.ReminderRules[0]) {
            todo.ReminderKind = todo.ReminderRules[0].Kind;
            todo.ReminderOffsetMins = todo.ReminderRules[0].OffsetMins;
        }
    } else if (!panels.has("notice")) {
        todo.ReminderRules = [];
        todo.ReminderKind = "none";
        todo.ReminderOffsetMins = 0;
    }
}

function syncBaseFields() {
    todo.ParentID = Number(todo.ParentID ?? todo.parent_id ?? 0);
    const titleInput = document.querySelector("#title");
    const detailInput = document.querySelector("#detail");
    if (titleInput) todo.Title = titleInput.value || "";
    if (detailInput) {
        todo.Detail = detailInput.value || "";
        detailEditorHeight = normalizeDetailEditorHeight(detailInput.getBoundingClientRect().height);
    }
    const allDay = todoAllDay(todo);
    const due = document.querySelector("#dueAt")?.value;
    const end = document.querySelector("#endAt")?.value;
    if (due !== undefined) todo.DueAt = fromScheduleInput(due, allDay, "start");
    if (end !== undefined) todo.EndAt = fromScheduleInput(end, allDay, "end");
    if (allDay && (due !== undefined || end !== undefined)) {
        normalizeAllDaySchedule(todo);
    }
}

function readReminderRulesFromDOM(skipIndex = -1) {
    const ruleEls = Array.from(document.querySelectorAll(".notice-rule"));
    if (!ruleEls.length) return [];
    const existingRules = currentReminderRules();
    return ruleEls
        .map((el, index) => {
            if (index === skipIndex) return null;
            const kind = el.querySelector(".reminder-kind")?.value || "before_start";
            const offset = el.querySelector(".reminder-offset")?.value || 0;
            const unit = el.querySelector(".reminder-unit")?.value || "mins";
            const desktop = Boolean(el.querySelector(".reminder-desktop")?.checked);
            const dialog = Boolean(el.querySelector(".reminder-dialog")?.checked);
            const enabled = Boolean(el.querySelector(".reminder-enabled")?.checked);
            const existing = existingRules[Number(el.dataset.reminderIndex) || 0] || {};
            return {
                ID: Number(existing.ID ?? existing.id ?? 0),
                TodoID: Number(todo.ID ?? todo.id ?? 0),
                Kind: kind,
                OffsetMins: reminderOffsetMins(offset, unit),
                Desktop: desktop || !dialog,
                Dialog: dialog,
                Enabled: enabled,
                FiredAt: enabled ? "" : (existing.FiredAt ?? existing.fired_at ?? ""),
            };
        })
        .filter((rule) => rule && rule.Kind && rule.Kind !== "none");
}

async function save(event) {
    event.preventDefault();
    syncFields();
    if (!String(todo.Title || "").trim()) {
        contentTab = "edit";
        render({preserveScroll: true, skipSync: true});
        const input = document.querySelector("#title");
        input?.setCustomValidity(t("editor.title_required", "标题不能为空"));
        input?.reportValidity();
        input?.addEventListener("input", () => input.setCustomValidity(""), {once: true});
        return;
    }
    await call("SaveTodo", todoSavePayload(todo));
    await call("HideAuxWindow", "editor");
}

function escapeHtml(value) {
    return String(value ?? "").replace(/[&<>"']/g, (ch) => ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#39;"
    }[ch]));
}

function escapeAttr(value) {
    return escapeHtml(value).replace(/`/g, "&#96;");
}

async function bootstrapEditor() {
    i18n = await callWithTimeout("LocaleBundle", 5000);
    applyI18n(i18n);
    const id = editorIdFromURL();
    const parent = editorParentFromURL();
    todo = blankTodo();
    detailEditorHeight = 80;
    parentTitle = "";
    panels.clear();
    if (id > 0) {
        const next = await callWithTimeout("GetTodo", 12000, id);
        todo = {...blankTodo(), ...normalizeTodoFields({...next})};
        inferAllDayFromSchedule(todo);
        todo.ParentID = Number(todo.ParentID ?? todo.parent_id ?? 0);
        if (todo.ParentID > 0) {
            const parentTodo = await callWithTimeout("GetTodo", 12000, todo.ParentID);
            parentTitle = parentTodo.Title || parentTodo.title || "";
        }
        if (todoDueAt(todo) || todoEndAt(todo) || todoAllDay(todo)) panels.add("date");
        if ((todo.ReminderRules && todo.ReminderRules.length) || (todo.ReminderKind && todo.ReminderKind !== "none")) panels.add("notice");
        panels.add("priority");
    } else if (parent > 0) {
        todo.ParentID = parent;
        const parentTodo = await callWithTimeout("GetTodo", 12000, parent);
        parentTitle = parentTodo.Title || parentTodo.title || "";
        panels.add("priority");
    }
    render();
}

document.addEventListener("contextmenu", (event) => event.preventDefault());
window.addEventListener("shirashi-reload-editor", () => {
    renderBootEditor();
    bootstrapEditor().catch(() => renderBootEditor());
});
watchThemeChanges(() => {
    if (document.querySelector("#editorForm")) render({preserveScroll: true});
    else renderBootEditor();
});

renderBootEditor();
bootstrapEditor().catch(() => renderBootEditor());
