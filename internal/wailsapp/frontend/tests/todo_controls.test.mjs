import assert from "node:assert/strict";
import {readFile} from "node:fs/promises";
import test from "node:test";

const cssURL = new URL("../dist/assets/css/app.css", import.meta.url);
const mainURL = new URL("../dist/assets/js/main.js", import.meta.url);
const dockURL = new URL("../dist/assets/js/dock.js", import.meta.url);

test("todo completion controls keep the original circular treatment", async () => {
    const css = await readFile(cssURL, "utf8");
    const baseRule = css.match(/^\.todo-complete-button\s*\{(?<body>[^}]*)\}/ms)?.groups?.body ?? "";
    assert.match(baseRule, /background:\s*transparent/);
    assert.match(baseRule, /border:\s*1px solid color-mix\(in srgb, var\(--accent\) 62%, transparent\)/);
    assert.match(baseRule, /border-radius:\s*999px/);
    assert.match(baseRule, /height:\s*18px/);
    assert.match(baseRule, /width:\s*18px/);
    assert.match(css, /\.todo-sub-row \.todo-complete-button,[^}]*\.dock-sub-row \.todo-complete-button\s*\{[^}]*height:\s*16px[^}]*width:\s*16px/s);
    assert.match(css, /\.todo-complete-button\.done\s*\{[^}]*background:\s*var\(--accent\)[^}]*border-color:\s*var\(--accent\)/s);
    assert.doesNotMatch(css, /\.todo-complete-button::before/);
});

test("parent and subtask controls use note-aware alignment", async () => {
    const [css, main, dock] = await Promise.all([
        readFile(cssURL, "utf8"),
        readFile(mainURL, "utf8"),
        readFile(dockURL, "utf8"),
    ]);

    assert.match(main, /class="todo-card-top todo-boundary-layout \$\{hasVisibleNote \? "has-note" : "no-note"\}"/);
    assert.match(dock, /class="dock-card-head todo-boundary-layout \$\{hasNote \? "has-note" : "no-note"\}"/);
    assert.match(main, /class="todo-sub-row todo-boundary-layout \$\{todo\.Done \? "done" : ""\} \$\{hasVisibleNote \? "has-note" : "no-note"\}"/);
    assert.match(dock, /class="dock-sub-row todo-boundary-layout \$\{detail \? "has-note" : "no-note"\}"/);
    assert.match(css, /\.todo-boundary-layout\s*\{[^}]*display:\s*grid[^}]*grid-template-rows:\s*auto auto/s);
    assert.match(css, /\.todo-boundary-layout > \.todo-copy\s*\{[^}]*display:\s*contents/s);
    assert.match(css, /\.todo-boundary-layout > \.todo-sub-copy,[^}]*\.todo-boundary-layout > \.dock-sub-copy\s*\{[^}]*display:\s*contents/s);
    assert.match(css, /\.todo-boundary-layout > \.todo-boundary-control\s*\{[^}]*align-items:\s*center[^}]*grid-row:\s*2[^}]*height:\s*0/s);
    assert.match(css, /\.todo-boundary-layout > \.todo-boundary-control-end\s*\{[^}]*grid-column:\s*3/s);
    assert.match(css, /\.todo-boundary-layout\.no-note > \.todo-boundary-control\s*\{[^}]*align-self:\s*center[^}]*grid-row:\s*1[^}]*height:\s*auto/s);
    assert.match(css, /\.todo-boundary-layout\.no-note > \.todo-copy > \.todo-title,[^{]*\{[^}]*align-self:\s*center/s);
    assert.match(css, /\.todo-boundary-layout \.todo-complete-button\s*\{[^}]*align-self:\s*auto/s);
    assert.match(css, /\.todo-sub-row\.todo-boundary-layout\s*\{[^}]*column-gap:\s*8px/s);
    assert.match(css, /\.dock-sub-row\.todo-boundary-layout\s*\{[^}]*column-gap:\s*6px[^}]*grid-template-columns:\s*auto minmax\(0, 1fr\)/s);
});

test("note disclosure controls share the subtask fold treatment", async () => {
    const [css, main, dock] = await Promise.all([
        readFile(cssURL, "utf8"),
        readFile(mainURL, "utf8"),
        readFile(dockURL, "utf8"),
    ]);

    const footer = main.slice(main.indexOf('<div class="todo-card-footer">'), main.indexOf('<div class="todo-meta-right">'));
    assert.ok(footer.indexOf("todoDetailToggle(todo)") < footer.indexOf("subFoldControl(todo)"));
    assert.match(main, /class="sub-fold-btn todo-detail-toggle" data-action="toggle-detail"/);
    assert.match(main, /todoDetailDisclosure\(todo, "todo-detail", true\)/);
    assert.match(dock, /class="todo-detail-disclosure dock-detail-disclosure detail-toggle-pending/);
    const dockDisclosure = dock.slice(dock.indexOf("function dockDetailDisclosure"), dock.indexOf("function syncDockDetailDisclosures"));
    assert.doesNotMatch(dockDisclosure.slice(0, dockDisclosure.indexOf("function dockDetailToggle")), /todo-detail-toggle/);
    assert.match(dockDisclosure, /class="sub-fold-btn todo-detail-toggle dock-detail-toggle"/);
    assert.match(dockDisclosure, /title="\$\{escapeHtml\(actionText\)\}"/);
    assert.doesNotMatch(dockDisclosure, /<span>\$\{escapeHtml\(actionText\)\}<\/span>/);
    assert.match(dock, /class="todo-boundary-control dock-boundary-controls">[\s\S]*?todo-complete-button[\s\S]*?dockDetailToggle\(todo\)/);
    assert.match(css, /\.dock-list \.dock-detail-disclosure\s*\{[^}]*display:\s*block/s);
    assert.match(css, /\.dock-list \.dock-boundary-controls > \.dock-detail-toggle\s*\{[^}]*position:\s*absolute[^}]*top:\s*calc\(50% \+ 11px\)/s);
    assert.match(css, /\.dock-list \.dock-detail-disclosure\.detail-toggle-hidden\s*\{[^}]*display:\s*block/s);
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

test("dock card content backgrounds follow overlay opacity", async () => {
    const [css, dock] = await Promise.all([readFile(cssURL, "utf8"), readFile(dockURL, "utf8")]);
    assert.match(dock, /--dock-content-fill-pct:\$\{contentFillPct\}/);
    assert.match(dock, /--dock-content-strong-fill-pct:\$\{contentStrongFillPct\}/);
    assert.match(css, /\.dock-window \.markdown-block pre,[\s\S]*?var\(--dock-content-fill-pct/s);
    assert.match(css, /\.dock-window \.todo-badge\.repeat\s*\{[^}]*var\(--dock-content-fill-pct/s);
    assert.match(css, /\.dock-window \.markdown-inline mark,[\s\S]*?var\(--dock-content-strong-fill-pct/s);
    assert.match(css, /\.dock-window \.markdown-block pre code\s*\{[^}]*background:\s*transparent/s);
});

test("main cards keep full-card drag behavior without showing a full-card grab cursor", async () => {
    const [css, main] = await Promise.all([readFile(cssURL, "utf8"), readFile(mainURL, "utf8")]);
    assert.match(main, /class="todo-card todo-parent[^"]*"[^>]*draggable="true"/);
    assert.match(css, /\.main-window \.todo-card\[draggable="true"\]\s*\{[^}]*cursor:\s*default/s);
    assert.match(css, /\.main-window \.todo-card\[draggable="true"\] \.todo-title,[\s\S]*?cursor:\s*grab/s);
});
