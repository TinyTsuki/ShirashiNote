import {computeMasonryLayout, createFrameBatcher} from "./masonry_layout.mjs";

const resizeObservers = new WeakMap();
const layoutControllers = new WeakMap();

function collectItems(host, itemSelector) {
    const columns = [...host.querySelectorAll(":scope > .masonry-column")];
    if (columns.length) return columns.flatMap((column) => [...column.children]);
    return [...host.querySelectorAll(itemSelector)];
}

function itemTodoKey(item, index) {
    const id = item.dataset?.todoId
        || item.getAttribute?.("data-todo-id")
        || item.querySelector?.("[data-todo-id]")?.dataset?.todoId
        || item.querySelector?.("[data-todo-id]")?.getAttribute?.("data-todo-id");
    return String(id || `index:${index}`);
}

function itemPositions(host, itemSelector) {
    const positions = new Map();
    collectItems(host, itemSelector).forEach((item, index) => {
        const rect = item.getBoundingClientRect();
        positions.set(itemTodoKey(item, index), {
            left: rect.left,
            top: rect.top,
            width: rect.width,
            height: rect.height,
        });
    });
    return positions;
}

function prefersReducedMotion() {
    return globalThis.matchMedia?.("(prefers-reduced-motion: reduce)")?.matches === true;
}

function animatePosition(item, from, to, options, isNew) {
    if (options.animate === false || prefersReducedMotion() || typeof item.animate !== "function") return;
    const duration = Math.max(0, Number(options.duration ?? 200));
    if (duration <= 0) return;

    item.getAnimations?.().forEach((animation) => animation.cancel());
    let keyframes;
    if (from) {
        const deltaX = from.left - to.left;
        const deltaY = from.top - to.top;
        if (Math.abs(deltaX) < 0.5 && Math.abs(deltaY) < 0.5) return;
        keyframes = [
            {transform: `translate(${deltaX}px, ${deltaY}px)`},
            {transform: "translate(0, 0)"},
        ];
    } else if (isNew) {
        keyframes = [
            {opacity: 0, transform: "translateY(6px) scale(.99)"},
            {opacity: 1, transform: "translateY(0) scale(1)"},
        ];
    } else {
        return;
    }

    const animation = item.animate(keyframes, {
        duration,
        easing: "cubic-bezier(.2,.8,.2,1)",
        fill: "both",
    });
    animation.finished.catch(() => {}).finally(() => animation.cancel());
}

function clearLayout(host, items) {
    host.classList.remove("masonry-active");
    host.style.height = "";
    delete host.dataset.masonryColumns;
    items.forEach((item) => {
        item.style.position = "";
        item.style.left = "";
        item.style.top = "";
        item.style.width = "";
    });
}

function controllerFor(host) {
    let controller = layoutControllers.get(host);
    if (controller) return controller;
    controller = {
        options: {},
        snapshot: undefined,
        batcher: createFrameBatcher(
            (callback) => requestAnimationFrame(callback),
            (handle) => cancelAnimationFrame(handle),
        ),
    };
    layoutControllers.set(host, controller);
    return controller;
}

/** 在完整重绘前保存卡片当前可见位置，供新 DOM 执行 FLIP。 */
export function captureMasonrySnapshot(host, options = {}) {
    if (!host) return null;
    const itemSelector = options.itemSelector || ":scope > .todo-group";
    const positions = itemPositions(host, itemSelector);
    return positions.size ? positions : null;
}

/** 对一个已经合并完成的界面状态执行一次批量测量和布局。 */
export function applyMasonry(host, options = {}, snapshot) {
    if (!host) return;
    const itemSelector = options.itemSelector || ":scope > .todo-group";
    const gap = Math.max(0, Number(options.gap ?? 10));
    const minColumnWidth = Math.max(1, Number(options.minColWidth ?? 300));
    const items = collectItems(host, itemSelector);

    if (host.querySelector(":scope > .empty-state") || !items.length) {
        clearLayout(host, items);
        return;
    }
    const containerWidth = host.clientWidth;
    if (containerWidth <= 0) return;

    const previousPositions = snapshot instanceof Map
        ? snapshot
        : host.classList.contains("masonry-active")
            ? itemPositions(host, itemSelector)
            : null;

    if (host.querySelector(":scope > .masonry-column")) host.replaceChildren(...items);
    const sizing = computeMasonryLayout({
        containerWidth,
        minColumnWidth,
        gap,
        items: items.map((item, index) => ({key: itemTodoKey(item, index), height: 0})),
    });

    items.forEach((item) => {
        item.getAnimations?.().forEach((animation) => animation.cancel());
        item.style.position = "absolute";
        item.style.width = `${sizing.columnWidth}px`;
    });
    options.prepareMeasure?.(host);

    const measured = items.map((item, index) => ({
        key: itemTodoKey(item, index),
        height: item.offsetHeight,
    }));
    const layout = computeMasonryLayout({containerWidth, minColumnWidth, gap, items: measured});

    host.classList.add("masonry-active");
    host.style.height = `${Math.ceil(layout.containerHeight)}px`;
    host.dataset.masonryColumns = String(layout.columnCount);
    layout.items.forEach((position, index) => {
        const item = items[index];
        item.style.left = `${position.x}px`;
        item.style.top = `${position.y}px`;
        item.style.width = `${position.width}px`;
    });

    options.beforeAnimate?.({host, layout});
    const hostRect = host.getBoundingClientRect();
    const hasSnapshot = snapshot instanceof Map;
    layout.items.forEach((position, index) => {
        const item = items[index];
        const target = {left: hostRect.left + position.x, top: hostRect.top + position.y};
        const previous = previousPositions?.get(position.key);
        animatePosition(item, previous, target, options, hasSnapshot && !previous);
    });
    options.afterLayout?.({host, layout});
}

export function scheduleMasonry(host, options = {}, snapshot) {
    if (!host) return;
    const controller = controllerFor(host);
    controller.options = options;
    if (snapshot instanceof Map) controller.snapshot = snapshot;
    controller.batcher.schedule(() => {
        const nextSnapshot = controller.snapshot;
        controller.snapshot = undefined;
        applyMasonry(host, controller.options, nextSnapshot);
    });
}

export function bindMasonryResize(host, options = {}) {
    if (!host || resizeObservers.has(host)) return;
    let lastWidth = Math.round(host.clientWidth);
    const observer = new ResizeObserver((entries) => {
        const width = Math.round(entries[0]?.contentRect?.width ?? host.clientWidth);
        if (Math.abs(width - lastWidth) < 2) return;
        lastWidth = width;
        scheduleMasonry(host, {...options, animate: false});
    });
    observer.observe(host);
    resizeObservers.set(host, observer);
}
