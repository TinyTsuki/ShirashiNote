import assert from "node:assert/strict";
import test from "node:test";

import {reminderCountdown} from "../dist/assets/js/reminder_timer.mjs";

test("reminder countdown clamps and rounds up remaining seconds", () => {
    assert.deepEqual(reminderCountdown(1000, 16000, 15000), {remainingMs: 15000, seconds: 15, progress: 1});
    assert.deepEqual(reminderCountdown(15501, 16000, 15000), {remainingMs: 499, seconds: 1, progress: 499 / 15000});
    assert.deepEqual(reminderCountdown(17000, 16000, 15000), {remainingMs: 0, seconds: 0, progress: 0});
});
