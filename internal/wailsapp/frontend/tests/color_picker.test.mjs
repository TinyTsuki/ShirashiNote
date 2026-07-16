import assert from "node:assert/strict";
import test from "node:test";

import {
    colorPickerMarkup,
    CUSTOM_COLOR_STORAGE_KEY,
    loadCustomColors,
    normalizeCustomColors,
    normalizeHexColor,
    storeCustomColors,
} from "../dist/assets/js/color_picker.mjs";

const colors = ["#54BAB9", "#EC407A", "#6366F1"];
const translate = (_key, fallback) => fallback;

test("normalizes compact and invalid color values", () => {
    assert.equal(normalizeHexColor("#abc"), "#AABBCC");
    assert.equal(normalizeHexColor("invalid", "#123456"), "#123456");
});

test("renders presets inline with one trailing custom color entry", () => {
    const markup = colorPickerMarkup({value: "#EC407A", colors, translate, customColors: []});
    assert.equal((markup.match(/data-color-choice=/g) || []).length, colors.length);
    assert.equal((markup.match(/data-color-custom-trigger/g) || []).length, 1);
    assert.ok(markup.indexOf("data-color-custom-trigger") > markup.lastIndexOf("data-color-choice"));
    assert.match(markup, /data-color-custom-panel hidden/);
    assert.doesNotMatch(markup, /eyedropper|屏幕取色/i);
});

test("persists unique custom colors without duplicating presets", () => {
    const values = new Map();
    const storage = {
        getItem: (key) => values.get(key) ?? null,
        setItem: (key, value) => values.set(key, value),
    };
    const saved = storeCustomColors(["#abc", "#AABBCC", "#EC407A", "invalid", "#123456"], storage, colors);
    assert.deepEqual(saved, ["#AABBCC", "#123456"]);
    assert.equal(values.has(CUSTOM_COLOR_STORAGE_KEY), true);
    assert.deepEqual(loadCustomColors(storage, colors), saved);
    assert.deepEqual(normalizeCustomColors(["#123456", "#123456"]), ["#123456"]);
});

test("renders remembered custom colors first with delete controls and confirm action", () => {
    const markup = colorPickerMarkup({
        value: "#123456",
        colors,
        translate,
        customColors: ["#123456", "#AABBCC"],
    });
    assert.ok(markup.indexOf('data-custom-color="#123456"') < markup.indexOf('data-color-preset="#54BAB9"'));
    assert.equal((markup.match(/data-color-delete=/g) || []).length, 2);
    assert.equal((markup.match(/data-color-custom-confirm/g) || []).length, 1);
});
