export function defaultHolidayRule() {
    return {
        OffsetDays: 0,
        TimeOfDay: "10:00",
        Notify: true,
        CreateTodo: false,
        Enabled: true,
    };
}

function normalizeRule(rule) {
    const time = String(rule?.TimeOfDay ?? rule?.time_of_day ?? "10:00");
    if (!/^(?:[01]\d|2[0-3]):[0-5]\d$/.test(time)) throw new Error("Invalid reminder time");
    const notify = Boolean(rule?.Notify ?? rule?.notify);
    const createTodo = Boolean(rule?.CreateTodo ?? rule?.create_todo);
    if (!notify && !createTodo) throw new Error("At least one reminder action is required");
    const offsetDays = Number(rule?.OffsetDays ?? rule?.offset_days ?? 0);
    if (!Number.isInteger(offsetDays) || offsetDays < -366 || offsetDays > 366) throw new Error("Invalid reminder offset");
    return {
        OffsetDays: offsetDays,
        TimeOfDay: time,
        Notify: notify,
        CreateTodo: createTodo,
        Enabled: Boolean(rule?.Enabled ?? rule?.enabled ?? true),
    };
}

export function buildHolidaySettings(eventKeys, enabled, rules) {
    const keys = [...new Set((eventKeys || []).map((key) => String(key).trim()).filter(Boolean))];
    if (!keys.length) throw new Error("Select at least one holiday");
    const normalized = (rules?.length ? rules : [defaultHolidayRule()]).map(normalizeRule);
    return keys.map((EventKey) => ({
        EventKey,
        Enabled: Boolean(enabled),
        Rules: normalized.map((rule) => ({...rule})),
    }));
}

export function toggleHolidaySelection(selected, eventKey, checked) {
    if (!selected || !eventKey) return selected;
    if (checked) selected.add(eventKey);
    else selected.delete(eventKey);
    return selected;
}
