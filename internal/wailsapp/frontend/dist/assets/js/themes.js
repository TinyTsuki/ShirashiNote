export const themes = {
    default: palette("default", "白芷（默认）", "#0d9488", "#e11d48", "#d1d1d6", "#ffffff", "#f4f4f5", "#18181b", false),
    default_dark: palette("default_dark", "暗香", "#2dd4bf", "#fb7185", "#111113", "#18181b", "#09090b", "#f4f4f5", true),
    spring: palette("spring", "春生", "#16a34a", "#be123c", "#dbeedd", "#f6fff8", "#e8f7eb", "#16351e", false),
    spring_dark: palette("spring_dark", "惊蛰", "#4ade80", "#fb7185", "#061d17", "#0c3b2f", "#06261f", "#ecfdf5", true),
    summer: palette("summer", "夏长", "#0284c7", "#ea580c", "#d7e8ef", "#f4fbff", "#e3f3fb", "#103246", false),
    summer_dark: palette("summer_dark", "萤火", "#38bdf8", "#fb923c", "#061722", "#082f49", "#0c2437", "#f0f9ff", true),
    autumn: palette("autumn", "秋收", "#d97706", "#991b1b", "#eadfcd", "#fffaf0", "#f7edd8", "#4a2c0a", false),
    autumn_dark: palette("autumn_dark", "寒露", "#fbbf24", "#ef4444", "#1f1208", "#451a03", "#2b1608", "#fffbeb", true),
    winter: palette("winter", "冬藏", "#4f46e5", "#4338ca", "#dfe3eb", "#f8fafc", "#edf1f7", "#1e293b", false),
    winter_dark: palette("winter_dark", "大雪", "#818cf8", "#a5b4fc", "#0b1020", "#101827", "#172033", "#f1f5f9", true),
};

function palette(id, name, accent, urgent, chrome, bg, sidebar, text, dark) {
    return {
        id,
        name,
        accent,
        urgent,
        chrome,
        bg,
        sidebar,
        text,
        dark,
        muted: dark ? "#a7b0bf" : "#707985",
        line: dark ? "rgba(255,255,255,.12)" : "rgba(24,24,27,.10)",
        panel: dark ? "rgba(255,255,255,.07)" : "#f3f3f4",
        card: dark ? "rgba(255,255,255,.055)" : "#ffffff",
        input: dark ? "rgba(255,255,255,.08)" : "#f3f3f4",
        inputText: text,
        navText: dark ? "#d3d9e4" : "#555b64",
        titleText: text,
        cardBorder: dark ? "rgba(255,255,255,.12)" : "#ededf0",
        scroll: accent,
    };
}

export function currentThemeId() {
    return localStorage.getItem("shirashi.theme") || "default";
}

export function currentTheme() {
    return themes[currentThemeId()] || themes.default;
}

export function setThemeId(id) {
    localStorage.setItem("shirashi.theme", id);
    applyTheme(themes[id] || themes.default);
    window.dispatchEvent(new CustomEvent("shirashi-theme", {detail: id}));
    try {
        new BroadcastChannel("shirashi-theme").postMessage(id);
    } catch {
        // Optional best-effort sync.
    }
}

export function applyStoredTheme() {
    applyTheme(currentTheme());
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
    const vars = {
        accent: theme.accent,
        "accent-soft": `${theme.accent}22`,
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
        shadow: theme.dark ? "0 26px 70px rgba(0,0,0,.42)" : "0 26px 70px rgba(24,24,27,.18)",
    };
    Object.entries(vars).forEach(([key, value]) => root.style.setProperty(`--${key}`, value));
}
