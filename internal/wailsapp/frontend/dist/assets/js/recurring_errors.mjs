const recurringValidationErrors = [
    ["title is required", "recurring.error.title", "请填写任务标题"],
    ["effective end cannot be before effective start", "recurring.error.effective_order", "循环结束时间不能早于开始时间"],
    ["task end offset cannot be before start offset", "recurring.error.task_order", "任务结束时间不能早于开始时间"],
    ["invalid recurrence end", "recurring.error.recurrence_end", "请检查循环结束方式"],
    ["invalid recurrence", "recurring.error.recurrence", "请检查循环规则"],
    ["recurrence end date is required", "recurring.error.end_date", "请选择循环结束日期"],
    ["recurrence count must be positive", "recurring.error.count", "生成次数至少为 1"],
    ["start time is required for this reminder", "recurring.error.reminder_start", "请先设置任务开始时间"],
    ["end time is required for this reminder", "recurring.error.reminder_end", "请先设置任务结束时间"],
];

export function recurringErrorMessage(error, translate = (_key, fallback) => fallback) {
    const message = String(error?.message || error || "").trim();
    const normalized = message.toLowerCase();
    const matched = recurringValidationErrors.find(([needle]) => normalized.includes(needle));
    return matched ? translate(matched[1], matched[2]) : message;
}
