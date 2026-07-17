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

export function normalizeHolidayYearScope(scope = {}, referenceYear = new Date().getFullYear()) {
    const mode = ["only", "future", "selected"].includes(scope.YearMode ?? scope.year_mode ?? scope.mode)
        ? String(scope.YearMode ?? scope.year_mode ?? scope.mode)
        : "all";
    const safeYear = (value, fallback = referenceYear) => {
        const year = Math.round(Number(value));
        return Number.isInteger(year) && year >= 1900 && year <= 2100 ? year : fallback;
    };
    if (mode === "only") return {YearMode: mode, YearStart: safeYear(scope.YearStart ?? scope.year_start), YearCount: 0, Years: []};
    if (mode === "future") {
        const start = safeYear(scope.YearStart ?? scope.year_start);
        const count = Math.max(1, Math.min(100, Math.round(Number(scope.YearCount ?? scope.year_count ?? 3)) || 3));
        return {YearMode: mode, YearStart: start, YearCount: Math.min(count, 2101 - start), Years: []};
    }
    if (mode === "selected") {
        const years = [...new Set((scope.Years ?? scope.years ?? []).map(Number).filter((year) => Number.isInteger(year) && year >= 1900 && year <= 2100))].sort((a, b) => a - b);
        if (!years.length) throw new Error("Select at least one reminder year");
        return {YearMode: mode, YearStart: 0, YearCount: 0, Years: years};
    }
    return {YearMode: "all", YearStart: 0, YearCount: 0, Years: []};
}

export function buildHolidaySettings(eventKeys, enabled, rules, yearScope = {}) {
    const keys = [...new Set((eventKeys || []).map((key) => String(key).trim()).filter(Boolean))];
    if (!keys.length) throw new Error("Select at least one holiday");
    const normalized = (rules?.length ? rules : [defaultHolidayRule()]).map(normalizeRule);
    const scope = normalizeHolidayYearScope(yearScope);
    return keys.map((EventKey) => {
        const Rules = normalized.map((rule) => ({...rule}));
        const rules = Rules.map((rule) => ({
            offset_days: rule.OffsetDays,
            time_of_day: rule.TimeOfDay,
            notify: rule.Notify,
            create_todo: rule.CreateTodo,
            enabled: rule.Enabled,
        }));
        return {
            EventKey,
            Enabled: Boolean(enabled),
            ...scope,
            Years: [...scope.Years],
            Rules,
            event_key: EventKey,
            enabled: Boolean(enabled),
            year_mode: scope.YearMode,
            year_start: scope.YearStart,
            year_count: scope.YearCount,
            years: [...scope.Years],
            rules,
        };
    });
}

export function toggleHolidaySelection(selected, eventKey, checked) {
    if (!selected || !eventKey) return selected;
    if (checked) selected.add(eventKey);
    else selected.delete(eventKey);
    return selected;
}
