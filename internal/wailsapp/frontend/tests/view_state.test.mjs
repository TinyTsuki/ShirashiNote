import assert from "node:assert/strict";
import test from "node:test";

import {
    detailEditorHeightStyle,
    detailNeedsToggle,
    localDayKey,
    nestedScrollDisposition,
    normalizeDetailEditorHeight,
    restoreInputFocus,
    restoreScrollTop,
    scrollRestoreValue,
    shouldRebuildForDay,
    stickyContentModel,
} from "../dist/assets/js/view_state.mjs";

test("normalizes and restores a resized detail editor height", () => {
    assert.equal(normalizeDetailEditorHeight(242.4), 242);
    assert.equal(normalizeDetailEditorHeight(20), 76);
    assert.equal(normalizeDetailEditorHeight(Number.NaN), 80);
    assert.equal(detailEditorHeightStyle(242), "height:242px");
});

test("restores a rerendered search input focus and caret", () => {
    const calls = [];
    const input = {value: "春节", focus: () => calls.push("focus"), setSelectionRange: (start, end) => calls.push([start, end])};
    assert.equal(restoreInputFocus({querySelector: () => input}, "#holidaySearch"), true);
    assert.deepEqual(calls, ["focus", [2, 2]]);
    assert.equal(restoreInputFocus({querySelector: () => null}, "#missing"), false);
});

test("restores scroll for views that do not use masonry", () => {
    const scroller = {scrollTop: 0};
    assert.equal(restoreScrollTop(scroller, 238), true);
    assert.equal(scroller.scrollTop, 238);
    assert.equal(restoreScrollTop(null, 99), false);
});

test("keeps the first captured scroll position across chained rerenders", () => {
    assert.equal(scrollRestoreValue(9, null, true), 9);
    assert.equal(scrollRestoreValue(0, 9, true), 9);
    assert.equal(scrollRestoreValue(20, 9, false), 0);
});

test("sticky content uses title as window caption and detail as body", () => {
    assert.deepEqual(stickyContentModel({Title: "Plan", Detail: "**body**"}, "Untitled"), {
        title: "Plan",
        body: "**body**",
        titleOnly: false,
    });
    assert.deepEqual(stickyContentModel({title: "Plan", detail: ""}, "Untitled"), {
        title: "Plan",
        body: "Plan",
        titleOnly: true,
    });
});

test("detail disclosure appears only when collapsed content overflows", () => {
    assert.equal(detailNeedsToggle(121, 80), true);
    assert.equal(detailNeedsToggle(80.5, 80), false);
});

test("periodic refresh rebuilds only after the local calendar day changes", () => {
    const before = new Date(2026, 6, 15, 23, 59, 0);
    const sameDay = new Date(2026, 6, 15, 23, 59, 45);
    const nextDay = new Date(2026, 6, 16, 0, 0, 1);
    assert.equal(localDayKey(before), "2026-07-15");
    assert.equal(shouldRebuildForDay(localDayKey(before), sameDay), false);
    assert.equal(shouldRebuildForDay(localDayKey(before), nextDay), true);
});

test("nested task scrolling hands wheel input to the outer list at its edges", () => {
    assert.equal(nestedScrollDisposition({scrollTop: 20, scrollHeight: 200, clientHeight: 80}, 30), "inner");
    assert.equal(nestedScrollDisposition({scrollTop: 120, scrollHeight: 200, clientHeight: 80}, 30), "outer");
    assert.equal(nestedScrollDisposition({scrollTop: 0, scrollHeight: 200, clientHeight: 80}, -30), "outer");
});
