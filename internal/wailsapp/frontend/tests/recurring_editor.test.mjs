import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import test from "node:test";
import * as reminderEditor from "../dist/assets/js/reminder_editor.mjs";

const source = readFileSync(new URL("../dist/assets/js/recurring.js", import.meta.url), "utf8");
const css = readFileSync(new URL("../dist/assets/css/app.css", import.meta.url), "utf8");

test("recurring editor uses the todo editor shell and tool panel order", () => {
    assert.match(source, /class=\"editor-modal editor-standalone\" id=\"recurringForm\"/);
    assert.match(source, /<div class=\"editor-scroll\"><div class=\"editor-body\">/);
    assert.ok(source.indexOf("${recurringConfigMarkup()}") < source.indexOf('<div class="quick-tools">'));
    for (const panel of ["date", "notice", "priority", "color"]) {
        assert.match(source, new RegExp(`toolButton\\(\\"${panel}\\"`));
    }
});

test("recurring editor separates frequency, effective range, and generated task offsets", () => {
    assert.match(source, /recurringPointMarkup\(\)/);
    assert.match(source, /recurringEffectiveRangeMarkup\(\)/);
    assert.match(source, /id="recurringRunTime"/);
    assert.match(source, /id="recurringRunWeekday"/);
    assert.match(source, /id="recurringRunMonth"/);
    assert.match(source, /id="recurringRunDay"/);
	assert.match(source, /scheduleFieldMarkup\("recurringEffectiveStart"/);
	assert.match(source, /scheduleFieldMarkup\("recurringEffectiveEnd"/);
	assert.match(source, /relativeOffsetMarkup\("Start"/);
	assert.match(source, /relativeOffsetMarkup\("End"/);
	assert.match(source, /recurringTask\$\{suffix\}Enabled/);
	assert.match(source, /TaskStartOffsetMins/);
	assert.match(source, /TaskEndOffsetMins/);
	assert.doesNotMatch(source, /id="recurringStart"/);
	assert.doesNotMatch(source, /id="recurringEnd"/);
    assert.doesNotMatch(source, /循环有效期（可选）/);
    const config = source.slice(source.indexOf("function recurringConfigMarkup"), source.indexOf("function recurringEffectiveRangeMarkup"));
    assert.match(config, /\$\{recurringPointMarkup\(\)\}/);
    assert.doesNotMatch(config, /recurringEffectiveStart|recurringEffectiveEnd/);
    assert.ok(source.indexOf("${recurringEffectiveRangeMarkup()}") < source.indexOf('toolButton("date"'));
});

test("removing the last recurring reminder closes the reminder panel", () => {
    assert.match(source, /function removeReminderRule\(index\)[\s\S]*?panels\.delete\("notice"\)[\s\S]*?render\(\{skipSync: true, preserveScroll: true\}\)/);
    assert.match(source, /\[data-reminder-remove\][\s\S]*?removeReminderRule\(Number\(button\.dataset\.reminderRemove\)\)/);
});

test("closing a todo reminder panel clears both modern and legacy reminder fields", () => {
    assert.equal(typeof reminderEditor.clearTodoReminders, "function");
    const todo = {
        ReminderKind: "before_start", reminder_kind: "before_start",
        ReminderOffsetMins: 15, reminder_offset_mins: 15,
        ReminderRules: [{Kind: "before_start"}], reminder_rules: [{kind: "before_start"}],
    };
    reminderEditor.clearTodoReminders(todo);
    assert.deepEqual(todo.ReminderRules, []);
    assert.deepEqual(todo.reminder_rules, []);
    assert.equal(todo.ReminderKind, "none");
    assert.equal(todo.reminder_kind, "none");
    assert.equal(todo.ReminderOffsetMins, 0);
    assert.equal(todo.reminder_offset_mins, 0);
});

test("recurring relative date inputs use complete themed control styling", () => {
    assert.match(css, /\.recurring-offset-units input\s*\{[^}]*background:\s*var\(--input[^}]*border:\s*1px solid var\(--line\)[^}]*border-radius:\s*9px[^}]*min-height:\s*36px/s);
    assert.match(css, /\.recurring-offset-units input:focus\s*\{[^}]*border-color:\s*var\(--accent\)[^}]*box-shadow:/s);
});
