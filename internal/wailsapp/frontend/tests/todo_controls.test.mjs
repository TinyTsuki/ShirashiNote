import assert from "node:assert/strict";
import {readFile} from "node:fs/promises";
import test from "node:test";

const cssURL = new URL("../dist/assets/css/app.css", import.meta.url);

test("todo completion checks stay centered while scaling", async () => {
    const css = await readFile(cssURL, "utf8");
    const baseRule = css.match(/\.todo-complete-button svg\s*\{(?<body>[^}]*)\}/s)?.groups?.body ?? "";
    assert.match(baseRule, /left:\s*50%/);
    assert.match(baseRule, /position:\s*absolute/);
    assert.match(baseRule, /top:\s*50%/);
    assert.match(baseRule, /transform:\s*translate\(-50%,\s*-50%\) scale\(\.72\)/);
    assert.match(css, /\.todo-complete-button\.done svg\s*\{[^}]*transform:\s*translate\(-50%,\s*-50%\) scale\(\.82\)/s);
});
