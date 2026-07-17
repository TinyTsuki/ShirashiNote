import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import test from "node:test";

const source = readFileSync(new URL("../dist/assets/js/recurring.js", import.meta.url), "utf8");

test("recurring editor uses the todo editor shell and tool panel order", () => {
    assert.match(source, /class=\"editor-modal editor-standalone\" id=\"recurringForm\"/);
    assert.match(source, /<div class=\"editor-scroll\"><div class=\"editor-body\">/);
    assert.ok(source.indexOf("${recurringConfigMarkup()}") < source.indexOf('<div class="quick-tools">'));
    for (const panel of ["date", "notice", "priority", "color"]) {
        assert.match(source, new RegExp(`toolButton\\(\\"${panel}\\"`));
    }
});

test("recurring editor renders frequency-specific point controls separately from the date range", () => {
    assert.match(source, /recurringPointMarkup\(\)/);
    assert.match(source, /id="recurringRunTime"/);
    assert.match(source, /id="recurringRunWeekday"/);
    assert.match(source, /id="recurringRunMonth"/);
    assert.match(source, /id="recurringRunDay"/);
    assert.ok(source.indexOf("${recurringPointMarkup()}") < source.indexOf('toolButton("date"'));
});
