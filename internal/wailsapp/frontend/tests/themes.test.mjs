import assert from "node:assert/strict";
import test from "node:test";

import {
    deleteCustomTheme,
    normalizeCustomTheme,
    readCustomThemes,
    saveCustomTheme,
    themeById,
} from "../dist/assets/js/themes.js";

function memoryStorage() {
    const values = new Map();
    return {
        getItem: (key) => values.get(key) ?? null,
        setItem: (key, value) => values.set(key, String(value)),
    };
}

test("normalizes a custom theme into a complete palette", () => {
    const theme = normalizeCustomTheme({id: "custom-moss", name: "苔色", accent: "#3a7d5d", bg: "#f4faf6", text: "#183126", dark: false});
    assert.equal(theme.id, "custom-moss");
    assert.equal(theme.name, "苔色");
    assert.equal(theme.accent, "#3A7D5D");
    assert.equal(theme.bg, "#F4FAF6");
    assert.equal(theme.card.startsWith("#"), true);
});

test("saves, resolves and deletes custom themes", () => {
    const storage = memoryStorage();
    const saved = saveCustomTheme({id: "custom-moss", name: "苔色", accent: "#3a7d5d", bg: "#f4faf6", text: "#183126"}, storage);
    assert.equal(readCustomThemes(storage).length, 1);
    assert.equal(themeById(saved.id, storage)?.name, "苔色");
    deleteCustomTheme(saved.id, storage);
    assert.equal(readCustomThemes(storage).length, 0);
});
