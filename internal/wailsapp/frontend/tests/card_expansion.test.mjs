import assert from "node:assert/strict";
import test from "node:test";

import {cardExpansionStorageKey, readCardExpansion, writeCardExpansion} from "../dist/assets/js/card_expansion.mjs";

function memoryStorage(initial = {}) {
    const values = new Map(Object.entries(initial));
    return {
        getItem: (key) => values.get(key) ?? null,
        setItem: (key, value) => values.set(key, value),
        values,
    };
}

test("card expansion defaults both details and subtasks to collapsed", () => {
    const got = readCardExpansion("main", memoryStorage());
    assert.deepEqual([...got.subtasks], []);
    assert.deepEqual([...got.details], []);
});

test("card expansion persists sanitized task ids", () => {
    const storage = memoryStorage();
    writeCardExpansion("main", {subtasks: new Set([3, 2, -1]), details: new Set([8, 8, 0])}, storage);
    const restored = readCardExpansion("main", storage);
    assert.deepEqual([...restored.subtasks], [2, 3]);
    assert.deepEqual([...restored.details], [8]);
});

test("main and dock expansion states use independent storage keys", () => {
    const storage = memoryStorage();
    writeCardExpansion("main", {subtasks: new Set([2]), details: new Set([3])}, storage);
    writeCardExpansion("dock", {subtasks: new Set([7]), details: new Set([8])}, storage);

    assert.notEqual(cardExpansionStorageKey("main"), cardExpansionStorageKey("dock"));
    assert.deepEqual([...readCardExpansion("main", storage).subtasks], [2]);
    assert.deepEqual([...readCardExpansion("dock", storage).subtasks], [7]);
    assert.deepEqual([...readCardExpansion("main", storage).details], [3]);
    assert.deepEqual([...readCardExpansion("dock", storage).details], [8]);
});
