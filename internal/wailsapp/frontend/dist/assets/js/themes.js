export const DEFAULT_THEME_ID = "sakura";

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
    bai_dark: palette("bai_dark", "白芷 · 夜雾", "#7ECFC8", "#F7A4A4", "#1a2420", "#141c18", "#1c2822", "#E8F5F0", true, "#8aa89e", "#54BAB9", "深绿夜色 · 安静护眼"),
    sakura: palette("sakura", "樱花 · 初绽", "#E8889A", "#C65A5A", "#FFF8FA", "#FFFBFD", "#FFF0F5", "#6B4F4F", false, "#b8a0a0", "#F5A8B8", "淡淡樱粉 · 温柔日常"),
    sakura_dark: palette("sakura_dark", "樱花 · 夜樱", "#F7A4A4", "#FF8A8A", "#1a1214", "#221418", "#2a1a20", "#FFF0F5", true, "#b898a0", "#F7A4A4", "深樱夜色 · 柔和静谧"),
    ginkgo: palette("ginkgo", "银杏 · 午阳", "#C9A227", "#A67C00", "#FFFCF5", "#FFFEF8", "#FFF8E8", "#5C4A20", false, "#A89870", "#E5C76B", "暖金叶色 · 明亮沉稳"),
    ginkgo_dark: palette("ginkgo_dark", "银杏 · 暮金", "#E5C76B", "#FFB74D", "#1A1408", "#221808", "#2A2010", "#FFF8E1", true, "#B8A080", "#E5C76B", "暮秋金辉 · 低饱和暖调"),
    narcissus: palette("narcissus", "水仙 · 清晓", "#D4AF37", "#B8941F", "#FFFEF8", "#FFFFF8", "#FFF9E8", "#5C5020", false, "#A89878", "#F0E6A8", "淡黄清润 · 早春气息"),
    narcissus_dark: palette("narcissus_dark", "水仙 · 夜灯", "#F0E6A8", "#FFD54F", "#1A1810", "#221E12", "#2A2418", "#FFFDE7", true, "#B8A888", "#F0E6A8", "暖黄夜灯 · 柔和聚焦"),
    bamboo: palette("bamboo", "青竹 · 新雨", "#4A9B6E", "#2E7D52", "#F5FBF7", "#F8FDF9", "#EEF7F0", "#1E4620", false, "#5E8A66", "#7CB899", "翠竹新绿 · 清爽自然"),
    bamboo_dark: palette("bamboo_dark", "青竹 · 夜风", "#7CB899", "#81C784", "#0F1A14", "#142018", "#1A2820", "#E8F5E9", true, "#8FA898", "#7CB899", "竹影夜风 · 清凉护眼"),
    spring: palette("spring", "春日 · 桃夭", "#E8889A", "#54BAB9", "#FFFAFC", "#FFFBFD", "#FFF5F8", "#6B4F4F", false, "#b8a0a0", "#F5A8B8", "桃粉新绿 · 万物初醒"),
    spring_dark: palette("spring_dark", "春日 · 夜雨", "#F7A4A4", "#7ECFC8", "#1a1218", "#22141c", "#2a1a24", "#FFF0F5", true, "#b898a8", "#F5A8B8", "夜雨春声 · 温柔低饱和"),
    summer: palette("summer", "夏日 · 清阴", "#2E7D32", "#EF6C00", "#F6FFF7", "#F8FFF9", "#EEF7F0", "#1E4620", false, "#5E8A66", "#66BB6A", "浓绿蝉鸣 · 生机盎然"),
    summer_dark: palette("summer_dark", "夏日 · 萤火", "#81C784", "#FFB74D", "#0A1810", "#0F2218", "#142A1E", "#E8F5E9", true, "#8FA898", "#81C784", "夏夜萤火 · 柔和护眼"),
    autumn: palette("autumn", "秋日 · 橘暖", "#E65100", "#BF360C", "#FFFAF5", "#FFFBF5", "#FFF3E0", "#4A2808", false, "#9A7550", "#FF9800", "橙黄暖意 · 收获时节"),
    autumn_dark: palette("autumn_dark", "秋日 · 寒露", "#FFB74D", "#FF8A65", "#1A1208", "#261808", "#331F0A", "#FFF8E1", true, "#B8A080", "#FFB74D", "寒露夜色 · 沉稳暖调"),
    winter: palette("winter", "冬日 · 晴雪", "#1976D2", "#0D47A1", "#F5FAFF", "#F8FAFD", "#E3F2FD", "#1A3050", false, "#5A7898", "#64B5F6", "冰蓝清冽 · 静思专注"),
    winter_dark: palette("winter_dark", "冬日 · 星夜", "#90CAF9", "#64B5F6", "#0A1420", "#0E1928", "#142236", "#E3F2FD", true, "#8AA0B8", "#90CAF9", "冬夜星雪 · 深蓝静谧"),
};

function palette(id, name, accent, urgent, chrome, bg, sidebar, text, dark, muted, mint, desc) {
    const inputBg = dark ? "rgba(255,255,255,.10)" : "#f8fafc";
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
        line: dark ? "rgba(255,255,255,.12)" : "rgba(255,255,255,0.50)",
        panel: dark ? "rgba(255,255,255,.06)" : sidebar,
        card: dark ? "rgba(255,255,255,.055)" : bg,
        input: inputBg,
        inputText: text,
        navText: dark ? colorMix(text, muted, 0.42) : muted,
        titleText: text,
        cardBorder: dark ? "rgba(255,255,255,.10)" : "rgba(148,163,184,0.22)",
        scroll: mint || accent,
        placeholder: dark ? colorMix(muted, text, 0.35) : "#cbd5e1",
    };
}

function colorMix(a, b, t) {
    const pa = hexRgb(a);
    const pb = hexRgb(b);
    if (!pa || !pb) return b;
    const mix = (x, y) => Math.round(x + (y - x) * t);
    return `#${[mix(pa.r, pb.r), mix(pa.g, pb.g), mix(pa.b, pb.b)].map((v) => v.toString(16).padStart(2, "0")).join("")}`;
}

function hexRgb(hex) {
    const raw = hex.replace("#", "");
    if (raw.length !== 6) return null;
    return {
        r: parseInt(raw.slice(0, 2), 16),
        g: parseInt(raw.slice(2, 4), 16),
        b: parseInt(raw.slice(4, 6), 16),
    };
}

export function normalizeThemeId(id) {
    const raw = (id || "").trim();
    const resolved = REMOVED_THEME_ALIASES[raw] || raw || DEFAULT_THEME_ID;
    return themes[resolved] ? resolved : DEFAULT_THEME_ID;
}

export function currentThemeId() {
    return normalizeThemeId(localStorage.getItem("shirashi.theme"));
}

export function currentTheme() {
    return themes[currentThemeId()];
}

export function setThemeId(id) {
    const normalized = normalizeThemeId(id);
    localStorage.setItem("shirashi.theme", normalized);
    applyTheme(themes[normalized]);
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
    applyTheme(themes[id]);
}

export function watchThemeChanges(onChange) {
    const apply = () => {
        applyStoredTheme();
        onChange?.(currentThemeId());
    };
    window.addEventListener("storage", (event) => {
        if (event.key === "shirashi.theme") apply();
    });
    window.addEventListener("shirashi-theme", apply);
    try {
        const channel = new BroadcastChannel("shirashi-theme");
        channel.onmessage = apply;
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
        "accent-soft": `${theme.mint || theme.accent}33`,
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
        "radius-sm": "10px",
        "radius-md": "16px",
        "radius-lg": "20px",
        shadow: theme.dark ? "0 24px 64px rgba(0,0,0,.38)" : "0 8px 32px rgba(107,79,79,0.08)",
    };
    Object.entries(vars).forEach(([key, value]) => root.style.setProperty(`--${key}`, value));
    document.documentElement.style.background = theme.chrome;
    document.body.style.background = theme.chrome;
}
