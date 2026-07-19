import {applyAccessibility} from "./accessibility.mjs";
import {normalizeHexColor} from "./color_picker.mjs";
import {installCustomSelects} from "./custom_select.mjs";

export const DEFAULT_THEME_ID = "sakura";
export const CUSTOM_THEME_STORAGE_KEY = "shirashi.customThemes";

const REMOVED_THEME_ALIASES = {
    default: "sakura",
    default_dark: "sakura_dark",
    shirashi: "bai",
    shirashi_dark: "bai_dark",
    sky: "winter",
    sky_dark: "winter_dark",
};

export const themeGroups = [
    {
        id: "plant",
        nameKey: "theme.group.plant",
        themes: ["bai", "bai_dark", "sakura", "sakura_dark", "ginkgo", "ginkgo_dark", "narcissus", "narcissus_dark", "bamboo", "bamboo_dark"],
    },
    {
        id: "season",
        nameKey: "theme.group.season",
        themes: ["spring", "spring_dark", "summer", "summer_dark", "autumn", "autumn_dark", "winter", "winter_dark"],
    },
];

export const themes = {
    bai: palette("bai", "白芷 · 晨露", "#54BAB9", "#E38484", "#f7f5f0", "rgba(255,255,255,0.92)", "rgba(255,255,255,0.72)", "#6B4F4F", false, "#94a3b8", "#9ED2C6", "薄荷清润 · 像清晨的白芷"),
    bai_dark: palette("bai_dark", "白芷 · 夜雾", "#6ABAB2", "#D89090", "#080C0A", "#0C100E", "#101412", "#C4D8D0", true, "#587068", "#54BAB9", "深绿夜色 · 安静护眼"),
    sakura: palette("sakura", "樱花 · 初绽", "#E8889A", "#C65A5A", "#FFF8FA", "#FFFBFD", "#FFF0F5", "#6B4F4F", false, "#b8a0a0", "#F5A8B8", "淡淡樱粉 · 温柔日常"),
    sakura_dark: palette("sakura_dark", "樱花 · 夜樱", "#D89098", "#C87878", "#0C080A", "#100C0E", "#141012", "#DCC8CE", true, "#705860", "#C88898", "深樱夜色 · 柔和静谧"),
    ginkgo: palette("ginkgo", "银杏 · 午阳", "#C9A227", "#A67C00", "#FFFCF5", "#FFFEF8", "#FFF8E8", "#5C4A20", false, "#A89870", "#E5C76B", "暖金叶色 · 明亮沉稳"),
    ginkgo_dark: palette("ginkgo_dark", "银杏 · 暮金", "#C8B060", "#D89848", "#0A0906", "#0E0C08", "#121008", "#DED4C0", true, "#686050", "#B8A050", "暮秋金辉 · 低饱和暖调"),
    narcissus: palette("narcissus", "水仙 · 清晓", "#D4AF37", "#B8941F", "#FFFEF8", "#FFFFF8", "#FFF9E8", "#5C5020", false, "#A89878", "#F0E6A8", "淡黄清润 · 早春气息"),
    narcissus_dark: palette("narcissus_dark", "水仙 · 夜灯", "#C8BC88", "#D4A840", "#0A0906", "#0E0D08", "#121008", "#E0DCC4", true, "#686458", "#B8AC78", "暖黄夜灯 · 柔和聚焦"),
    bamboo: palette("bamboo", "青竹 · 新雨", "#4A9B6E", "#2E7D52", "#F5FBF7", "#F8FDF9", "#EEF7F0", "#1E4620", false, "#5E8A66", "#7CB899", "翠竹新绿 · 清爽自然"),
    bamboo_dark: palette("bamboo_dark", "青竹 · 夜风", "#68A880", "#70B878", "#060A08", "#080E0A", "#0C1210", "#C4D8CC", true, "#506860", "#68A880", "竹影夜风 · 清凉护眼"),
    spring: palette("spring", "春日 · 桃夭", "#E8889A", "#54BAB9", "#FFFAFC", "#FFFBFD", "#FFF5F8", "#6B4F4F", false, "#b8a0a0", "#F5A8B8", "桃粉新绿 · 万物初醒"),
    spring_dark: palette("spring_dark", "春日 · 夜雨", "#D89098", "#6ABAB2", "#0A0810", "#0E0C14", "#121018", "#DCC8D4", true, "#685868", "#C88898", "夜雨春声 · 温柔低饱和"),
    summer: palette("summer", "夏日 · 清阴", "#2E7D32", "#EF6C00", "#F6FFF7", "#F8FFF9", "#EEF7F0", "#1E4620", false, "#5E8A66", "#66BB6A", "浓绿蝉鸣 · 生机盎然"),
    summer_dark: palette("summer_dark", "夏日 · 萤火", "#70B878", "#D89848", "#060A08", "#080E0A", "#0C1210", "#C4D8CC", true, "#506860", "#70B878", "夏夜萤火 · 柔和护眼"),
    autumn: palette("autumn", "秋日 · 橘暖", "#E65100", "#BF360C", "#FFFAF5", "#FFFBF5", "#FFF3E0", "#4A2808", false, "#9A7550", "#FF9800", "橙黄暖意 · 收获时节"),
    autumn_dark: palette("autumn_dark", "秋日 · 寒露", "#C89850", "#C87860", "#0A0806", "#0E0C08", "#121008", "#DED0C0", true, "#686050", "#B89048", "寒露夜色 · 沉稳暖调"),
    winter: palette("winter", "冬日 · 晴雪", "#1976D2", "#0D47A1", "#F5FAFF", "#F8FAFD", "#E3F2FD", "#1A3050", false, "#5A7898", "#64B5F6", "冰蓝清冽 · 静思专注"),
    winter_dark: palette("winter_dark", "冬日 · 星夜", "#78A8D0", "#5898C8", "#060810", "#080C14", "#0C1018", "#C4D0DC", true, "#505868", "#78A8D0", "冬夜星雪 · 深蓝静谧"),
};

function palette(id, name, accent, urgent, chrome, bg, sidebar, text, dark, muted, mint, desc) {
    const inputBg = dark ? colorMix(bg, "#ffffff", 0.06) : "#f8fafc";
    const panelBg = dark ? colorMix(chrome, bg, 0.55) : sidebar;
    const cardBg = dark ? sidebar : bg;
    const lineColor = dark ? colorMix(chrome, "#ffffff", 0.10) : "rgba(255,255,255,0.50)";
    const hoverBg = dark ? colorMix(bg, "#ffffff", 0.08) : "rgba(255, 255, 255, 0.80)";
    const hoverSoft = dark ? colorMix(bg, "#ffffff", 0.05) : "rgba(255, 255, 255, 0.70)";
    return {
        id,
        name,
        desc,
        accent,
        urgent,
        chrome,
        bg,
        sidebar,
        text,
        dark,
        muted,
        mint: mint || accent,
        line: lineColor,
        panel: panelBg,
        card: cardBg,
        input: inputBg,
        inputText: text,
        navText: dark ? colorMix(text, muted, 0.42) : muted,
        titleText: text,
        cardBorder: dark ? colorMix(chrome, "#ffffff", 0.12) : "rgba(148,163,184,0.22)",
        scroll: mint || accent,
        placeholder: dark ? colorMix(muted, text, 0.35) : "#cbd5e1",
        surfaceHover: hoverBg,
        surfaceSoft: hoverSoft,
    };
}

function colorMix(a, b, t) {
    const pa = hexRgba(a);
    const pb = hexRgba(b);
    if (!pa || !pb) return b;
    const mix = (x, y) => Math.round(x + (y - x) * t);
    return rgbaHex(mix(pa.r, pb.r), mix(pa.g, pb.g), mix(pa.b, pb.b), mix(pa.a, pb.a));
}

function hexRgba(hex) {
    const raw = String(hex || "").replace("#", "");
    if (raw.length !== 6 && raw.length !== 8) return null;
    return {
        r: parseInt(raw.slice(0, 2), 16),
        g: parseInt(raw.slice(2, 4), 16),
        b: parseInt(raw.slice(4, 6), 16),
        a: raw.length === 8 ? parseInt(raw.slice(6, 8), 16) : 255,
    };
}

function rgbaHex(r, g, b, a = 255) {
    const parts = [r, g, b, a].map((value) => Math.max(0, Math.min(255, value)).toString(16).padStart(2, "0").toUpperCase());
    return `#${parts.slice(0, a >= 255 ? 3 : 4).join("")}`;
}

function colorWithOpacity(value, opacity) {
    const parsed = hexRgba(value);
    if (!parsed) return value;
    return rgbaHex(parsed.r, parsed.g, parsed.b, Math.round(parsed.a * opacity));
}

function normalizeHex(value, fallback) {
    return normalizeHexColor(value, fallback);
}

export function normalizeCustomTheme(input = {}) {
    const dark = Boolean(input.dark);
    const accent = normalizeHex(input.accent, dark ? "#78A8D0" : "#54BAB9");
    const bg = normalizeHex(input.bg, dark ? "#0C1014" : "#F7FAF9");
    const text = normalizeHex(input.text, dark ? "#D6E0DC" : "#28433A");
    const urgent = normalizeHex(input.urgent, dark ? "#D89090" : "#C65A5A");
    const rawID = String(input.id || "").trim().toLocaleLowerCase().replace(/[^a-z0-9_-]+/g, "-").replace(/^-+|-+$/g, "");
    const id = rawID.startsWith("custom-") ? rawID : `custom-${rawID || Date.now().toString(36)}`;
    const name = String(input.name || "自定义主题").trim().slice(0, 40) || "自定义主题";
    const chrome = dark ? colorMix(bg, "#000000", 0.18) : colorMix(bg, "#FFFFFF", 0.45);
    const sidebar = dark ? colorMix(bg, "#FFFFFF", 0.05) : colorMix(bg, accent, 0.08);
    return palette(id, name, accent, urgent, chrome, bg, sidebar, text, dark, colorMix(text, bg, 0.48), accent, "自定义配色");
}

export function readCustomThemes(storage = globalThis.localStorage) {
    if (!storage) return [];
    try {
        const parsed = JSON.parse(storage.getItem(CUSTOM_THEME_STORAGE_KEY) || "[]");
        return Array.isArray(parsed) ? parsed.map(normalizeCustomTheme).slice(0, 12) : [];
    } catch {
        return [];
    }
}

export function saveCustomTheme(input, storage = globalThis.localStorage) {
    const theme = normalizeCustomTheme(input);
    const list = readCustomThemes(storage).filter((item) => item.id !== theme.id);
    list.push(theme);
    storage?.setItem(CUSTOM_THEME_STORAGE_KEY, JSON.stringify(list.slice(-12)));
    return theme;
}

export function deleteCustomTheme(id, storage = globalThis.localStorage) {
    const list = readCustomThemes(storage).filter((item) => item.id !== id);
    storage?.setItem(CUSTOM_THEME_STORAGE_KEY, JSON.stringify(list));
    return list;
}

export function themeById(id, storage = globalThis.localStorage) {
    return themes[id] || readCustomThemes(storage).find((theme) => theme.id === id) || null;
}

export function normalizeThemeId(id) {
    const raw = (id || "").trim();
    const resolved = REMOVED_THEME_ALIASES[raw] || raw || DEFAULT_THEME_ID;
    return themeById(resolved) ? resolved : DEFAULT_THEME_ID;
}

export function currentThemeId() {
    return normalizeThemeId(localStorage.getItem("shirashi.theme"));
}

export function currentTheme() {
    return themeById(currentThemeId()) || themes[DEFAULT_THEME_ID];
}

export function setThemeId(id) {
    const normalized = normalizeThemeId(id);
    localStorage.setItem("shirashi.theme", normalized);
    applyTheme(themeById(normalized) || themes[DEFAULT_THEME_ID]);
    window.dispatchEvent(new CustomEvent("shirashi-theme", {detail: normalized}));
    try {
        new BroadcastChannel("shirashi-theme").postMessage(normalized);
    } catch {
        // Optional best-effort sync.
    }
}

export function applyStoredTheme() {
    const id = currentThemeId();
    const stored = localStorage.getItem("shirashi.theme");
    if (stored !== id) {
        localStorage.setItem("shirashi.theme", id);
    }
    applyTheme(themeById(id) || themes[DEFAULT_THEME_ID]);
    applyAccessibility();
}

export function watchThemeChanges(onChange) {
    const apply = (reason = "theme") => {
        applyStoredTheme();
        onChange?.(currentThemeId(), reason);
    };
    window.addEventListener("storage", (event) => {
        if (event.key === "shirashi.theme") apply("theme");
    });
    window.addEventListener("shirashi-theme", () => apply("theme"));
    window.addEventListener("shirashi-accessibility", () => apply("accessibility"));
    try {
        const channel = new BroadcastChannel("shirashi-theme");
        channel.onmessage = () => apply("theme");
    } catch {
        // BroadcastChannel is not required for runtime correctness.
    }
    try {
        const accessibilityChannel = new BroadcastChannel("shirashi-accessibility");
        accessibilityChannel.onmessage = () => apply("accessibility");
    } catch {
        // BroadcastChannel is not required for runtime correctness.
    }
}

export function applyTheme(theme) {
    const root = document.documentElement;
    root.dataset.themeMode = theme.dark ? "dark" : "light";
    root.style.colorScheme = theme.dark ? "dark" : "light";
    const vars = {
        accent: theme.accent,
        "accent-soft": colorWithOpacity(theme.mint || theme.accent, 0.2),
        mint: theme.mint || theme.accent,
        urgent: theme.urgent,
        chrome: theme.chrome,
        bg: theme.bg,
        sidebar: theme.sidebar,
        text: theme.text,
        muted: theme.muted,
        line: theme.line,
        panel: theme.panel,
        card: theme.card,
        input: theme.input,
        "input-text": theme.inputText,
        "nav-text": theme.navText,
        "title-text": theme.titleText,
        "card-border": theme.cardBorder,
        scroll: theme.scroll,
        placeholder: theme.placeholder,
        "surface-hover": theme.surfaceHover,
        "surface-soft": theme.surfaceSoft,
        "radius-sm": "10px",
        "radius-md": "16px",
        "radius-lg": "20px",
        shadow: theme.dark ? "0 24px 64px rgba(0,0,0,.52)" : "0 8px 32px rgba(107,79,79,0.08)",
    };
    Object.entries(vars).forEach(([key, value]) => root.style.setProperty(`--${key}`, value));
    document.documentElement.style.background = "transparent";
    document.body.style.background = "transparent";
}
installCustomSelects();
