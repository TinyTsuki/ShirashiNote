import assert from "node:assert/strict";
import test from "node:test";

import {readCardExpansion, writeCardExpansion} from "../dist/assets/js/card_expansion.mjs";

function memoryStorage(initial = {}) {
    const values = new Map(Object.entries(initial));
    return {
        getItem: (key) => values.get(key) ?? null,
        setItem: (key, value) => values.set(key, value),
        values,
    };
}

test("card expansion defaults both details and subtasks to collapsed", () => {
    const got = readCardExpansion(memoryStorage());
    assert.deepEqual([...got.subtasks], []);
    assert.deepEqual([...got.details], []);
});

test("card expansion persists sanitized task ids for both windows", () => {
    const storage = memoryStorage();
    writeCardExpansion({subtasks: new Set([3, 2, -1]), details: new Set([8, 8, 0])}, storage);
    const restored = readCardExpansion(storage);
    assert.deepEqual([...restored.subtasks], [2, 3]);
    assert.deepEqual([...restored.details], [8]);
});
