const resizeObservers = new WeakMap();

function collectItems(host, itemSelector) {
    const items = [];
    host.querySelectorAll(".masonry-column").forEach((column) => {
        [...column.children].forEach((node) => items.push(node));
    });
    if (!items.length) {
        host.querySelectorAll(itemSelector).forEach((node) => items.push(node));
    }
    return items;
}

function itemTodoKey(item) {
    const id = item.dataset?.todoId
        || item.getAttribute?.("data-todo-id")
        || item.querySelector?.("[data-todo-id]")?.dataset?.todoId
        || item.querySelector?.("[data-todo-id]")?.getAttribute?.("data-todo-id");
    const folded = item.classList.contains("subs-collapsed")
        || item.querySelector?.(".todo-parent.subs-collapsed, .todo-card.subs-collapsed");
    return `${id}:${folded ? "c" : "e"}`;
}

function masonrySignature(host, items, colCount) {
    const ids = items.map((item) => itemTodoKey(item)).join("|");
    return `${colCount}:${Math.round(host.clientWidth)}:${ids}`;
}

/** 按列高最短分配卡片，实现砌体瀑布流 */
export function applyMasonry(host, options = {}) {
    if (!host) return;
    const itemSelector = options.itemSelector || ":scope > .todo-group";
    const gap = Number(options.gap ?? 10);
    const minColWidth = Number(options.minColWidth ?? 300);

    if (host.querySelector(":scope > .empty-state")) {
        host.classList.remove("masonry-active");
        host.dataset.masonrySig = "";
        return;
    }

    const items = collectItems(host, itemSelector);
    if (!items.length) {
        host.classList.remove("masonry-active");
        host.dataset.masonrySig = "";
        return;
    }

    const width = host.clientWidth;
    if (width <= 0) return;

    const colCount = Math.max(1, Math.floor((width + gap) / (minColWidth + gap)));
    const signature = masonrySignature(host, items, colCount);
    if (host.dataset.masonrySig === signature && host.classList.contains("masonry-active")) {
        return;
    }
    const colWidth = (width - gap * (colCount - 1)) / colCount;
    const buckets = Array.from({length: colCount}, () => []);
    const heights = Array(colCount).fill(0);

    host.replaceChildren(...items);
    items.forEach((item) => {
        item.style.width = `${colWidth}px`;
    });
    items.forEach((item) => {
        const h = item.offsetHeight;
        let idx = 0;
        for (let i = 1; i < colCount; i++) {
            if (heights[i] < heights[idx]) idx = i;
        }
        buckets[idx].push(item);
        heights[idx] += h + gap;
        item.style.width = "";
    });

    host.replaceChildren();
    host.classList.add("masonry-active");
    buckets.forEach((bucket) => {
        const column = document.createElement("div");
        column.className = "masonry-column";
        bucket.forEach((item) => column.appendChild(item));
        host.appendChild(column);
    });
    host.dataset.masonrySig = signature;
}

export function scheduleMasonry(host, options = {}) {
    if (!host) return;
    requestAnimationFrame(() => {
        applyMasonry(host, options);
    });
}

export function bindMasonryResize(host, options = {}) {
    if (!host || resizeObservers.has(host)) return;
    let timer = 0;
    let lastWidth = 0;
    const ro = new ResizeObserver(() => {
        const width = host.clientWidth;
        if (Math.abs(width - lastWidth) < 2) return;
        lastWidth = width;
        clearTimeout(timer);
        timer = setTimeout(() => scheduleMasonry(host, options), 80);
    });
    ro.observe(host);
    resizeObservers.set(host, ro);
}
