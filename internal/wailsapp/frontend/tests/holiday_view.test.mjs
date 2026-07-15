import assert from "node:assert/strict";
import test from "node:test";

import {
    dedupeHolidayEvents,
    filterHolidayEvents,
    groupHolidayOverview,
    holidayRunLength,
} from "../dist/assets/js/holiday_view.mjs";

const events = [
    {EventKey: "solar_festival:元旦", Date: "2026-01-01", Name: "元旦", Kind: "solar_festival", Lunar: "冬月十三"},
    {EventKey: "public_holiday:元旦", Date: "2026-01-01", Name: "元旦", Kind: "public_holiday", Holiday: true, ReminderEnabled: true},
    {EventKey: "public_holiday:春节#1", Date: "2026-02-17", Name: "春节", Kind: "public_holiday", Holiday: true},
    {EventKey: "traditional_festival:春节", Date: "2026-02-17", Name: "春节", Kind: "traditional_festival", Lunar: "正月初一"},
    {EventKey: "public_holiday:春节#2", Date: "2026-02-18", Name: "春节", Kind: "public_holiday", Holiday: true},
    {EventKey: "solar_term:雨水", Date: "2026-02-18", Name: "雨水", Kind: "solar_term"},
];

test("deduplicates same-day same-name events and keeps configured or public event", () => {
    const deduped = dedupeHolidayEvents(events);
    assert.equal(deduped.length, 4);
    assert.equal(deduped.find((event) => event.Name === "元旦")?.EventKey, "public_holiday:元旦");
    assert.equal(deduped.find((event) => event.Name === "春节" && event.Date === "2026-02-17")?.Kind, "public_holiday");
});

test("filters holiday tabs, month, today, reminders and search", () => {
    const deduped = dedupeHolidayEvents(events);
    assert.equal(filterHolidayEvents(deduped, {tab: "month", month: 2}).length, 3);
    assert.deepEqual(filterHolidayEvents(deduped, {tab: "today", today: "2026-02-18"}).map((event) => event.Name), ["春节", "雨水"]);
    assert.deepEqual(filterHolidayEvents(deduped, {tab: "reminders"}).map((event) => event.Name), ["元旦"]);
    assert.deepEqual(filterHolidayEvents(deduped, {tab: "year", search: "雨水"}).map((event) => event.Name), ["雨水"]);
});

test("groups overview without year and reports consecutive holiday days", () => {
    const deduped = dedupeHolidayEvents(events);
    assert.equal(holidayRunLength(deduped[1], deduped), 2);
    const overview = groupHolidayOverview(deduped);
    const spring = overview.find((item) => item.name === "春节");
    assert.equal(spring.dateLabel, "02-17");
    assert.equal(spring.daysOff, 2);
});
