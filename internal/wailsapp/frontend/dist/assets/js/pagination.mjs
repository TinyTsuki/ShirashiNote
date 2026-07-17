const PAGE_SIZE_OPTIONS = {
    todo: [6, 12, 24, 48],
    recurring: [6, 9, 18, 36],
};

export function pageSizeOptions(scope = "todo") {
    return [...(PAGE_SIZE_OPTIONS[scope] || PAGE_SIZE_OPTIONS.todo)];
}

export function normalizePageSize(scope, value) {
    const options = pageSizeOptions(scope);
    const size = Math.floor(Number(value));
    return options.includes(size) ? size : options[1];
}

export function paginate(items, page = 1, pageSize = 12) {
    const source = Array.isArray(items) ? items : [];
    const size = Math.max(1, Math.floor(Number(pageSize)) || 12);
    const totalPages = Math.max(1, Math.ceil(source.length / size));
    const current = Math.max(1, Math.min(totalPages, Math.floor(Number(page)) || 1));
    const start = (current - 1) * size;
    return {items: source.slice(start, start + size), page: current, pageSize: size, total: source.length, totalPages};
}

export function pageTokens(page, totalPages) {
    const total = Math.max(1, Math.floor(Number(totalPages)) || 1);
    const current = Math.max(1, Math.min(total, Math.floor(Number(page)) || 1));
    if (total <= 7) return Array.from({length: total}, (_, index) => index + 1);
    const ordered = [...new Set([1, total, current - 1, current, current + 1])]
        .filter((value) => value >= 1 && value <= total)
        .sort((a, b) => a - b);
    const out = [];
    ordered.forEach((value, index) => {
        const previous = ordered[index - 1];
        if (index > 0 && value - previous > 1) out.push(`ellipsis-${value < current ? "left" : "right"}`);
        out.push(value);
    });
    return out;
}
