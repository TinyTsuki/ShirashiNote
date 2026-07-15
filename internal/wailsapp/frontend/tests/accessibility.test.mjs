import assert from "node:assert/strict";
import test from "node:test";

import {
    accessibilityLayoutMode,
    accessibilityViewportPercent,
    normalizeAccessibility,
    readAccessibility,
    shouldRebuildSettingsForAppearanceChange,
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

test("compensates the root viewport when CSS zoom changes", () => {
    assert.equal(accessibilityViewportPercent(160), 62.5);
    assert.equal(accessibilityViewportPercent(100), 100);
    assert.equal(accessibilityViewportPercent(75), 133.3333);
});

test("selects responsive layouts from the post-scale logical width", () => {
    assert.equal(accessibilityLayoutMode(920, 100), "wide");
    assert.equal(accessibilityLayoutMode(700, 125), "compact");
    assert.equal(accessibilityLayoutMode(700, 160), "narrow");
});

test("keeps the settings form mounted during live accessibility changes", () => {
    assert.equal(shouldRebuildSettingsForAppearanceChange("accessibility"), false);
    assert.equal(shouldRebuildSettingsForAppearanceChange("theme"), true);
});

test("round trips accessibility preferences through storage", () => {
    const storage = memoryStorage();
    writeAccessibility({uiScale: 135, fontSize: 16}, storage);
    assert.deepEqual(readAccessibility(storage), {uiScale: 135, fontSize: 16});
});
