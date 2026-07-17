const LEGACY_STORAGE_KEY = "shirashi.todo-card-expansion.v1";
const STORAGE_KEYS = {
    main: "shirashi.todo-card-expansion.main.v1",
    dock: "shirashi.todo-card-expansion.dock.v1",
};

export function cardExpansionStorageKey(scope = "main") {
    return STORAGE_KEYS[scope] || STORAGE_KEYS.main;
}

export function readCardExpansion(scope = "main", storage = globalThis.localStorage) {
    try {
        const stored = storage?.getItem?.(cardExpansionStorageKey(scope)) ?? storage?.getItem?.(LEGACY_STORAGE_KEY);
        const value = JSON.parse(stored || "{}");
        return {subtasks: new Set(normalizeIDs(value.subtasks)), details: new Set(normalizeIDs(value.details))};
    } catch {
        return {subtasks: new Set(), details: new Set()};
    }
}

export function writeCardExpansion(scope = "main", state, storage = globalThis.localStorage) {
    const value = {subtasks: normalizeIDs(state?.subtasks), details: normalizeIDs(state?.details)};
    try {
        storage?.setItem?.(cardExpansionStorageKey(scope), JSON.stringify(value));
    } catch {
        // 持久化失败时保留当前窗口的内存状态。
    }
    return value;
}

function normalizeIDs(values) {
    return [...new Set(Array.from(values || []).map(Number).filter((value) => Number.isInteger(value) && value > 0))].sort((a, b) => a - b);
}
