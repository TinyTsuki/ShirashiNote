let messages = {};
let languages = [
    {Code: "auto", Name: "System default"},
    {Code: "zh", Name: "Chinese"},
    {Code: "en", Name: "English"},
];
let active = "zh";

export function applyI18n(bundle = {}) {
    messages = bundle.Messages || bundle.messages || messages || {};
    languages = bundle.Languages || bundle.languages || languages;
    active = bundle.Active || bundle.active || active;
    document.documentElement.lang = active === "zh" ? "zh-CN" : active;
}

export function t(key, fallback = key, ...args) {
    let text = messages[key] || fallback || key;
    args.forEach((value) => {
        text = text.replace(/%[ds]/, String(value));
    });
    return text;
}

export function langOptions(selected) {
    return languages.map((lang) => {
        const code = lang.Code || lang.code;
        const name = lang.Name || lang.name || code;
        return `<option value="${escapeHtml(code)}" ${selected === code ? "selected" : ""}>${escapeHtml(name)}</option>`;
    }).join("");
}

export function activeLang() {
    return active;
}

export function escapeHtml(value) {
    return String(value ?? "").replace(/[&<>"']/g, (ch) => ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#39;"
    }[ch]));
}
