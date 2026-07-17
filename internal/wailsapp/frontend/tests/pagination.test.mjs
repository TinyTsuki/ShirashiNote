import assert from "node:assert/strict";
import test from "node:test";

import {pageTokens, paginate} from "../dist/assets/js/pagination.mjs";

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
