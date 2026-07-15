import assert from "node:assert/strict";
import test from "node:test";

import {dismissQuoteForToday, isQuoteDismissedToday, quoteForDate} from "../dist/assets/js/daily_quote.mjs";

test("selects one stable quote for the same local date", () => {
    const quotes = [{text: "A", source: "甲"}, {text: "B", source: "乙"}, {text: "C", source: "丙"}];
    const first = quoteForDate(new Date(2026, 6, 15, 8), quotes);
    const second = quoteForDate(new Date(2026, 6, 15, 23), quotes);
    assert.deepEqual(first, second);
    assert.equal(quotes.includes(first), true);
});

test("returns an empty safe value when no quotes are available", () => {
    assert.deepEqual(quoteForDate(new Date(2026, 6, 15), []), {text: "", source: ""});
});

test("dismisses the quote for one local day only", () => {
    const values = new Map();
    const storage = {getItem: (key) => values.get(key) ?? null, setItem: (key, value) => values.set(key, value)};
    dismissQuoteForToday(storage, new Date(2026, 6, 15, 9));
    assert.equal(isQuoteDismissedToday(storage, new Date(2026, 6, 15, 23)), true);
    assert.equal(isQuoteDismissedToday(storage, new Date(2026, 6, 16, 0)), false);
});
