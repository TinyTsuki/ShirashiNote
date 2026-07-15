import assert from "node:assert/strict";
import test from "node:test";

import {calendarCells, parseScheduleValue, scheduleDisplay, scheduleValue} from "../dist/assets/js/schedule_picker.mjs";

test("parses and formats date and datetime values without native segmented inputs", () => {
    assert.deepEqual(parseScheduleValue("2026-07-15T23:10"), {year: 2026, month: 7, day: 15, hour: 23, minute: 10});
    assert.equal(scheduleDisplay("2026-07-15T23:10"), "2026/07/15 23:10");
    assert.equal(scheduleDisplay("2026-07-15", "date"), "2026/07/15");
    assert.equal(scheduleValue({year: 2026, month: 7, day: 5, hour: 9, minute: 3}), "2026-07-05T09:03");
    assert.deepEqual(parseScheduleValue("09:03"), {hour: 9, minute: 3, timeOnly: true});
    assert.equal(scheduleDisplay("09:03", "time"), "09:03");
    assert.equal(scheduleValue({hour: 9, minute: 3}, "time"), "09:03");
});

test("builds a stable six-week calendar grid", () => {
    const cells = calendarCells(2026, 7);
    assert.equal(cells.length, 42);
    assert.deepEqual(cells.find((cell) => cell.currentMonth), {year: 2026, month: 7, day: 1, currentMonth: true});
    assert.equal(cells.filter((cell) => cell.currentMonth).length, 31);
});
