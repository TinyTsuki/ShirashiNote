import assert from "node:assert/strict";
import {readFile} from "node:fs/promises";
import test from "node:test";

const dist = new URL("../dist/", import.meta.url);

test("main todo and recurring lists render themed pagination while full-data stats remain outside paging", async () => {
    const [main, css] = await Promise.all([
        readFile(new URL("assets/js/main.js", dist), "utf8"),
        readFile(new URL("assets/css/app.css", dist), "utf8"),
    ]);
    assert.match(main, /paginate\(rows, currentListPage\(\), TODO_PAGE_SIZE\)/);
    assert.match(main, /paginate\(state\.recurringTasks, currentListPage\(\), RECURRING_PAGE_SIZE\)/);
    assert.match(main, /class="cute-pagination"/);
    assert.doesNotMatch(main, /if \(!page \|\| page\.totalPages <= 1\) return ""/);
    assert.match(css, /\.cute-pagination\s*\{/);
    assert.match(main, /state\.todos\.filter[\s\S]*main\.productivity_summary/);
});

test("configured holiday cards stay visible instead of inheriting the hidden reminder input style", async () => {
    const css = await readFile(new URL("assets/css/app.css", dist), "utf8");
    assert.doesNotMatch(css, /(?:^|\n)\.reminder-enabled\s*\{[\s\S]*?opacity:\s*0/s);
    assert.match(css, /input\.reminder-enabled\s*\{[\s\S]*?opacity:\s*0/s);
});

test("recurring and holiday details use modal layers and card double click", async () => {
    const main = await readFile(new URL("assets/js/main.js", dist), "utf8");
    assert.match(main, /class="recurring-detail-modal/);
    assert.match(main, /PreviewRecurringTask/);
    assert.match(main, /\.recurring-card[\s\S]*addEventListener\("dblclick"/);
    assert.match(main, /class="holiday-detail-modal/);
    assert.match(main, /\[data-holiday-key\][\s\S]*addEventListener\("dblclick"/);
    assert.doesNotMatch(main, /holidayEventToolbar\(events\)\}\$\{holidayReminderEditor\(\)\}\$\{holidayEventDetails\(\)\}/);
});

test("main and dock expose list-area expand and collapse all menus", async () => {
    const [main, dock] = await Promise.all([
        readFile(new URL("assets/js/main.js", dist), "utf8"),
        readFile(new URL("assets/js/dock.js", dist), "utf8"),
    ]);
    for (const source of [main, dock]) {
        assert.match(source, /expand-all-cards/);
        assert.match(source, /collapse-all-cards/);
        assert.match(source, /writeCardExpansion/);
    }
});
