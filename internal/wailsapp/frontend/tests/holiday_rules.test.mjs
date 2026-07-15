import test from "node:test";
import assert from "node:assert/strict";

import {buildHolidaySettings, defaultHolidayRule, toggleHolidaySelection} from "../dist/assets/js/holiday_rules.mjs";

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
