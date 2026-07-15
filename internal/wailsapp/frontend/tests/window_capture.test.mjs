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
