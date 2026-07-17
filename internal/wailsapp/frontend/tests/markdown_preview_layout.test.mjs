import assert from "node:assert/strict";
import {readFile} from "node:fs/promises";
import test from "node:test";

const css = await readFile(new URL("../dist/assets/css/app.css", import.meta.url), "utf8");
const main = await readFile(new URL("../dist/assets/js/main.js", import.meta.url), "utf8");

test("editor markdown preview contains wide content and gives code blocks their own scroller", () => {
    assert.match(css, /\.editor-markdown-preview\s*\{[^}]*min-width:\s*0;[^}]*overflow:\s*hidden;/s);
    assert.match(css, /\.editor-markdown-preview\s*>\s*\.markdown-block\s*\{[^}]*max-width:\s*100%;[^}]*min-width:\s*0;/s);
    assert.match(css, /\.markdown-block pre\s*\{[^}]*max-width:\s*100%;[^}]*overflow-x:\s*auto;[^}]*width:\s*100%;/s);
});

test("todo detail keeps its chrome fixed while only markdown content scrolls", () => {
    assert.match(css, /\.todo-detail-dialog\s*\{[^}]*display:\s*flex;[^}]*flex-direction:\s*column;[^}]*overflow:\s*hidden;/s);
    assert.match(css, /\.todo-detail-preview\s*\{[^}]*flex:\s*1 1 auto;[^}]*min-height:\s*0;[^}]*overflow:\s*auto;/s);
    assert.doesNotMatch(main, /class="control-btn close" data-detail-close/);
    assert.match(main, /class="cancel-btn" data-detail-close/);
    assert.match(main, /class="primary-btn" data-detail-edit/);
});

test("markdown scroll containers share the application scrollbar theme", () => {
    assert.match(css, /\.todo-detail-preview::\-webkit-scrollbar/);
    assert.match(css, /\.markdown-block pre::\-webkit-scrollbar/);
    assert.match(css, /\.markdown-table-wrap::\-webkit-scrollbar/);
});
