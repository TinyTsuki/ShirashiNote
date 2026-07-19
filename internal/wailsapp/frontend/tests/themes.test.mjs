import assert from "node:assert/strict";
import {readFile} from "node:fs/promises";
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

test("custom themes preserve alpha channels in core and derived colors", () => {
    const theme = normalizeCustomTheme({
        id: "custom-glass",
        name: "玻璃",
        accent: "#3a7d5d80",
        bg: "#f4faf6cc",
        text: "#183126e6",
        urgent: "#c65a5a99",
        dark: false,
    });
    assert.equal(theme.accent, "#3A7D5D80");
    assert.equal(theme.bg, "#F4FAF6CC");
    assert.equal(theme.text, "#183126E6");
    assert.equal(theme.urgent, "#C65A5A99");
    assert.match(theme.sidebar, /^#[0-9A-F]{8}$/);
});

test("custom theme editor exposes alpha controls for every core color", async () => {
    const source = await readFile(new URL("../dist/assets/js/main.js", import.meta.url), "utf8");
    for (const id of ["customThemeAccent", "customThemeBG", "customThemeText", "customThemeUrgent"]) {
        assert.match(source, new RegExp(`${id}Alpha`));
    }
    assert.match(source, /accent: withColorAlpha\(document\.querySelector\("#customThemeAccent"\)[\s\S]*?#customThemeAccentAlpha/);
});

test("saves, resolves and deletes custom themes", () => {
    const storage = memoryStorage();
    const saved = saveCustomTheme({id: "custom-moss", name: "苔色", accent: "#3a7d5d", bg: "#f4faf6", text: "#183126"}, storage);
    assert.equal(readCustomThemes(storage).length, 1);
    assert.equal(themeById(saved.id, storage)?.name, "苔色");
    deleteCustomTheme(saved.id, storage);
    assert.equal(readCustomThemes(storage).length, 0);
});
