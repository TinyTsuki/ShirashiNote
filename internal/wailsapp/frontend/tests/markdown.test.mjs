import assert from "node:assert/strict";
import test from "node:test";

import {renderMarkdownBlock, renderMarkdownBlockWithoutImages, renderMarkdownInline, resolveMarkdownImageSource} from "../dist/assets/js/markdown.mjs";

test("renders supported inline markdown", () => {
    const html = renderMarkdownInline("**bold** *em* ~~gone~~ ==marked== `code` [site](https://example.com)");
    assert.match(html, /<strong>bold<\/strong>/);
    assert.match(html, /<em>em<\/em>/);
    assert.match(html, /<del>gone<\/del>/);
    assert.match(html, /<mark>marked<\/mark>/);
    assert.match(html, /<code>code<\/code>/);
    assert.match(html, /href="https:\/\/example\.com"/);
});

test("escapes raw html and rejects unsafe links without consuming following links", () => {
    const html = renderMarkdownInline('<img src=x onerror=alert(1)> <kbd onclick="alert(1)">X</kbd> [bad](javascript:alert(1)) [safe](https://example.com)');
    assert.doesNotMatch(html, /<img/i);
    assert.match(html, /&lt;img/);
    assert.doesNotMatch(html, /<kbd[^>]+onclick=/i);
    assert.doesNotMatch(html, /javascript:/i);
    assert.match(html, /bad/);
    assert.match(html, /href="https:\/\/example\.com"/);
});

test("renders supported block markdown", () => {
    const html = renderMarkdownBlock("###### Heading\n\n---\n\n- [x] done\n- [ ] open\n\n| A | B |\n| - | - |\n| 1 | 2 |\n\n> quote\n\n```go\nfmt.Println(\"ok\")\n```");
    assert.match(html, /<h6>Heading<\/h6>/);
    assert.match(html, /<hr\s*\/?\s*>/);
    assert.match(html, /type="checkbox"[^>]*checked/);
    assert.match(html, /type="checkbox"/);
    assert.match(html, /<table>/);
    assert.match(html, /class="markdown-table-wrap"/);
    assert.match(html, /<th>A<\/th>/);
    assert.match(html, /<td>1<\/td>/);
    assert.match(html, /<blockquote>\s*<p>quote<\/p>\s*<\/blockquote>/);
    assert.match(html, /<pre><code class="language-go"><span class="hljs">/);
    assert.match(html, /<span class="hljs-string">&quot;ok&quot;<\/span>/);
});

test("highlights known fenced languages and safely escapes unknown ones", () => {
    const highlighted = renderMarkdownBlock("```java\npublic class Note { String value = \"ok\"; }\n```");
    assert.match(highlighted, /class="language-java"/);
    assert.match(highlighted, /class="hljs"/);
    assert.match(highlighted, /class="hljs-keyword">public<\/span>/);

    const fallback = renderMarkdownBlock("```unknown-language\n<script>alert(1)<\/script>\n```");
    assert.match(fallback, /class="language-unknown-language"/);
    assert.doesNotMatch(fallback, /<script>/i);
    assert.match(fallback, /&lt;script&gt;/i);
});

test("renders safe disclosure and common inline html without enabling arbitrary html", () => {
    const html = renderMarkdownBlock(`<details open>
<summary>**Matrix details**</summary>

Press <kbd>Ctrl</kbd> and H<sub>2</sub>O.

</details>

<script>alert(1)</script>`);
    assert.match(html, /<details class="markdown-details" open="">/);
    assert.match(html, /<summary><strong>Matrix details<\/strong><\/summary>/);
    assert.match(html, /<kbd>Ctrl<\/kbd>/);
    assert.match(html, /H<sub>2<\/sub>O/);
    assert.doesNotMatch(html, /<script>/i);
    assert.match(html, /&lt;script&gt;/i);
});

test("renders inline and display math through bundled KaTeX", () => {
    const html = renderMarkdownBlock(`Inline $a^2+b^2=c^2$.

$$
\\begin{pmatrix}
a & b \\\\
c & d
\\end{pmatrix}
$$`);
    assert.match(html, /class="markdown-math-inline"/);
    assert.match(html, /class="katex"/);
    assert.match(html, /class="markdown-math-block"/);
    assert.match(html, /class="katex-display"/);
    assert.match(html, /<mtable/);
});

test("renders paragraphs and soft line breaks", () => {
    const html = renderMarkdownBlock("first line\nsecond line\n\nnext");
    assert.match(html, /<p>first line<br\s*\/?>(?:\n)?second line<\/p>/);
    assert.match(html, /<p>next<\/p>/);
});

test("resolves data placeholders as clickable thumbnails and offers text-only dock output", () => {
    const source = "![示例图片]({data}/images/todo/7/example.png)";
    const html = renderMarkdownBlock(source);
    assert.equal(resolveMarkdownImageSource("{data}/images/todo/7/example.png"), "/shirashi-data/images/todo/7/example.png");
    assert.match(html, /class="markdown-image-button"/);
    assert.match(html, /data-markdown-image="\/shirashi-data\/images\/todo\/7\/example.png"/);
    assert.match(html, /loading="lazy"/);
    const textOnly = renderMarkdownBlockWithoutImages(source);
    assert.match(textOnly, /〔图片〕示例图片/);
    assert.doesNotMatch(textOnly, /<img|markdown-image-button/);
});
