import assert from "node:assert/strict";
import test from "node:test";

import {colorPickerMarkup, normalizeHexColor} from "../dist/assets/js/color_picker.mjs";

const colors = ["#54BAB9", "#EC407A", "#6366F1"];
const translate = (_key, fallback) => fallback;

test("normalizes compact and invalid color values", () => {
    assert.equal(normalizeHexColor("#abc"), "#AABBCC");
    assert.equal(normalizeHexColor("invalid", "#123456"), "#123456");
});

test("renders presets inline with one trailing custom color entry", () => {
    const markup = colorPickerMarkup({value: "#EC407A", colors, translate});
    assert.equal((markup.match(/data-color-choice=/g) || []).length, colors.length);
    assert.equal((markup.match(/data-color-custom-trigger/g) || []).length, 1);
    assert.ok(markup.indexOf("data-color-custom-trigger") > markup.lastIndexOf("data-color-choice"));
    assert.match(markup, /data-color-custom-panel hidden/);
    assert.doesNotMatch(markup, /eyedropper|屏幕取色/i);
});
