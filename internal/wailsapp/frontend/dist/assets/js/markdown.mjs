let MarkdownIt = globalThis.markdownit;

if (!MarkdownIt && typeof process !== "undefined" && process.versions?.node) {
    MarkdownIt = (await import("markdown-it")).default;
}

if (!MarkdownIt) {
    throw new Error("markdown-it is not available");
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

const renderer = new MarkdownIt({
    breaks: true,
    html: false,
    linkify: true,
    typographer: false,
});

renderer.use(markPlugin).use(taskListPlugin);
renderer.renderer.rules.s_open = () => "<del>";
renderer.renderer.rules.s_close = () => "</del>";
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

function stripUnsafeLinks(source) {
    return String(source ?? "").replace(/\[([^\]\n]+)]\(\s*(?:javascript|vbscript|data):(?:[^()\n]|\([^()\n]*\))*\)/gi, "$1");
}
