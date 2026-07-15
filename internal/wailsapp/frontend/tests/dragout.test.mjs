import assert from "node:assert/strict";
import test from "node:test";

import {shouldOpenStickyFromDrag} from "../dist/assets/js/dragout.mjs";

const mainBounds = {x: 100, y: 80, width: 920, height: 640};

test("opens a sticky only when the drag ends outside the main window", () => {
    assert.equal(shouldOpenStickyFromDrag({x: 80, y: 300}, mainBounds), true);
    assert.equal(shouldOpenStickyFromDrag({x: 500, y: 200}, mainBounds), false);
    assert.equal(shouldOpenStickyFromDrag({x: 1040, y: 300}, mainBounds), true);
});

test("ignores missing drag-end screen coordinates", () => {
    assert.equal(shouldOpenStickyFromDrag({x: 0, y: 0}, mainBounds), false);
    assert.equal(shouldOpenStickyFromDrag({x: Number.NaN, y: 300}, mainBounds), false);
});
