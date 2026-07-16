import assert from "node:assert/strict";
import {readFile} from "node:fs/promises";
import test from "node:test";

const distURL = new URL("../dist/", import.meta.url);

const windowMounts = [
    ["index.html", "app"],
    ["settings.html", "settingsApp"],
    ["editor.html", "editorApp"],
    ["recurring.html", "recurringEditorApp"],
    ["sticky.html", "stickyApp"],
    ["reminder.html", "reminderApp"],
    ["confirm.html", "confirmApp"],
    ["dock.html", "dockApp"],
];

test("simulated windows use layout-free mount nodes", async () => {
    for (const [file, id] of windowMounts) {
        const html = await readFile(new URL(file, distURL), "utf8");
        assert.match(html, new RegExp(`<div id="${id}" class="window-mount"></div>`), file);
        assert.doesNotMatch(html, new RegExp(`<main id="${id}"`), file);
    }
});

test("every simulated window exposes one explicit capture target", async () => {
    const sources = [
        "assets/js/main.js",
        "assets/js/settings.js",
        "assets/js/editor.js",
        "assets/js/recurring.js",
        "assets/js/sticky.js",
        "assets/js/reminder.js",
        "assets/js/confirm.js",
        "assets/js/dock.js",
    ];
    for (const file of sources) {
        const source = await readFile(new URL(file, distURL), "utf8");
        assert.match(source, /class="[^"]*window-capture-target[^"]*"[^>]*data-window-capture-target/, file);
    }
});

test("section capture targets keep a layout-neutral inner hit area", async () => {
    const css = await readFile(new URL("assets/css/app.css", distURL), "utf8");
    assert.match(css, /section\.window-capture-target\s*\{[^}]*--window-capture-inset:\s*2px/s);
    assert.match(css, /section\.window-capture-target\s*\{[^}]*padding:\s*var\(--window-capture-inset\)/s);
    assert.match(css, /\.main-window\.maximized\s*\{[^}]*--window-capture-inset:\s*0px[^}]*padding:\s*0/s);
    for (const edge of ["top", "right", "bottom", "left"]) {
        assert.match(css, new RegExp(`section\\.window-capture-target > \\.resize-edge-${edge}[^{]*\\{[^}]*${edge}:\\s*var\\(--window-capture-inset\\)`, "s"));
    }
});

test("sticky uses the shared standalone simulated-window surface", async () => {
    const html = await readFile(new URL("sticky.html", distURL), "utf8");
    const source = await readFile(new URL("assets/js/sticky.js", distURL), "utf8");
    const css = await readFile(new URL("assets/css/app.css", distURL), "utf8");
    assert.match(html, /<body class="standalone-page sticky-page">/);
    assert.match(source, /class="window sticky-window window-capture-target/);
    assert.match(css, /\.sticky-page \.sticky-window\s*\{[^}]*border-radius:\s*12px[^}]*box-shadow:/s);
});

test("confirm uses the shared standalone simulated-window surface and shadow", async () => {
    const html = await readFile(new URL("confirm.html", distURL), "utf8");
    const source = await readFile(new URL("assets/js/confirm.js", distURL), "utf8");
    const css = await readFile(new URL("assets/css/app.css", distURL), "utf8");
    assert.match(html, /<body class="standalone-page confirm-window-page">/);
    assert.match(source, /class="window editor-window confirm-dialog confirm-window-card window-capture-target/);
    assert.match(css, /\.confirm-window-page\s*\{[^}]*padding:\s*12px/s);
    assert.match(css, /\.confirm-window-page \.confirm-dialog\.confirm-window-card,[\s\S]*?border-radius:\s*12px;[\s\S]*?box-shadow:\s*0 1px 2px rgba\(24, 24, 27, 0\.05\), 0 3px 8px rgba\(24, 24, 27, 0\.09\)/s);
});

test("compact settings keep range values beside their sliders", async () => {
    const css = await readFile(new URL("assets/css/app.css", distURL), "utf8");
    assert.match(css, /@media \(max-width: 560px\)[\s\S]*?\.range-line\s*\{[^}]*grid-template-columns:\s*minmax\(0, 1fr\) 46px/s);
    assert.match(css, /@media \(max-width: 560px\)[\s\S]*?\.range-line strong\s*\{[^}]*grid-column:\s*2[^}]*position:\s*static/s);
});

test("bundles KaTeX runtime, styles, fonts and license", async () => {
    for (const file of [
        "assets/vendor/katex/katex.min.js",
        "assets/vendor/katex/katex.min.css",
        "assets/vendor/katex/fonts/KaTeX_Main-Regular.woff2",
        "assets/vendor/katex/LICENSE",
    ]) {
        const content = await readFile(new URL(file, distURL));
        assert.ok(content.length > 0, file);
    }
});
