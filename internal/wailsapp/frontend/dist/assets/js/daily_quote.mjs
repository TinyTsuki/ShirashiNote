export const DAILY_QUOTES = [
    {text: "知者不惑，仁者不忧，勇者不惧。", source: "《论语》"},
    {text: "不积跬步，无以至千里。", source: "《荀子》"},
    {text: "日日行，不怕千万里。", source: "《格言联璧》"},
    {text: "一寸光阴不可轻。", source: "朱熹"},
    {text: "为者常成，行者常至。", source: "《晏子春秋》"},
    {text: "慎终如始，则无败事。", source: "《道德经》"},
    {text: "凡事预则立，不预则废。", source: "《礼记》"},
    {text: "路虽远，行则将至。", source: "《荀子》"},
    {text: "功崇惟志，业广惟勤。", source: "《尚书》"},
    {text: "博观而约取，厚积而薄发。", source: "苏轼"},
    {text: "欲速则不达，见小利则大事不成。", source: "《论语》"},
    {text: "岁不寒，无以知松柏。", source: "《荀子》"},
];

export const DAILY_QUOTE_DISMISS_KEY = "shirashi.daily_quote.dismissed";

export function quoteDayKey(value = new Date()) {
    const date = value instanceof Date ? value : new Date(value);
    const pad = (part) => String(part).padStart(2, "0");
    return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

export function dismissQuoteForToday(storage = globalThis.localStorage, value = new Date()) {
    storage?.setItem?.(DAILY_QUOTE_DISMISS_KEY, quoteDayKey(value));
}

export function isQuoteDismissedToday(storage = globalThis.localStorage, value = new Date()) {
    return storage?.getItem?.(DAILY_QUOTE_DISMISS_KEY) === quoteDayKey(value);
}

export function quoteForDate(value = new Date(), quotes = DAILY_QUOTES) {
    if (!Array.isArray(quotes) || !quotes.length) return {text: "", source: ""};
    const date = value instanceof Date ? value : new Date(value);
    const seed = date.getFullYear() * 372 + (date.getMonth() + 1) * 31 + date.getDate();
    return quotes[Math.abs(seed) % quotes.length];
}
