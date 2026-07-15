function value(event, pascal, snake, fallback = "") {
    return event?.[pascal] ?? event?.[snake] ?? fallback;
}

function canonicalName(event) {
    return String(value(event, "Name", "name")).trim().replace(/[\s·・]+/g, "").toLocaleLowerCase();
}

function dateOf(event) {
    return String(value(event, "Date", "date"));
}

function kindOf(event) {
    return String(value(event, "Kind", "kind"));
}

function reminderEnabled(event) {
    return Boolean(value(event, "ReminderEnabled", "reminder_enabled", false));
}

function eventPriority(event) {
    if (reminderEnabled(event)) return 100;
    return {
        public_holiday: 80,
        adjusted_workday: 70,
        traditional_festival: 60,
        solar_term: 50,
        solar_festival: 40,
    }[kindOf(event)] ?? 0;
}

export function dedupeHolidayEvents(events = []) {
    const positions = new Map();
    const result = [];
    for (const event of events) {
        const key = `${dateOf(event)}\0${canonicalName(event)}`;
        const index = positions.get(key);
        if (index === undefined) {
            positions.set(key, result.length);
            result.push(event);
            continue;
        }
        if (eventPriority(event) > eventPriority(result[index])) result[index] = event;
    }
    return result;
}

export function filterHolidayEvents(events = [], options = {}) {
    const tab = options.tab || "overview";
    const month = Math.max(1, Math.min(12, Number(options.month) || new Date().getMonth() + 1));
    const today = String(options.today || "");
    const search = String(options.search || "").trim().toLocaleLowerCase();
    return events.filter((event) => {
        const date = dateOf(event);
        if (tab === "month" && Number(date.slice(5, 7)) !== month) return false;
        if (tab === "today" && date !== today) return false;
        if (tab === "reminders" && !reminderEnabled(event)) return false;
        if (search) {
            const haystack = [value(event, "Name", "name"), value(event, "Lunar", "lunar"), kindOf(event), date]
                .join(" ").toLocaleLowerCase();
            if (!haystack.includes(search)) return false;
        }
        return true;
    });
}

function localDayNumber(date) {
    const [year, month, day] = String(date).split("-").map(Number);
    return Date.UTC(year, month - 1, day) / 86400000;
}

export function holidayRunLength(event, events = []) {
    if (kindOf(event) !== "public_holiday" || !Boolean(value(event, "Holiday", "holiday", false))) return 0;
    const name = canonicalName(event);
    const days = events
        .filter((candidate) => kindOf(candidate) === "public_holiday" && Boolean(value(candidate, "Holiday", "holiday", false)) && canonicalName(candidate) === name)
        .map((candidate) => localDayNumber(dateOf(candidate)))
        .filter(Number.isFinite)
        .sort((a, b) => a - b);
    const current = localDayNumber(dateOf(event));
    let start = current;
    let end = current;
    const set = new Set(days);
    while (set.has(start - 1)) start--;
    while (set.has(end + 1)) end++;
    return end - start + 1;
}

export function groupHolidayOverview(events = []) {
    const groups = new Map();
    for (const event of events) {
        const name = String(value(event, "Name", "name")).trim();
        const key = canonicalName(event);
        const current = groups.get(key);
        const candidate = {
            key: String(value(event, "EventKey", "event_key")),
            name,
            date: dateOf(event),
            dateLabel: dateOf(event).slice(5),
            kind: kindOf(event),
            lunar: String(value(event, "Lunar", "lunar")),
            daysOff: holidayRunLength(event, events),
            event,
        };
        if (!current || candidate.date < current.date || eventPriority(event) > eventPriority(current.event)) groups.set(key, candidate);
        else current.daysOff = Math.max(current.daysOff, candidate.daysOff);
    }
    return [...groups.values()].sort((a, b) => a.date.localeCompare(b.date));
}
