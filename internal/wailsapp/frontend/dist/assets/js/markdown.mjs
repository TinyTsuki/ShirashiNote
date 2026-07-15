function escapeHtml(value) {
    return String(value ?? "").replace(/[&<>"']/g, (char) => ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#39;",
    })[char]);
}

function safeLink(url) {
    const value = String(url ?? "").trim();
    return /^(https?:\/\/|mailto:)/i.test(value) ? value : "";
}

export function renderMarkdownInline(source) {
    const tokens = [];
    const stash = (html) => {
        const token = `\u0000${tokens.length}\u0000`;
        tokens.push(html);
        return token;
    };
    let text = String(source ?? "");
    text = text.replace(/`([^`\n]+)`/g, (_, code) => stash(`<code>${escapeHtml(code)}</code>`));
    text = text.replace(/\[([^\]\n]+)]\(([^\s]+)\)/g, (_, label, target) => {
        const href = safeLink(target);
        if (!href) return label;
        return stash(`<a href="${escapeHtml(href)}" target="_blank" rel="noreferrer noopener">${escapeHtml(label)}</a>`);
    });
    text = escapeHtml(text)
        .replace(/\*\*([^*\n]+)\*\*/g, "<strong>$1</strong>")
        .replace(/~~([^~\n]+)~~/g, "<del>$1</del>")
        .replace(/(^|[^*])\*([^*\n]+)\*/g, "$1<em>$2</em>")
        .replace(/(^|[^_])_([^_\n]+)_/g, "$1<em>$2</em>");
    return text.replace(/\u0000(\d+)\u0000/g, (_, index) => tokens[Number(index)] || "");
}

export function renderMarkdownBlock(source) {
    const lines = String(source ?? "").replace(/\r\n?/g, "\n").split("\n");
    const blocks = [];
    for (let index = 0; index < lines.length;) {
        const line = lines[index];
        if (!line.trim()) {
            index++;
            continue;
        }
        const fence = line.match(/^```([A-Za-z0-9_-]*)\s*$/);
        if (fence) {
            const code = [];
            index++;
            while (index < lines.length && !/^```\s*$/.test(lines[index])) {
                code.push(lines[index]);
                index++;
            }
            if (index < lines.length) index++;
            const language = fence[1] ? ` class="language-${fence[1]}"` : "";
            blocks.push(`<pre><code${language}>${escapeHtml(`${code.join("\n")}\n`)}</code></pre>`);
            continue;
        }
        const heading = line.match(/^(#{1,3})\s+(.+)$/);
        if (heading) {
            const level = heading[1].length;
            blocks.push(`<h${level}>${renderMarkdownInline(heading[2])}</h${level}>`);
            index++;
            continue;
        }
        if (/^>\s?/.test(line)) {
            const quote = [];
            while (index < lines.length && /^>\s?/.test(lines[index])) {
                quote.push(lines[index].replace(/^>\s?/, ""));
                index++;
            }
            blocks.push(`<blockquote>${quote.map(renderMarkdownInline).join("<br>")}</blockquote>`);
            continue;
        }
        const listMatch = line.match(/^\s*((?:[-+*])|(?:\d+\.))\s+(.+)$/);
        if (listMatch) {
            const ordered = /\d+\./.test(listMatch[1]);
            const items = [];
            while (index < lines.length) {
                const match = lines[index].match(/^\s*((?:[-+*])|(?:\d+\.))\s+(.+)$/);
                if (!match || /\d+\./.test(match[1]) !== ordered) break;
                items.push(`<li>${renderMarkdownInline(match[2])}</li>`);
                index++;
            }
            const tag = ordered ? "ol" : "ul";
            blocks.push(`<${tag}>${items.join("")}</${tag}>`);
            continue;
        }
        const paragraph = [];
        while (index < lines.length && lines[index].trim()) {
            if (paragraph.length && (/^```/.test(lines[index]) || /^(#{1,3})\s+/.test(lines[index]) || /^>\s?/.test(lines[index]) || /^\s*((?:[-+*])|(?:\d+\.))\s+/.test(lines[index]))) break;
            paragraph.push(lines[index]);
            index++;
        }
        blocks.push(`<p>${paragraph.map(renderMarkdownInline).join("<br>")}</p>`);
    }
    return blocks.join("");
}
