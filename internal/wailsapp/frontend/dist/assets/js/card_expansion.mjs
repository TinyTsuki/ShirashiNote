const STORAGE_KEY = "shirashi.todo-card-expansion.v1";
export const cardExpansionStorageKey = STORAGE_KEY;

export function readCardExpansion(storage = globalThis.localStorage) {
    try {
        const value = JSON.parse(storage?.getItem?.(STORAGE_KEY) || "{}");
        return {subtasks: new Set(normalizeIDs(value.subtasks)), details: new Set(normalizeIDs(value.details))};
    } catch {
        return {subtasks: new Set(), details: new Set()};
    }
}

export function writeCardExpansion(state, storage = globalThis.localStorage) {
    const value = {subtasks: normalizeIDs(state?.subtasks), details: normalizeIDs(state?.details)};
    try {
        storage?.setItem?.(STORAGE_KEY, JSON.stringify(value));
    } catch {
        // 持久化失败时保留当前窗口的内存状态。
    }
    return value;
}

function normalizeIDs(values) {
    return [...new Set(Array.from(values || []).map(Number).filter((value) => Number.isInteger(value) && value > 0))].sort((a, b) => a - b);
}
