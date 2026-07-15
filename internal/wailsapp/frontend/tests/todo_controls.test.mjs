import assert from "node:assert/strict";
import {readFile} from "node:fs/promises";
import test from "node:test";

const cssURL = new URL("../dist/assets/css/app.css", import.meta.url);

test("todo completion controls keep the original circular treatment", async () => {
    const css = await readFile(cssURL, "utf8");
    const baseRule = css.match(/\.todo-complete-button\s*\{(?<body>[^}]*)\}/s)?.groups?.body ?? "";
    assert.match(baseRule, /background:\s*transparent/);
    assert.match(baseRule, /border:\s*1px solid color-mix\(in srgb, var\(--accent\) 62%, transparent\)/);
    assert.match(baseRule, /border-radius:\s*999px/);
    assert.match(baseRule, /height:\s*18px/);
    assert.match(baseRule, /width:\s*18px/);
    assert.match(css, /\.todo-sub-row \.todo-complete-button,[^}]*\.dock-sub-row \.todo-complete-button\s*\{[^}]*height:\s*16px[^}]*width:\s*16px/s);
    assert.match(css, /\.dock-window \.todo-complete-button\s*\{[^}]*align-self:\s*center/s);
    assert.match(css, /\.todo-complete-button\.done\s*\{[^}]*background:\s*var\(--accent\)[^}]*border-color:\s*var\(--accent\)/s);
    assert.doesNotMatch(css, /\.todo-complete-button::before/);
});

test("dock surface keeps an explicit rounded clip", async () => {
    const css = await readFile(cssURL, "utf8");
    assert.match(css, /\.dock-window\s*\{[^}]*background:\s*color-mix\(in srgb, var\(--bg\)[^}]*border-radius:\s*8px[^}]*clip-path:\s*inset\(0 round 8px\)/s);
});

test("dock title fill follows the inset window corners", async () => {
    const css = await readFile(cssURL, "utf8");
    assert.match(css, /\.dock-window\s*\{[^}]*--dock-inner-radius:\s*calc\(8px - var\(--window-capture-inset, 0px\)\)/s);
    assert.match(css, /\.dock-window:not\(\.folded\) > \.dock-title\s*\{[^}]*border-radius:\s*var\(--dock-inner-radius\) var\(--dock-inner-radius\) 0 0/s);
    assert.match(css, /\.dock-root\.dock-folded \.dock-window\.folded \.dock-title\s*\{[^}]*border-radius:\s*var\(--dock-inner-radius, 6px\)/s);
});
