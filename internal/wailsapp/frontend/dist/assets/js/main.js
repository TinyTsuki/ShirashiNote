import {
    call,
    callWithTimeout,
    confirmDialog,
    deadlineStatus,
    fmtDate,
    bindWindowResizeHandles,
    bindF5Refresh,
    installFirstClickBridge,
    normalizeReminderRules,
    normalizeTodoFields,
    todoDeleteConfirmMessage,
    todoDueAt,
    todoEndAt,
    windowResizeHandlesMarkup,
} from "./api.js";
import {emojiIcon, icon, mascotIcon} from "./icons.js";
import {applyI18n, t} from "./i18n.js";
import {bindMasonryResize, captureMasonrySnapshot, scheduleMasonry} from "./masonry.js";
import {bindMarkdownImagePreview, renderMarkdownBlock, renderMarkdownInline} from "./markdown.mjs";
import {shouldOpenStickyFromDrag} from "./dragout.mjs";
import {todoContextExpansionActions} from "./menu.mjs";
import {
    applyStoredTheme,
    currentTheme,
    currentThemeId,
    deleteCustomTheme,
    readCustomThemes,
    saveCustomTheme,
    setThemeId,
    themeGroups,
    themes,
    watchThemeChanges,
} from "./themes.js";
import {
    bindNestedScrollHandoff,
    detailNeedsToggle,
    localDayKey,
    restoreInputFocus,
    restoreScrollTop,
    scrollRestoreValue,
    shouldRebuildForDay,
} from "./view_state.mjs";
import {buildHolidaySettings, defaultHolidayRule, normalizeHolidayYearScope, toggleHolidaySelection} from "./holiday_rules.mjs";
import {
    dedupeHolidayEvents,
    filterHolidayEvents,
    groupHolidayOverview,
    holidayRunLength,
    holidayWeekBounds,
    normalizeHolidayDate,
    shiftHolidayDate,
} from "./holiday_view.mjs";
import {installWebErrorReporting} from "./weblog.js";
import {syncAccessibilityFromSettings} from "./accessibility.mjs";
import {dismissQuoteForToday, isQuoteDismissedToday, quoteForDate} from "./daily_quote.mjs";
import {bindSchedulePickers} from "./schedule_picker.mjs";
import {normalizePageSize, pageSizeOptions, pageTokens, paginate} from "./pagination.mjs";
import {cardExpansionStorageKey, readCardExpansion, writeCardExpansion} from "./card_expansion.mjs";
import {colorAlphaPercent, normalizeHexColor, opaqueHexColor, withColorAlpha} from "./color_picker.mjs";
import {
    SIDEBAR_COLLAPSED_WIDTH,
    SIDEBAR_MAX_WIDTH,
    SIDEBAR_MIN_WIDTH,
    readSidebarLayout,
    writeSidebarLayout,
} from "./sidebar_layout.mjs";

window.__shirashiBootStarted = true;
installWebErrorReporting("main");
installFirstClickBridge("main");
bindMarkdownImagePreview(document);

const MAIN_EXPANSION_SCOPE = "main";
const SINGLE_PAGE_PAGINATION_KEY = "shirashi.todo-single-page-pagination.v1";
const PAGINATION_PAGE_SIZE_KEY = "shirashi.pagination-page-size.v1";
const rememberedCardExpansion = readCardExpansion(MAIN_EXPANSION_SCOPE);
const rememberedSidebarLayout = readSidebarLayout();

const state = {
    todos: [],
    recurringTasks: [],
    settings: {},
    i18n: {},
    active: "all",
    search: "",
    themeId: currentThemeId(),
    floatVisible: false,
    expandedParents: rememberedCardExpansion.subtasks,
    expandedDetails: rememberedCardExpansion.details,
    showSinglePagePagination: readSinglePagePaginationPreference(),
    pageSizes: readPaginationPageSizes(),
    pages: {all: 1, today: 1, upcoming: 1, done: 1, recurring: 1},
    calendar: null,
    calendarYear: new Date().getFullYear(),
    calendarLoading: false,
    holidaySelected: new Set(),
    holidayEditor: null,
    customThemeEditor: null,
    holidayTab: "overview",
    holidaySearch: "",
    holidayDate: localDayKey(),
    holidayDetailKey: "",
    holidaySeries: [],
    holidaySeriesLoading: false,
    holidaySourcesExpanded: false,
    recurringDetailID: 0,
    recurringPreview: [],
    recurringPreviewLoading: false,
    mainMaximized: false,
    build: {},
    sidebarWidth: rememberedSidebarLayout.width,
    sidebarCollapsed: rememberedSidebarLayout.collapsed,
};

const navIcons = {
    all: "🌱",
    today: "☀️",
    upcoming: "📅",
    done: "✨",
    recurring: "🔁",
    holidays: "🎁",
};

const navTop = [
    ["all", "All todos", "list"],
    ["today", "Today", "calendar"],
    ["upcoming", "Next 7 days", "calendar"],
    ["done", "Completed", "clock"],
];

const navBottom = [
    ["recurring", "Recurring tasks", "clock"],
    ["holidays", "Subscriptions", "gift"],
];

let pendingScrollTop = null;

function render(options = {}) {
    document.querySelector(".todo-context-menu")?.remove();
    const scroll = document.querySelector(".scroll-area");
    const scrollTop = scrollRestoreValue(scroll?.scrollTop, pendingScrollTop, Boolean(options.preserveScroll));
    pendingScrollTop = options.preserveScroll ? scrollTop : null;
    const masonrySnapshot = captureMasonrySnapshot(
        document.querySelector(".scroll-area .todo-list.masonry-list"),
        mainMasonryOptions,
    );
    applyStoredTheme();
    applyI18n(state.i18n);
    state.themeId = currentThemeId();
    const listViewActive = ["all", "today", "upcoming", "done"].includes(state.active);
    document.querySelector("#app").innerHTML = `
    <section class="window main-window window-capture-target${state.mainMaximized ? " maximized" : ""}" data-window-capture-target role="main">
      ${titlebar()}
      <div class="body-grid ${state.sidebarCollapsed ? "sidebar-collapsed" : ""}" style="--sidebar-width:${state.sidebarCollapsed ? SIDEBAR_COLLAPSED_WIDTH : state.sidebarWidth}px">
        <aside class="sidebar" aria-label="${t("main.sidebar", "主菜单")}">
          <div class="sidebar-scroll">
            <nav class="nav">${navTop.map(navButton).join("")}</nav>
            <nav class="nav nav-bottom nav-tools">${navBottom.map(navButton).join("")}</nav>
          </div>
          ${sidebarSticker()}
          <div class="sidebar-controls">
            <button class="sidebar-toggle" data-action="toggle-sidebar" type="button" title="${state.sidebarCollapsed ? t("main.sidebar_expand", "展开菜单") : t("main.sidebar_collapse", "折叠菜单")}" aria-label="${state.sidebarCollapsed ? t("main.sidebar_expand", "展开菜单") : t("main.sidebar_collapse", "折叠菜单")}">${icon(state.sidebarCollapsed ? "chevronRight" : "chevronLeft", 14)}<span class="sidebar-toggle-text">${state.sidebarCollapsed ? t("main.sidebar_expand", "展开菜单") : t("main.sidebar_collapse", "折叠菜单")}</span></button>
          </div>
          ${state.sidebarCollapsed ? "" : `<div class="sidebar-resizer" data-sidebar-resizer role="separator" aria-orientation="vertical" title="${t("main.sidebar_resize", "拖动调节菜单宽度")}"></div>`}
        </aside>
        <section class="content">
          <header class="content-head">
            <h1 class="page-title">${pageTitle()}${listViewActive ? `<span class="page-stats">${listStats()}</span>` : ""}</h1>
            <div class="head-actions">${headActions()}</div>
          </header>
          <div class="scroll-area">${activeView()}</div>
          ${state.active === "all" ? mainFooter() : ""}
        </section>
      </div>
      ${detailLayers()}
      ${windowResizeHandlesMarkup()}
    </section>
    `;
    bindEvents();
    bindWindowResizeHandles(document, "main");
    syncTodoTooltips();
    layoutMainTodoMasonry(masonrySnapshot, options.preserveScroll ? scrollTop : null);
    if (options.preserveScroll) {
        requestAnimationFrame(() => {
            restoreScrollTop(document.querySelector(".scroll-area"), scrollTop);
            if (pendingScrollTop === scrollTop) pendingScrollTop = null;
        });
    }
    if (options.focusSearch) {
        requestAnimationFrame(() => restoreInputFocus(document, "#todoSearch"));
    }
    if (options.focusHolidaySearch) {
        requestAnimationFrame(() => restoreInputFocus(document, "#holidaySearch"));
    }
}

const mainMasonryOptions = {
    minColWidth: 300,
    gap: 10,
    itemSelector: ":scope > .todo-group",
    prepareMeasure: syncDetailDisclosures,
};

function layoutMainTodoMasonry(snapshot, scrollTop = null) {
    const list = document.querySelector(".scroll-area .todo-list.masonry-list");
    if (!list) return;
    const options = scrollTop === null ? mainMasonryOptions : {
        ...mainMasonryOptions,
        beforeAnimate: () => {
            const scroll = document.querySelector(".scroll-area");
            if (scroll) scroll.scrollTop = scrollTop;
        },
    };
    scheduleMasonry(list, options, snapshot);
    bindMasonryResize(list, mainMasonryOptions);
}

function titlebar() {
    const version = state.build.DisplayVersion ?? state.build.display_version ?? "";
    return `<header class="titlebar">
    <div class="titlebar-left">
      ${mascotIcon(20)}
      <div class="titlebar-title main-product-title">${t("main.workbench_title", "白芷笺·ShirashiNote")}${version ? `<span class="version-tag">${escapeHtml(version)}</span>` : ""}</div>
    </div>
    <div class="titlebar-actions window-controls">
      <button class="titlebar-icon-btn ${state.floatVisible ? "active" : ""}" data-action="open-float" title="${t("main.nav.float", "浮窗模式")}">${icon("float", 16)}</button>
      <button class="titlebar-icon-btn ${state.active === "themes" ? "active" : ""}" data-action="open-themes" title="${t("main.nav.themes", "主题中心")}">${icon("palette", 16)}</button>
      <button class="titlebar-icon-btn" data-action="open-settings-window" title="${t("main.nav.settings", "软件设置")}">${icon("settings", 16)}</button>
      <span class="titlebar-divider"></span>
      <button class="control-btn" data-main-window="minimise" title="${t("window.minimise", "Minimise")}">${icon("minimize", 12)}</button>
      <button class="control-btn" data-main-window="maximise" title="${t("window.maximise", "Maximise")}">${icon("maximize", 12)}</button>
      <button class="control-btn close" data-main-window="close" data-skip-activate="true" title="${t("window.close", "Close")}">${icon("close", 12)}</button>
    </div>
  </header>`;
}

function sidebarSticker() {
    if (settingValue(state.settings, "ShowDailyQuote", "show_daily_quote", true) === false) return "";
    if (isQuoteDismissedToday()) return "";
    const quote = quoteForDate();
    return `<div class="sidebar-sticker">
    <button class="sidebar-sticker-close" data-action="quote-close" type="button" title="${t("main.quote_close", "关闭每日一言")}">${icon("close", 10)}</button>
    <div class="sidebar-sticker-mark">${mascotIcon(64)}</div>
    <strong>${escapeHtml(quote.text)}</strong>
    <span>${escapeHtml(quote.source)}</span>
  </div>`;
}

function mainFooter() {
    const today = localDayKey();
    const completedToday = state.todos.filter((todo) => Boolean(todo.Done ?? todo.done) && localDayKey(todo.UpdatedAt ?? todo.updated_at ?? 0) === today).length;
    const upcoming = navCounts().upcoming;
    const pending = state.todos.filter((todo) => !Boolean(todo.Done ?? todo.done)).length;
    const overdue = state.todos.filter((todo) => !Boolean(todo.Done ?? todo.done) && deadlineStatus(todo, t)?.kind === "overdue").length;
    const unscheduled = state.todos.filter((todo) => !Boolean(todo.Done ?? todo.done) && !scheduleSpan(todo).hasDate).length;
    const nextTodo = state.todos
        .filter((todo) => !Boolean(todo.Done ?? todo.done))
        .map((todo) => ({todo, at: new Date(scheduleTarget(todo)?.value || 0).getTime()}))
        .filter((item) => Number.isFinite(item.at) && item.at > Date.now())
        .sort((a, b) => a.at - b.at)[0]?.todo;
    const nextTitle = nextTodo?.Title ?? nextTodo?.title ?? "";
    return `<footer class="main-footer">
    <div class="main-footer-left">
      <span class="status-dot"></span>
      <span>${t("main.productivity_summary", "今日完成 {done} · 待办 {pending} · 已逾期 {overdue} · 未来七日 {upcoming} · 未排期 {unscheduled}").replace("{done}", String(completedToday)).replace("{pending}", String(pending)).replace("{overdue}", String(overdue)).replace("{upcoming}", String(upcoming)).replace("{unscheduled}", String(unscheduled))}${nextTitle ? ` · ${t("main.next_task", "下一项")}：<strong>${escapeHtml(nextTitle)}</strong>` : ""}</span>
    </div>
    <div class="main-footer-actions">
      <button class="footer-link" data-action="export" type="button">${icon("export", 14)} ${t("nav.export", "导出 JSON")}</button>
      <button class="footer-link" data-action="import" type="button">${icon("import", 14)} ${t("nav.import", "导入 JSON")}</button>
    </div>
  </footer>`;
}

function listStats() {
    const open = state.todos.filter((todo) => !todo.Done).length;
    const done = state.todos.filter((todo) => todo.Done).length;
    return t("main.list_stats", "({open} 未完成 / {done} 已完成)")
        .replace("{open}", String(open))
        .replace("{done}", String(done));
}

function navCounts() {
    const roots = state.todos.filter((todo) => parentId(todo) === 0);
    return {
        all: roots.filter((todo) => !todo.Done).length || roots.length,
        today: roots.filter((todo) => rootMatchesView(todo, "today")).length,
        upcoming: roots.filter((todo) => rootMatchesView(todo, "upcoming")).length,
        done: roots.filter((todo) => todo.Done).length,
    };
}

function pageTitle() {
    return {
        all: t("main.nav.all", "All todos"),
        today: t("main.nav.today", "Today"),
        upcoming: t("main.nav.upcoming", "Next 7 days"),
        done: t("main.nav.done", "Completed"),
        recurring: t("main.nav.recurring", "循环任务"),
        holidays: t("main.nav.holidays", "Subscriptions"),
        themes: t("main.nav.themes", "Themes"),
    }[state.active] || t("main.nav.all", "All todos");
}

function navButton([id, label]) {
    const counts = navCounts();
    const countHtml = counts[id] !== undefined ? `<span class="nav-count">${counts[id]}</span>` : "";
    const text = t(`main.nav.${id}`, label);
    return `<button class="nav-btn ${state.active === id ? "active" : ""}" data-nav="${id}" title="${escapeAttr(text)}" aria-label="${escapeAttr(text)}"><span class="nav-btn-label">${emojiIcon(navIcons[id] || "•", 16)}<span class="nav-btn-text">${text}</span></span>${countHtml}</button>`;
}

function headActions() {
    if (state.active === "themes") return `<button class="outline-btn" data-action="custom-theme">${icon("plus", 14)} ${t("theme.custom", "Custom theme")}</button>`;
    if (["all", "today", "upcoming", "done"].includes(state.active)) {
        return `${searchBox()}<button class="create-btn-inline" data-action="new" type="button">${icon("plus", 14)} ${t("main.add_todo", "记下一笔")}</button>`;
    }
    if (state.active === "recurring") return `<button class="create-btn-inline" data-action="new-recurring" type="button">${icon("plus", 14)} ${t("recurring.add_action", "新增任务")}</button>`;
    return "";
}

function searchBox() {
    return `<label class="todo-search" title="${t("main.search", "Search")}">
      ${icon("search", 14)}
      <input id="todoSearch" type="search" value="${escapeAttr(state.search)}" placeholder="${t("main.search_ph", "Search todos")}"/>
    </label>`;
}

function activeView() {
    if (state.active === "themes") return themeView();
    if (state.active === "recurring") return recurringView();
    if (state.active === "holidays") return holidayView();
    return listView();
}

function parentId(todo) {
    return Number(todo.ParentID ?? todo.parent_id ?? 0);
}

function childrenOf(parent) {
    const pid = parent.ID ?? parent.id;
    return state.todos
        .filter((todo) => parentId(todo) === pid)
        .sort((a, b) => Number(a.ID ?? a.id) - Number(b.ID ?? b.id));
}

function todoMatchesView(todo, view) {
    if (view === "done") return Boolean(todo.Done);
    if (todo.Done) return false;
    if (view === "today") {
        const span = scheduleSpan(todo);
        return span.hasDate && span.startDay <= 0 && span.endDay >= 0;
    }
    if (view === "upcoming") {
        const span = scheduleSpan(todo);
        return span.hasDate && span.endDay >= 0 && span.startDay <= 7;
    }
    return true;
}

function todoMatchesFilter(todo) {
    return todoMatchesView(todo, state.active);
}

function searchTerm() {
    return String(state.search || "").trim().toLocaleLowerCase();
}

function todoMatchesSearch(todo) {
    const q = searchTerm();
    if (!q) return true;
    return [todo.Title, todo.title, todo.Detail, todo.detail]
        .filter(Boolean)
        .some((value) => String(value).toLocaleLowerCase().includes(q));
}

function rootMatchesView(root, view) {
    if (view === "done") return Boolean(root.Done);
    if (view === "all") return !root.Done;
    return todoMatchesView(root, view) || childrenOf(root).some((child) => todoMatchesView(child, view));
}

function rootMatchesSearch(root) {
    return todoMatchesSearch(root) || childrenOf(root).some(todoMatchesSearch);
}

function filteredRootTodos() {
    const roots = state.todos.filter((todo) => parentId(todo) === 0);
    return roots.filter((root) => rootMatchesView(root, state.active) && rootMatchesSearch(root));
}

function subtaskStats(todo) {
    const kids = childrenOf(todo);
    if (!kids.length) return null;
    const done = kids.filter((item) => item.Done).length;
    return {done, open: kids.length - done, total: kids.length};
}

function subtaskCountLabel(stats) {
    const template = t("todo.sub_count", "{done}/{total} 子项");
    if (template.includes("{done}") || template.includes("{total}")) {
        return template
            .replace("{done}", String(stats.done))
            .replace("{total}", String(stats.total))
            .replace("{n}", String(stats.total));
    }
    const suffix = template.replace("{n}", "").trim() || t("todo.subtasks_label", "子项");
    return `${stats.done}/${stats.total} ${suffix}`;
}

function subtaskCountTooltip(stats, collapsed) {
    const status = collapsed ? t("todo.subs_collapsed", "当前已折叠，点击展开") : t("todo.subs_expanded", "当前已展开，点击折叠");
    return `${t("todo.subtasks_label", "子项")}：${t("main.nav.done", "已完成")} ${stats.done} ${t("todo.unit.items", "项")}，${t("todo.open", "未完成")} ${stats.open} ${t("todo.unit.items", "项")}，${t("todo.total", "共")} ${stats.total} ${t("todo.unit.items", "项")}。${status}`;
}

function scheduleSpan(todo) {
    const now = new Date();
    const today = new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime();
    const due = dayValue(todoDueAt(todo));
    const end = dayValue(todoEndAt(todo));
    if (due === null && end === null) return {hasDate: false, startDay: 9999, endDay: 9999};
    const start = due ?? end;
    const finish = end ?? due;
    return {
        hasDate: true,
        startDay: Math.round((start - today) / 86400000),
        endDay: Math.round((finish - today) / 86400000),
    };
}

function dayValue(value) {
    if (!value) return null;
    const d = new Date(value);
    if (Number.isNaN(d.getTime())) return null;
    return new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
}

function listView() {
    const rows = filteredRootTodos();
    if (!rows.length) {
        return `<div class="empty-state">${mascotIcon(48)}<strong>${t("main.empty.title", "这一栏空空如也哦~")}</strong><span>${t("main.empty.hint", "点击 “记下一笔” 添加今天需要完成的白芷笺吧！")}</span></div>`;
    }
    const page = paginate(rows, currentListPage(), state.pageSizes.todo);
    state.pages[state.active] = page.page;
    const pagination = cutePagination(page, state.showSinglePagePagination);
    return `<div class="paged-list ${pagination ? "has-pagination" : ""}"><div class="todo-list masonry-list">${page.items.map((todo) => todoGroup(todo)).join("")}</div>${pagination}</div>`;
}

function readSinglePagePaginationPreference(storage = globalThis.localStorage) {
    try {
        return storage?.getItem?.(SINGLE_PAGE_PAGINATION_KEY) !== "hidden";
    } catch {
        return true;
    }
}

function writeSinglePagePaginationPreference(visible, storage = globalThis.localStorage) {
    try {
        storage?.setItem?.(SINGLE_PAGE_PAGINATION_KEY, visible ? "visible" : "hidden");
    } catch {
        // 当前窗口仍保留内存设置。
    }
}

function readPaginationPageSizes(storage = globalThis.localStorage) {
    try {
        const stored = JSON.parse(storage?.getItem?.(PAGINATION_PAGE_SIZE_KEY) || "{}");
        return {
            todo: normalizePageSize("todo", stored.todo),
            recurring: normalizePageSize("recurring", stored.recurring),
        };
    } catch {
        return {todo: normalizePageSize("todo"), recurring: normalizePageSize("recurring")};
    }
}

function writePaginationPageSizes(storage = globalThis.localStorage) {
    try {
        storage?.setItem?.(PAGINATION_PAGE_SIZE_KEY, JSON.stringify(state.pageSizes));
    } catch {
        // 当前窗口仍保留本轮选择。
    }
}

function visibleChildren(todo) {
    const kids = childrenOf(todo);
    const searched = kids.filter(todoMatchesSearch);
    if (state.active === "done") return searched.filter((item) => item.Done);
    if (state.active === "all") return searched;
    return searched.filter((item) => todoMatchesFilter(item));
}

function isSubsCollapsed(todoId) {
    return !state.expandedParents.has(Number(todoId));
}

function subFoldControl(todo) {
    const kids = childrenOf(todo);
    if (!kids.length) return "";
    const collapsed = isSubsCollapsed(todo.ID);
    const stats = subtaskStats(todo);
    const label = subtaskCountLabel(stats);
    const tooltip = subtaskCountTooltip(stats, collapsed);
    return `<button type="button" class="sub-fold-btn" data-action="toggle-subs" data-id="${todo.ID}" aria-expanded="${collapsed ? "false" : "true"}" title="${escapeAttr(tooltip)}">
      <span class="sub-fold-icon ${collapsed ? "" : "expanded"}" aria-hidden="true">${icon("chevronRight", 12)}</span>
      <span class="sub-fold-count">${escapeHtml(label)}</span>
    </button>`;
}

function todoGroup(todo) {
    const subs = visibleChildren(todo);
    const collapsed = isSubsCollapsed(todo.ID);
    return `<div class="todo-group ${subs.length ? "has-subs" : ""}" data-todo-id="${todo.ID}">${parentTodoCard(todo, subs, collapsed)}</div>`;
}

function findTodoById(id) {
    return state.todos.find((item) => Number(item.ID ?? item.id) === Number(id));
}

function findRootTodo(todo) {
    if (!todo) return null;
    const pid = parentId(todo);
    return pid > 0 ? findTodoById(pid) || todo : todo;
}

function nestedSubList(subs) {
    if (!subs.length) return "";
    return `<div class="todo-sublist">
      <div class="todo-sublist-scroll">${subs.map((item) => todoSubRow(item)).join("")}</div>
    </div>`;
}

function todoSubRow(todo) {
    const itemColor = todo.ItemColor ? `--item-color:${todo.ItemColor};` : "";
    const hasVisibleNote = !todo.Done && String(todo.Detail ?? "").trim() !== "";
    return `<div class="todo-sub-row todo-boundary-layout ${todo.Done ? "done" : ""} ${hasVisibleNote ? "has-note" : "no-note"}" data-todo-id="${todo.ID}" draggable="true" style="${itemColor}">
      <div class="todo-boundary-control">
        <button class="todo-complete-button ${todo.Done ? "done" : ""}" data-action="toggle" data-id="${todo.ID}" data-sub-open="0" title="${todo.Done ? t("todo.restore", "Restore") : t("todo.complete", "Complete")}" type="button">${icon("check", 13)}</button>
      </div>
      <div class="todo-sub-copy">
        <div class="todo-sub-title markdown-inline">${renderMarkdownInline(todo.Title)}</div>
        ${hasVisibleNote ? todoDetailDisclosure(todo, "todo-sub-detail") : ""}
      </div>
      <div class="todo-boundary-control todo-boundary-control-end">
        <div class="todo-sub-tools">
          <button class="todo-menu-button" data-action="todo-menu" data-id="${todo.ID}" data-has-children="0" draggable="false" type="button" title="${t("todo.more_actions", "更多操作")}">${icon("moreVertical", 17)}</button>
        </div>
      </div>
    </div>`;
}

function parentTodoCard(todo, subs, collapsed) {
    const status = deadlineStatus(todo, t);
    const priority = priorityMeta(todo.Priority);
    const itemColor = todo.ItemColor ? `--item-color:${todo.ItemColor};` : "";
    const subCount = childrenOf(todo).length;
    const openSubs = childrenOf(todo).filter((item) => !item.Done).length;
    const subBlock = subs.length && !collapsed ? nestedSubList(subs) : "";
    const hasVisibleNote = !todo.Done && String(todo.Detail ?? "").trim() !== "";
    return `<article class="todo-card todo-parent ${todo.Done ? "done" : ""} ${subs.length ? "has-subs" : ""} ${collapsed ? "subs-collapsed" : ""}" data-todo-id="${todo.ID}" draggable="true" style="${itemColor}">
    <div class="todo-card-top todo-boundary-layout ${hasVisibleNote ? "has-note" : "no-note"}">
      <div class="todo-boundary-control">
        <button class="todo-complete-button ${todo.Done ? "done" : ""}" data-action="toggle" data-id="${todo.ID}" data-sub-open="${openSubs}" title="${todo.Done ? t("todo.restore", "Restore") : t("todo.complete", "Complete")}" type="button">${icon("check", 14)}</button>
      </div>
      <div class="todo-copy">
        <div class="todo-title markdown-inline"><strong>${renderMarkdownInline(todo.Title)}</strong></div>
        ${hasVisibleNote ? todoDetailDisclosure(todo, "todo-detail", true) : ""}
      </div>
      <div class="todo-boundary-control todo-boundary-control-end">
        <div class="todo-tools">
          <button class="todo-menu-button" data-action="todo-menu" data-id="${todo.ID}" data-has-children="${subCount ? "1" : "0"}" draggable="false" type="button" title="${t("todo.more_actions", "更多操作")}">${icon("moreVertical", 17)}</button>
        </div>
      </div>
    </div>
    <div class="todo-card-footer">
      <div class="todo-meta-left">
        ${hasVisibleNote ? todoDetailToggle(todo) : ""}
        ${subFoldControl(todo)}
        <span class="priority-tag ${priority.cls}" data-tooltip="${escapeAttr(`${t("todo.priority", "优先级")}：${priority.label}`)}">${emojiIcon(priority.emoji, 13)} ${priority.label}</span>
        ${datePill(todo, status)}
        ${todo.Done ? `<span class="todo-pill done-pill" data-tooltip="${escapeAttr(doneTooltip(todo))}">${icon("check", 12)} ${t("main.nav.done", "Completed")}</span>` : ""}
      </div>
      <div class="todo-meta-right">${todoBadges(todo)}</div>
    </div>
    ${subBlock}
  </article>`;
}

function todoDetailToggle(todo) {
    const id = Number(todo.ID ?? todo.id ?? 0);
    const expanded = state.expandedDetails.has(id);
    const actionText = expanded ? t("todo.detail_collapse", "收起") : t("todo.detail_expand", "展开");
    return `<button class="sub-fold-btn todo-detail-toggle" data-action="toggle-detail" data-id="${id}" type="button" aria-expanded="${expanded}" hidden>
      <span class="sub-fold-icon ${expanded ? "expanded" : ""}" aria-hidden="true">${icon("chevronRight", 12)}</span>
      <span>${escapeHtml(actionText)}</span>
    </button>`;
}

function todoDetailDisclosure(todo, className, externalToggle = false) {
    const id = Number(todo.ID ?? todo.id ?? 0);
    const expanded = state.expandedDetails.has(id);
    return `<div class="todo-detail-disclosure detail-toggle-pending ${expanded ? "expanded" : ""}" data-detail-disclosure data-detail-id="${id}">
      <div class="${className} todo-detail-body markdown-block markdown-compact">${renderMarkdownBlock(todo.Detail ?? todo.detail ?? "")}</div>
      ${externalToggle ? "" : todoDetailToggle(todo)}
    </div>`;
}

function syncDetailDisclosures(root = document) {
    const states = [...root.querySelectorAll("[data-detail-disclosure]")].map((shell) => {
        const body = shell.querySelector(".todo-detail-body");
        const button = root.querySelector(`.todo-detail-toggle[data-id="${shell.dataset.detailId}"]`);
        if (!body || !button) return null;
        return {
            shell,
            button,
            hidden: !shell.classList.contains("expanded") && !detailNeedsToggle(body.scrollHeight, body.clientHeight),
        };
    });
    states.forEach((state) => {
        if (!state) return;
        state.button.hidden = state.hidden;
        state.shell.classList.toggle("detail-toggle-hidden", state.hidden);
        state.shell.classList.remove("detail-toggle-pending");
    });
}

function priorityMeta(priority) {
    const value = Number(priority);
    if (value >= 3) return {cls: "high", emoji: "☠️", label: t("priority.urgent", "紧急")};
    if (value >= 2) return {cls: "medium", emoji: "🔥", label: t("priority.high", "高")};
    if (value >= 1) return {cls: "low", emoji: "💧", label: t("priority.normal", "普通")};
    return {cls: "low", emoji: "🧊", label: t("priority.low", "低")};
}

function durationLabel(ms, detailed = false) {
    const mins = Math.max(1, Math.ceil(Math.abs(ms) / 60000));
    const days = Math.floor(mins / 1440);
    const hours = Math.floor((mins % 1440) / 60);
    const minutes = mins % 60;
    const parts = [];
    if (days) parts.push(`${days}${t("recur.unit.day", "天")}`);
    if (hours && (detailed || !days)) parts.push(`${hours}${t("todo.unit.hours", "小时")}`);
    if (!days && !hours) parts.push(`${minutes}${t("todo.unit.mins", "分钟")}`);
    return parts.slice(0, detailed ? 2 : 1).join("");
}

function scheduleTarget(todo) {
    const now = Date.now();
    const due = todoDueAt(todo);
    const end = todoEndAt(todo);
    const dueTime = due ? new Date(due).getTime() : NaN;
    const endTime = end ? new Date(end).getTime() : NaN;
    if (!Number.isNaN(dueTime) && now < dueTime) return {value: due, kind: "start"};
    if (!Number.isNaN(endTime)) return {value: end, kind: "end"};
    if (!Number.isNaN(dueTime)) return {value: due, kind: "start"};
    return null;
}

function scheduleTooltip(todo, target, diff) {
    const kindText = target.kind === "end" ? t("todo.ends", "结束") : t("todo.starts", "开始");
    const when = fmtDate(target.value, todo.AllDay, langCode());
    const span = durationLabel(diff, true);
    if (diff < 0) return `${t("todo.deadline.overdue", "已逾期 %s", span)}，原定${kindText}：${when}`;
    return `还有 ${span} ${kindText}，时间：${when}`;
}

function datePill(todo, status) {
    const temporalAttr = ` data-temporal-todo-id="${Number(todo.ID ?? todo.id ?? 0)}"`;
    const allDay = Boolean(todo.AllDay ?? todo.all_day);
    if (allDay && (todo.DueAt || todo.EndAt || todo.due_at || todo.end_at)) {
        return `<span class="todo-pill"${temporalAttr} data-tooltip="${escapeAttr(`${t("todo.all_day", "全天任务")}：${scheduleText(todo)}`)}">${icon("calendar", 12)} ${t("todo.all_day", "全天任务")}</span>`;
    }
    const target = scheduleTarget(todo);
    if (status && target) {
        const diff = new Date(target.value).getTime() - Date.now();
        const short = durationLabel(diff);
        const tooltip = scheduleTooltip(todo, target, diff);
        return `<span class="todo-pill ${status.kind === "overdue" ? "overdue" : ""}"${temporalAttr} data-tooltip="${escapeAttr(tooltip)}">${icon(status.kind === "overdue" ? "warn" : "alarm", 12)} ${escapeHtml(short)}</span>`;
    }
    const text = scheduleText(todo);
    if (!text || text === t("todo.no_date", "No date")) return "";
    return `<span class="todo-pill"${temporalAttr} data-tooltip="${escapeAttr(text)}">${icon("alarm", 12)} ${escapeHtml(text)}</span>`;
}

function todoRecur(todo) {
    return todo.Recur ?? todo.recurrence ?? todo.RepeatRule ?? todo.repeat ?? "";
}

function todoBadges(todo) {
    const badges = [];
    const recur = todoRecur(todo);
    if (recur && recur !== "none") {
        const label = repeatLabel(recur);
        badges.push(`<span class="todo-badge repeat" data-tooltip="${escapeAttr(`${t("editor.repeat", "重复")}：${label}`)}">${icon("repeat", 12)} ${escapeHtml(label)}</span>`);
    }
    const reminder = reminderLabel(todo);
    if (reminder) {
        badges.push(`<span class="todo-badge remind" data-tooltip="${escapeAttr(reminderTooltip(todo))}">${icon("bell", 12)} ${escapeHtml(reminderTagLabel(todo))}</span>`);
    }
    const sourceID = Number(todo.SourceRecurringID ?? todo.source_recurring_id ?? 0);
    if (sourceID > 0) {
        const tip = t("recurring.source_tip", "点击跳转至循环任务");
        badges.push(`<button class="todo-badge repeat todo-source-tag source-icon-only" data-action="recurring-source" data-id="${sourceID}" type="button" aria-label="${escapeAttr(tip)}" data-tooltip="${escapeAttr(tip)}">${icon("repeat", 12)}</button>`);
    }
    const holidayKey = String(todo.SourceHolidayKey ?? todo.source_holiday_key ?? "");
    const holidayDate = String(todo.SourceHolidayDate ?? todo.source_holiday_date ?? "");
    if (holidayKey && holidayDate) {
        const holidayName = todo.SourceHolidayName ?? todo.source_holiday_name ?? t("holiday.source", "节日订阅");
        const tip = t("holiday.source_tip", "跳转至节日：{name}").replace("{name}", holidayName);
        badges.push(`<button class="todo-badge holiday todo-source-tag" data-action="holiday-source" data-key="${escapeAttr(holidayKey)}" data-date="${escapeAttr(holidayDate)}" type="button" data-tooltip="${escapeAttr(tip)}">${icon("gift", 12)} ${escapeHtml(holidayName)}</button>`);
    }
    return badges.join("");
}

function repeatLabel(rule) {
    if (String(rule).startsWith("custom:")) {
        const parts = String(rule).split(":");
        const unit = parts[1] || "day";
        const count = parts[2] || "1";
        const unitLabel = {
            day: t("recur.unit.day", "天"),
            week: t("recur.unit.week", "周"),
            month: t("recur.unit.month", "月"),
            year: t("recur.unit.year", "年"),
        }[unit] || unit;
        return `${count}${unitLabel}`;
    }
    const map = {
        daily: t("recur.daily", "每日"),
        weekly: t("recur.weekly", "每周"),
        monthly: t("recur.monthly", "每月"),
        yearly: t("recur.yearly", "每年"),
    };
    return map[rule] || rule;
}

function reminderLabel(todo) {
    const rules = normalizeReminderRules(todo);
    if (rules.length > 1) {
        return t("todo.reminder_rules", "{n} reminders").replace("{n}", String(rules.length));
    }
    const kind = rules[0]?.Kind ?? todo.ReminderKind ?? todo.reminder_kind ?? "none";
    if (!kind || kind === "none") return "";
    const mins = Number(rules[0]?.OffsetMins ?? todo.ReminderOffsetMins ?? todo.reminder_offset_mins ?? 0);
    const prefix = {
        before_start: t("editor.remind.before_start", "开始前"),
        after_start: t("editor.remind.after_start", "开始后"),
        before_end: t("editor.remind.before_end", "结束前"),
        after_end: t("editor.remind.after_end", "结束后"),
    }[kind];
    if (!prefix) return t("editor.remind", "提醒");
    if (mins <= 0) return prefix;
    return `${prefix}${mins}${t("time.minute_short", "分")}`;
}

function reminderTagLabel(todo) {
    const rules = normalizeReminderRules(todo);
    if (rules.length > 1) return `${rules.length}${t("todo.unit.items", "项")}`;
    return t("editor.remind", "提醒");
}

function reminderRuleText(rule) {
    const kind = rule.Kind ?? rule.kind ?? "none";
    const mins = Number(rule.OffsetMins ?? rule.offset_mins ?? 0);
    const prefix = {
        before_start: t("editor.remind.before_start", "开始前"),
        after_start: t("editor.remind.after_start", "开始后"),
        before_end: t("editor.remind.before_end", "结束前"),
        after_end: t("editor.remind.after_end", "结束后"),
    }[kind] || t("editor.remind", "提醒");
    const channels = [
        (rule.Desktop ?? rule.desktop) ? t("editor.remind_system", "系统") : "",
        (rule.Dialog ?? rule.dialog) ? t("editor.remind_popup", "弹窗") : "",
    ].filter(Boolean).join(" + ");
    const next = rule.NextAt || rule.next_at ? `，下次：${fmtDate(rule.NextAt || rule.next_at, false, langCode())}` : "";
    return `${prefix}${mins > 0 ? `${mins}${t("time.minute_short", "分")}` : ""}${channels ? `，方式：${channels}` : ""}${next}`;
}

function reminderTooltip(todo) {
    const rules = normalizeReminderRules(todo);
    if (!rules.length) return "";
    if (rules.length === 1) return `${t("editor.remind", "提醒")}：${reminderRuleText(rules[0])}`;
    return `${t("editor.remind", "提醒")}：${rules.length}${t("todo.unit.items", "项")}\n${rules.map((rule, index) => `${index + 1}. ${reminderRuleText(rule)}`).join("\n")}`;
}

function scheduleText(todo) {
    const due = todoDueAt(todo);
    const end = todoEndAt(todo);
    if (due && end) return `${fmtDate(due, todo.AllDay, langCode())} - ${fmtDate(end, todo.AllDay, langCode())}`;
    if (end) return `${t("todo.ends", "Ends")} ${fmtDate(end, todo.AllDay, langCode())}`;
    if (due) return `${t("todo.starts", "Starts")} ${fmtDate(due, todo.AllDay, langCode())}`;
    return t("todo.no_date", "No date");
}

function themeView() {
    const groups = themeGroups.map((group) => {
        const cards = group.themes.map((id) => themes[id]).filter(Boolean).map((theme) => `<button class="theme-card ${state.themeId === theme.id ? "active" : ""}" data-theme="${theme.id}" style="--theme-bg:${theme.bg};--theme-text:${theme.text};--theme-accent:${theme.accent}">
        <span class="theme-dot" style="background:${theme.mint || theme.accent}"></span>
        <span><span class="theme-name">${theme.name}</span><span class="theme-card-desc">${theme.desc || ""}</span></span>
      </button>`).join("");
        return `<div class="theme-group">
        <h3 class="theme-group-title">${t(group.nameKey, group.id === "plant" ? "植物系列" : "季节系列")}</h3>
        <div class="theme-grid theme-grid-wide">${cards}</div>
      </div>`;
    }).join("");
    const custom = readCustomThemes();
    const customGroup = `<div class="theme-group"><h3 class="theme-group-title">${t("theme.group.custom", "我的主题")}</h3>${custom.length ? `<div class="theme-grid theme-grid-wide">${custom.map(customThemeCard).join("")}</div>` : `<div class="theme-empty">${t("theme.custom_empty", "还没有自定义主题，点击右上角创建你的配色。")}</div>`}</div>`;
    return `<section class="panel">
    <div class="section-title">${t("theme.library", "外观主题")}</div>
    ${customGroup}${groups}
  </section>${customThemeDialog()}`;
}

function customThemeCard(theme) {
    return `<article class="theme-card custom ${state.themeId === theme.id ? "active" : ""}" style="--theme-bg:${theme.bg};--theme-text:${theme.text};--theme-accent:${theme.accent}">
      <button class="custom-theme-select" data-theme="${escapeAttr(theme.id)}" type="button"><span class="theme-dot" style="background:${theme.accent}"></span><span><span class="theme-name">${escapeHtml(theme.name)}</span><span class="theme-card-desc">${t("theme.custom_desc", "自定义配色")}</span></span></button>
      <span class="custom-theme-tools"><button data-action="custom-theme-edit" data-theme-id="${escapeAttr(theme.id)}" type="button" title="${t("todo.edit", "编辑")}">${icon("edit", 12)}</button><button data-action="custom-theme-delete" data-theme-id="${escapeAttr(theme.id)}" type="button" title="${t("todo.delete", "删除")}">${icon("close", 12)}</button></span>
    </article>`;
}

function customThemeDialog() {
    if (!state.customThemeEditor) return "";
    const base = state.customThemeEditor.id ? state.customThemeEditor : currentTheme();
    const value = (key, fallback) => escapeAttr(state.customThemeEditor[key] ?? base?.[key] ?? fallback);
    const colorControl = (id, key, label, fallback) => {
        const color = normalizeHexColor(state.customThemeEditor[key] ?? base?.[key] ?? fallback, fallback);
        const alpha = colorAlphaPercent(color);
        return `<fieldset class="custom-theme-color"><legend>${label}</legend><input id="${id}" type="color" value="${opaqueHexColor(color)}"/><label class="custom-theme-alpha"><span>${t("editor.color_alpha", "不透明度")}</span><input id="${id}Alpha" data-theme-alpha="${id}" type="range" min="0" max="100" step="1" value="${alpha}"/><output data-theme-alpha-value="${id}">${alpha}%</output></label></fieldset>`;
    };
    return `<div class="modal-layer custom-theme-layer"><section class="editor-modal custom-theme-modal" role="dialog" aria-modal="true">
      <header class="custom-theme-head"><div><strong>${state.customThemeEditor.id ? t("theme.custom_edit", "编辑自定义主题") : t("theme.custom_create", "创建自定义主题")}</strong><span>${t("theme.custom_hint", "选择核心颜色，其余界面层级会自动生成。")}</span></div></header>
      <form class="custom-theme-form" id="customThemeForm">
        <input id="customThemeID" type="hidden" value="${value("id", "")}"/>
        <label class="custom-theme-name"><span>${t("theme.name", "主题名称")}</span><input id="customThemeName" type="text" maxlength="40" value="${value("name", "我的主题")}" autocomplete="off" required/></label>
        <div class="custom-theme-colors">
          ${colorControl("customThemeAccent", "accent", t("theme.accent", "强调色"), "#54BAB9")}
          ${colorControl("customThemeBG", "bg", t("theme.background", "背景色"), "#F7FAF9")}
          ${colorControl("customThemeText", "text", t("theme.text", "文字色"), "#28433A")}
          ${colorControl("customThemeUrgent", "urgent", t("theme.urgent", "警示色"), "#C65A5A")}
        </div>
        <label class="setting-toggle custom-theme-dark"><input id="customThemeDark" type="checkbox" ${Boolean(state.customThemeEditor.dark ?? base?.dark) ? "checked" : ""}/><span><strong>${t("theme.dark_mode", "深色主题")}</strong><small>${t("theme.dark_mode_hint", "为原生控件和滚动条启用深色模式")}</small></span></label>
      </form>
      <footer class="custom-theme-actions"><button class="cancel-btn" data-action="custom-theme-cancel" type="button">${t("settings.cancel", "取消")}</button><button class="primary-btn" data-action="custom-theme-save" type="button">${t("settings.save", "保存")}</button></footer>
    </section></div>`;
}

function holidayView() {
    const subscriptions = state.calendar?.Subscriptions || state.calendar?.subscriptions || {};
    const options = [
        ["public_holidays", "🏮", t("holiday.public", "法定节假日与调休"), t("holiday.public_hint", "联网更新，失败时自动使用本地缓存")],
        ["traditional_festivals", "🌕", t("holiday.traditional", "农历传统节日"), t("holiday.traditional_hint", "在本地按农历计算，无需联网")],
        ["solar_terms", "🌿", t("holiday.solar_terms", "二十四节气"), t("holiday.solar_terms_hint", "精确到每个节气所在日期")],
        ["solar_festivals", "☀️", t("holiday.solar_festivals", "公历节日"), t("holiday.solar_festivals_hint", "元旦、劳动节等固定日期节日")],
    ];
    const source = state.calendar?.PublicSource || state.calendar?.public_source || "";
    const sourceLabel = {
        remote: t("holiday.source_remote", "法定节假日已联网更新"),
        cache: t("holiday.source_cache", "法定节假日来自本地缓存"),
        database: t("holiday.source_database", "法定节假日来自本地持久化数据"),
        unavailable: t("holiday.source_unavailable", "法定节假日暂不可用"),
        disabled: t("holiday.source_disabled", "法定节假日订阅已关闭"),
    }[source] || t("holiday.source_loading", "正在准备日历数据");
    const warning = state.calendar?.Warning || state.calendar?.warning || "";
    const warningText = {
        cache_fallback: t("holiday.warning_cache", "法定节假日接口暂不可用，正在使用本地缓存"),
        cache_invalid: t("holiday.warning_invalid_cache", "法定节假日接口与本地缓存均不可用"),
        no_cache: t("holiday.warning_no_cache", "法定节假日接口暂不可用，尚无本地缓存"),
    }[warning] || warning;
    const events = holidayVisibleEvents();
    const cards = options.map(([key, glyph, title, hint]) => `<article class="sub-card holiday-sub-card">
      <span class="holiday-sub-icon">${emojiIcon(glyph, 19)}</span><span class="holiday-sub-copy"><strong>${title}</strong><small>${hint}</small></span>
      <button class="switch ${subscriptions[key] !== false ? "on" : ""}" data-holiday-subscription="${key}" type="button" aria-pressed="${subscriptions[key] !== false}"><span></span></button>
    </article>`).join("");
    return `<section class="panel holiday-panel">
      <div class="holiday-toolbar"><div><h2>${t("holiday.title", "节日与历法订阅")}</h2><span>${t("holiday.subtitle", "法定安排在线更新，农历与节气在本地计算")}</span></div><div class="holiday-toolbar-actions"><button class="holiday-source-toggle ${state.holidaySourcesExpanded ? "active" : ""}" data-action="holiday-toggle-sources" type="button">${icon("settings", 13)} ${t("holiday.subscription_settings", "订阅设置")}</button></div></div>
      ${state.holidaySourcesExpanded ? `<section class="holiday-subscription-panel"><div class="subscription-grid holiday-subscriptions">${cards}</div></section>` : ""}
      <div class="holiday-source-line"><div class="holiday-source ${source}">${icon(source === "remote" ? "cloud" : "calendar", 14)}<span>${escapeHtml(sourceLabel)}</span></div>${warningText ? `<div class="holiday-warning">${escapeHtml(warningText)}</div>` : ""}</div>
      <section class="holiday-events">${holidayBrowserToolbar()}${holidayEventToolbar(events)}${holidayReminderEditor()}${holidayEventList(events)}</section>
    </section>`;
}

function holidayEventKey(event) {
    return String(event.EventKey ?? event.event_key ?? "");
}

function holidayEventRules(event) {
    return event.ReminderRules ?? event.reminder_rules ?? [];
}

function holidayLocalSeriesKey(event) {
    const kind = event?.Kind || event?.kind || "";
    if (kind === "traditional_festival") return holidayEventKey(event);
    const name = String(event?.Name || event?.name || "").trim();
    const date = String(event?.Date || event?.date || "");
    const local = holidayRawEvents().find((candidate) => (candidate.Kind || candidate.kind) === "traditional_festival"
        && String(candidate.Name || candidate.name || "").trim() === name
        && String(candidate.Date || candidate.date || "") === date);
    return local ? holidayEventKey(local) : "";
}

function holidayRawEvents() {
    return state.calendar?.Events || state.calendar?.events || [];
}

function holidayVisibleEvents() {
    const events = state.holidayTab === "overview" ? holidayRawEvents() : dedupeHolidayEvents(holidayRawEvents());
    return filterHolidayEvents(events, {
        tab: state.holidayTab,
        selectedDate: state.holidayDate,
        search: state.holidaySearch,
    });
}

function holidayBrowserToolbar() {
    const tabs = [
        ["overview", t("holiday.tab.overview", "总览")],
        ["year", t("holiday.tab.year", "年")],
        ["month", t("holiday.tab.month", "月")],
        ["week", t("holiday.tab.week", "周")],
        ["day", t("holiday.tab.day", "日")],
        ["reminders", t("holiday.tab.reminders", "已设置")],
    ];
    return `<div class="holiday-browser-toolbar"><div class="holiday-tabs" role="tablist">${tabs.map(([id, label]) => `<button class="${state.holidayTab === id ? "active" : ""}" data-holiday-tab="${id}" type="button" role="tab" aria-selected="${state.holidayTab === id}">${label}</button>`).join("")}</div><div class="holiday-browser-filters">${holidayDimensionSelector()}<label class="holiday-search">${icon("search", 13)}<input id="holidaySearch" type="search" value="${escapeAttr(state.holidaySearch)}" placeholder="${t("holiday.search", "搜索节日、节气或农历日期")}"/></label></div></div>`;
}

function holidayDimensionSelector() {
    if (!["year", "month", "week", "day"].includes(state.holidayTab)) return "";
    const [year, month] = state.holidayDate.split("-").map(Number);
    const unit = state.holidayTab;
    const previous = `<button class="holiday-date-step" data-holiday-date-step="-1" type="button" title="${t("calendar.previous", "上一个")}">${icon("chevronLeft", 15)}</button>`;
    const next = `<button class="holiday-date-step" data-holiday-date-step="1" type="button" title="${t("calendar.next", "下一个")}">${icon("chevronRight", 15)}</button>`;
    let control = "";
    if (unit === "year") {
        control = `<label class="holiday-period-field holiday-period-year"><input id="holidayYearInput" type="number" min="1900" max="2100" value="${year}" aria-label="${t("calendar.year", "年份")}"/><span>${t("calendar.year_suffix", "年")}</span></label>`;
    } else if (unit === "month") {
        control = `<label class="holiday-period-field holiday-period-year"><input id="holidayMonthYear" type="number" min="1900" max="2100" value="${year}" aria-label="${t("calendar.year", "年份")}"/><span>${t("calendar.year_suffix", "年")}</span></label><span class="holiday-period-field holiday-period-month"><select id="holidayMonthInput" aria-label="${t("holiday.month", "月份")}">${Array.from({length: 12}, (_, index) => `<option value="${index + 1}" ${month === index + 1 ? "selected" : ""}>${index + 1}${t("holiday.month_unit", "月")}</option>`).join("")}</select></span>`;
    } else {
        const id = `holiday${unit === "week" ? "Week" : "Day"}Date`;
        control = `<span class="schedule-control holiday-anchor-control holiday-period-field"><input id="${id}" type="hidden" data-holiday-anchor-date data-schedule-kind="date" data-empty-label="${t("calendar.select_date", "选择日期")}" value="${escapeAttr(state.holidayDate)}"/><button class="schedule-picker-trigger" data-solar-target="${id}" type="button"><span data-schedule-display></span><span class="schedule-picker-icon">${icon("calendar", 13)}</span></button></span>`;
    }
    return `<div class="holiday-dimension-picker" data-holiday-dimension="${unit}">${previous}<div class="holiday-dimension-control">${control}</div>${next}</div>`;
}

function holidayDimensionTitle() {
    const [year, month] = state.holidayDate.split("-").map(Number);
    if (state.holidayTab === "overview") return t("holiday.tab.overview", "总览");
    if (state.holidayTab === "year") return `${year}${t("calendar.year_suffix", "年")}`;
    if (state.holidayTab === "month") return `${year}${t("calendar.year_suffix", "年")} ${month}${t("holiday.month_unit", "月")}`;
    if (state.holidayTab === "week") {
        const range = holidayWeekBounds(state.holidayDate);
        return `${range.start} — ${range.end}`;
    }
    if (state.holidayTab === "day") return state.holidayDate;
    if (state.holidayTab === "reminders") return t("holiday.tab.reminders", "已设置");
    return t("holiday.events", "节日日期");
}

function holidayEventToolbar(events) {
    const keys = [...new Set(events.map(holidayEventKey).filter(Boolean))];
    const selected = keys.filter((key) => state.holidaySelected.has(key)).length;
    const allSelected = keys.length > 0 && selected === keys.length;
    return `<div class="holiday-event-toolbar">
      <div><h3>${escapeHtml(holidayDimensionTitle())}</h3><span>${t("holiday.reminder_hint", "可单独选择，也可批量设置多个提醒时间")}</span></div>
      <div class="holiday-batch-actions">
        <button class="outline-btn compact" data-action="holiday-select-all" type="button">${allSelected ? t("holiday.clear_selection", "取消全选") : t("holiday.select_all", "全选")}</button>
        <button class="outline-btn compact" data-action="holiday-batch-disable" type="button" ${selected ? "" : "disabled"}>${t("holiday.disable_reminder", "关闭提醒")} (${selected})</button>
        <button class="create-btn-inline compact" data-action="holiday-batch-config" type="button" ${selected ? "" : "disabled"}>${icon("settings", 13)} ${t("holiday.batch_config", "批量设置")} (${selected})</button>
      </div>
    </div>`;
}

function holidayReminderEditor() {
    const editor = state.holidayEditor;
    if (!editor) return "";
    const rules = editor.rules?.length ? editor.rules : [defaultHolidayRule()];
    return `<section class="holiday-reminder-editor">
      <header><div><strong>${escapeHtml(editor.label)}</strong><span>${t("holiday.editor_hint", "通知与创建普通待办可独立选择；同一节日只会创建一条待办。")}</span></div>
        <label class="holiday-enable"><input id="holidayReminderEnabled" type="checkbox" ${editor.enabled ? "checked" : ""}/><span>${t("holiday.enable_reminder", "启用提醒")}</span></label></header>
      ${holidayYearScopeEditor(editor.yearScope)}
      <div class="holiday-rule-list">${rules.map((rule, index) => holidayRuleRow(rule, index)).join("")}</div>
      <footer><button class="outline-btn compact" data-action="holiday-editor-add" type="button">${icon("plus", 12)} ${t("holiday.add_time", "添加时间")}</button><span></span><button class="cancel-btn" data-action="holiday-editor-cancel" type="button">${t("settings.cancel", "取消")}</button><button class="create-btn-inline" data-action="holiday-editor-save" type="button">${t("settings.save", "保存")}</button></footer>
    </section>`;
}

function holidayYearScopeEditor(scope = {}) {
    const normalized = normalizeHolidayYearScope(scope, state.calendarYear);
    const modes = [
        ["all", "repeat", t("holiday.year_scope.all", "永久提醒"), t("holiday.year_scope.all_hint", "每年都按这些规则提醒")],
        ["only", "calendar", t("holiday.year_scope.only", "仅指定年"), t("holiday.year_scope.only_hint", "只在某一个年份提醒")],
        ["future", "clock", t("holiday.year_scope.future", "未来 N 年"), t("holiday.year_scope.future_hint", "从今年开始连续提醒")],
        ["selected", "checkCircle", t("holiday.year_scope.selected", "指定几年"), t("holiday.year_scope.selected_hint", "自由选择多个不连续年份")],
    ];
    let detail = "";
    if (normalized.YearMode === "only") {
        detail = `<label class="holiday-scope-field"><span>${t("holiday.year_scope.target_year", "提醒年份")}</span><input id="holidayScopeOnlyYear" type="number" min="1900" max="2100" value="${normalized.YearStart}"/></label>`;
    } else if (normalized.YearMode === "future") {
        const end = normalized.YearStart + normalized.YearCount - 1;
        detail = `<div class="holiday-future-scope"><label class="holiday-scope-field"><span>${t("holiday.year_scope.count", "连续年数")}</span><input id="holidayScopeFutureCount" type="number" min="1" max="100" value="${normalized.YearCount}"/></label><span>${t("holiday.year_scope.range", "范围：{start}—{end}").replace("{start}", String(normalized.YearStart)).replace("{end}", String(end))}</span></div>`;
    } else if (normalized.YearMode === "selected") {
        const quickYears = Array.from({length: 6}, (_, index) => new Date().getFullYear() + index).filter((year) => year <= 2100);
        const quick = quickYears.map((year) => `<button class="holiday-year-chip ${normalized.Years.includes(year) ? "selected" : ""}" data-action="holiday-year-toggle" data-year="${year}" type="button" aria-pressed="${normalized.Years.includes(year)}">${year}${normalized.Years.includes(year) ? icon("check", 11) : ""}</button>`).join("");
        const extras = normalized.Years.filter((year) => !quickYears.includes(year)).map((year) => `<button class="holiday-year-chip selected" data-action="holiday-year-toggle" data-year="${year}" type="button" aria-pressed="true">${year}${icon("close", 10)}</button>`).join("");
        detail = `<div class="holiday-selected-years"><div class="holiday-year-chips">${quick}${extras}</div><label class="holiday-year-add"><input id="holidayScopeCustomYear" type="number" min="1900" max="2100" placeholder="${t("holiday.year_scope.custom_year", "输入年份")}"/><button data-action="holiday-year-add" type="button">${icon("plus", 12)} ${t("holiday.year_scope.add", "添加")}</button></label></div>`;
    }
    return `<section class="holiday-year-scope"><div class="holiday-year-scope-head"><strong>${t("holiday.year_scope.title", "适用年份")}</strong><span>${t("holiday.year_scope.hint", "控制这些提醒规则在哪些年份生效")}</span></div><div class="holiday-year-mode-grid">${modes.map(([mode, iconName, label, hint]) => `<label class="holiday-year-mode ${normalized.YearMode === mode ? "selected" : ""}"><input name="holidayYearMode" type="radio" value="${mode}" ${normalized.YearMode === mode ? "checked" : ""}/><span>${icon(iconName, 15)}<strong>${label}</strong><small>${hint}</small></span></label>`).join("")}</div>${detail ? `<div class="holiday-year-scope-detail">${detail}</div>` : ""}</section>`;
}

function holidayEventYearScope(event) {
    return normalizeHolidayYearScope({
        YearMode: event?.ReminderYearMode ?? event?.reminder_year_mode ?? "all",
        YearStart: event?.ReminderYearStart ?? event?.reminder_year_start ?? state.calendarYear,
        YearCount: event?.ReminderYearCount ?? event?.reminder_year_count ?? 3,
        Years: event?.ReminderYears ?? event?.reminder_years ?? [],
    }, state.calendarYear);
}

function readHolidayYearScope(fallback = state.holidayEditor?.yearScope) {
    const mode = document.querySelector('[name="holidayYearMode"]:checked')?.value || fallback?.YearMode || "all";
    const base = normalizeHolidayYearScope(fallback || {}, state.calendarYear);
    if (mode === "only") return normalizeHolidayYearScope({YearMode: mode, YearStart: Number(document.querySelector("#holidayScopeOnlyYear")?.value || base.YearStart)}, state.calendarYear);
    if (mode === "future") return normalizeHolidayYearScope({YearMode: mode, YearStart: base.YearStart || new Date().getFullYear(), YearCount: Number(document.querySelector("#holidayScopeFutureCount")?.value || base.YearCount || 3)}, state.calendarYear);
    if (mode === "selected") return normalizeHolidayYearScope({YearMode: mode, Years: base.Years || []}, state.calendarYear);
    return normalizeHolidayYearScope({YearMode: "all"}, state.calendarYear);
}

function holidayRuleRow(rule, index) {
    const offset = Number(rule.OffsetDays ?? rule.offset_days ?? 0);
    const time = rule.TimeOfDay ?? rule.time_of_day ?? "10:00";
    const notify = Boolean(rule.Notify ?? rule.notify);
    const createTodo = Boolean(rule.CreateTodo ?? rule.create_todo);
    return `<div class="holiday-rule-row" data-holiday-rule-row>
      <select data-holiday-rule-offset aria-label="${t("holiday.offset", "相对日期")}">
        ${[[-7, "提前 7 天"], [-2, "提前 2 天"], [-1, "提前 1 天"], [0, "节日当天"], [1, "节日后 1 天"]].map(([value, label]) => `<option value="${value}" ${offset === value ? "selected" : ""}>${t(`holiday.offset_${value}`, label)}</option>`).join("")}
      </select>
      ${timePickerMarkup(time, index)}
      <label><input data-holiday-rule-notify type="checkbox" ${notify ? "checked" : ""}/> ${icon("bell", 13)} ${t("holiday.action_notify", "发送通知")}</label>
      <label><input data-holiday-rule-create type="checkbox" ${createTodo ? "checked" : ""}/> ${icon("note", 13)} ${t("holiday.action_create", "创建待办")}</label>
      <button class="icon-only" data-action="holiday-editor-remove" data-index="${index}" type="button" title="${t("todo.delete", "删除")}">${icon("close", 12)}</button>
    </div>`;
}

function timePickerMarkup(value, index) {
    const safe = escapeAttr(value || "10:00");
    const id = `holidayRuleTime-${index}`;
    return `<span class="schedule-control holiday-time-control"><input id="${id}" data-holiday-rule-time type="hidden" data-schedule-kind="time" data-empty-label="HH:mm" value="${safe}"/><button class="schedule-picker-trigger" data-solar-target="${id}" type="button"><span data-schedule-display>${safe}</span><span class="schedule-picker-icon" aria-hidden="true">${icon("clock", 13)}</span></button></span>`;
}

function readHolidayEditorRules() {
    return [...document.querySelectorAll("[data-holiday-rule-row]")].map((row) => ({
        OffsetDays: Number(row.querySelector("[data-holiday-rule-offset]")?.value || 0),
        TimeOfDay: row.querySelector("[data-holiday-rule-time]")?.value || "10:00",
        Notify: Boolean(row.querySelector("[data-holiday-rule-notify]")?.checked),
        CreateTodo: Boolean(row.querySelector("[data-holiday-rule-create]")?.checked),
        Enabled: true,
    }));
}

function captureHolidayEditorForm() {
    if (!state.holidayEditor) return;
    state.holidayEditor.rules = readHolidayEditorRules();
    state.holidayEditor.enabled = Boolean(document.querySelector("#holidayReminderEnabled")?.checked);
    state.holidayEditor.yearScope = readHolidayYearScope(state.holidayEditor.yearScope);
}

function holidayKindLabel(kind) {
    return {
        public_holiday: t("holiday.kind_public", "法定休假"),
        adjusted_workday: t("holiday.kind_workday", "调休上班"),
        traditional_festival: t("holiday.kind_lunar", "农历节日"),
        solar_term: t("holiday.kind_term", "节气"),
        solar_festival: t("holiday.kind_solar", "公历节日"),
    }[kind] || kind;
}

function holidayEventDetails() {
    if (!state.holidayDetailKey) return "";
    const event = holidayRawEvents().find((item) => holidayEventKey(item) === state.holidayDetailKey);
    if (!event) return "";
    const date = event.Date || event.date || "";
    const name = event.Name || event.name || "";
    const kind = event.Kind || event.kind || "";
    const lunar = event.Lunar || event.lunar || "";
    const rules = holidayEventRules(event);
    const seriesKey = holidayLocalSeriesKey(event);
    const daysOff = holidayRunLength(event, dedupeHolidayEvents(holidayRawEvents()));
    const weekday = date ? new Date(`${date}T12:00:00`).toLocaleDateString(langCode(), {weekday: "long"}) : "—";
    const dayType = (event.Workday ?? event.workday)
        ? t("holiday.workday", "调休工作日")
        : (event.Holiday ?? event.holiday) ? t("holiday.rest_day", "休息日") : t("holiday.observance", "纪念日");
    const series = state.holidaySeriesLoading
        ? `<span>${t("holiday.series_loading", "正在计算未来日期…")}</span>`
        : state.holidaySeries.length
            ? state.holidaySeries.map((item) => `<time datetime="${escapeAttr(item.Date || item.date)}">${escapeHtml(item.Date || item.date)}</time>`).join("")
            : `<span>${t("holiday.series_unavailable", "该类型不推测未来日期")}</span>`;
    const ruleList = rules.length
        ? `<ol class="holiday-detail-rules">${rules.map((rule) => {
            const offset = Number(rule.OffsetDays ?? rule.offset_days ?? 0);
            const dayText = offset === 0 ? t("holiday.on_day", "当天") : offset < 0
                ? t("holiday.days_before", "提前 {n} 天").replace("{n}", String(Math.abs(offset)))
                : t("holiday.days_after", "之后 {n} 天").replace("{n}", String(offset));
            const actions = [(rule.Notify ?? rule.notify) ? t("holiday.action_notify", "发送通知") : "", (rule.CreateTodo ?? rule.create_todo) ? t("holiday.action_todo", "创建待办") : ""].filter(Boolean).join(" + ");
            return `<li><span>${escapeHtml(`${dayText} ${rule.TimeOfDay ?? rule.time_of_day ?? "10:00"}`)}</span><strong>${escapeHtml(actions || t("holiday.no_action", "未选择动作"))}</strong></li>`;
        }).join("")}</ol>`
        : `<div class="holiday-detail-empty">${t("holiday.not_configured", "未提醒")}</div>`;
    return `<div class="holiday-detail-modal todo-detail-modal" role="presentation"><article class="holiday-detail-dialog entity-detail-dialog cute-detail-dialog" role="dialog" aria-modal="true">
      <header class="holiday-detail-head"><div><em>${escapeHtml(holidayKindLabel(kind))}</em><h3>${escapeHtml(name)}</h3><span>${escapeHtml(dayType)} · ${escapeHtml(weekday)}</span></div></header>
      <div class="holiday-detail-scroll"><div class="holiday-detail-grid"><div><span>${t("holiday.solar_date", "公历日期")}</span><strong>${escapeHtml(date || "—")}</strong></div><div><span>${t("holiday.lunar_date", "农历日期")}</span><strong>${escapeHtml(lunar || "—")}</strong></div><div><span>${t("holiday.days_off", "休假天数")}</span><strong>${daysOff ? t("holiday.days_count", "{n} 天").replace("{n}", String(daysOff)) : "—"}</strong></div><div><span>${t("holiday.year_scope.title", "适用年份")}</span><strong>${escapeHtml(holidayYearScopeSummary(event))}</strong></div></div>
      <section class="holiday-detail-section"><header><strong>${t("holiday.reminder_rules", "提醒规则")}</strong><span>${rules.length ? t("holiday.configured_times", "已设置 {n} 个时间").replace("{n}", String(rules.length)) : t("holiday.not_configured", "未提醒")}</span></header>${ruleList}</section>
      ${seriesKey ? `<section class="holiday-series holiday-detail-section"><strong>${t("holiday.next_dates", "未来五年日期")}</strong><div>${series}</div></section>` : ""}</div>
      <footer><button class="cancel-btn" data-action="holiday-detail-close" type="button">${t("window.close", "关闭")}</button><button class="outline-btn" data-action="holiday-config" data-key="${escapeAttr(holidayEventKey(event))}" type="button">${icon("settings", 12)} ${t("holiday.configure", "设置提醒")}</button></footer>
    </article></div>`;
}

function holidayOverviewList(events) {
    const groups = groupHolidayOverview(events);
    return `<div class="holiday-overview-list">${groups.map((item) => {
        const event = item.event;
        const enabled = Boolean(event.ReminderEnabled ?? event.reminder_enabled);
        const selected = state.holidaySelected.has(item.key);
        const hasFixedDate = Boolean(item.dateLabel);
        const date = hasFixedDate ? `<time datetime="${escapeAttr(item.date)}">${escapeHtml(item.dateLabel)}</time>` : "";
        const subtitle = item.kind === "traditional_festival" ? holidayKindLabel(item.kind) : (item.lunar || holidayKindLabel(item.kind));
        return `<article class="holiday-overview-card ${item.kind} ${hasFixedDate ? "" : "no-fixed-date"} ${enabled ? "reminder-enabled" : ""}" data-holiday-key="${escapeAttr(item.key)}"><label class="holiday-select"><input data-holiday-select="${escapeAttr(item.key)}" type="checkbox" ${selected ? "checked" : ""}/></label>${date}<div><strong>${escapeHtml(item.name)}</strong><span>${escapeHtml(subtitle)}</span></div>${item.daysOff ? `<em>${t("holiday.days_count", "{n} 天").replace("{n}", String(item.daysOff))}</em>` : `<em>${escapeHtml(holidayKindLabel(item.kind))}</em>`}<button class="holiday-open-btn" data-action="holiday-open" data-key="${escapeAttr(item.key)}" type="button">${t("holiday.details", "详情")}</button></article>`;
    }).join("")}</div>`;
}

function holidayEventCard(event) {
    const date = event.Date || event.date || "";
    const name = event.Name || event.name || "";
    const kind = event.Kind || event.kind || "";
    const lunar = event.Lunar || event.lunar || "";
    const eventKey = holidayEventKey(event);
    const enabled = Boolean(event.ReminderEnabled ?? event.reminder_enabled);
    const rules = holidayEventRules(event);
    const selected = state.holidaySelected.has(eventKey);
    const ruleSummary = enabled ? `${t("holiday.configured_times", "已设置 {n} 个时间").replace("{n}", String(rules.length))} · ${holidayYearScopeSummary(event)}` : t("holiday.not_configured", "未提醒");
    const year = state.holidayTab === "overview" ? "" : `<span>${escapeHtml(date.slice(0, 4))}</span>`;
    return `<article class="holiday-event ${kind} ${enabled ? "reminder-enabled" : ""}" data-holiday-key="${escapeAttr(eventKey)}">
      <label class="holiday-select"><input data-holiday-select="${escapeAttr(eventKey)}" type="checkbox" ${selected ? "checked" : ""}/></label>
      <time datetime="${escapeAttr(date)}"><strong>${escapeHtml(date.slice(5))}</strong>${year}</time>
      <div class="holiday-event-copy"><strong>${escapeHtml(name)}</strong><span>${escapeHtml(lunar)}</span><small>${escapeHtml(ruleSummary)}</small></div>
      <em>${escapeHtml(holidayKindLabel(kind))}</em>
      <span class="holiday-card-actions"><button class="holiday-open-btn" data-action="holiday-open" data-key="${escapeAttr(eventKey)}" type="button">${t("holiday.details", "详情")}</button><button class="holiday-config-btn ${enabled ? "enabled" : ""}" data-action="holiday-config" data-key="${escapeAttr(eventKey)}" type="button">${icon(enabled ? "bell" : "settings", 12)} ${t("holiday.configure", "设置")}</button></span>
    </article>`;
}

function holidayYearScopeSummary(event) {
    const scope = holidayEventYearScope(event);
    if (scope.YearMode === "only") return t("holiday.year_scope.summary_only", "仅 {year}").replace("{year}", String(scope.YearStart));
    if (scope.YearMode === "future") return t("holiday.year_scope.summary_future", "{start}—{end}").replace("{start}", String(scope.YearStart)).replace("{end}", String(scope.YearStart + scope.YearCount - 1));
    if (scope.YearMode === "selected") return scope.Years.join("、");
    return t("holiday.year_scope.summary_all", "每年");
}

function holidayEventList(events) {
    if (state.calendarLoading) return `<div class="holiday-loading">${t("holiday.loading", "正在计算农历与节气…")}</div>`;
    if (!events.length) return `<div class="empty-state holiday-empty">${icon("calendar", 34)}<strong>${state.holidaySearch ? t("holiday.search_empty", "没有匹配的节日") : t("holiday.empty", "当前视图没有日期")}</strong></div>`;
    if (state.holidayTab === "overview") return holidayOverviewList(events);
    return `<div class="holiday-event-list">${events.map(holidayEventCard).join("")}</div>`;
}

function currentListPage() {
    return Math.max(1, Number(state.pages[state.active]) || 1);
}

function paginationPageSizeControl(scope, current) {
    const label = t("pagination.per_page", "每页");
    const itemLabel = t("pagination.items", "项");
    const options = pageSizeOptions(scope).map((size) => `<option value="${size}" ${size === current ? "selected" : ""}>${size} ${itemLabel}</option>`).join("");
    return `<label class="pagination-size-control"><span>${label}</span><select data-page-size="${scope}" aria-label="${label}">${options}</select></label>`;
}

function cutePagination(page, showSinglePage = true, scope = "todo") {
    if (!page) return "";
    if (page.totalPages <= 1 && !showSinglePage) return "";
    const buttons = pageTokens(page.page, page.totalPages).map((token) => {
        if (typeof token !== "number") return `<span class="pagination-ellipsis" aria-hidden="true">•••</span>`;
        return `<button class="pagination-page ${token === page.page ? "active" : ""}" data-list-page="${token}" type="button" aria-current="${token === page.page ? "page" : "false"}">${token}</button>`;
    }).join("");
    return `<nav class="cute-pagination" aria-label="${t("pagination.label", "列表分页")}">
      <button class="pagination-step" data-list-page="${page.page - 1}" type="button" ${page.page <= 1 ? "disabled" : ""} title="${t("pagination.previous", "上一页")}">${icon("chevronLeft", 13)}</button>
      ${buttons}
      <button class="pagination-step" data-list-page="${page.page + 1}" type="button" ${page.page >= page.totalPages ? "disabled" : ""} title="${t("pagination.next", "下一页")}">${icon("chevronRight", 13)}</button>
      <span class="pagination-total">${t("pagination.total", "共 {n} 项").replace("{n}", String(page.total))}</span>
      ${paginationPageSizeControl(scope, page.pageSize)}
    </nav>`;
}

function recurringView() {
    if (!state.recurringTasks.length) {
        return `<section class="panel recurring-panel"><div class="empty-state recurring-empty">${icon("clock", 42)}<strong>${t("recurring.empty", "还没有循环任务")}</strong><span>${t("recurring.empty_hint", "设置循环点后，白芷笺会自动创建普通待办。")}</span></div></section>`;
    }
    const page = paginate(state.recurringTasks, currentListPage(), state.pageSizes.recurring);
    state.pages.recurring = page.page;
    const pagination = cutePagination(page, state.showSinglePagePagination, "recurring");
    return `<section class="panel recurring-panel paged-list ${pagination ? "has-pagination" : ""}"><div class="recurring-grid">${page.items.map(recurringCard).join("")}</div>${pagination}</section>`;
}

function recurringCard(item) {
    const id = Number(item.ID ?? item.id);
    const enabled = Boolean(item.Enabled ?? item.enabled);
    const title = item.Title ?? item.title ?? "";
    const detail = item.Detail ?? item.detail ?? "";
    const recurrence = item.Recurrence ?? item.recurrence ?? "daily";
    const next = item.NextRunAt ?? item.next_run_at;
    const occurrences = Number(item.Occurrences ?? item.occurrences ?? 0);
    const nextText = next
        ? t("recurring.next", "下次：{time}").replace("{time}", fmtDate(next, Boolean(item.AllDay ?? item.all_day), langCode()))
        : t("recurring.ended", "循环已结束");
    return `<article class="recurring-card ${enabled ? "enabled" : "disabled"}" data-recurring-id="${id}">
      <header><div><span class="recurring-kicker">${escapeHtml(repeatLabel(recurrence))}</span><h3 class="markdown-inline">${renderMarkdownInline(title)}</h3></div><button class="switch ${enabled ? "on" : ""}" data-recurring-toggle="${id}" type="button" aria-pressed="${enabled}"><span></span></button></header>
      ${detail ? `<div class="recurring-detail markdown-block markdown-compact">${renderMarkdownBlock(detail)}</div>` : ""}
      <div class="recurring-schedule"><span>${icon("calendar", 13)} ${escapeHtml(nextText)}</span><span>${escapeHtml(t("recurring.generated_count", "已生成 {n} 次").replace("{n}", String(occurrences)))}</span></div>
      <footer><button class="todo-tool-link" data-action="edit-recurring" data-id="${id}" type="button">${t("todo.edit", "编辑")}</button><button class="todo-tool-link danger" data-action="delete-recurring" data-id="${id}" type="button">${t("todo.delete", "删除")}</button></footer>
    </article>`;
}

function detailLayers() {
    return `${holidayEventDetails()}${recurringDetailModal()}`;
}

function recurringDetailModal() {
    const item = state.recurringTasks.find((entry) => Number(entry.ID ?? entry.id) === Number(state.recurringDetailID));
    if (!item) return "";
    const id = Number(item.ID ?? item.id);
    const title = item.Title ?? item.title ?? "";
    const detail = String(item.Detail ?? item.detail ?? "").trim();
    const enabled = Boolean(item.Enabled ?? item.enabled);
    const recurrence = item.Recurrence ?? item.recurrence ?? "daily";
    const occurrences = Number(item.Occurrences ?? item.occurrences ?? 0);
    const reminders = normalizeReminderRules(item);
    const range = recurringTaskRangeText(item);
    const endRule = recurringEndText(item);
    const preview = state.recurringPreviewLoading
        ? `<div class="recurring-preview-empty">${t("recurring.preview_loading", "正在计算后续任务时间…")}</div>`
        : state.recurringPreview.length
            ? `<ol class="recurring-preview-list">${state.recurringPreview.map((entry, index) => {
                const runAt = entry.RunAt ?? entry.run_at;
                const startAt = entry.StartAt ?? entry.start_at;
                const endAt = entry.EndAt ?? entry.end_at;
                const taskRange = startAt && endAt ? `${fmtDate(startAt, Boolean(item.AllDay ?? item.all_day), langCode())} — ${fmtDate(endAt, Boolean(item.AllDay ?? item.all_day), langCode())}` : startAt ? fmtDate(startAt, Boolean(item.AllDay ?? item.all_day), langCode()) : endAt ? fmtDate(endAt, Boolean(item.AllDay ?? item.all_day), langCode()) : t("todo.no_date", "未设置日期");
                return `<li><span class="recurring-preview-index">${index + 1}</span><div><strong>${escapeHtml(taskRange)}</strong><small>${t("recurring.preview_created_at", "创建时间：{time}").replace("{time}", escapeHtml(fmtDate(runAt, false, langCode())))}</small></div></li>`;
            }).join("")}</ol>`
            : `<div class="recurring-preview-empty">${t("recurring.preview_empty", "当前规则没有更多待生成任务")}</div>`;
    return `<div class="recurring-detail-modal todo-detail-modal" role="presentation"><article class="recurring-detail-dialog entity-detail-dialog cute-detail-dialog" role="dialog" aria-modal="true">
      <header><div><span class="recurring-kicker">${escapeHtml(repeatLabel(recurrence))}</span><h2 class="markdown-inline">${renderMarkdownInline(title)}</h2><p>${enabled ? t("recurring.preview_enabled", "已启用，等待下一循环点") : t("recurring.preview_disabled", "当前已停用")}</p></div></header>
      <div class="recurring-detail-scroll">
        <div class="recurring-fact-grid"><div><span>${t("recurring.frequency", "频率")}</span><strong>${escapeHtml(repeatLabel(recurrence))}</strong></div><div><span>${t("recurring.point.title", "循环点")}</span><strong>${escapeHtml(recurringPointText(item))}</strong></div><div><span>${t("recurring.task_range", "生成任务相对时段")}</span><strong>${escapeHtml(range)}</strong></div><div><span>${t("recurring.effective_range", "循环有效期")}</span><strong>${escapeHtml(endRule)}</strong></div><div><span>${t("recurring.generated", "已生成")}</span><strong>${occurrences}${t("recurring.times", "次")}</strong></div><div><span>${t("holiday.reminder_rules", "提醒规则")}</span><strong>${reminders.length}${t("todo.unit.items", "项")}</strong></div></div>
        ${detail ? `<section class="recurring-detail-note"><strong>${t("editor.detail", "备注")}</strong><div class="markdown-block">${renderMarkdownBlock(detail)}</div></section>` : ""}
        <section class="recurring-preview-section"><header><strong>${t("recurring.preview_title", "后续任务时间")}</strong><span>${t("recurring.preview_hint", "预览不会创建待办，也不会改变循环次数")}</span></header>${preview}</section>
      </div>
      <footer><button class="cancel-btn" data-action="recurring-detail-close" type="button">${t("window.close", "关闭")}</button><button class="outline-btn" data-action="edit-recurring" data-id="${id}" type="button">${icon("edit", 12)} ${t("todo.edit", "编辑")}</button></footer>
    </article></div>`;
}

function recurringPointText(item) {
    const recurrence = String(item.Recurrence ?? item.recurrence ?? "daily");
    const unit = recurrence.startsWith("custom:") ? recurrence.split(":")[1] : ({daily: "day", weekly: "week", monthly: "month", yearly: "year"}[recurrence] || "day");
    const time = item.RunTime ?? item.run_time ?? "00:00";
    if (unit === "week") return `${t(`recurring.weekday.${Number(item.RunWeekday ?? item.run_weekday ?? 1)}`, "")} ${time}`.trim();
    if (unit === "month") return `${t("recurring.point.day", "日期")} ${Number(item.RunDay ?? item.run_day ?? 1)} · ${time}`;
    if (unit === "year") return `${Number(item.RunMonth ?? item.run_month ?? 1)}${t("holiday.month_unit", "月")}${Number(item.RunDay ?? item.run_day ?? 1)}${t("recurring.point.day_suffix", "日")} · ${time}`;
    return time;
}

function recurringEndText(item) {
    const start = item.EffectiveStartAt ?? item.effective_start_at;
    const end = item.EffectiveEndAt ?? item.effective_end_at;
    const count = Number(item.MaxOccurrences ?? item.max_occurrences ?? 0);
    const parts = [];
    if (start && end) parts.push(`${fmtDate(start, false, langCode())} — ${fmtDate(end, false, langCode())}`);
    else if (start) parts.push(`${t("editor.start_time", "开始")} ${fmtDate(start, false, langCode())}`);
    else if (end) parts.push(`${t("editor.end_time", "结束")} ${fmtDate(end, false, langCode())}`);
    if (count > 0) parts.push(`${t("recurring.end_count", "最多生成")} ${count}${t("recurring.times", "次")}`);
    return parts.join(" · ") || t("recurring.end_never", "永久有效");
}

function recurringTaskRangeText(item) {
    const start = item.TaskStartOffsetMins ?? item.task_start_offset_mins;
    const end = item.TaskEndOffsetMins ?? item.task_end_offset_mins;
    const text = (value) => {
        if (value === null || value === undefined || value === "") return "";
        const total = Math.abs(Number(value) || 0);
        const days = Math.floor(total / 1440);
        const hours = Math.floor((total % 1440) / 60);
        const minutes = total % 60;
        const amount = [days ? `${days}天` : "", hours ? `${hours}小时` : "", minutes || (!days && !hours) ? `${minutes}分钟` : ""].filter(Boolean).join("");
        return `${Number(value) < 0 ? t("recurring.offset_before", "创建前") : t("recurring.offset_after", "创建后")}${amount}`;
    };
    const startText = text(start);
    const endText = text(end);
    if (startText && endText) return `${startText} — ${endText}`;
    return startText || endText || t("todo.no_date", "不设置任务时段");
}

function settingValue(source, pascalKey, snakeKey, fallback) {
    const value = source?.[pascalKey] ?? source?.[snakeKey];
    return value === undefined || value === null || value === "" ? fallback : value;
}

function bindEvents() {
    bindSchedulePickers(document, {t});
    bindSidebarResize();
    document.querySelectorAll("[data-main-window]").forEach((btn) => {
        btn.addEventListener("click", handleMainWindowAction);
        btn.addEventListener("shirashi-direct-click", handleMainWindowAction);
    });
    document.querySelectorAll("[data-nav]").forEach((btn) => btn.addEventListener("click", async () => {
        state.active = btn.dataset.nav;
        render();
        if (state.active === "holidays") await loadHolidays();
    }));
    document.querySelector("#todoSearch")?.addEventListener("input", (event) => {
        state.search = event.currentTarget.value || "";
        state.pages[state.active] = 1;
        render({preserveScroll: true, focusSearch: true});
    });
    document.querySelectorAll("[data-theme]").forEach((btn) => btn.addEventListener("click", () => {
        state.themeId = btn.dataset.theme;
        setThemeId(state.themeId);
        render({preserveScroll: true});
    }));
    document.querySelectorAll("[data-holiday-subscription]").forEach((btn) => btn.addEventListener("click", async () => {
        const key = btn.dataset.holidaySubscription;
        await call("SetHolidaySubscription", key, !btn.classList.contains("on"));
        await loadHolidays({preserveScroll: true});
    }));
    document.querySelectorAll("[data-theme-alpha]").forEach((input) => input.addEventListener("input", () => {
        const output = document.querySelector(`[data-theme-alpha-value="${input.dataset.themeAlpha}"]`);
        if (output) output.textContent = `${input.value}%`;
    }));
    document.querySelectorAll("[data-holiday-tab]").forEach((btn) => btn.addEventListener("click", async () => {
        state.holidayTab = btn.dataset.holidayTab;
        state.holidayDetailKey = "";
        state.holidaySeries = [];
        await loadHolidays({preserveScroll: true});
    }));
    document.querySelectorAll("[data-holiday-date-step]").forEach((button) => button.addEventListener("click", async () => {
        await setHolidayDate(shiftHolidayDate(state.holidayDate, state.holidayTab, Number(button.dataset.holidayDateStep || 0)));
    }));
    document.querySelector("#holidayYearInput")?.addEventListener("change", async (event) => setHolidayYear(event.currentTarget.value));
    document.querySelector("#holidayYearInput")?.addEventListener("keydown", async (event) => {
        if (event.key === "Enter") {
            event.preventDefault();
            await setHolidayYear(event.currentTarget.value);
        }
    });
    document.querySelector("#holidayMonthYear")?.addEventListener("change", async (event) => setHolidayMonth(event.currentTarget.value, document.querySelector("#holidayMonthInput")?.value));
    document.querySelector("#holidayMonthInput")?.addEventListener("change", async (event) => setHolidayMonth(document.querySelector("#holidayMonthYear")?.value, event.currentTarget.value));
    document.querySelector("[data-holiday-anchor-date]")?.addEventListener("change", async (event) => setHolidayDate(event.currentTarget.value));
    document.querySelectorAll('[name="holidayYearMode"]').forEach((input) => input.addEventListener("change", () => {
        state.holidayEditor.rules = readHolidayEditorRules();
        state.holidayEditor.enabled = Boolean(document.querySelector("#holidayReminderEnabled")?.checked);
        const mode = input.value;
        const currentYear = new Date().getFullYear();
        state.holidayEditor.yearScope = mode === "selected"
            ? {YearMode: mode, Years: [currentYear]}
            : mode === "future"
                ? {YearMode: mode, YearStart: currentYear, YearCount: 3, Years: []}
                : mode === "only"
                    ? {YearMode: mode, YearStart: state.calendarYear, YearCount: 0, Years: []}
                    : {YearMode: "all", YearStart: 0, YearCount: 0, Years: []};
        render({preserveScroll: true});
    }));
    document.querySelector("#holidaySearch")?.addEventListener("input", (event) => {
        state.holidaySearch = event.currentTarget.value || "";
        render({preserveScroll: true, focusHolidaySearch: true});
    });
    document.querySelectorAll("[data-holiday-select]").forEach((input) => input.addEventListener("change", () => {
        toggleHolidaySelection(state.holidaySelected, input.dataset.holidaySelect, input.checked);
        render({preserveScroll: true});
    }));
    document.querySelectorAll("[data-recurring-toggle]").forEach((btn) => btn.addEventListener("click", async () => {
        const id = Number(btn.dataset.recurringToggle || 0);
        await call("SetRecurringTaskEnabled", id, !btn.classList.contains("on"));
        await load({preserveScroll: true});
    }));
    document.querySelectorAll("[data-list-page]").forEach((button) => button.addEventListener("click", () => {
        if (button.disabled) return;
        state.pages[state.active] = Math.max(1, Number(button.dataset.listPage) || 1);
        render();
    }));
    document.querySelectorAll("[data-page-size]").forEach((select) => select.addEventListener("change", () => {
        const scope = select.dataset.pageSize === "recurring" ? "recurring" : "todo";
        const next = normalizePageSize(scope, select.value);
        if (state.pageSizes[scope] === next) return;
        state.pageSizes[scope] = next;
        if (scope === "recurring") state.pages.recurring = 1;
        else ["all", "today", "upcoming", "done"].forEach((key) => { state.pages[key] = 1; });
        writePaginationPageSizes();
        render();
    }));
    document.querySelectorAll("[data-action]").forEach((el) => el.addEventListener("click", handleAction));
    document.querySelectorAll(".todo-card, .todo-sub-row").forEach((el) => {
        el.addEventListener("dblclick", handleTodoDblClick);
        el.addEventListener("contextmenu", openTodoContextMenuFromEvent);
        el.addEventListener("dragstart", handleTodoDragStart);
        el.addEventListener("dragend", handleTodoDragEnd);
    });
    document.querySelectorAll(".todo-card.todo-parent").forEach((el) => {
        el.addEventListener("dragover", handleTodoDragOver);
        el.addEventListener("dragleave", handleTodoDragLeave);
        el.addEventListener("drop", handleTodoDrop);
    });
    const listDropZone = document.querySelector(".scroll-area:has(.todo-list)");
    if (listDropZone) {
        listDropZone.addEventListener("dragover", handleTodoListDragOver);
        listDropZone.addEventListener("dragleave", handleTodoListDragLeave);
        listDropZone.addEventListener("drop", handleTodoListDrop);
    }
    document.querySelectorAll(".recurring-card").forEach((card) => card.addEventListener("dblclick", (event) => {
        if (event.target.closest("button,a,input,select,textarea,[data-action]")) return;
        openRecurringDetail(Number(card.dataset.recurringId || 0)).catch(() => {});
    }));
    document.querySelectorAll("[data-holiday-key]").forEach((card) => card.addEventListener("dblclick", (event) => {
        if (event.target.closest("button,a,input,select,textarea,label,[data-action]")) return;
        openHolidayDetail(card.dataset.holidayKey || "").catch(() => {});
    }));
    document.querySelector(".content")?.addEventListener("contextmenu", openTodoListContextMenuFromEvent);
    bindNestedScrollHandoff(document, ".todo-sublist-scroll", ".scroll-area");
    document.querySelectorAll(".holiday-detail-modal,.recurring-detail-modal").forEach((layer) => layer.addEventListener("click", (event) => {
        if (event.target !== layer) return;
        state.holidayDetailKey = "";
        state.holidaySeries = [];
        state.recurringDetailID = 0;
        state.recurringPreview = [];
        render({preserveScroll: true});
    }));
    document.querySelector(".titlebar")?.addEventListener("dblclick", (event) => {
        if (event.target.closest("button")) return;
        toggleMainMaximise();
    });
}

async function handleMainWindowAction(event) {
    event.preventDefault?.();
    const action = event.currentTarget.dataset.mainWindow;
    if (action === "minimise") await call("MinimiseMain");
    if (action === "maximise") await toggleMainMaximise();
    if (action === "close") {
        let result = "ask";
        try {
            result = await call("HandleMainClose");
        } catch (err) {
            showToast(t("app.action_failed", "Action failed"));
            return;
        }
        if (result === "ask") showCloseChoice();
    }
}

function renderBoot(message = t("app.loading", "Loading…")) {
    applyStoredTheme();
    document.querySelector("#app").innerHTML = `
    <section class="window main-window boot-window window-capture-target" data-window-capture-target role="main">
      ${titlebar()}
      <div class="boot-state">
        <div class="boot-mark">${mascotIcon(34)}</div>
        <strong>${escapeHtml(message)}</strong>
      </div>
    </section>
  `;
    bindBootControls();
}

function renderBootError(err) {
    applyStoredTheme();
    const message = err?.message || String(err || "Unknown error");
    call("LogWebError", "main", `boot load failed: ${message}`, err?.stack || "").catch(() => {
    });
    document.querySelector("#app").innerHTML = `
    <section class="window main-window boot-window window-capture-target" data-window-capture-target role="main">
      ${titlebar()}
      <div class="boot-state error">
        <div class="boot-mark">${icon("warn", 34)}</div>
        <strong>${t("app.load_failed", "Load failed")}</strong>
        <span>${escapeHtml(message)}</span>
        <button class="outline-btn" data-boot-retry data-no-activate="true">${t("app.retry", "Retry")}</button>
      </div>
    </section>
  `;
    bindBootControls();
    const retry = (event) => {
        event?.preventDefault?.();
        event?.stopPropagation?.();
        call("LogWebError", "main", "boot retry clicked", "").catch(() => {
        });
        location.reload();
    };
    const retryButton = document.querySelector("[data-boot-retry]");
    retryButton?.addEventListener("pointerdown", retry, true);
    retryButton?.addEventListener("click", retry);
}

function bindBootControls() {
    document.querySelectorAll("[data-main-window]").forEach((btn) => {
        btn.addEventListener("click", handleMainWindowAction);
        btn.addEventListener("shirashi-direct-click", handleMainWindowAction);
    });
}

async function toggleMainMaximise() {
    const maximized = await call("ToggleMaximiseMain");
    syncMainMaximized(Boolean(maximized));
    await call("RefreshWindowHitArea", "main");
}

function syncMainMaximized(maximized) {
    state.mainMaximized = Boolean(maximized);
    document.querySelector(".main-window")?.classList.toggle("maximized", state.mainMaximized);
}

function showCloseChoice() {
    const remembered = Boolean(state.settings?.CloseRemember || state.settings?.close_remember);
    const action = settingValue(state.settings, "CloseAction", "close_action", "ask");
    if (remembered && action === "tray") {
        call("HideMain");
        return;
    }
    if (remembered && action === "quit") {
        call("QuitApp");
        return;
    }
    if (document.querySelector(".close-choice")) return;
    const layer = document.createElement("div");
    layer.className = "close-choice";
    layer.innerHTML = `
    <article class="confirm-dialog confirm-window-card close-dialog" role="dialog" aria-modal="true" aria-labelledby="closeChoiceTitle" aria-describedby="closeChoiceMessage">
      <header class="confirm-dialog-head">
        <span class="confirm-dialog-icon">${icon("warn", 19)}</span>
        <strong id="closeChoiceTitle">${t("close.title", "Close Shirashi?")}</strong>
      </header>
      <p id="closeChoiceMessage">${t("close.message", "Exit the app, or minimise it to the tray and keep receiving reminders.")}</p>
      <label class="remember-choice confirm-remember-choice"><input class="check-input" type="checkbox" id="rememberCloseChoice"/>${t("close.remember", "Remember my choice")}</label>
      <footer class="confirm-dialog-actions close-dialog-actions">
        <button class="confirm-action secondary" data-close-choice="cancel" type="button">${t("settings.cancel", "Cancel")}</button>
        <button class="confirm-action secondary" data-close-choice="tray" data-skip-activate="true" type="button">${icon("minimize", 13)} ${t("close.tray", "Minimise to tray")}</button>
        <button class="confirm-action danger" data-close-choice="quit" data-skip-activate="true" type="button">${icon("close", 13)} ${t("close.quit", "Exit app")}</button>
      </footer>
    </article>
  `;
    (document.querySelector(".main-window") || document.body).appendChild(layer);
    const choose = async (nextAction) => {
        const remember = Boolean(layer.querySelector("#rememberCloseChoice")?.checked);
        layer.remove();
        try {
            state.settings = await call("ApplyMainCloseChoice", nextAction, remember);
        } catch (err) {
            if (nextAction === "tray") await call("HideMain");
            if (nextAction === "quit") await call("QuitApp");
        }
    };
    layer.querySelector("[data-close-choice='cancel']").addEventListener("click", () => layer.remove());
    layer.querySelector("[data-close-choice='tray']").addEventListener("click", () => choose("tray"));
    layer.querySelector("[data-close-choice='quit']").addEventListener("click", () => choose("quit"));
    layer.addEventListener("click", (event) => {
        if (event.target === layer) layer.remove();
    });
    layer.querySelector("[data-close-choice='cancel']")?.focus();
}

async function handleAction(event) {
    const action = event.currentTarget.dataset.action;
    const id = Number(event.currentTarget.dataset.id || 0);
    if (action === "toggle-sidebar") {
        state.sidebarCollapsed = !state.sidebarCollapsed;
        Object.assign(state, writeSidebarLayout({width: state.sidebarWidth, collapsed: state.sidebarCollapsed}));
        render({preserveScroll: true});
        return;
    }
    if (action === "new") await call("OpenEditor", 0, 0);
    if (action === "recurring-detail-close") {
        state.recurringDetailID = 0;
        state.recurringPreview = [];
        render({preserveScroll: true});
        return;
    }
    if (action === "todo-menu") {
        const rect = event.currentTarget.getBoundingClientRect();
        openTodoContextMenu(id, rect.right, rect.bottom, event.currentTarget.dataset.hasChildren === "1");
        return;
    }
    if (action === "quote-close") {
        dismissQuoteForToday();
        render({preserveScroll: true});
        return;
    }
    if (action === "new-recurring") await call("OpenRecurringEditor", 0);
    if (action === "edit-recurring") {
        state.recurringDetailID = 0;
        state.recurringPreview = [];
        await call("OpenRecurringEditor", id);
    }
    if (action === "recurring-source") focusRecurringById(id);
    if (action === "holiday-source") {
        await focusHolidayByKey(event.currentTarget.dataset.key, event.currentTarget.dataset.date);
        return;
    }
    if (action === "holiday-toggle-sources") {
        state.holidaySourcesExpanded = !state.holidaySourcesExpanded;
        render({preserveScroll: true});
        return;
    }
    if (action === "holiday-open") {
        await openHolidayDetail(event.currentTarget.dataset.key || "");
        return;
    }
    if (action === "holiday-detail-close") {
        state.holidayDetailKey = "";
        state.holidaySeries = [];
        render({preserveScroll: true});
        return;
    }
    if (action === "holiday-select-all") {
        const keys = [...new Set(holidayVisibleEvents().map(holidayEventKey).filter(Boolean))];
        const shouldSelect = keys.some((key) => !state.holidaySelected.has(key));
        state.holidaySelected = shouldSelect ? new Set(keys) : new Set();
        render({preserveScroll: true});
        return;
    }
    if (action === "holiday-config") {
        const key = event.currentTarget.dataset.key;
        const item = holidayRawEvents().find((entry) => holidayEventKey(entry) === key);
        if (!item) return;
        state.holidayEditor = {
            eventKeys: [key],
            label: item.Name ?? item.name ?? key,
            enabled: Boolean(item.ReminderEnabled ?? item.reminder_enabled),
            rules: holidayEventRules(item).length ? holidayEventRules(item).map((rule) => ({...rule})) : [defaultHolidayRule()],
            yearScope: holidayEventYearScope(item),
        };
        state.holidayDetailKey = "";
        state.holidaySeries = [];
        render({preserveScroll: true});
        return;
    }
    if (action === "holiday-batch-config") {
        const keys = [...state.holidaySelected];
        if (!keys.length) return;
        state.holidayEditor = {
            eventKeys: keys,
            label: t("holiday.batch_title", "批量设置 {n} 个节日").replace("{n}", String(keys.length)),
            enabled: true,
            rules: [defaultHolidayRule()],
            yearScope: {YearMode: "all", YearStart: 0, YearCount: 0, Years: []},
        };
        render({preserveScroll: true});
        return;
    }
    if (action === "holiday-batch-disable") {
        const events = holidayRawEvents();
        const settings = [...state.holidaySelected].map((key) => {
            const item = events.find((entry) => holidayEventKey(entry) === key);
            return buildHolidaySettings([key], false, holidayEventRules(item).length ? holidayEventRules(item) : [defaultHolidayRule()], holidayEventYearScope(item))[0];
        });
        if (settings.length) await call("SaveHolidayReminderSettings", settings);
        state.holidaySelected.clear();
        await loadHolidays({preserveScroll: true});
        return;
    }
    if (action === "holiday-editor-cancel") {
        state.holidayEditor = null;
        render({preserveScroll: true});
        return;
    }
    if (action === "holiday-editor-add") {
        captureHolidayEditorForm();
        state.holidayEditor.rules = [...state.holidayEditor.rules, defaultHolidayRule()];
        render({preserveScroll: true});
        return;
    }
    if (action === "holiday-editor-remove") {
        captureHolidayEditorForm();
        const rules = [...state.holidayEditor.rules];
        rules.splice(Number(event.currentTarget.dataset.index || 0), 1);
        state.holidayEditor.rules = rules.length ? rules : [defaultHolidayRule()];
        render({preserveScroll: true});
        return;
    }
    if (action === "holiday-year-toggle") {
        captureHolidayEditorForm();
        const year = Number(event.currentTarget.dataset.year);
        const years = new Set(state.holidayEditor.yearScope?.Years || []);
        if (years.has(year)) years.delete(year);
        else years.add(year);
        if (!years.size) years.add(new Date().getFullYear());
        state.holidayEditor.yearScope = normalizeHolidayYearScope({YearMode: "selected", Years: [...years]}, state.calendarYear);
        render({preserveScroll: true});
        return;
    }
    if (action === "holiday-year-add") {
        captureHolidayEditorForm();
        const year = Number(document.querySelector("#holidayScopeCustomYear")?.value);
        if (!Number.isInteger(year) || year < 1900 || year > 2100) return;
        const years = new Set(state.holidayEditor.yearScope?.Years || []);
        years.add(year);
        state.holidayEditor.yearScope = normalizeHolidayYearScope({YearMode: "selected", Years: [...years]}, state.calendarYear);
        render({preserveScroll: true});
        return;
    }
    if (action === "holiday-editor-save") {
        try {
            captureHolidayEditorForm();
            const settings = buildHolidaySettings(
                state.holidayEditor.eventKeys,
                state.holidayEditor.enabled,
                state.holidayEditor.rules,
                state.holidayEditor.yearScope,
            );
            await call("SaveHolidayReminderSettings", settings);
            state.holidayEditor = null;
            state.holidaySelected.clear();
            showToast(t("holiday.saved", "节日提醒设置已保存"));
            await loadHolidays({preserveScroll: true});
        } catch (error) {
            showToast(t("dialog.error", "错误"), error?.message || String(error), "warn");
        }
        return;
    }
    if (action === "add-sub") await call("OpenEditor", 0, id);
    if (action === "open-themes") {
        state.active = "themes";
        render();
    }
    if (action === "open-float") {
        state.floatVisible = await call("ToggleFloatingMode");
        render({preserveScroll: true});
    }
    if (action === "open-settings-window") await call("OpenSettings");
    if (action === "toggle-subs") {
        if (state.expandedParents.has(id)) state.expandedParents.delete(id);
        else state.expandedParents.add(id);
        persistCardExpansion();
        render({preserveScroll: true});
        return;
    }
    if (action === "toggle-detail") {
        if (state.expandedDetails.has(id)) state.expandedDetails.delete(id);
        else state.expandedDetails.add(id);
        persistCardExpansion();
        render({preserveScroll: true});
        return;
    }
    if (action === "toggle") {
        const todo = findTodoById(id);
        const wasDone = Boolean(todo?.Done ?? todo?.done);
        try {
            if (!wasDone) {
                const ok = await call("ConfirmCompleteTodo", id);
                if (!ok) return;
            } else {
                await call("ToggleDone", id, false);
            }
            const card = document.querySelector(`[data-todo-id="${id}"]`);
            if (card) {
                card.classList.add("cute-pop-active");
                setTimeout(() => card.classList.remove("cute-pop-active"), 300);
            }
            showToast(
                wasDone ? t("todo.restore_toast", "任务已恢复") : t("todo.done_toast", "任务完成了！"),
                wasDone ? t("todo.restore_hint", "白芷帮你把它重新放回了待办列表。") : t("todo.done_hint", "白芷给你送出了一朵小红花！加油哦~"),
                wasDone ? "leaf" : "sparkles",
            );
        } catch (err) {
            console.error("toggle todo failed", err);
            showToast(t("dialog.error", "错误"), err?.message || "Toggle failed", "warn");
        } finally {
            await load({preserveScroll: true});
        }
    }
    if (action === "edit") await call("OpenEditor", id, 0);
    if (action === "sticky") await call("OpenTodoSticky", id);
    if (action === "delete") {
        const todo = findTodoById(id);
        const hasChildren = event.currentTarget.dataset.hasChildren === "1";
        const message = todoDeleteConfirmMessage(t, todo?.Title ?? todo?.title ?? "", hasChildren);
        const ok = await showConfirm(t("todo.delete_title", "Delete todo?"), message);
        if (ok) {
            await call("DeleteTodo", id);
            showToast(t("todo.delete_toast", "任务已移去"), t("todo.delete_hint", "该待办已被静静地移出本地数据库。"), "trash");
            await load();
        }
    }
    if (action === "delete-recurring") {
        const item = state.recurringTasks.find((entry) => Number(entry.ID ?? entry.id) === id);
        const message = t("recurring.delete_message", "确认删除循环任务「{name}」？已经生成的普通待办会保留。").replace("{name}", item?.Title ?? item?.title ?? "");
        if (await showConfirm(t("recurring.delete_title", "删除循环任务？"), message)) {
            await call("DeleteRecurringTask", id);
            await load({preserveScroll: true});
        }
    }
    if (action === "export") await call("ExportBackup");
    if (action === "import") await call("ImportBackup").then(applyState);
    if (action === "custom-theme") {
        state.customThemeEditor = {id: ""};
        render({preserveScroll: true});
    }
    if (action === "custom-theme-edit") {
        const item = readCustomThemes().find((theme) => theme.id === event.currentTarget.dataset.themeId);
        if (item) {
            state.customThemeEditor = {...item};
            render({preserveScroll: true});
        }
    }
    if (action === "custom-theme-cancel") {
        state.customThemeEditor = null;
        render({preserveScroll: true});
    }
    if (action === "custom-theme-save") {
        const saved = saveCustomTheme({
            id: document.querySelector("#customThemeID")?.value || "",
            name: document.querySelector("#customThemeName")?.value || "",
            accent: withColorAlpha(document.querySelector("#customThemeAccent")?.value, document.querySelector("#customThemeAccentAlpha")?.value),
            bg: withColorAlpha(document.querySelector("#customThemeBG")?.value, document.querySelector("#customThemeBGAlpha")?.value),
            text: withColorAlpha(document.querySelector("#customThemeText")?.value, document.querySelector("#customThemeTextAlpha")?.value),
            urgent: withColorAlpha(document.querySelector("#customThemeUrgent")?.value, document.querySelector("#customThemeUrgentAlpha")?.value),
            dark: Boolean(document.querySelector("#customThemeDark")?.checked),
        });
        state.customThemeEditor = null;
        state.themeId = saved.id;
        setThemeId(saved.id);
        render({preserveScroll: true});
    }
    if (action === "custom-theme-delete") {
        const themeID = event.currentTarget.dataset.themeId;
        const item = readCustomThemes().find((theme) => theme.id === themeID);
        if (item && await showConfirm(t("theme.delete_title", "删除自定义主题？"), t("theme.delete_message", "确认删除主题「{name}」？").replace("{name}", item.name))) {
            deleteCustomTheme(themeID);
            if (state.themeId === themeID) setThemeId("sakura");
            render({preserveScroll: true});
        }
    }
}

function openTodoContextMenuFromEvent(event) {
    event.preventDefault();
    event.stopPropagation();
    const id = Number(event.currentTarget.dataset.todoId || 0);
    const todo = findTodoById(id);
    if (!todo) return;
    openTodoContextMenu(id, event.clientX, event.clientY, childrenOf(todo).length > 0);
}

function persistCardExpansion() {
    writeCardExpansion(MAIN_EXPANSION_SCOPE, {subtasks: state.expandedParents, details: state.expandedDetails});
}

async function openRecurringDetail(id) {
    if (!state.recurringTasks.some((item) => Number(item.ID ?? item.id) === Number(id))) return;
    state.recurringDetailID = Number(id);
    state.recurringPreview = [];
    state.recurringPreviewLoading = true;
    render({preserveScroll: true});
    try {
        const preview = await callWithTimeout("PreviewRecurringTask", 6000, Number(id), 5);
        if (state.recurringDetailID === Number(id)) state.recurringPreview = Array.isArray(preview) ? preview : [];
    } catch (error) {
        console.error("load recurring preview failed", error);
    } finally {
        if (state.recurringDetailID === Number(id)) {
            state.recurringPreviewLoading = false;
            render({preserveScroll: true});
        }
    }
}

async function openHolidayDetail(key) {
    const event = holidayRawEvents().find((item) => holidayEventKey(item) === String(key));
    if (!event) return;
    const seriesKey = holidayLocalSeriesKey(event);
    state.holidayDetailKey = String(key);
    state.holidaySeries = [];
    state.holidaySeriesLoading = Boolean(seriesKey);
    render({preserveScroll: true});
    if (!seriesKey) return;
    try {
        const startYear = Math.max(state.calendarYear, new Date().getFullYear());
        const series = await callWithTimeout("HolidaySeries", 8000, seriesKey, startYear, 5);
        if (state.holidayDetailKey === String(key)) state.holidaySeries = Array.isArray(series) ? series : [];
    } catch (error) {
        console.error("load holiday series failed", error);
    } finally {
        if (state.holidayDetailKey === String(key)) {
            state.holidaySeriesLoading = false;
            render({preserveScroll: true});
        }
    }
}

function openTodoListContextMenuFromEvent(event) {
    const todoList = ["all", "today", "upcoming", "done"].includes(state.active);
    const recurringList = state.active === "recurring";
    if (!todoList && !recurringList) return;
    if (event.target.closest(".todo-card,.todo-sub-row,button,a,input,select,textarea")) return;
    event.preventDefault();
    event.stopPropagation();
    document.querySelector(".todo-context-menu")?.remove();
    const menu = document.createElement("div");
    menu.className = "todo-context-menu todo-list-context-menu";
    menu.setAttribute("role", "menu");
    const page = recurringList
        ? paginate(state.recurringTasks, currentListPage(), state.pageSizes.recurring)
        : paginate(filteredRootTodos(), currentListPage(), state.pageSizes.todo);
    const paginationAction = page.total > 0 && page.totalPages <= 1
        ? `<button data-list-context-action="${state.showSinglePagePagination ? "hide-single-page-pagination" : "show-single-page-pagination"}" type="button"><span class="todo-context-icon">${icon("layout", 15)}</span>${state.showSinglePagePagination ? t("pagination.hide_single_page", "隐藏分页") : t("pagination.show_single_page", "显示分页")}</button>`
        : "";
    const expansionActions = todoList ? `
      <button data-list-context-action="expand-all-cards" type="button"><span class="todo-context-icon">${icon("unfold", 15)}</span>${t("todo.expand_all_cards", "展开全部内容")}</button>
      <button data-list-context-action="collapse-all-cards" type="button"><span class="todo-context-icon">${icon("fold", 15)}</span>${t("todo.collapse_all_cards", "折叠全部内容")}</button>` : "";
    menu.innerHTML = `
      <div class="todo-context-title">${t("todo.list_menu_title", "列表显示")}</div>
      ${expansionActions}
      ${paginationAction}`;
    document.body.appendChild(menu);
    menu.style.left = `${Math.max(8, Math.min(event.clientX, innerWidth - menu.offsetWidth - 8))}px`;
    menu.style.top = `${Math.max(8, Math.min(event.clientY, innerHeight - menu.offsetHeight - 8))}px`;
    menu.querySelectorAll("[data-list-context-action]").forEach((button) => button.addEventListener("click", () => {
        const action = button.dataset.listContextAction;
        if (action === "expand-all-cards") {
            state.expandedParents = new Set(state.todos.filter((todo) => parentId(todo) === 0 && childrenOf(todo).length).map((todo) => Number(todo.ID ?? todo.id)));
            state.expandedDetails = new Set(state.todos.filter((todo) => String(todo.Detail ?? todo.detail ?? "").trim()).map((todo) => Number(todo.ID ?? todo.id)));
            persistCardExpansion();
        } else if (action === "collapse-all-cards") {
            state.expandedParents.clear();
            state.expandedDetails.clear();
            persistCardExpansion();
        } else {
            state.showSinglePagePagination = action === "show-single-page-pagination";
            writeSinglePagePaginationPreference(state.showSinglePagePagination);
        }
        menu.remove();
        render({preserveScroll: true});
    }));
    menu.querySelector("button")?.focus();
}

function ownTodoDetailToggle(id) {
    const root = document.querySelector(`.todo-card[data-todo-id="${id}"], .todo-sub-row[data-todo-id="${id}"]`);
    if (!root) return null;
    if (root.classList.contains("todo-card")) {
        return root.querySelector(":scope > .todo-card-footer .todo-detail-toggle");
    }
    return root.querySelector(":scope > .todo-sub-copy > .todo-detail-disclosure > .todo-detail-toggle");
}

function openTodoContextMenu(id, clientX, clientY, hasChildren = false) {
    const todo = findTodoById(id);
    if (!todo) return;
    const detailToggle = ownTodoDetailToggle(id);
    const expansionActions = todoContextExpansionActions({
        detailToggleVisible: Boolean(detailToggle && !detailToggle.hidden),
        detailExpanded: state.expandedDetails.has(id),
        hasChildren,
        childrenCollapsed: isSubsCollapsed(id),
    });
    const detailAction = expansionActions.detail
        ? `<button data-context-action="toggle-detail" type="button" aria-expanded="${expansionActions.detail === "collapse"}"><span class="todo-context-icon">${icon("note", 15)}</span>${expansionActions.detail === "collapse" ? t("todo.detail_collapse_menu", "收起备注") : t("todo.detail_expand_menu", "展开内容")}</button>`
        : "";
    const childrenAction = expansionActions.children
        ? `<button data-context-action="toggle-subs" type="button" aria-expanded="${expansionActions.children === "collapse"}"><span class="todo-context-icon">${icon("list", 15)}</span>${expansionActions.children === "collapse" ? t("todo.subs_collapse_menu", "收起子项") : t("todo.subs_expand_menu", "展开子项")}</button>`
        : "";
    document.querySelector(".todo-context-menu")?.remove();
    const menu = document.createElement("div");
    menu.className = "todo-context-menu";
    menu.setAttribute("role", "menu");
    menu.innerHTML = `
      <div class="todo-context-title">${escapeHtml(todo.Title ?? todo.title ?? "")}</div>
      <button data-context-action="toggle" type="button"><span class="todo-context-icon">${icon(todo.Done ? "restore" : "checkCircle", 15)}</span>${todo.Done ? t("todo.restore", "恢复待办") : t("todo.complete", "标记完成")}</button>
      ${detailAction}
      ${childrenAction}
      ${parentId(todo) > 0 ? "" : `<button data-context-action="add-sub" type="button"><span class="todo-context-icon">${icon("plus", 15)}</span>${t("todo.add_sub", "新增子项")}</button>`}
      <button data-context-action="edit" type="button"><span class="todo-context-icon">${icon("edit", 15)}</span>${t("todo.edit", "编辑")}</button>
      <button data-context-action="sticky" type="button"><span class="todo-context-icon">${icon("pin", 15)}</span>${t("todo.sticky", "贴为便签")}</button>
      <span class="todo-context-separator"></span>
      <button class="danger" data-context-action="delete" type="button"><span class="todo-context-icon">${icon("trash", 15)}</span>${t("todo.delete", "删除")}</button>`;
    document.body.appendChild(menu);
    const width = 190;
    const height = menu.offsetHeight;
    menu.style.left = `${Math.max(8, Math.min(clientX, innerWidth - width - 8))}px`;
    menu.style.top = `${Math.max(8, Math.min(clientY, innerHeight - height - 8))}px`;
    menu.querySelectorAll("[data-context-action]").forEach((button) => button.addEventListener("click", () => {
        const action = button.dataset.contextAction;
        menu.remove();
        handleAction({currentTarget: {dataset: {action, id: String(id), hasChildren: hasChildren ? "1" : "0"}}});
    }));
    menu.querySelector("button")?.focus();
}

const TODO_UNNEST_TARGET = -1;

const todoDrag = {
    sourceId: 0,
    dropped: false,
    targetId: 0,
};

function clearTodoDropTargets() {
    document.querySelectorAll(".todo-drop-target").forEach((el) => el.classList.remove("todo-drop-target"));
    document.querySelectorAll(".todo-unnest-target").forEach((el) => el.classList.remove("todo-unnest-target"));
    todoDrag.targetId = 0;
}

function dragSourceTodoId(event) {
    return todoDrag.sourceId || Number(event?.dataTransfer?.getData?.("application/x-shirashi-todo") || event?.dataTransfer?.getData?.("text/plain") || 0);
}

function canNestTodoUnder(sourceId, parentID) {
    sourceId = Number(sourceId || 0);
    parentID = Number(parentID || 0);
    if (!sourceId || !parentID || sourceId === parentID) return false;
    const source = findTodoById(sourceId);
    const parent = findTodoById(parentID);
    if (!source || !parent) return false;
    if (parentId(parent) !== 0) return false;
    if (parentId(source) === parentID) return false;
    if (childrenOf(source).length > 0) return false;
    return true;
}

function canUnnestTodo(sourceId) {
    const source = findTodoById(Number(sourceId || 0));
    return Boolean(source && parentId(source) > 0);
}

function nestDropTargetCard(event) {
    const card = event.target.closest?.(".todo-card.todo-parent");
    if (!card || card.classList.contains("todo-dragging")) return null;
    const parentID = Number(card.dataset.todoId || 0);
    if (!canNestTodoUnder(todoDrag.sourceId, parentID)) return null;
    return card;
}

function isTodoListBlankDrop(event) {
    return !event.target.closest?.(".todo-card, .todo-group, .todo-sub-row, .cute-pagination, .empty-state");
}

function handleTodoDragStart(event) {
    const source = event.target.closest?.('[draggable="true"]');
    if (source !== event.currentTarget) return;
    if (event.target.closest?.("button,a,input,select,textarea,[contenteditable='true']")) {
        event.preventDefault();
        return;
    }
    const id = Number(event.currentTarget.dataset.todoId || 0);
    if (!id) {
        event.preventDefault();
        return;
    }
    event.stopPropagation();
    todoDrag.sourceId = id;
    todoDrag.dropped = false;
    todoDrag.targetId = 0;
    event.currentTarget.classList.add("todo-dragging");
    event.dataTransfer.effectAllowed = "copyMove";
    event.dataTransfer.setData("text/plain", String(id));
    event.dataTransfer.setData("application/x-shirashi-todo", String(id));
}

function handleTodoDragOver(event) {
    const card = nestDropTargetCard(event);
    if (!card) return;
    event.preventDefault();
    event.stopPropagation();
    event.dataTransfer.dropEffect = "move";
    const parentID = Number(card.dataset.todoId || 0);
    if (todoDrag.targetId === parentID) return;
    clearTodoDropTargets();
    card.classList.add("todo-drop-target");
    todoDrag.targetId = parentID;
}

function handleTodoDragLeave(event) {
    const card = event.currentTarget;
    if (!card.classList.contains("todo-drop-target")) return;
    const related = event.relatedTarget;
    if (related && card.contains(related)) return;
    card.classList.remove("todo-drop-target");
    if (todoDrag.targetId === Number(card.dataset.todoId || 0)) todoDrag.targetId = 0;
}

async function handleTodoDrop(event) {
    const card = nestDropTargetCard(event);
    if (!card) return;
    event.preventDefault();
    event.stopPropagation();
    const parentID = Number(card.dataset.todoId || 0);
    const sourceId = dragSourceTodoId(event);
    if (!canNestTodoUnder(sourceId, parentID)) {
        clearTodoDropTargets();
        return;
    }
    todoDrag.dropped = true;
    clearTodoDropTargets();
    try {
        await call("SetTodoParent", sourceId, parentID);
        state.expandedParents.add(parentID);
        writeCardExpansion(MAIN_EXPANSION_SCOPE, {subtasks: state.expandedParents, details: state.expandedDetails});
        await load({preserveScroll: true});
        showToast(t("todo.nest_ok", "已设为子项"));
    } catch (err) {
        todoDrag.dropped = false;
        const msg = String(err?.message || err || "");
        if (msg.includes("has subtasks")) {
            showToast(t("todo.nest_has_children", "已有子项的待办不能再挂到其他待办下"));
        } else {
            showToast(t("todo.nest_failed", "无法设为子项"));
        }
        console.error("nest todo from drag failed", err);
    }
}

function handleTodoListDragOver(event) {
    if (!isTodoListBlankDrop(event) || !canUnnestTodo(todoDrag.sourceId)) return;
    event.preventDefault();
    event.dataTransfer.dropEffect = "move";
    if (todoDrag.targetId === TODO_UNNEST_TARGET) return;
    clearTodoDropTargets();
    event.currentTarget.classList.add("todo-unnest-target");
    todoDrag.targetId = TODO_UNNEST_TARGET;
}

function handleTodoListDragLeave(event) {
    const zone = event.currentTarget;
    if (!zone.classList.contains("todo-unnest-target")) return;
    const related = event.relatedTarget;
    if (related && zone.contains(related)) return;
    zone.classList.remove("todo-unnest-target");
    if (todoDrag.targetId === TODO_UNNEST_TARGET) todoDrag.targetId = 0;
}

async function handleTodoListDrop(event) {
    if (!isTodoListBlankDrop(event)) return;
    const sourceId = dragSourceTodoId(event);
    if (!canUnnestTodo(sourceId)) return;
    event.preventDefault();
    event.stopPropagation();
    todoDrag.dropped = true;
    clearTodoDropTargets();
    try {
        await call("SetTodoParent", sourceId, 0);
        await load({preserveScroll: true});
        showToast(t("todo.unnest_ok", "已取消子项关系"));
    } catch (err) {
        todoDrag.dropped = false;
        showToast(t("todo.unnest_failed", "无法取消子项关系"));
        console.error("unnest todo from drag failed", err);
    }
}

function handleTodoDragEnd(event) {
    if (!event.currentTarget.classList.contains("todo-dragging")) return;
    event.stopPropagation();
    event.currentTarget.classList.remove("todo-dragging");
    const id = Number(event.currentTarget.dataset.todoId || todoDrag.sourceId || 0);
    const dropped = todoDrag.dropped;
    clearTodoDropTargets();
    todoDrag.sourceId = 0;
    todoDrag.dropped = false;
    if (dropped || !id) return;
    const point = {x: event.screenX, y: event.screenY};
    const bounds = {
        x: window.screenX ?? window.screenLeft,
        y: window.screenY ?? window.screenTop,
        width: window.outerWidth,
        height: window.outerHeight,
    };
    if (shouldOpenStickyFromDrag(point, bounds)) {
        call("OpenTodoStickyAt", id, Math.round(point.x), Math.round(point.y)).catch((err) => {
            console.error("open sticky from drag failed", err);
        });
    }
}

function showToast(title, message, iconName = "leaf") {
    if (message === undefined && iconName === "leaf") {
        message = title;
        title = t("app.toast_default", "白芷温馨提醒");
    }
    let toast = document.querySelector(".app-toast");
    if (!toast) {
        toast = document.createElement("div");
        toast.className = "app-toast";
        toast.innerHTML = `<span class="app-toast-icon"></span><div class="app-toast-copy"><strong></strong><span></span></div>`;
        document.body.appendChild(toast);
    }
    toast.querySelector(".app-toast-icon").innerHTML = icon(iconName, 18);
    toast.querySelector(".app-toast-copy strong").textContent = title;
    toast.querySelector(".app-toast-copy span").textContent = message || "";
    toast.classList.add("show");
    clearTimeout(showToast.timer);
    showToast.timer = setTimeout(() => toast.classList.remove("show"), 3200);
}

function showConfirm(title, message) {
    return confirmDialog({
        title,
        message,
        okLabel: t("todo.delete", "删除"),
        cancelLabel: t("settings.cancel", "取消"),
        okClass: "danger-btn",
    });
}

function syncTodoTooltips() {
    document.querySelectorAll(".todo-card-footer .priority-tag, .todo-card-footer .todo-pill, .todo-card-footer .todo-badge").forEach((el) => {
        const text = el.dataset.tooltip || el.textContent?.trim();
        if (text) el.title = text;
    });
    document.querySelectorAll(".todo-card.done .done-pill").forEach((el) => {
        if (el.dataset.tooltip) return;
        const card = el.closest("[data-todo-id]");
        const todo = findTodoById(Number(card?.dataset?.todoId || 0));
        el.title = doneTooltip(todo);
    });
}

function doneTooltip(todo) {
    const updated = todo?.UpdatedAt ?? todo?.updated_at ?? "";
    if (!updated) return t("main.nav.done", "Completed");
    return `${t("main.nav.done", "Completed")} · ${fmtDate(updated, false, langCode())}`;
}

function handleTodoDblClick(event) {
    if (event.target?.closest?.("button,a,input,select,textarea,[data-action]")) return;
    event.preventDefault();
    event.stopPropagation();
    showTodoDetail(Number(event.currentTarget.dataset.todoId || 0));
}

function showTodoDetail(id) {
    const todo = findTodoById(id);
    if (!todo) return;
    document.querySelector(".todo-detail-modal")?.remove();
    const priority = priorityMeta(todo.Priority);
    const detail = String(todo.Detail ?? todo.detail ?? "").trim();
    const layer = document.createElement("div");
    layer.className = "todo-detail-modal";
    layer.innerHTML = `
    <article class="todo-detail-dialog entity-detail-dialog cute-detail-dialog">
      <header>
        <span class="priority-tag ${priority.cls}">${emojiIcon(priority.emoji, 15)} ${priority.label}</span>
      </header>
      <h2 class="markdown-inline">${renderMarkdownInline(todo.Title ?? todo.title ?? "")}</h2>
      <div class="todo-detail-dialog-meta">
        <span>${escapeHtml(scheduleText(todo))}</span>
        ${todo.Done ? `<span>${escapeHtml(doneTooltip(todo))}</span>` : ""}
        ${reminderLabel(todo) ? `<span>${escapeHtml(reminderLabel(todo))}</span>` : ""}
      </div>
      <div class="markdown-block todo-detail-preview">${detail ? renderMarkdownBlock(detail) : `<p>${escapeHtml(t("editor.detail_ph", "Notes (optional)"))}</p>`}</div>
      <footer>
        <button class="cancel-btn" data-detail-close type="button">${t("settings.cancel", "取消")}</button>
        <button class="primary-btn" data-detail-edit type="button">${icon("edit", 12)} ${t("todo.edit", "编辑")}</button>
      </footer>
    </article>`;
    (document.querySelector(".main-window") || document.body).appendChild(layer);
    const close = () => layer.remove();
    layer.querySelectorAll("[data-detail-close]").forEach((btn) => btn.addEventListener("click", close));
    layer.querySelector("[data-detail-edit]")?.addEventListener("click", async () => {
        close();
        await call("OpenEditor", id, 0);
    });
    layer.addEventListener("click", (event) => {
        if (event.target === layer) close();
    });
}

function focusTodoById(id, retry = true) {
    const todo = findTodoById(id);
    if (!todo) {
        if (retry) load({preserveScroll: true}).then(() => focusTodoById(id, false)).catch(() => {});
        return;
    }
    const root = findRootTodo(todo);
    state.active = "all";
    state.search = "";
    if (root?.ID) {
        state.expandedParents.add(Number(root.ID));
        const rootIndex = filteredRootTodos().findIndex((item) => Number(item.ID ?? item.id) === Number(root.ID));
        if (rootIndex >= 0) state.pages.all = Math.floor(rootIndex / state.pageSizes.todo) + 1;
        persistCardExpansion();
    }
    render();
    requestAnimationFrame(() => {
        const target = document.querySelector(`.todo-card[data-todo-id="${id}"], .todo-sub-row[data-todo-id="${id}"]`);
        if (!target) return;
        target.scrollIntoView({block: "center", behavior: "smooth"});
        const frame = target.closest(".todo-group") || target;
        frame.classList.add("todo-focus-frame");
        target.classList.add("todo-focus-highlight");
        setTimeout(() => {
            target.classList.remove("todo-focus-highlight");
            frame.classList.remove("todo-focus-frame");
        }, 4200);
    });
}

function focusRecurringById(id, retry = true) {
    const exists = state.recurringTasks.some((item) => Number(item.ID ?? item.id) === Number(id));
    if (!exists) {
        if (retry) load({preserveScroll: true}).then(() => focusRecurringById(id, false)).catch(() => {});
        return;
    }
    state.active = "recurring";
    const recurringIndex = state.recurringTasks.findIndex((item) => Number(item.ID ?? item.id) === Number(id));
    if (recurringIndex >= 0) state.pages.recurring = Math.floor(recurringIndex / state.pageSizes.recurring) + 1;
    render();
    requestAnimationFrame(() => {
        const target = document.querySelector(`[data-recurring-id="${id}"]`);
        if (!target) return;
        target.scrollIntoView({block: "center", behavior: "smooth"});
        target.classList.add("recurring-focus");
        setTimeout(() => target.classList.remove("recurring-focus"), 4200);
    });
}

async function focusHolidayByKey(key, date) {
    if (!key) return;
    const year = Number(String(date || "").slice(0, 4));
    if (year >= 1900 && year <= 2100) {
        state.calendarYear = year;
        state.holidayDate = normalizeHolidayDate(date);
    }
    state.active = "holidays";
    state.holidayTab = "year";
    state.holidaySearch = "";
    await loadHolidays();
    requestAnimationFrame(() => {
        const target = [...document.querySelectorAll("[data-holiday-key]")].find((item) => item.dataset.holidayKey === key);
        if (!target) return;
        target.scrollIntoView({block: "center", behavior: "smooth"});
        target.classList.add("holiday-focus");
        setTimeout(() => target.classList.remove("holiday-focus"), 4200);
    });
}

function applyState(next, options = {}) {
    state.todos = (next.Todos || next.todos || []).map((item) => normalizeTodoFields({...item}));
    state.recurringTasks = next.RecurringTasks || next.recurringTasks || next.recurring_tasks || [];
    state.settings = next.Settings || {};
    syncAccessibilityFromSettings(state.settings);
    state.i18n = next.I18N || next.i18n || {};
    state.build = next.Build || next.build || {};
    state.floatVisible = Boolean(next.FloatingVisible ?? next.floatingVisible);
    const expansion = readCardExpansion(MAIN_EXPANSION_SCOPE);
    state.expandedParents = expansion.subtasks;
    state.expandedDetails = expansion.details;
    render({preserveScroll: options.preserveScroll});
}

function bindSidebarResize() {
    const handle = document.querySelector("[data-sidebar-resizer]");
    const grid = document.querySelector(".body-grid");
    if (!handle || !grid) return;
    handle.addEventListener("pointerdown", (event) => {
        if (event.button !== 0) return;
        event.preventDefault();
        const startX = event.clientX;
        const startWidth = state.sidebarWidth;
        handle.setPointerCapture?.(event.pointerId);
        document.documentElement.classList.add("sidebar-resizing");
        const move = (moveEvent) => {
            if (moveEvent.pointerId !== event.pointerId) return;
            state.sidebarWidth = Math.round(Math.max(
                SIDEBAR_MIN_WIDTH,
                Math.min(SIDEBAR_MAX_WIDTH, startWidth + moveEvent.clientX - startX),
            ));
            grid.style.setProperty("--sidebar-width", `${state.sidebarWidth}px`);
        };
        const finish = (upEvent) => {
            if (upEvent.pointerId !== event.pointerId) return;
            handle.releasePointerCapture?.(event.pointerId);
            handle.removeEventListener("pointermove", move);
            handle.removeEventListener("pointerup", finish);
            handle.removeEventListener("pointercancel", finish);
            document.documentElement.classList.remove("sidebar-resizing");
            Object.assign(state, writeSidebarLayout({width: state.sidebarWidth, collapsed: false}));
        };
        handle.addEventListener("pointermove", move);
        handle.addEventListener("pointerup", finish);
        handle.addEventListener("pointercancel", finish);
    });
}

async function load(options = {}) {
    applyState(await callWithTimeout("State", 9000), options);
    call("RefreshWindowHitArea", "main").catch(() => {
    });
}

async function loadHolidays(options = {}) {
    state.calendarLoading = true;
    render({preserveScroll: options.preserveScroll});
    try {
        const years = holidayTargetYears();
        const calendars = await Promise.all(years.map((year) => callWithTimeout("HolidayState", 12000, year)));
        const primary = calendars[0] || {};
        state.calendar = {
            ...primary,
            Year: state.calendarYear,
            Events: calendars.flatMap((calendar) => calendar.Events || calendar.events || []),
        };
    } catch (error) {
        state.calendar = {Year: state.calendarYear, Events: [], Subscriptions: {}, PublicSource: "unavailable", Warning: String(error?.message || error)};
    } finally {
        state.calendarLoading = false;
        render({preserveScroll: options.preserveScroll});
    }
}

function holidayTargetYears() {
    if (state.holidayTab === "week") {
        const range = holidayWeekBounds(state.holidayDate);
        return [...new Set([Number(range.start.slice(0, 4)), Number(range.end.slice(0, 4))])];
    }
    return [state.calendarYear];
}

async function setHolidayDate(value) {
    state.holidayDate = normalizeHolidayDate(value);
    state.calendarYear = Number(state.holidayDate.slice(0, 4));
    state.holidayDetailKey = "";
    state.holidaySeries = [];
    await loadHolidays({preserveScroll: true});
}

async function setHolidayYear(value) {
    const year = Math.max(1900, Math.min(2100, Math.round(Number(value)) || state.calendarYear));
    await setHolidayDate(shiftHolidayDate(state.holidayDate, "year", year - state.calendarYear));
}

async function setHolidayMonth(yearValue, monthValue) {
    const year = Math.max(1900, Math.min(2100, Math.round(Number(yearValue)) || state.calendarYear));
    const month = Math.max(1, Math.min(12, Math.round(Number(monthValue)) || 1));
    await setHolidayDate(`${year}-${String(month).padStart(2, "0")}-01`);
}

function langCode() {
    const value = settingValue(state.settings, "UILanguage", "ui_language", "auto");
    if (value === "zh") return "zh-CN";
    if (value === "en") return "en-US";
    return navigator.language || "en-US";
}

function escapeHtml(value) {
    return String(value ?? "").replace(/[&<>"']/g, (ch) => ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#39;"
    }[ch]));
}

function escapeAttr(value) {
    return escapeHtml(value).replace(/`/g, "&#96;");
}

let temporalDay = localDayKey();

function refreshTemporalTodoLabels(now = new Date()) {
    if (shouldRebuildForDay(temporalDay, now)) {
        temporalDay = localDayKey(now);
        render({preserveScroll: true});
        return;
    }
    document.querySelectorAll("[data-temporal-todo-id]").forEach((element) => {
        const todo = findTodoById(Number(element.dataset.temporalTodoId || 0));
        if (!todo) return;
        const markup = datePill(todo, deadlineStatus(todo, t));
        if (markup) element.outerHTML = markup;
        else element.remove();
    });
    syncTodoTooltips();
}

document.addEventListener("contextmenu", (event) => {
    if (!event.target.closest?.(".todo-card,.todo-sub-row")) event.preventDefault();
});
document.addEventListener("pointerdown", (event) => {
    if (!event.target.closest?.(".todo-context-menu,.todo-menu-button")) document.querySelector(".todo-context-menu")?.remove();
});
document.addEventListener("keydown", (event) => {
    if (event.key === "Escape") document.querySelector(".todo-context-menu")?.remove();
});
bindF5Refresh(() => state.active === "holidays"
    ? loadHolidays({preserveScroll: true})
    : load({preserveScroll: true}));
window.addEventListener("shirashi-todos-change", () => {
    load({preserveScroll: true}).catch(() => {
    });
});
window.addEventListener("shirashi-recurring-change", () => {
    load({preserveScroll: true}).catch(() => {});
});
window.addEventListener("shirashi-settings-change", () => {
    load({preserveScroll: true}).catch(() => {
    });
});
window.addEventListener("shirashi-focus-todo", (event) => {
    const id = Number(event.detail?.id || 0);
    if (id > 0) focusTodoById(id);
});
window.addEventListener("storage", (event) => {
    if (event.key !== cardExpansionStorageKey(MAIN_EXPANSION_SCOPE)) return;
    const expansion = readCardExpansion(MAIN_EXPANSION_SCOPE);
    state.expandedParents = expansion.subtasks;
    state.expandedDetails = expansion.details;
    render({preserveScroll: true});
});
window.addEventListener("shirashi-focus-recurring", (event) => {
    const id = Number(event.detail?.id || 0);
    if (id > 0) focusRecurringById(id);
});
window.addEventListener("shirashi-focus-holiday", (event) => {
    focusHolidayByKey(String(event.detail?.key || ""), String(event.detail?.date || "")).catch(() => {});
});
let mainWindowStateTimer = 0;
window.addEventListener("shirashi-window-maximized", (event) => syncMainMaximized(Boolean(event.detail?.maximized)));
window.addEventListener("resize", () => {
    requestAnimationFrame(() => syncDetailDisclosures());
    clearTimeout(mainWindowStateTimer);
    mainWindowStateTimer = setTimeout(() => {
        call("IsMainMaximised").then(syncMainMaximized).catch(() => {});
    }, 80);
});
setInterval(() => {
    if (!["all", "today", "upcoming", "done"].includes(state.active)) return;
    if (!document.querySelector(".main-window .scroll-area")) return;
    refreshTemporalTodoLabels();
}, 45000);
watchThemeChanges(() => render({preserveScroll: true}));
renderBoot();
Promise.all([load(), call("IsMainMaximised")])
    .then(([, maximized]) => syncMainMaximized(Boolean(maximized)))
    .catch(renderBootError);
