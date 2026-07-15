function finiteNumber(value, fallback = 0) {
    const number = Number(value);
    return Number.isFinite(number) ? number : fallback;
}

function nonNegative(value, fallback = 0) {
    return Math.max(0, finiteNumber(value, fallback));
}

/** 根据卡片高度计算稳定的最短列瀑布流坐标。 */
export function computeMasonryLayout(options = {}) {
    const containerWidth = nonNegative(options.containerWidth);
    const gap = nonNegative(options.gap);
    const requestedMinWidth = finiteNumber(options.minColumnWidth);
    const minColumnWidth = requestedMinWidth > 0
        ? requestedMinWidth
        : Math.max(1, containerWidth);
    const sourceItems = Array.isArray(options.items) ? options.items : [];

    if (containerWidth <= 0 || !sourceItems.length) {
        return {columnCount: 0, columnWidth: 0, containerHeight: 0, items: []};
    }

    const columnCount = Math.max(1, Math.floor((containerWidth + gap) / (minColumnWidth + gap)));
    const columnWidth = (containerWidth - gap * (columnCount - 1)) / columnCount;
    const columnHeights = Array(columnCount).fill(0);
    const items = sourceItems.map((source, index) => {
        const height = nonNegative(source?.height);
        let column = 0;
        for (let candidate = 1; candidate < columnCount; candidate++) {
            if (columnHeights[candidate] < columnHeights[column]) column = candidate;
        }
        const x = column * (columnWidth + gap);
        const y = columnHeights[column];
        columnHeights[column] += height + gap;
        return {
            key: String(source?.key ?? index),
            x,
            y,
            width: columnWidth,
            height,
            column,
        };
    });
    const containerHeight = Math.max(0, Math.max(...columnHeights) - gap);
    return {columnCount, columnWidth, containerHeight, items};
}

/** 将同一动画帧内的请求合并，只执行最新任务。 */
export function createFrameBatcher(requestFrame, cancelFrame = () => {}) {
    let frameHandle = null;
    let latestTask = null;

    return {
        schedule(task) {
            latestTask = typeof task === "function" ? task : null;
            if (frameHandle !== null) return;
            frameHandle = requestFrame(() => {
                frameHandle = null;
                const run = latestTask;
                latestTask = null;
                run?.();
            });
        },
        cancel() {
            if (frameHandle !== null) cancelFrame(frameHandle);
            frameHandle = null;
            latestTask = null;
        },
    };
}
