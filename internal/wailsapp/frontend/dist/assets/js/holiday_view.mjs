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
    const selectedDate = normalizeHolidayDate(options.selectedDate || options.today);
    const selectedMonth = selectedDate.slice(0, 7);
    const week = holidayWeekBounds(selectedDate);
    const search = String(options.search || "").trim().toLocaleLowerCase();
    return events.filter((event) => {
        const date = dateOf(event);
        if (tab === "month" && date.slice(0, 7) !== selectedMonth) return false;
        if (tab === "week" && (date < week.start || date > week.end)) return false;
        if (tab === "day" && date !== selectedDate) return false;
        if (tab === "reminders" && !reminderEnabled(event)) return false;
        if (search) {
            const haystack = [value(event, "Name", "name"), value(event, "Lunar", "lunar"), kindOf(event), date]
                .join(" ").toLocaleLowerCase();
            if (!haystack.includes(search)) return false;
        }
        return true;
    });
}

export function normalizeHolidayDate(value, fallback = new Date()) {
    const match = String(value || "").match(/^(\d{4})-(\d{2})-(\d{2})$/);
    if (match) {
        const year = Number(match[1]);
        const month = Number(match[2]);
        const day = Number(match[3]);
        const candidate = new Date(Date.UTC(year, month - 1, day));
        if (candidate.getUTCFullYear() === year && candidate.getUTCMonth() === month - 1 && candidate.getUTCDate() === day) return match[0];
    }
    const date = fallback instanceof Date ? fallback : new Date(fallback);
    return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, "0")}-${String(date.getDate()).padStart(2, "0")}`;
}

export function shiftHolidayDate(value, unit, amount) {
    const normalized = normalizeHolidayDate(value);
    const [year, month, day] = normalized.split("-").map(Number);
    if (unit === "year") {
        const nextYear = Math.max(1900, Math.min(2100, year + Number(amount || 0)));
        const lastDay = new Date(Date.UTC(nextYear, month, 0)).getUTCDate();
        return normalizeHolidayDate(`${nextYear}-${String(month).padStart(2, "0")}-${String(Math.min(day, lastDay)).padStart(2, "0")}`);
    }
    if (unit === "month") {
        const first = new Date(Date.UTC(year, month - 1 + Number(amount || 0), 1));
        const nextYear = Math.max(1900, Math.min(2100, first.getUTCFullYear()));
        const nextMonth = first.getUTCMonth() + 1;
        const lastDay = new Date(Date.UTC(nextYear, nextMonth, 0)).getUTCDate();
        return normalizeHolidayDate(`${nextYear}-${String(nextMonth).padStart(2, "0")}-${String(Math.min(day, lastDay)).padStart(2, "0")}`);
    }
    const days = unit === "week" ? 7 : 1;
    return isoFromDayNumber(localDayNumber(normalized) + days * Number(amount || 0));
}

export function holidayWeekBounds(value) {
    const normalized = normalizeHolidayDate(value);
    const dayNumber = localDayNumber(normalized);
    const [year, month, day] = normalized.split("-").map(Number);
    const weekday = new Date(Date.UTC(year, month - 1, day)).getUTCDay();
    const mondayOffset = weekday === 0 ? -6 : 1 - weekday;
    return {start: isoFromDayNumber(dayNumber + mondayOffset), end: isoFromDayNumber(dayNumber + mondayOffset + 6)};
}

export function overviewHolidayDateLabel(event) {
    const kind = kindOf(event);
    if (kind === "traditional_festival") return String(value(event, "Lunar", "lunar"));
    if (kind === "solar_festival") return dateOf(event).slice(5);
    return "";
}

function localDayNumber(date) {
    const [year, month, day] = String(date).split("-").map(Number);
    return Date.UTC(year, month - 1, day) / 86400000;
}

function isoFromDayNumber(value) {
    const date = new Date(Number(value) * 86400000);
    return `${date.getUTCFullYear()}-${String(date.getUTCMonth() + 1).padStart(2, "0")}-${String(date.getUTCDate()).padStart(2, "0")}`;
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
            dateLabel: overviewHolidayDateLabel(event),
            kind: kindOf(event),
            lunar: String(value(event, "Lunar", "lunar")),
            daysOff: holidayRunLength(event, events),
            event,
        };
        if (!current) {
            groups.set(key, candidate);
            continue;
        }
        if (candidate.date < current.date || eventPriority(event) > eventPriority(current.event)) {
            if (!candidate.dateLabel) candidate.dateLabel = current.dateLabel;
            groups.set(key, candidate);
            continue;
        }
        current.daysOff = Math.max(current.daysOff, candidate.daysOff);
        if (!current.dateLabel && candidate.dateLabel) current.dateLabel = candidate.dateLabel;
    }
    return [...groups.values()].sort((a, b) => a.date.localeCompare(b.date));
}
