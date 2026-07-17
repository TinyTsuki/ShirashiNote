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
import {emojiIcon, icon} from "./icons.js";
import {applyI18n, t} from "./i18n.js";
import {bindMarkdownImagePaste, bindMarkdownImagePreview, renderMarkdownBlock, renderMarkdownInline} from "./markdown.mjs";
import {bindDatePickerButtons} from "./lunar_picker.mjs";
import {applyStoredTheme, watchThemeChanges} from "./themes.js";
import {detailEditorHeightStyle, normalizeDetailEditorHeight} from "./view_state.mjs";
import {installWebErrorReporting} from "./weblog.js";
import {bindColorPicker, colorPickerMarkup} from "./color_picker.mjs";
import {
    defaultReminderRule as makeDefaultReminderRule,
    readReminderRulesFromDOM as readSharedReminderRules,
    reminderRuleMarkup as sharedReminderRuleMarkup,
} from "./reminder_editor.mjs";

installWebErrorReporting("editor");
installFirstClickBridge("editor");
bindMarkdownImagePreview(document);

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
    bindWindowResizeHandles(document, "editor");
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
    return ["🧊", "💧", "🔥", "☠️"][Math.max(0, Math.min(3, Number(priority) || 0))];
}

function priorityButtonMarkup(priority) {
    const label = escapeHtml(priorityDisplayLabel(priority, t));
    const active = Number(todo.Priority) === priority ? "active" : "";
    return `<button type="button" class="priority-btn ${active}" data-priority="${priority}"><span class="priority-btn-icon">${emojiIcon(priorityIcon(priority), 16)}</span><span>${label}</span></button>`;
}

function defaultReminderRule() {
    return makeDefaultReminderRule(Number(todo.ID ?? todo.id ?? 0));
}

function currentReminderRules() {
    const rules = normalizeReminderRules(todo);
    todo.ReminderRules = rules;
    return rules;
}

function reminderRuleMarkup(rule, index) {
    return sharedReminderRuleMarkup(rule, index, t);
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
    ${colorPickerMarkup({value: todo.ItemColor, colors: TODO_MARK_COLORS, translate: t})}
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
    bindColorPicker(document, {onChange: (color) => { todo.ItemColor = color; }, translate: t});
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
    bindMarkdownImagePaste(document.querySelector("#detail"), {todoID: Number(todo.ID ?? todo.id ?? 0)});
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
    return readSharedReminderRules(document, currentReminderRules(), Number(todo.ID ?? todo.id ?? 0), skipIndex);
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
