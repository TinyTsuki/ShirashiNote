import assert from "node:assert/strict";
import {readFile} from "node:fs/promises";
import test from "node:test";

import {computeMasonryLayout, createFrameBatcher} from "../dist/assets/js/masonry_layout.mjs";

test("computes stable shortest-column masonry positions", () => {
    const input = {
        containerWidth: 620,
        minColumnWidth: 200,
        gap: 10,
        items: [
            {key: "a", height: 100},
            {key: "b", height: 80},
            {key: "c", height: 120},
            {key: "d", height: 50},
        ],
    };

    const first = computeMasonryLayout(input);
    const second = computeMasonryLayout(input);

    assert.deepEqual(first, second);
    assert.equal(first.columnCount, 3);
    assert.equal(first.columnWidth, 200);
    assert.equal(first.containerHeight, 140);
    assert.deepEqual(first.items, [
        {key: "a", x: 0, y: 0, width: 200, height: 100, column: 0},
        {key: "b", x: 210, y: 0, width: 200, height: 80, column: 1},
        {key: "c", x: 420, y: 0, width: 200, height: 120, column: 2},
        {key: "d", x: 210, y: 90, width: 200, height: 50, column: 1},
    ]);
});

test("normalizes invalid dimensions without producing negative geometry", () => {
    const layout = computeMasonryLayout({
        containerWidth: 300,
        minColumnWidth: 0,
        gap: -8,
        items: [{key: "a", height: -20}, {key: "b", height: Number.NaN}],
    });

    assert.equal(layout.columnCount, 1);
    assert.equal(layout.columnWidth, 300);
    assert.equal(layout.containerHeight, 0);
    assert.deepEqual(layout.items.map((item) => item.height), [0, 0]);
});

test("coalesces multiple requests in one animation frame", () => {
    const frames = [];
    const calls = [];
    const batcher = createFrameBatcher((callback) => {
        frames.push(callback);
        return frames.length;
    });

    batcher.schedule(() => calls.push("first"));
    batcher.schedule(() => calls.push("second"));
    batcher.schedule(() => calls.push("latest"));

    assert.equal(frames.length, 1);
    assert.deepEqual(calls, []);
    frames[0]();
    assert.deepEqual(calls, ["latest"]);
});

test("cancels a pending animation frame", () => {
    const cancelled = [];
    const calls = [];
    const batcher = createFrameBatcher(() => 17, (handle) => cancelled.push(handle));

    batcher.schedule(() => calls.push("run"));
    batcher.cancel();

    assert.deepEqual(cancelled, [17]);
    assert.deepEqual(calls, []);
});

test("scrollbar and resize layouts do not animate masonry geometry", async () => {
    const masonry = await readFile(new URL("../dist/assets/js/masonry.js", import.meta.url), "utf8");
    const css = await readFile(new URL("../dist/assets/css/app.css", import.meta.url), "utf8");
    assert.match(masonry, /scheduleMasonry\(host, \{\.\.\.options, animate: false\}\)/);
    assert.match(masonry, /options\.animate === false/);
    assert.match(css, /\.scroll-area\s*\{[^}]*scrollbar-gutter:\s*stable/s);
    assert.doesNotMatch(css, /:hover::\-webkit-scrollbar[^}]*width:\s*11px/s);
});
