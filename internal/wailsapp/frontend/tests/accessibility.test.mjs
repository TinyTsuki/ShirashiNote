import assert from "node:assert/strict";
import test from "node:test";

import {
    normalizeAccessibility,
    readAccessibility,
    writeAccessibility,
} from "../dist/assets/js/accessibility.mjs";

function memoryStorage() {
    const values = new Map();
    return {
        getItem: (key) => values.get(key) ?? null,
        setItem: (key, value) => values.set(key, String(value)),
    };
}

test("normalizes accessibility scale and font size", () => {
    assert.deepEqual(normalizeAccessibility({uiScale: 40, fontSize: 99}), {uiScale: 75, fontSize: 20});
    assert.deepEqual(normalizeAccessibility({uiScale: 125, fontSize: 15}), {uiScale: 125, fontSize: 15});
    assert.deepEqual(normalizeAccessibility({uiScale: Number.NaN, fontSize: 0}), {uiScale: 100, fontSize: 13});
});

test("round trips accessibility preferences through storage", () => {
    const storage = memoryStorage();
    writeAccessibility({uiScale: 135, fontSize: 16}, storage);
    assert.deepEqual(readAccessibility(storage), {uiScale: 135, fontSize: 16});
});
