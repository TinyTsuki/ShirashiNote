import assert from "node:assert/strict";
import {readFile} from "node:fs/promises";
import test from "node:test";

import {
    SIDEBAR_COLLAPSED_KEY,
    SIDEBAR_DEFAULT_WIDTH,
    SIDEBAR_MAX_WIDTH,
    SIDEBAR_MIN_WIDTH,
    SIDEBAR_WIDTH_KEY,
    normalizeSidebarWidth,
    readSidebarLayout,
    writeSidebarLayout,
} from "../dist/assets/js/sidebar_layout.mjs";

function memoryStorage(initial = {}) {
    const values = new Map(Object.entries(initial));
    return {
        getItem: (key) => values.has(key) ? values.get(key) : null,
        setItem: (key, value) => values.set(key, String(value)),
    };
}

test("sidebar width is bounded and defaults without persisted data", () => {
    assert.equal(normalizeSidebarWidth(null), SIDEBAR_DEFAULT_WIDTH);
    assert.equal(normalizeSidebarWidth(20), SIDEBAR_MIN_WIDTH);
    assert.equal(normalizeSidebarWidth(999), SIDEBAR_MAX_WIDTH);
});

test("sidebar width and collapsed state persist together", () => {
    const storage = memoryStorage();
    writeSidebarLayout({width: 248, collapsed: true}, storage);
    assert.deepEqual(readSidebarLayout(storage), {width: 248, collapsed: true});
    assert.equal(storage.getItem(SIDEBAR_WIDTH_KEY), "248");
    assert.equal(storage.getItem(SIDEBAR_COLLAPSED_KEY), "true");
});

test("list pages bind F5 and the main menu exposes resizable collapsed markup", async () => {
    const dist = new URL("../dist/", import.meta.url);
    const [api, main, dock, css] = await Promise.all([
        readFile(new URL("assets/js/api.js", dist), "utf8"),
        readFile(new URL("assets/js/main.js", dist), "utf8"),
        readFile(new URL("assets/js/dock.js", dist), "utf8"),
        readFile(new URL("assets/css/app.css", dist), "utf8"),
    ]);
    assert.match(api, /export function bindF5Refresh/);
    assert.match(main, /bindF5Refresh\([\s\S]*?loadHolidays[\s\S]*?load\(/);
    assert.match(dock, /bindF5Refresh\(\(\) => reloadState\(\)\)/);
    assert.match(main, /data-sidebar-resizer/);
    assert.match(main, /data-action="toggle-sidebar"/);
    assert.match(css, /grid-template-columns:\s*var\(--sidebar-width/);
    assert.match(css, /\.sidebar-collapsed \.nav-btn-text/);
    assert.match(css, /\.sidebar\s*\{[^}]*overflow:\s*visible;[^}]*position:\s*relative;/s);
    assert.match(main, /\$\{sidebarSticker\(\)\}[\s\S]*?class="sidebar-controls"/);
    assert.match(main, /class="sidebar-toggle-text"/);
    assert.match(css, /\.sidebar-controls\s*\{[^}]*border-top:[^}]*flex:\s*0 0 auto;[^}]*width:\s*100%;/s);
    assert.match(css, /\.sidebar-toggle\s*\{[^}]*border-radius:\s*10px;[^}]*width:\s*100%;/s);
    assert.match(css, /\.sidebar-collapsed \.sidebar-toggle-text\s*\{[^}]*display:\s*none;/s);
});

test("build metadata is rendered as a titlebar tag and injected by packaging", async () => {
    const root = new URL("../../../../", import.meta.url);
    const [main, script] = await Promise.all([
        readFile(new URL("internal/wailsapp/frontend/dist/assets/js/main.js", root), "utf8"),
        readFile(new URL("scripts/package.ps1", root), "utf8"),
    ]);
    assert.match(main, /class="version-tag"/);
    assert.match(main, /白芷笺·ShirashiNote/);
    assert.match(script, /shirashi_note-\$Version-\$BuildDate/);
    assert.match(script, /internal\/meta\.Version=\$Version/);
    assert.match(script, /internal\/meta\.BuildDate=\$BuildDate/);
});
