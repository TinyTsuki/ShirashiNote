import assert from "node:assert/strict";
import test from "node:test";

import {recurringErrorMessage} from "../dist/assets/js/recurring_errors.mjs";

const messages = new Map([
    ["recurring.error.reminder_start", "请先设置任务开始时间"],
    ["recurring.error.reminder_end", "请先设置任务结束时间"],
]);
const translate = (key, fallback) => messages.get(key) || fallback;

test("known recurring validation errors are short and localized", () => {
    assert.equal(
        recurringErrorMessage(new Error("start time is required for this reminder"), translate),
        "请先设置任务开始时间",
    );
    assert.equal(
        recurringErrorMessage("Binding call failed: end time is required for this reminder", translate),
        "请先设置任务结束时间",
    );
});

test("unknown recurring errors retain their diagnostic message", () => {
    assert.equal(recurringErrorMessage(new Error("database is busy"), translate), "database is busy");
});
