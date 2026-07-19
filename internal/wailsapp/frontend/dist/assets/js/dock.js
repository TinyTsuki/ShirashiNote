import {bindF5Refresh, call, callWithTimeout, deadlineStatus, fmtDate, installFirstClickBridge, refreshStorageRestartBadge} from "./api.js";
import {emojiIcon, icon} from "./icons.js";
import {edgePeekMarkup, installEdgeAssist} from "./edge_assist.js";
import {applyI18n, t} from "./i18n.js";
import {bindMasonryResize, captureMasonrySnapshot, scheduleMasonry} from "./masonry.js";
import {renderMarkdownBlockWithoutImages, renderMarkdownInline} from "./markdown.mjs";
import {applyStoredTheme, watchThemeChanges} from "./themes.js";
import {bindNestedScrollHandoff, expandableDetailIDs, measureDetailDisclosure} from "./view_state.mjs";
import {cardExpansionStorageKey, readCardExpansion, writeCardExpansion} from "./card_expansion.mjs";
import {installWebErrorReporting} from "./weblog.js";

document.documentElement.classList.add("dock-root");
installWebErrorReporting("dock");
installFirstClickBridge("taskdock");
installEdgeAssist("taskdock");

let folded = false;
let todos = [];
const DOCK_EXPANSION_SCOPE = "dock";
let rememberedCardExpansion = readCardExpansion(DOCK_EXPANSION_SCOPE);
let expandedParents = rememberedCardExpansion.subtasks;
let expandedDetails = rememberedCardExpansion.details;
let pendingExpandAllDetails = false;
let settings = {};
let i18n = {};
let dockPinned = false;
let toastTimer = 0;

function renderBoot(message = t("app.loading", "Loading…")) {
    applyStoredTheme();
    applyI18n(i18n);
    document.querySelector("#dockApp").innerHTML = `
    <section class="dock-window window-capture-target backdrop-normal" data-window-capture-target style="--dock-alpha:.86;--dock-alpha-pct:86%;--dock-text-alpha:1;--dock-text-alpha-pct:100%;--dock-button-bg-alpha-pct:72%;--dock-blur-px:14px;">
      <header class="dock-title">
        <div class="dock-title-brand"><span class="brand-text">${escapeHtml(t("dock.brand", "白芷笺"))}</span></div>
        <div class="dock-title-center">${dockCountCaptionHtml(0)}</div>
        <div class="window-controls"></div>
      </header>
      <div class="dock-list"><div class="empty-state">${icon("archive", 42)}<strong>${escapeHtml(message)}</strong></div></div>
      ${edgePeekMarkup()}
    </section>
  `;
    refreshStorageRestartBadge(document);
}

function dockCountCaptionHtml(count) {
    const wrapCount = (n) => `<span class="dock-title-count">${escapeHtml(String(n))}</span>`;
    const withPlaceholder = (template, n) => {
        if (!template.includes("{n}")) {
            const num = String(n);
            const idx = template.indexOf(num);
            if (idx < 0) return escapeHtml(template);
            return escapeHtml(template.slice(0, idx)) + wrapCount(n) + escapeHtml(template.slice(idx + num.length));
        }
        const parts = template.split("{n}");
        return escapeHtml(parts[0]) + wrapCount(n) + escapeHtml(parts.slice(1).join("{n}"));
    };
    if (count <= 0) return escapeHtml(t("dock.count_empty", "今天空空如也，休息一下吧~"));
    if (count === 1) return withPlaceholder(t("dock.count_one", "还有 1 个待办等着你呢~"), 1);
    return withPlaceholder(t("dock.count_many", "还有 {n} 个待办，加油鸭~"), count);
}

function render() {
    const masonrySnapshot = captureMasonrySnapshot(
        document.querySelector(".dock-list.masonry-list"),
        dockMasonryOptions,
    );
    document.documentElement.classList.toggle("dock-folded", folded);
    applyStoredTheme();
    applyI18n(i18n);
    const limit = overlayListLimit(settings);
    const openTodos = todos.filter((todo) => !isTodoDone(todo) && !Number(todo.ParentID ?? todo.parent_id ?? 0));
    const sorted = [...openTodos].sort(compareDockTodos);
    const rows = limit > 0 ? sorted.slice(0, limit) : sorted;
    const pendingCount = openTodos.length;
    const clickThrough = isClickThrough();
    const throughButtonEnabled = Boolean(settingValue(settings, "OverlayThroughButtonEnabled", "overlay_through_button_enabled", true));
    const alpha = normalizeOpacityPercent(settingValue(settings, "OverlayAlpha", "overlay_alpha", 86)) / 100;
    const textAlpha = normalizeOpacityPercent(settingValue(settings, "OverlayTextAlpha", "overlay_text_alpha", 100)) / 100;
    const buttonBgAlpha = normalizeOpacityPercent(settingValue(settings, "OverlayButtonBgAlpha", "overlay_button_bg_alpha", 72));
    const blurStrength = normalizeBlurStrength(settingValue(settings, "OverlayBlurStrength", "overlay_blur_strength", 14));
    const backdropMode = normalizeBackdropMode(settingValue(settings, "OverlayBackdropMode", "overlay_backdrop_mode", "normal"));
    const alphaPct = `${Math.round(alpha * 10000) / 100}%`;
    const textAlphaPct = `${Math.round(textAlpha * 10000) / 100}%`;
    const buttonBgAlphaPct = `${buttonBgAlpha}%`;
    const buttonIconAlphaPct = `${Math.max(58, Math.round(textAlpha * 100))}%`;
    const alphaPercent = Math.round(alpha * 100);
    const titleFillPct = `${Math.max(8, Math.min(42, Math.round(alphaPercent * 0.42)))}%`;
    const cardFillPct = `${Math.max(3, Math.min(16, Math.round(alphaPercent * 0.16)))}%`;
    const subFillPct = `${Math.max(0, Math.min(7, Math.round(alphaPercent * 0.07)))}%`;
    const contentFillPct = `${Math.max(1, Math.min(18, Math.round(alphaPercent * 0.18)))}%`;
    const contentStrongFillPct = `${Math.max(2, Math.min(36, Math.round(alphaPercent * 0.36)))}%`;
    const lightTranslucent = document.documentElement.dataset.themeMode !== "dark" && alpha < 0.72;
    const readableText = lightTranslucent ? "#f8fafc" : "var(--text)";
    const readableMuted = lightTranslucent ? "rgba(248,250,252,.78)" : "var(--muted)";
    const readableShadow = lightTranslucent && textAlpha > 0.08 ? "0 1px 2px rgba(0,0,0,.55)" : "none";
    document.querySelector("#dockApp").innerHTML = `
    <section class="dock-window window-capture-target backdrop-${backdropMode} ${folded ? "folded" : ""}" data-window-capture-target style="--dock-alpha:${alpha};--dock-alpha-pct:${alphaPct};--dock-title-fill-pct:${titleFillPct};--dock-card-fill-pct:${cardFillPct};--dock-sub-fill-pct:${subFillPct};--dock-content-fill-pct:${contentFillPct};--dock-content-strong-fill-pct:${contentStrongFillPct};--dock-text-alpha:${textAlpha};--dock-text-alpha-pct:${textAlphaPct};--dock-button-bg-alpha-pct:${buttonBgAlphaPct};--dock-button-icon-alpha-pct:${buttonIconAlphaPct};--dock-blur-px:${blurStrength}px;--dock-readable-text:${readableText};--dock-readable-muted:${readableMuted};--dock-text-shadow:${readableShadow};">
      <header class="dock-title" title="${t("dock.brand", "白芷笺")}">
        <div class="dock-title-brand"><span class="brand-text">${escapeHtml(t("dock.brand", "白芷笺"))}</span></div>
        <div class="dock-title-center">${dockCountCaptionHtml(pendingCount)}</div>
        <div class="window-controls">
          <button class="control-btn" id="foldBtn" type="button" ${clickThrough ? "disabled" : ""} title="${folded ? t("dock.fold_expand_tip", "Expand window") : t("dock.fold_collapse_tip", "Collapse window")}">${icon(folded ? "calendar" : "minimize", 14)}</button>
          <button class="control-btn ${dockPinned ? "active" : ""}" id="pinBtn" type="button" ${clickThrough ? "disabled" : ""} title="${dockPinned ? t("dock.unpin", "Unpin") : t("dock.pin", "Pin on top")}">${icon(dockPinned ? "pinOff" : "pin", 12)}</button>
          ${throughButtonEnabled ? `<button class="control-btn ${clickThrough ? "active" : ""}" id="throughBtn" type="button" title="${clickThrough ? t("tray.through_disable", "Disable click-through") : t("tray.through_enable", "Enable click-through")}">${icon(clickThrough ? "pointerOff" : "pointer", 12)}</button>` : ""}
        </div>
      </header>
      ${folded ? "" : `<div class="dock-list masonry-list">${rows.length ? rows.map((todo) => dockTodoGroup(todo)).join("") : `<div class="empty-state dock-empty-card">${icon("archive", 42)}<strong>${t("dock.empty_open", "No open tasks")}</strong></div>`}</div>`}
      ${folded ? "" : `<div class="dock-toast" id="dockToast"></div><div class="resize-edge resize-edge-right"></div>`}
      ${edgePeekMarkup()}
    </section>
  `;
    refreshStorageRestartBadge(document);
    document.querySelector("#foldBtn")?.addEventListener("click", () => toggleFold());
    document.querySelector("#pinBtn")?.addEventListener("click", () => togglePin());
    document.querySelector("#throughBtn")?.addEventListener("click", () => toggleThrough());
    document.querySelectorAll("[data-dock-action]").forEach((btn) => btn.addEventListener("click", handleDockAction));
    document.querySelectorAll("[data-dock-fold]").forEach((btn) => btn.addEventListener("click", handleDockFold));
    document.querySelector(".dock-list")?.addEventListener("contextmenu", showDockListContextMenu);
    bindNestedScrollHandoff(document, ".dock-sublist-scroll", ".dock-list");
    layoutDockTodoMasonry(masonrySnapshot);
    bindDockShellResize();
}

const dockMasonryOptions = {
    minColWidth: 200,
    gap: 8,
    itemSelector: ":scope > .dock-todo-group",
    prepareMeasure: prepareDockMasonryMeasure,
    afterLayout: refreshDockHitArea,
};

function layoutDockTodoMasonry(snapshot) {
    const list = document.querySelector(".dock-list.masonry-list");
    if (!list) return;
    scheduleMasonry(list, dockMasonryOptions, snapshot);
    bindMasonryResize(list, dockMasonryOptions);
}

function refreshDockHitArea() {
    call("RefreshWindowHitArea", "taskdock").catch(() => {
    });
}

function bindDockShellResize() {
    const shell = document.querySelector(".dock-window");
    if (!shell || shell.dataset.resizeBound === "1") return;
    shell.dataset.resizeBound = "1";
    let lastWidth = Math.round(shell.clientWidth);
    const ro = new ResizeObserver((entries) => {
        const width = Math.round(entries[0]?.contentRect?.width ?? shell.clientWidth);
        if (Math.abs(width - lastWidth) < 2) return;
        lastWidth = width;
        layoutDockTodoMasonry();
    });
    ro.observe(shell);
}

function settingValue(source, pascalKey, snakeKey, fallback) {
    const value = source?.[pascalKey] ?? source?.[snakeKey];
    return value === undefined || value === null || value === "" ? fallback : value;
}

function normalizeOpacityPercent(value) {
    let n = Math.round(Number(value));
    if (!Number.isFinite(n)) return 100;
    if (n > 100) n = Math.round((n / 255) * 100);
    return Math.max(1, Math.min(100, n));
}

function normalizeBackdropMode(value) {
    return ["normal", "blur", "acrylic"].includes(value) ? value : "normal";
}

function normalizeBlurStrength(value) {
    let n = Math.round(Number(value));
    if (!Number.isFinite(n)) return 14;
    return Math.max(4, Math.min(32, n));
}

function isClickThrough() {
    return Boolean(settingValue(settings, "ClickThrough", "click_through", false));
}

function isInteractiveTarget(target) {
    return Boolean(target.closest("button, .control-btn, .check-btn, a, input, select, textarea"));
}

/** 后端 bool 与 JSON 可能为 Done / done */
function isTodoDone(todo) {
    const d = todo.Done ?? todo.done;
    if (d === true || d === 1 || d === "1" || d === "true") return true;
    if (d === false || d === 0 || d === "0" || d === "false") return false;
    return Boolean(d);
}

function todoDeadlineMs(todo) {
    const raw = todo.EndAt ?? todo.DueAt ?? todo.end_at ?? todo.due_at;
    if (!raw) return null;
    const ms = new Date(raw).getTime();
    return Number.isNaN(ms) ? null : ms;
}

/** 优先级降序；同级内：逾期优先，再按截止升序（越紧迫越靠上）；无日期靠后 */
function compareDockTodos(a, b) {
    const pa = Number(a.Priority ?? a.priority ?? 1);
    const pb = Number(b.Priority ?? b.priority ?? 1);
    if (pb !== pa) return pb - pa;
    const da = todoDeadlineMs(a);
    const db = todoDeadlineMs(b);
    const now = Date.now();
    if (da == null && db == null) return 0;
    if (da == null) return 1;
    if (db == null) return -1;
    const aOver = da < now;
    const bOver = db < now;
    if (aOver && !bOver) return -1;
    if (!aOver && bOver) return 1;
    return da - db;
}

/** 0=不限制；1–500=上限（与后端 Normalize 一致） */
function overlayListLimit(settings) {
    const raw = settings?.OverlayListLimit ?? settings?.overlay_list_limit;
    if (raw === undefined || raw === null || raw === "") return 0;
    const n = Math.floor(Number(raw));
    if (!Number.isFinite(n) || n < 0) return 0;
    if (n === 0) return 0;
    return Math.min(500, n);
}

function dockPriorityMeta(priority) {
    const value = Math.max(0, Math.min(3, Number(priority ?? 1) || 0));
    const tips = [
        t("priority.low", "低"),
        t("priority.normal", "普通"),
        t("priority.high", "高"),
        t("priority.urgent", "紧急"),
    ];
    const glyph = ["🧊", "💧", "🔥", "☠️"][value];
    return {glyph, tip: tips[value]};
}

function dockChildrenOf(parent) {
    const pid = parent.ID ?? parent.id;
    return todos
        .filter((todo) => Number(todo.ParentID ?? todo.parent_id ?? 0) === pid && !isTodoDone(todo))
        .sort((a, b) => Number(a.ID ?? a.id) - Number(b.ID ?? b.id));
}

function dockSubsCollapsed(todoId) {
    return !expandedParents.has(Number(todoId));
}

function dockSubFoldControl(todo) {
    const subs = dockChildrenOf(todo);
    if (!subs.length) return "";
    const collapsed = dockSubsCollapsed(todo.ID ?? todo.id);
    const label = t("todo.sub_count", "{n} 个子项").replace("{n}", String(subs.length));
    return `<button type="button" class="sub-fold-btn dock-sub-fold" data-dock-fold="${todo.ID ?? todo.id}" aria-expanded="${collapsed ? "false" : "true"}">
      <span class="sub-fold-icon ${collapsed ? "" : "expanded"}" aria-hidden="true">${icon("chevronRight", 12)}</span>
      <span>${escapeHtml(label)}</span>
    </button>`;
}

function dockTodoGroup(todo) {
    const subs = dockChildrenOf(todo);
    const collapsed = dockSubsCollapsed(todo.ID ?? todo.id);
    const id = todo.ID ?? todo.id;
    return `<div class="todo-group dock-todo-group ${subs.length ? "has-subs" : ""}" data-todo-id="${id}">${dockTodoCard(todo, subs, collapsed)}</div>`;
}

function dockSubRow(todo) {
    const title = todo.Title ?? todo.title ?? "";
    const detail = String(todo.Detail ?? todo.detail ?? "").trim();
    const itemColor = todo.ItemColor || todo.item_color || "";
    const detailBlock = detail ? dockDetailDisclosure(todo, detail, "dock-sub-detail") : "";
    return `<div class="dock-sub-row todo-boundary-layout ${detail ? "has-note" : "no-note"}" data-todo-id="${todo.ID ?? todo.id}" style="${itemColor ? `--item-color:${itemColor};` : ""}">
      <div class="todo-boundary-control dock-boundary-controls">
        <button class="todo-complete-button" data-dock-action="toggle" data-id="${todo.ID ?? todo.id}" data-sub-open="0" type="button">${icon("check", 12)}</button>
        ${detail ? dockDetailToggle(todo) : ""}
      </div>
      <div class="dock-sub-copy"><span class="dock-sub-title markdown-inline">${renderMarkdownInline(title)}</span>${detailBlock}</div>
    </div>`;
}

function dockDetailText(todo) {
    const detail = String(todo.Detail ?? todo.detail ?? "").trim();
    if (detail) return detail;
    const text = scheduleText(todo);
    if (!text || text === t("todo.no_date", "No date")) return "";
    return text;
}

function dockTodoCard(todo, subs, collapsed) {
    const status = deadlineStatus(todo, t);
    const title = todo.Title ?? todo.title ?? "";
    const {glyph, tip} = dockPriorityMeta(todo.Priority ?? todo.priority ?? 1);
    const itemColor = todo.ItemColor || todo.item_color || "";
    const subOpen = subs.length;
    const hasNote = String(todo.Detail ?? todo.detail ?? "").trim() !== "";
    const detailText = dockDetailText(todo);
    const detailBlock = detailText ? dockDetailDisclosure(todo, detailText, "todo-detail") : "";
    const subBlock = subs.length && !collapsed
        ? `<div class="dock-sublist"><div class="dock-sublist-scroll">${subs.map((item) => dockSubRow(item)).join("")}</div></div>`
        : "";
    const sourceID = Number(todo.SourceRecurringID ?? todo.source_recurring_id ?? 0);
    const sourceTip = t("recurring.source_tip", "点击跳转至循环任务");
    const sourceTag = sourceID > 0 ? `<button class="todo-badge repeat dock-source-tag source-icon-only" data-dock-action="recurring-source" data-id="${todo.ID ?? todo.id}" data-source-id="${sourceID}" type="button" aria-label="${escapeHtml(sourceTip)}" title="${escapeHtml(sourceTip)}">${icon("repeat", 12)}</button>` : "";
    const holidayKey = String(todo.SourceHolidayKey ?? todo.source_holiday_key ?? "");
    const holidayDate = String(todo.SourceHolidayDate ?? todo.source_holiday_date ?? "");
    const holidayName = todo.SourceHolidayName ?? todo.source_holiday_name ?? t("holiday.source", "节日订阅");
    const holidayTag = holidayKey && holidayDate ? `<button class="todo-badge holiday dock-source-tag" data-dock-action="holiday-source" data-holiday-key="${escapeHtml(holidayKey)}" data-holiday-date="${escapeHtml(holidayDate)}" type="button">${icon("gift", 12)} ${escapeHtml(holidayName)}</button>` : "";
    return `<article class="todo-card todo-parent ${subs.length ? "has-subs" : ""} ${collapsed ? "subs-collapsed" : ""}" style="${itemColor ? `--item-color:${itemColor};` : ""}">
    <div class="dock-card-head todo-boundary-layout ${hasNote ? "has-note" : "no-note"}">
      <div class="todo-boundary-control dock-boundary-controls">
        <button class="todo-complete-button" data-dock-action="toggle" data-id="${todo.ID ?? todo.id}" data-sub-open="${subOpen}" title="${t("todo.complete", "Complete")}" type="button">${icon("check", 14)}</button>
        ${detailText ? dockDetailToggle(todo) : ""}
      </div>
      <div class="todo-copy">
        <div class="todo-title-row">
          ${dockSubFoldControl(todo)}
          <div class="todo-title markdown-inline"><strong>${renderMarkdownInline(title)}</strong></div>
        </div>
        ${detailBlock}
      </div>
      <div class="todo-boundary-control todo-boundary-control-end">
        <div class="todo-tools">
          <span class="dock-priority-mark" title="${escapeHtml(tip)}">${emojiIcon(glyph, 14)}</span>
          ${status?.kind === "overdue" ? `<span class="deadline overdue" title="${escapeHtml(status.text)}">${icon("warn", 14)}</span>` : ""}
          ${sourceTag}
        </div>
      </div>
    </div>
    ${holidayTag ? `<div class="dock-card-tags">${holidayTag}</div>` : ""}
    ${subBlock}
  </article>`;
}

function dockDetailDisclosure(todo, detail, className) {
    const id = Number(todo.ID ?? todo.id ?? 0);
    const expanded = expandedDetails.has(id);
    return `<div class="todo-detail-disclosure dock-detail-disclosure detail-toggle-pending ${expanded ? "expanded" : ""}" data-detail-disclosure data-detail-expandable="false" data-detail-id="${id}">
      <div class="${className} todo-detail-body markdown-block markdown-compact">${renderMarkdownBlockWithoutImages(detail)}</div>
    </div>`;
}

function dockDetailToggle(todo) {
    const id = Number(todo.ID ?? todo.id ?? 0);
    const expanded = expandedDetails.has(id);
    const actionText = expanded ? t("todo.detail_collapse", "收起") : t("todo.detail_expand", "展开");
    return `<button class="sub-fold-btn todo-detail-toggle dock-detail-toggle" data-dock-action="toggle-detail" data-detail-toggle-id="${id}" data-id="${id}" type="button" aria-label="${escapeHtml(actionText)}" aria-expanded="${expanded}" title="${escapeHtml(actionText)}" hidden>
      <span class="sub-fold-icon ${expanded ? "expanded" : ""}" aria-hidden="true">${icon("chevronRight", 12)}</span>
    </button>`;
}

function syncDockDetailDisclosures(root = document) {
    const states = [...root.querySelectorAll("[data-detail-disclosure]")].map((shell) => {
        const body = shell.querySelector(".todo-detail-body");
        const button = root.querySelector(`[data-detail-toggle-id="${Number(shell.dataset.detailId || 0)}"]`);
        if (!body || !button) return null;
        return {
            id: Number(shell.dataset.detailId || 0),
            shell,
            button,
            expandable: measureDetailDisclosure(shell, body),
        };
    });
    let pruned = false;
    states.forEach((state) => {
        if (!state) return;
        state.button.hidden = !state.expandable;
        state.shell.classList.toggle("detail-toggle-hidden", !state.expandable);
        state.shell.classList.remove("detail-toggle-pending");
        if (!state.expandable && expandedDetails.delete(state.id)) pruned = true;
    });
    if (pruned) persistDockCardExpansion();
}

function applyDockDetailExpansionState(root) {
    root.querySelectorAll("[data-detail-disclosure]").forEach((shell) => {
        const id = Number(shell.dataset.detailId || 0);
        const expanded = shell.dataset.detailExpandable === "true" && expandedDetails.has(id);
        const button = root.querySelector(`[data-detail-toggle-id="${id}"]`);
        shell.classList.toggle("expanded", expanded);
        if (!button) return;
        const actionText = expanded ? t("todo.detail_collapse", "收起") : t("todo.detail_expand", "展开");
        button.setAttribute("aria-expanded", String(expanded));
        button.setAttribute("aria-label", actionText);
        button.title = actionText;
        button.querySelector(".sub-fold-icon")?.classList.toggle("expanded", expanded);
    });
}

function prepareDockMasonryMeasure(root) {
    if (root !== document.querySelector(".dock-list.masonry-list")) return;
    syncDockDetailDisclosures(root);
    if (!pendingExpandAllDetails || folded) return;
    pendingExpandAllDetails = false;
    expandedDetails = expandableDetailIDs(root);
    applyDockDetailExpansionState(root);
    persistDockCardExpansion();
}

function handleDockFold(event) {
    if (isClickThrough()) return;
    const id = Number(event.currentTarget.dataset.dockFold || 0);
    if (!id) return;
    if (expandedParents.has(id)) expandedParents.delete(id);
    else expandedParents.add(id);
    persistDockCardExpansion();
    render();
}

function persistDockCardExpansion() {
    writeCardExpansion(DOCK_EXPANSION_SCOPE, {subtasks: expandedParents, details: expandedDetails});
}

function setDockAllExpanded(expanded) {
    if (expanded) {
        expandedParents = new Set(todos.filter((todo) => !Number(todo.ParentID ?? todo.parent_id ?? 0) && dockChildrenOf(todo).length).map((todo) => Number(todo.ID ?? todo.id)));
        expandedDetails.clear();
        pendingExpandAllDetails = true;
    } else {
        pendingExpandAllDetails = false;
        expandedParents.clear();
        expandedDetails.clear();
    }
    persistDockCardExpansion();
    render();
}

function showDockListContextMenu(event) {
    if (event.target.closest(".todo-card,.dock-sub-row,button,a,input,select,textarea")) return;
    event.preventDefault();
    event.stopPropagation();
    document.querySelector(".dock-list-context-menu")?.remove();
    const menu = document.createElement("div");
    menu.className = "todo-context-menu dock-list-context-menu";
    menu.setAttribute("role", "menu");
    menu.innerHTML = `
      <div class="todo-context-title">${t("todo.list_menu_title", "列表显示")}</div>
      <button data-list-context-action="expand-all-cards" type="button"><span class="todo-context-icon">${icon("unfold", 15)}</span>${t("todo.expand_all_cards", "展开全部内容")}</button>
      <button data-list-context-action="collapse-all-cards" type="button"><span class="todo-context-icon">${icon("fold", 15)}</span>${t("todo.collapse_all_cards", "折叠全部内容")}</button>`;
    document.body.appendChild(menu);
    menu.style.left = `${Math.max(8, Math.min(event.clientX, innerWidth - menu.offsetWidth - 8))}px`;
    menu.style.top = `${Math.max(8, Math.min(event.clientY, innerHeight - menu.offsetHeight - 8))}px`;
    menu.querySelectorAll("[data-list-context-action]").forEach((button) => button.addEventListener("click", () => {
        menu.remove();
        setDockAllExpanded(button.dataset.listContextAction === "expand-all-cards");
    }));
    menu.querySelector("button")?.focus();
}

function scheduleText(todo) {
    const due = todo.DueAt ?? todo.due_at;
    const end = todo.EndAt ?? todo.end_at;
    const allDay = todo.AllDay ?? todo.all_day;
    if (due && end) return `${fmtDate(due, allDay)} - ${fmtDate(end, allDay)}`;
    if (end) return `${t("todo.ends", "Ends")} ${fmtDate(end, allDay)}`;
    if (due) return `${t("todo.starts", "Starts")} ${fmtDate(due, allDay)}`;
    return t("todo.no_date", "No date");
}

async function toggleFold() {
    if (isClickThrough()) return;
    const next = !folded;
    try {
        await call("SetTaskDockFolded", next);
        folded = next;
        render();
    } catch {
        // ignore
    }
}

async function togglePin() {
    if (isClickThrough()) return;
    dockPinned = await call("ToggleTaskDockPinned");
    render();
}

async function toggleThrough() {
    const enabled = await call("ToggleFloatingClickThrough");
    settings.ClickThrough = enabled;
    settings.click_through = enabled;
    render();
}

async function closeDock() {
    await call("CloseTaskDock").catch(() => {
    });
}

function closeDockContextMenu() {
    call("DockMenuHide").catch(() => {
    });
}

function showDockContextMenu(x, y) {
    call("ShowDockContextMenu", Math.round(x), Math.round(y)).catch(() => {
    });
}

async function handleDockAction(event) {
    if (isClickThrough()) return;
    const action = event.currentTarget.dataset.dockAction;
    const id = Number(event.currentTarget.dataset.id || 0);
    const todo = todos.find((item) => (item.ID ?? item.id) === id);
    if (!todo) return;
    if (action === "toggle-detail") {
        if (expandedDetails.has(id)) expandedDetails.delete(id);
        else expandedDetails.add(id);
        persistDockCardExpansion();
        render();
        return;
    }
    if (action === "recurring-source") {
        await call("OpenMainRecurring", Number(event.currentTarget.dataset.sourceId || 0));
        return;
    }
    if (action === "holiday-source") {
        await call("OpenMainHoliday", event.currentTarget.dataset.holidayKey || "", event.currentTarget.dataset.holidayDate || "");
        return;
    }
    if (action === "toggle") {
        try {
            const ok = await call("ConfirmCompleteTodo", id);
            if (!ok) return;
            showToast(t("todo.done_toast", "Todo completed"));
        } catch (err) {
            console.error("dock toggle todo failed", err);
        } finally {
            await reloadState();
        }
    }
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

function showToast(message) {
    const toast = document.querySelector("#dockToast");
    if (!toast) return;
    toast.textContent = message;
    toast.classList.add("show");
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => toast.classList.remove("show"), 1600);
}

async function reloadState() {
    let lastErr = null;
    for (let attempt = 0; attempt < 3; attempt++) {
        try {
            const state = await callWithTimeout("State", 12000);
            todos = state.Todos || state.todos || [];
            settings = state.Settings || {};
            i18n = state.I18N || state.i18n || {};
            rememberedCardExpansion = readCardExpansion(DOCK_EXPANSION_SCOPE);
            expandedParents = rememberedCardExpansion.subtasks;
            expandedDetails = rememberedCardExpansion.details;
            dockPinned = Boolean(state.DockPinned ?? state.dockPinned ?? (settingValue(settings, "WindowMode", "window_mode", "normal") === "topmost"));
            folded = Boolean(state.DockFolded ?? state.dockFolded);
            render();
            setTimeout(() => call("RefreshWindowHitArea", "taskdock").catch(() => {
            }), 0);
            return;
        } catch (err) {
            lastErr = err;
            await new Promise((r) => setTimeout(r, 240 * (attempt + 1)));
        }
    }
    applyI18n(i18n);
    renderBoot(lastErr?.message || t("app.load_failed", "Load failed"));
}

document.addEventListener("contextmenu", (event) => {
    event.preventDefault();
    if (!event.target.closest(".dock-title")) return;
    if (isClickThrough()) return;
    if (isInteractiveTarget(event.target)) return;
    showDockContextMenu(event.clientX, event.clientY);
});
document.addEventListener("click", () => {
    closeDockContextMenu();
    document.querySelector(".dock-list-context-menu")?.remove();
});
document.addEventListener("keydown", (event) => {
    if (event.key === "Escape") {
        closeDockContextMenu();
        document.querySelector(".dock-list-context-menu")?.remove();
    }
});
bindF5Refresh(() => reloadState());

window.shirashiDockToast = showToast;
window.shirashiDockSetAllExpanded = setDockAllExpanded;
window.addEventListener("shirashi-settings-change", () => reloadState().catch(() => {
}));
window.addEventListener("shirashi-todos-change", () => reloadState().catch(() => {
}));
window.addEventListener("storage", (event) => {
    if (event.key !== cardExpansionStorageKey(DOCK_EXPANSION_SCOPE)) return;
    rememberedCardExpansion = readCardExpansion(DOCK_EXPANSION_SCOPE);
    expandedParents = rememberedCardExpansion.subtasks;
    expandedDetails = rememberedCardExpansion.details;
    render();
});
watchThemeChanges(() => render());
renderBoot();
reloadState().catch((err) => {
    renderBoot(err?.message || "Load failed");
});
