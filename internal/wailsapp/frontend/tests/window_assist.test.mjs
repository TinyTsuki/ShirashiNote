import assert from "node:assert/strict";
import {readFile} from "node:fs/promises";
import test from "node:test";

const distURL = new URL("../dist/", import.meta.url);

test("window settings expose snapping and independent edge auto-hide switches", async () => {
    const settings = await readFile(new URL("assets/js/settings.js", distURL), "utf8");
    const api = await readFile(new URL("assets/js/api.js", distURL), "utf8");
    assert.match(settings, /id="windowSnapEnabled"/);
    assert.match(settings, /id="dockEdgeAutoHideEnabled"/);
    assert.match(settings, /id="stickyEdgeAutoHideEnabled"/);
    assert.match(settings, /WindowSnapEnabled:\s*windowSnapEnabled/);
    assert.match(settings, /DockEdgeAutoHideEnabled:\s*dockEdgeAutoHideEnabled/);
    assert.match(settings, /StickyEdgeAutoHideEnabled:\s*stickyEdgeAutoHideEnabled/);
    assert.match(settings, /autoHide\.disabled\s*=\s*!event\.currentTarget\.checked/);
    assert.match(api, /WindowSnapEnabled:\s*true/);
    assert.match(api, /DockEdgeAutoHideEnabled:\s*false/);
    assert.match(api, /StickyEdgeAutoHideEnabled:\s*false/);
    assert.doesNotMatch(settings, /鼠标靠近叶子标签时/);
});

test("settings navigation separates window behavior, appearance, notifications, and display aids", async () => {
    const settings = await readFile(new URL("assets/js/settings.js", distURL), "utf8");
    for (const tab of ["general", "windows", "appearance", "notifications", "accessibility", "system"]) {
        assert.match(settings, new RegExp(`\\["${tab}"`));
    }
    assert.match(settings, /function windowsTab\(\)/);
    assert.match(settings, /function appearanceTab\(\)/);
    assert.match(settings, /function notificationsTab\(\)/);
});

test("dock and sticky windows share the edge-peek controller", async () => {
    const controller = await readFile(new URL("assets/js/edge_assist.js", distURL), "utf8");
    assert.match(controller, /bindWindowSurface\(assistedWindowName\)/);
    assert.match(controller, /window\.addEventListener\("shirashi-edge-peek"/);
    assert.match(controller, /call\("WindowAssistState", assistedWindowName\)/);
    assert.match(controller, /call\("RevealEdgeWindow", assistedWindowName\)/);
    assert.match(controller, /class="edge-peek-mascot"/);
    assert.match(controller, /class="edge-peek-eye"/);
    assert.doesNotMatch(controller, /icon\("leaf"/);

    for (const file of ["assets/js/dock.js", "assets/js/sticky.js"]) {
        const source = await readFile(new URL(file, distURL), "utf8");
        assert.match(source, /edgePeekMarkup/);
        assert.match(source, /installEdgeAssist/);
    }
});

test("edge-peek styling covers every outer screen edge", async () => {
    const css = await readFile(new URL("assets/css/app.css", distURL), "utf8");
    assert.match(css, /\.edge-peek-active/);
    assert.match(css, /\.edge-peek-tab/);
    for (const edge of ["left", "right", "top", "bottom"]) {
        assert.match(css, new RegExp(`edge-peek-active\\[data-edge-peek="${edge}"\\]`));
    }
    assert.match(css, /data-edge-peek="left"[^}]*\.edge-peek-tab,[\s\S]*?height:\s*52px[^}]*width:\s*24px/s);
    assert.match(css, /data-edge-peek="top"[^}]*\.edge-peek-tab,[\s\S]*?height:\s*24px[^}]*width:\s*52px/s);
    assert.match(css, /\.edge-peek-mascot svg\s*\{[^}]*height:\s*18px[^}]*width:\s*18px/s);
});

test("simulated window surfaces report their real shadow-free insets", async () => {
    const api = await readFile(new URL("assets/js/api.js", distURL), "utf8");
    assert.match(api, /target\.getBoundingClientRect\(\)/);
    assert.match(api, /window\.innerWidth - rect\.right/);
    assert.match(api, /window\.innerHeight - rect\.bottom/);
    assert.match(api, /call\("UpdateWindowSurfaceInsets", name, left, top, right, bottom\)/);
    assert.match(api, /dragSafe\.getBoundingClientRect\(\)\.top - rect\.top/);
    assert.match(api, /call\("UpdateWindowTitleSafeTop", name, titleSafeTop\)/);

    const sticky = await readFile(new URL("assets/js/sticky.js", distURL), "utf8");
    assert.match(sticky, /class="sticky-titlebar" data-window-drag-safe/);

    const windows = [
        ["assets/js/main.js", 'bindWindowResizeHandles(document, "main")'],
        ["assets/js/editor.js", 'bindWindowResizeHandles(document, "editor")'],
        ["assets/js/recurring.js", 'bindWindowResizeHandles(document, "recurring-editor")'],
        ["assets/js/settings.js", 'bindWindowResizeHandles(document, "settings")'],
        ["assets/js/sticky.js", "bindWindowResizeHandles(document, `sticky-${todoID}`)"],
        ["assets/js/reminder.js", 'bindWindowSurface("reminder")'],
        ["assets/js/confirm.js", "bindWindowSurface(`confirm-${confirmId}`)"],
    ];
    for (const [file, binding] of windows) {
        const source = await readFile(new URL(file, distURL), "utf8");
        assert.ok(source.includes(binding), file);
    }
});
