import assert from "node:assert/strict";
import {readFile} from "node:fs/promises";
import test from "node:test";

const dist = new URL("../dist/", import.meta.url);

test("main todo and recurring lists render configurable themed pagination without a decorative svg", async () => {
    const [main, css] = await Promise.all([
        readFile(new URL("assets/js/main.js", dist), "utf8"),
        readFile(new URL("assets/css/app.css", dist), "utf8"),
    ]);
    assert.match(main, /paginate\(rows, currentListPage\(\), state\.pageSizes\.todo\)/);
    assert.match(main, /paginate\(state\.recurringTasks, currentListPage\(\), state\.pageSizes\.recurring\)/);
    assert.match(main, /class="cute-pagination"/);
    assert.match(main, /data-page-size=/);
    assert.doesNotMatch(main, /pagination-sprout/);
    assert.doesNotMatch(main, /if \(!page \|\| page\.totalPages <= 1\) return ""/);
    assert.match(css, /\.cute-pagination\s*\{/);
    assert.match(css, /\.pagination-size-control\s*\{/);
    assert.match(
        css,
        /\.cute-pagination\s*\{[^}]*align-self:\s*center;/,
        "pagination itself must opt out of vertical grid stretching",
    );
    assert.match(main, /const pagination = cutePagination\(page, state\.showSinglePagePagination\)/);
    assert.match(main, /class="paged-list \$\{pagination \? "has-pagination" : ""\}"/);
    assert.match(
        main,
        /function recurringView\(\)[\s\S]*?const pagination = cutePagination\(page, state\.showSinglePagePagination, "recurring"\)[\s\S]*?class="panel recurring-panel paged-list \$\{pagination \? "has-pagination" : ""\}"/,
        "recurring pagination must share the persisted visibility preference and fixed bottom layout",
    );
    assert.match(
        css,
        /\.paged-list\.has-pagination\s*\{[^}]*grid-template-rows:\s*minmax\(0,\s*1fr\)\s+max-content;/,
        "visible pagination must occupy a fixed bottom track without reserving one when hidden",
    );
    assert.match(
        css,
        /\.recurring-grid\s*\{[^}]*align-content:\s*start;[^}]*align-items:\s*start;/s,
        "short recurring grids must not stretch cards across the available page height",
    );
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
    const [main, dock, dockMenu, dockMenuHTML, backend] = await Promise.all([
        readFile(new URL("assets/js/main.js", dist), "utf8"),
        readFile(new URL("assets/js/dock.js", dist), "utf8"),
        readFile(new URL("assets/js/dockmenu.js", dist), "utf8"),
        readFile(new URL("dockmenu.html", dist), "utf8"),
        readFile(new URL("../../dock_menu.go", import.meta.url), "utf8"),
    ]);
    for (const source of [main, dock]) {
        assert.match(source, /expand-all-cards/);
        assert.match(source, /collapse-all-cards/);
        assert.match(source, /writeCardExpansion/);
    }
    assert.match(main, /querySelector\("\.content"\)[\s\S]*?openTodoListContextMenuFromEvent/);
    assert.match(main, /showSinglePagePagination/);
    assert.match(main, /hide-single-page-pagination|show-single-page-pagination/);
    assert.match(
        main,
        /openTodoListContextMenuFromEvent[\s\S]*?state\.active === "recurring"[\s\S]*?state\.recurringTasks/,
        "the recurring list must expose the same single-page pagination switch",
    );
    assert.match(dockMenuHTML, /dockMenuExpandAll/);
    assert.match(dockMenuHTML, /dockMenuCollapseAll/);
    assert.match(dockMenu, /DockMenuExpandAll/);
    assert.match(dockMenu, /DockMenuCollapseAll/);
    assert.match(backend, /func \(a \*App\) DockMenuExpandAll/);
    assert.match(backend, /func \(a \*App\) DockMenuCollapseAll/);
    assert.match(dock, /window\.shirashiDockSetAllExpanded/);
});

test("dock bulk expansion excludes short details and menu copy distinguishes content from window folding", async () => {
    const [main, dock, zh, en] = await Promise.all([
        readFile(new URL("assets/js/main.js", dist), "utf8"),
        readFile(new URL("assets/js/dock.js", dist), "utf8"),
        readFile(new URL("../../../loc/strings_zh.go", import.meta.url), "utf8"),
        readFile(new URL("../../../loc/strings_en.go", import.meta.url), "utf8"),
    ]);
    assert.match(dock, /data-detail-expandable/);
    assert.match(dock, /expandedDetails\s*=\s*expandableDetailIDs\(root\)/);
    assert.match(
        dock,
        /expandedParents\s*=\s*new Set[\s\S]*?expandedDetails\.clear\(\);\s*pendingExpandAllDetails\s*=\s*true/,
    );
    assert.match(dock, /prepareMeasure:\s*prepareDockMasonryMeasure/);
    assert.match(dock, /function prepareDockMasonryMeasure\(root\)[\s\S]*?syncDockDetailDisclosures\(root\);[\s\S]*?expandedDetails\s*=\s*expandableDetailIDs\(root\);[\s\S]*?applyDockDetailExpansionState\(root\)/);
    assert.doesNotMatch(dock, /expandedDetails\s*=\s*new Set\(todos\.filter\(\(todo\) => String\(todo\.Detail/);
    assert.match(zh, /"todo\.expand_all_cards":\s+"展开全部内容"/);
    assert.match(zh, /"todo\.collapse_all_cards":\s+"折叠全部内容"/);
    assert.match(zh, /"dock\.fold_expand_tip":\s+"展开窗口"/);
    assert.match(zh, /"dock\.fold_collapse_tip":\s+"折叠窗口"/);
    assert.match(zh, /"todo\.detail_expand_menu":\s+"展开内容"/);
    assert.match(en, /"todo\.expand_all_cards":\s+"Expand all content"/);
    assert.doesNotMatch(main, /t\("todo\.detail_expand_menu", "展开备注"\)/);
});

test("recurring source actions stay icon-only with one concise tooltip everywhere", async () => {
    const [main, dock, sticky, zh] = await Promise.all([
        readFile(new URL("assets/js/main.js", dist), "utf8"),
        readFile(new URL("assets/js/dock.js", dist), "utf8"),
        readFile(new URL("assets/js/sticky.js", dist), "utf8"),
        readFile(new URL("../../../loc/strings_zh.go", import.meta.url), "utf8"),
    ]);
    assert.match(zh, /"recurring\.source_tip":\s+"点击跳转至循环任务"/);
    for (const source of [main, dock, sticky]) {
        assert.doesNotMatch(source, /recurring\.source_tip[\s\S]{0,160}replace\("\{name\}"/);
    }
    assert.match(sticky, /sticky-source-tag source-icon-only/);
    assert.doesNotMatch(sticky, /data-sticky-action="source"[^>]*>[\s\S]{0,120}source\?\.Title/);
});
