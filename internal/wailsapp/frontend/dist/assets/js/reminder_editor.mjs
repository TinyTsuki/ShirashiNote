import {icon} from "./icons.js";

function reminderOffsetParts(mins) {
    const value = Math.max(0, Number(mins) || 0);
    if (value > 0 && value % 1440 === 0) return {value: value / 1440, unit: "days"};
    if (value > 0 && value % 60 === 0) return {value: value / 60, unit: "hours"};
    return {value, unit: "mins"};
}

function reminderOffsetMins(value, unit) {
    const amount = Math.max(0, Number(value) || 0);
    if (unit === "days") return amount * 1440;
    if (unit === "hours") return amount * 60;
    return amount;
}

export function defaultReminderRule(ownerID = 0) {
    return {
        ID: 0,
        TodoID: Number(ownerID) || 0,
        Kind: "before_start",
        OffsetMins: 15,
        Desktop: true,
        Dialog: true,
        Enabled: true,
        FiredAt: "",
    };
}

export function clearTodoReminders(todo) {
    if (!todo || typeof todo !== "object") return todo;
    todo.ReminderRules = [];
    todo.reminder_rules = [];
    todo.ReminderKind = "none";
    todo.reminder_kind = "none";
    todo.ReminderOffsetMins = 0;
    todo.reminder_offset_mins = 0;
    return todo;
}

export function reminderRuleMarkup(rule, index, translate) {
    const offset = reminderOffsetParts(rule.OffsetMins);
    const desktop = rule.Desktop !== false;
    const dialog = Boolean(rule.Dialog);
    const enabled = rule.Enabled !== false;
    const fired = Boolean(rule.FiredAt || rule.fired_at);
    const status = fired && !enabled
        ? translate("editor.remind_auto_closed", "已提醒并自动关闭")
        : enabled
            ? translate("editor.remind_enabled", "已启用")
            : translate("editor.remind_disabled", "已关闭");
    const disabled = enabled ? "" : "disabled";
    return `<div class="notice-rule ${enabled ? "enabled" : "disabled"}" data-reminder-index="${index}">
      <div class="reminder-rule-head">
        <label class="reminder-enable-control">
          <input class="reminder-enabled" data-reminder-enable="${index}" type="checkbox" ${enabled ? "checked" : ""}/>
          <span class="reminder-switch-track"><span></span></span>
          <span class="reminder-state-badge ${fired && !enabled ? "fired" : ""}">${status}</span>
        </label>
        <button type="button" class="notice-remove-btn" data-reminder-remove="${index}" title="${translate("editor.remind_remove", "移除")}">${icon("close", 12)}</button>
      </div>
      <div class="reminder-rule-time">
        <select class="reminder-kind" aria-label="${translate("editor.remind", "提醒")}" ${disabled}>
          <option value="before_start" ${rule.Kind === "before_start" ? "selected" : ""}>${translate("editor.remind.before_start", "开始前")}</option>
          <option value="after_start" ${rule.Kind === "after_start" ? "selected" : ""}>${translate("editor.remind.after_start", "开始后")}</option>
          <option value="before_end" ${rule.Kind === "before_end" ? "selected" : ""}>${translate("editor.remind.before_end", "结束前")}</option>
          <option value="after_end" ${rule.Kind === "after_end" ? "selected" : ""}>${translate("editor.remind.after_end", "结束后")}</option>
        </select>
        <input class="reminder-offset" type="number" min="0" max="10080" value="${offset.value || 0}" aria-label="${translate("editor.remind_offset", "偏移量")}" ${disabled}/>
        <select class="reminder-unit" aria-label="${translate("editor.remind_unit", "单位")}" ${disabled}>
          <option value="mins" ${offset.unit === "mins" ? "selected" : ""}>${translate("time.minutes", "分钟")}</option>
          <option value="hours" ${offset.unit === "hours" ? "selected" : ""}>${translate("time.hours", "小时")}</option>
          <option value="days" ${offset.unit === "days" ? "selected" : ""}>${translate("time.days", "天")}</option>
        </select>
        <span class="reminder-rule-phrase">${translate("editor.remind_send", "发送提醒")}</span>
      </div>
      <div class="reminder-rule-foot">
        <span>${translate("editor.remind_via", "提醒方式")}</span>
        <div class="reminder-channels" aria-label="${translate("editor.remind_via", "提醒方式")}">
          <label><input class="reminder-desktop" type="checkbox" ${desktop ? "checked" : ""} ${disabled}/><span>${translate("editor.remind_system", "系统")}</span></label>
          <label><input class="reminder-dialog" type="checkbox" ${dialog ? "checked" : ""} ${disabled}/><span>${translate("editor.remind_popup", "弹窗")}</span></label>
        </div>
      </div>
    </div>`;
}

export function readReminderRulesFromDOM(root, existingRules, ownerID = 0, skipIndex = -1) {
    const ruleEls = Array.from(root?.querySelectorAll?.(".notice-rule") || []);
    if (!ruleEls.length) return [];
    return ruleEls.map((element, index) => {
        if (index === skipIndex) return null;
        const kind = element.querySelector(".reminder-kind")?.value || "before_start";
        const offset = element.querySelector(".reminder-offset")?.value || 0;
        const unit = element.querySelector(".reminder-unit")?.value || "mins";
        const desktop = Boolean(element.querySelector(".reminder-desktop")?.checked);
        const dialog = Boolean(element.querySelector(".reminder-dialog")?.checked);
        const enabled = Boolean(element.querySelector(".reminder-enabled")?.checked);
        const existing = existingRules[Number(element.dataset.reminderIndex) || 0] || {};
        return {
            ID: Number(existing.ID ?? existing.id ?? 0),
            TodoID: Number(ownerID) || 0,
            Kind: kind,
            OffsetMins: reminderOffsetMins(offset, unit),
            Desktop: desktop || !dialog,
            Dialog: dialog,
            Enabled: enabled,
            FiredAt: enabled ? "" : (existing.FiredAt ?? existing.fired_at ?? ""),
        };
    }).filter((rule) => rule && rule.Kind && rule.Kind !== "none");
}
