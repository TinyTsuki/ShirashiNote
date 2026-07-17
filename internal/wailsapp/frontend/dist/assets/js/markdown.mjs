let MarkdownIt = globalThis.markdownit;
let KaTeX = globalThis.katex;
let Highlighter = globalThis.hljs;

if (!MarkdownIt && typeof process !== "undefined" && process.versions?.node) {
    MarkdownIt = (await import("markdown-it")).default;
}

if (!Highlighter && typeof process !== "undefined" && process.versions?.node) {
    Highlighter = (await import("highlight.js")).default;
}

if (!MarkdownIt) {
    throw new Error("markdown-it is not available");
}

if (!KaTeX) {
    const temporarySelf = typeof globalThis.self === "undefined";
    if (temporarySelf) globalThis.self = globalThis;
    try {
        const module = await import("../vendor/katex/katex.min.js");
        KaTeX = module.default ?? globalThis.katex;
    } catch {
        KaTeX = null;
    } finally {
        if (temporarySelf) delete globalThis.self;
    }
}

function markPlugin(md) {
    md.inline.ruler.before("emphasis", "mark", (state, silent) => {
        const start = state.pos;
        if (state.src.slice(start, start + 2) !== "==") return false;
        const end = state.src.indexOf("==", start + 2);
        if (end < 0 || end === start + 2 || state.src.slice(start + 2, end).includes("\n")) return false;
        if (!silent) {
            state.push("mark_open", "mark", 1);
            const text = state.push("text", "", 0);
            text.content = state.src.slice(start + 2, end);
            state.push("mark_close", "mark", -1);
        }
        state.pos = end + 2;
        return true;
    });
}

function taskListPlugin(md) {
    md.core.ruler.after("inline", "shirashi_task_lists", (state) => {
        for (let index = 0; index < state.tokens.length; index++) {
            const inline = state.tokens[index];
            if (inline.type !== "inline" || !inline.children?.length || inline.children[0].type !== "text") continue;
            const match = inline.children[0].content.match(/^\[([ xX])]\s+/);
            if (!match) continue;
            inline.children[0].content = inline.children[0].content.slice(match[0].length);
            const checkbox = new state.Token("task_checkbox", "input", 0);
            checkbox.meta = {checked: match[1].toLowerCase() === "x"};
            inline.children.unshift(checkbox);
            for (let cursor = index - 1; cursor >= 0; cursor--) {
                if (state.tokens[cursor].type === "list_item_open") {
                    state.tokens[cursor].attrJoin("class", "task-list-item");
                    break;
                }
                if (state.tokens[cursor].type.endsWith("_list_open")) break;
            }
        }
    });
    md.renderer.rules.task_checkbox = (tokens, index) => `<input class="task-list-checkbox" type="checkbox" disabled${tokens[index].meta?.checked ? " checked" : ""}> `;
}

function safeHtmlPlugin(md) {
    const detailsOpen = /^<details(\s+open)?\s*>\s*(?:<summary>(.*?)<\/summary>)?\s*$/i;
    const detailsClose = /^<\/details>\s*$/i;
    const summaryLine = /^<summary>(.*?)<\/summary>\s*$/i;

    md.block.ruler.before("blockquote", "safe_details", (state, startLine, endLine, silent) => {
        const opening = lineText(state, startLine).trim().match(detailsOpen);
        if (!opening) return false;

        let depth = 1;
        let closeLine = -1;
        for (let line = startLine + 1; line < endLine; line++) {
            const text = lineText(state, line).trim();
            if (detailsOpen.test(text)) depth++;
            if (!detailsClose.test(text)) continue;
            depth--;
            if (depth === 0) {
                closeLine = line;
                break;
            }
        }
        if (closeLine < 0) return false;
        if (silent) return true;

        const open = state.push("details_open", "details", 1);
        open.block = true;
        open.map = [startLine, closeLine + 1];
        open.attrSet("class", "markdown-details");
        if (opening[1]) open.attrSet("open", "");

        let contentStart = startLine + 1;
        let summary = opening[2] ?? "";
        if (!summary && contentStart < closeLine) {
            const match = lineText(state, contentStart).trim().match(summaryLine);
            if (match) {
                summary = match[1];
                contentStart++;
            }
        }
        if (summary) {
            const summaryOpen = state.push("summary_open", "summary", 1);
            summaryOpen.block = true;
            const inline = state.push("inline", "", 0);
            inline.content = summary;
            inline.children = [];
            const summaryClose = state.push("summary_close", "summary", -1);
            summaryClose.block = true;
        }

        if (contentStart < closeLine) state.md.block.tokenize(state, contentStart, closeLine);
        const close = state.push("details_close", "details", -1);
        close.block = true;
        state.line = closeLine + 1;
        return true;
    });

    md.inline.ruler.before("autolink", "safe_html_inline", (state, silent) => {
        if (state.src[state.pos] !== "<") return false;
        const source = state.src.slice(state.pos);
        const lineBreak = source.match(/^<br\s*\/?>/i);
        const tag = source.match(/^<(\/?)((?:kbd|sub|sup|u|small|ins))>/i);
        const match = lineBreak || tag;
        if (!match) return false;
        if (!silent) {
            const token = state.push("safe_html_inline", "", 0);
            token.content = lineBreak ? "<br>" : `<${match[1]}${match[2].toLowerCase()}>`;
        }
        state.pos += match[0].length;
        return true;
    });
    md.renderer.rules.safe_html_inline = (tokens, index) => tokens[index].content;
}

function mathPlugin(md) {
    md.block.ruler.before("fence", "math_block", (state, startLine, endLine, silent) => {
        const opening = lineText(state, startLine).trim();
        if (!opening.startsWith("$$")) return false;

        const lines = [];
        const first = opening.slice(2);
        let closeLine = -1;
        if (first.endsWith("$$")) {
            lines.push(first.slice(0, -2));
            closeLine = startLine;
        } else {
            if (first) lines.push(first);
            for (let line = startLine + 1; line < endLine; line++) {
                const text = lineText(state, line);
                if (text.trimEnd().endsWith("$$")) {
                    lines.push(text.trimEnd().slice(0, -2));
                    closeLine = line;
                    break;
                }
                lines.push(text);
            }
        }
        if (closeLine < 0) return false;
        if (silent) return true;

        const token = state.push("math_block", "math", 0);
        token.block = true;
        token.map = [startLine, closeLine + 1];
        token.content = lines.join("\n").trim();
        state.line = closeLine + 1;
        return true;
    });

    md.inline.ruler.before("escape", "math_inline", (state, silent) => {
        const start = state.pos;
        if (state.src[start] !== "$" || state.src[start + 1] === "$") return false;
        for (let end = start + 1; end < state.posMax; end++) {
            if (state.src[end] === "\n") return false;
            if (state.src[end] !== "$" || escapedAt(state.src, end)) continue;
            const content = state.src.slice(start + 1, end);
            if (!content || /^\s|\s$/.test(content)) return false;
            if (!silent) {
                const token = state.push("math_inline", "math", 0);
                token.content = content;
            }
            state.pos = end + 1;
            return true;
        }
        return false;
    });

    md.renderer.rules.math_inline = (tokens, index) => `<span class="markdown-math-inline">${renderMath(tokens[index].content, false)}</span>`;
    md.renderer.rules.math_block = (tokens, index) => `<div class="markdown-math-block">${renderMath(tokens[index].content, true)}</div>\n`;
}

const renderer = new MarkdownIt({
    breaks: true,
    html: false,
    linkify: true,
    typographer: false,
    highlight(source, language) {
        const requestedLanguage = String(language ?? "").trim().split(/\s+/)[0].toLowerCase();
        if (!requestedLanguage || !Highlighter?.getLanguage?.(requestedLanguage)) return "";
        try {
            const highlighted = Highlighter.highlight(source, {
                language: requestedLanguage,
                ignoreIllegals: true,
            }).value;
            return `<span class="hljs">${highlighted}</span>`;
        } catch {
            return "";
        }
    },
});

renderer.use(markPlugin).use(taskListPlugin).use(safeHtmlPlugin).use(mathPlugin);
renderer.renderer.rules.s_open = () => "<del>";
renderer.renderer.rules.s_close = () => "</del>";
renderer.renderer.rules.table_open = () => '<div class="markdown-table-wrap"><table>';
renderer.renderer.rules.table_close = () => "</table></div>\n";
renderer.renderer.rules.image = (tokens, index) => {
    const token = tokens[index];
    const source = resolveMarkdownImageSource(token.attrGet("src") || "");
    const alt = token.content || token.attrGet("alt") || "图片";
    if (!source) return `<span class="markdown-image-missing">〔图片〕${escapeHtml(alt)}</span>`;
    return `<button class="markdown-image-button" type="button" data-markdown-image="${escapeAttribute(source)}" data-markdown-image-alt="${escapeAttribute(alt)}" title="点击放大图片"><img src="${escapeAttribute(source)}" alt="${escapeAttribute(alt)}" loading="lazy" decoding="async"></button>`;
};
const defaultLinkOpen = renderer.renderer.rules.link_open
    || ((tokens, index, options, _env, self) => self.renderToken(tokens, index, options));
renderer.renderer.rules.link_open = (tokens, index, options, env, self) => {
    tokens[index].attrSet("target", "_blank");
    tokens[index].attrSet("rel", "noreferrer noopener");
    return defaultLinkOpen(tokens, index, options, env, self);
};

export function renderMarkdownInline(source) {
    return renderer.renderInline(stripUnsafeLinks(source));
}

export function renderMarkdownBlock(source) {
    return renderer.render(stripUnsafeLinks(source));
}

export function renderMarkdownBlockWithoutImages(source) {
    const textOnly = String(source ?? "").replace(/!\[([^\]\n]*)]\((?:[^()\n]|\([^()\n]*\))*\)/g, (_match, alt) => `〔图片〕${alt || "未命名图片"}`);
    return renderer.render(stripUnsafeLinks(textOnly));
}

export function bindMarkdownImagePreview(root = document) {
    if (root.documentElement?.dataset.markdownImagePreviewBound === "true") return;
    if (root.documentElement) root.documentElement.dataset.markdownImagePreviewBound = "true";
    root.addEventListener("click", (event) => {
        const button = event.target.closest?.("[data-markdown-image]");
        if (!button) return;
        event.preventDefault();
        call("OpenImagePreview", button.dataset.markdownImage || "", button.dataset.markdownImageAlt || "").catch(() => {});
    });
}

export function bindMarkdownImagePaste(textarea, {todoID = 0, onStored = null} = {}) {
    if (!textarea || textarea.dataset.markdownPasteBound === "true") return;
    textarea.dataset.markdownPasteBound = "true";
    textarea.addEventListener("paste", async (event) => {
        const images = [...(event.clipboardData?.files || [])].filter((file) => String(file.type).startsWith("image/"));
        if (!images.length) return;
        event.preventDefault();
        textarea.classList.add("is-uploading-image");
        try {
            for (const file of images) {
                const encoded = await fileAsBase64(file);
                const saved = await call("SaveClipboardImage", Number(todoID) || 0, file.name || "clipboard-image", encoded);
                const placeholder = saved.Placeholder ?? saved.placeholder;
                const alt = saved.Alt ?? saved.alt ?? "粘贴的图片";
                insertAtSelection(textarea, `![${escapeMarkdownAlt(alt)}](${placeholder})`);
                onStored?.(saved);
            }
            textarea.dispatchEvent(new Event("input", {bubbles: true}));
        } catch (error) {
            textarea.setCustomValidity?.(`图片保存失败：${error?.message || error}`);
            textarea.reportValidity?.();
            setTimeout(() => textarea.setCustomValidity?.(""), 1800);
        } finally {
            textarea.classList.remove("is-uploading-image");
        }
    });
}

export function resolveMarkdownImageSource(source) {
    let value = String(source ?? "").trim();
    try { value = decodeURIComponent(value); } catch {}
    const prefix = "{data}/";
    if (value.startsWith(prefix)) {
        const relative = value.slice(prefix.length).replaceAll("\\", "/");
        if (!relative.startsWith("images/") || relative.split("/").includes("..")) return "";
        return `/shirashi-data/${relative.split("/").map(encodeURIComponent).join("/")}`;
    }
    if (/^https?:\/\//i.test(value) || value.startsWith("/shirashi-data/images/")) return value;
    return "";
}

function stripUnsafeLinks(source) {
    return String(source ?? "").replace(/\[([^\]\n]+)]\(\s*(?:javascript|vbscript|data):(?:[^()\n]|\([^()\n]*\))*\)/gi, "$1");
}

function lineText(state, line) {
    return state.src.slice(state.bMarks[line] + state.tShift[line], state.eMarks[line]);
}

function escapedAt(source, index) {
    let slashes = 0;
    for (let cursor = index - 1; cursor >= 0 && source[cursor] === "\\"; cursor--) slashes++;
    return slashes % 2 === 1;
}

function renderMath(source, displayMode) {
    if (KaTeX?.renderToString) {
        return KaTeX.renderToString(source, {
            displayMode,
            output: "htmlAndMathml",
            strict: "warn",
            throwOnError: false,
            trust: false,
        });
    }
    return `<code class="markdown-math-source">${escapeHtml(source)}</code>`;
}

function escapeHtml(value) {
    return String(value ?? "").replace(/[&<>"']/g, (character) => ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#39;",
    }[character]));
}

function escapeAttribute(value) { return escapeHtml(value).replace(/`/g, "&#96;"); }
function escapeMarkdownAlt(value) { return String(value ?? "").replace(/[\]\\]/g, "\\$&"); }

function fileAsBase64(file) {
    return new Promise((resolve, reject) => {
        const reader = new FileReader();
        reader.onload = () => resolve(String(reader.result || "").split(",", 2)[1] || "");
        reader.onerror = () => reject(reader.error || new Error("read clipboard image failed"));
        reader.readAsDataURL(file);
    });
}

function insertAtSelection(textarea, markdown) {
    const start = Number(textarea.selectionStart ?? textarea.value.length);
    const end = Number(textarea.selectionEnd ?? start);
    const before = textarea.value.slice(0, start);
    const after = textarea.value.slice(end);
    const prefix = before && !before.endsWith("\n") ? "\n" : "";
    const suffix = after && !after.startsWith("\n") ? "\n" : "";
    const inserted = `${prefix}${markdown}${suffix}`;
    textarea.setRangeText(inserted, start, end, "end");
}
import {call} from "./api.js";
