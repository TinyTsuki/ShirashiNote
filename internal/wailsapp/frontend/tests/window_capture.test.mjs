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
