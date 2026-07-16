import assert from "node:assert/strict";
import {readFile} from "node:fs/promises";
import test from "node:test";

const distURL = new URL("../dist/", import.meta.url);

test("overlay settings expose snapping and opt-in edge auto-hide", async () => {
    const settings = await readFile(new URL("assets/js/settings.js", distURL), "utf8");
    const api = await readFile(new URL("assets/js/api.js", distURL), "utf8");
    assert.match(settings, /id="windowSnapEnabled"/);
    assert.match(settings, /id="edgeAutoHideEnabled"/);
    assert.match(settings, /WindowSnapEnabled:\s*windowSnapEnabled/);
    assert.match(settings, /EdgeAutoHideEnabled:\s*edgeAutoHideEnabled/);
    assert.match(settings, /autoHide\.disabled\s*=\s*!event\.currentTarget\.checked/);
    assert.match(api, /WindowSnapEnabled:\s*true/);
    assert.match(api, /EdgeAutoHideEnabled:\s*false/);
});

test("dock and sticky windows share the edge-peek controller", async () => {
    const controller = await readFile(new URL("assets/js/edge_assist.js", distURL), "utf8");
    assert.match(controller, /window\.addEventListener\("shirashi-edge-peek"/);
    assert.match(controller, /call\("WindowAssistState", assistedWindowName\)/);
    assert.match(controller, /call\("RevealEdgeWindow", assistedWindowName\)/);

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
});
