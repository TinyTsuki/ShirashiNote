import assert from "node:assert/strict";
import test from "node:test";

import * as pagination from "../dist/assets/js/pagination.mjs";

const {pageTokens, paginate} = pagination;

test("paginates display items without changing the full total", () => {
    const source = Array.from({length: 31}, (_, index) => index + 1);
    const result = paginate(source, 3, 12);
    assert.deepEqual(result.items, [25, 26, 27, 28, 29, 30, 31]);
    assert.equal(result.total, 31);
    assert.equal(result.page, 3);
    assert.equal(result.totalPages, 3);
});

test("pagination tokens keep nearby pages and compact distant ranges", () => {
    assert.deepEqual(pageTokens(5, 10), [1, "ellipsis-left", 4, 5, 6, "ellipsis-right", 10]);
    assert.deepEqual(pageTokens(1, 2), [1, 2]);
});

test("normalizes themed page-size choices for todo and recurring lists", () => {
    assert.equal(typeof pagination.normalizePageSize, "function");
    assert.equal(typeof pagination.pageSizeOptions, "function");
    assert.deepEqual(pagination.pageSizeOptions("todo"), [6, 12, 24, 48]);
    assert.deepEqual(pagination.pageSizeOptions("recurring"), [6, 12, 24, 48]);
    assert.equal(pagination.normalizePageSize("todo", 24), 24);
    assert.equal(pagination.normalizePageSize("todo", 9), 12);
    assert.equal(pagination.normalizePageSize("recurring", 9), 12);
});
