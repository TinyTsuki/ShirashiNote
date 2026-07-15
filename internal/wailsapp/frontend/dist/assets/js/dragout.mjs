export function shouldOpenStickyFromDrag(point, bounds) {
    const x = Number(point?.x);
    const y = Number(point?.y);
    const left = Number(bounds?.x);
    const top = Number(bounds?.y);
    const width = Number(bounds?.width);
    const height = Number(bounds?.height);
    if (![x, y, left, top, width, height].every(Number.isFinite)) return false;
    if (x === 0 && y === 0) return false;
    if (width <= 0 || height <= 0) return false;
    return x < left || x > left + width || y < top || y > top + height;
}
