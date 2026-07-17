import test from "node:test";
import assert from "node:assert/strict";

import {buildHolidaySettings, defaultHolidayRule, normalizeHolidayYearScope, toggleHolidaySelection} from "../dist/assets/js/holiday_rules.mjs";

test("default holiday rule notifies at 10:00 on the holiday", () => {
    assert.deepEqual(defaultHolidayRule(), {
        OffsetDays: 0,
        TimeOfDay: "10:00",
        Notify: true,
        CreateTodo: false,
        Enabled: true,
    });
});

test("batch settings keep notification and todo actions independent", () => {
    const settings = buildHolidaySettings(["solar_term:立秋", "solar_term:冬至"], true, [
        {OffsetDays: -1, TimeOfDay: "10:00", Notify: true, CreateTodo: false, Enabled: true},
        {OffsetDays: 0, TimeOfDay: "10:00", Notify: false, CreateTodo: true, Enabled: true},
    ]);
    assert.equal(settings.length, 2);
    assert.equal(settings[0].Rules[0].Notify, true);
    assert.equal(settings[0].Rules[0].CreateTodo, false);
    assert.equal(settings[0].Rules[1].Notify, false);
    assert.equal(settings[0].Rules[1].CreateTodo, true);
    assert.notEqual(settings[0].Rules, settings[1].Rules);
});

test("invalid holiday rules are rejected before saving", () => {
    assert.throws(() => buildHolidaySettings(["solar_term:立秋"], true, [
        {OffsetDays: 0, TimeOfDay: "10:00", Notify: false, CreateTodo: false, Enabled: true},
    ]), /action/i);
    assert.throws(() => buildHolidaySettings(["solar_term:立秋"], true, [
        {OffsetDays: 0, TimeOfDay: "25:00", Notify: true, CreateTodo: false, Enabled: true},
    ]), /time/i);
});

test("holiday selection toggles without duplicates", () => {
    const selected = new Set(["a"]);
    toggleHolidaySelection(selected, "b", true);
    toggleHolidaySelection(selected, "b", true);
    toggleHolidaySelection(selected, "a", false);
    assert.deepEqual([...selected], ["b"]);
});

test("normalizes permanent, future and selected reminder years", () => {
    assert.deepEqual(normalizeHolidayYearScope({YearMode: "all"}, 2026), {YearMode: "all", YearStart: 0, YearCount: 0, Years: []});
    assert.deepEqual(normalizeHolidayYearScope({YearMode: "future", YearStart: 2026, YearCount: 3}, 2026), {YearMode: "future", YearStart: 2026, YearCount: 3, Years: []});
    assert.deepEqual(normalizeHolidayYearScope({YearMode: "selected", Years: [2030, 2026, 2030]}, 2026), {YearMode: "selected", YearStart: 0, YearCount: 0, Years: [2026, 2030]});
    assert.throws(() => normalizeHolidayYearScope({YearMode: "selected", Years: []}, 2026), /year/i);
});

test("copies reminder year scope into every batch setting", () => {
    const settings = buildHolidaySettings(["a", "b"], true, [defaultHolidayRule()], {YearMode: "only", YearStart: 2028});
    assert.equal(settings[0].YearMode, "only");
    assert.equal(settings[0].YearStart, 2028);
    assert.notEqual(settings[0].Years, settings[1].Years);
});

test("holiday settings include the JSON field names consumed by the Wails binding", () => {
    const [setting] = buildHolidaySettings(["solar_term:立秋"], true, [
        {OffsetDays: -1, TimeOfDay: "09:30", Notify: true, CreateTodo: false, Enabled: true},
    ]);
    assert.equal(setting.event_key, "solar_term:立秋");
    assert.equal(setting.enabled, true);
    assert.equal(setting.year_mode, "all");
    assert.equal(setting.rules[0].offset_days, -1);
    assert.equal(setting.rules[0].time_of_day, "09:30");
});
