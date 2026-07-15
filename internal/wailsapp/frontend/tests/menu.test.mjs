import assert from "node:assert/strict";
import test from "node:test";

import {label, measuredMenuSize, menuFocusIndex, todoContextExpansionActions} from "../dist/assets/js/menu.mjs";

test("menu labels support camel and pascal state keys", () => {
    assert.equal(label({fold: "Collapse"}, "fold", "Fold"), "Collapse");
    assert.equal(label({Fold: "Expand"}, "fold", "Fold"), "Expand");
    assert.equal(label({}, "fold", "Fold"), "");
});

test("menu keyboard navigation wraps visible items", () => {
    assert.equal(menuFocusIndex(4, 0, "ArrowDown"), 1);
    assert.equal(menuFocusIndex(4, 3, "ArrowDown"), 0);
    assert.equal(menuFocusIndex(4, 0, "ArrowUp"), 3);
    assert.equal(menuFocusIndex(0, 0, "ArrowDown"), -1);
});

test("measured menu size includes body padding and rounds outward", () => {
    assert.deepEqual(measuredMenuSize({width: 208.2, height: 165.1}, {left: 6, right: 6, top: 6, bottom: 6}), {
        width: 221,
        height: 178,
    });
});

test("todo context menu exposes only applicable expansion actions", () => {
    assert.deepEqual(todoContextExpansionActions({
        detailToggleVisible: true,
        detailExpanded: false,
        hasChildren: true,
        childrenCollapsed: false,
    }), {detail: "expand", children: "collapse"});
    assert.deepEqual(todoContextExpansionActions({
        detailToggleVisible: true,
        detailExpanded: true,
        hasChildren: true,
        childrenCollapsed: true,
    }), {detail: "collapse", children: "expand"});
    assert.deepEqual(todoContextExpansionActions(), {detail: "", children: ""});
});
