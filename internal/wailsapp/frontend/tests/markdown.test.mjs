import assert from "node:assert/strict";
import test from "node:test";

import {renderMarkdownBlock, renderMarkdownInline} from "../dist/assets/js/markdown.mjs";

test("renders supported inline markdown", () => {
    const html = renderMarkdownInline("**bold** *em* ~~gone~~ `code` [site](https://example.com)");
    assert.match(html, /<strong>bold<\/strong>/);
    assert.match(html, /<em>em<\/em>/);
    assert.match(html, /<del>gone<\/del>/);
    assert.match(html, /<code>code<\/code>/);
    assert.match(html, /href="https:\/\/example\.com"/);
});

test("escapes raw html and rejects unsafe links", () => {
    const html = renderMarkdownInline('<img src=x onerror=alert(1)> [bad](javascript:alert(1))');
    assert.doesNotMatch(html, /<img/i);
    assert.match(html, /&lt;img/);
    assert.doesNotMatch(html, /javascript:/i);
    assert.doesNotMatch(html, /href=/i);
    assert.match(html, /bad/);
});

test("renders supported block markdown", () => {
    const html = renderMarkdownBlock("## Heading\n\n- one\n- two\n\n> quote\n\n```go\nfmt.Println(\"ok\")\n```");
    assert.match(html, /<h2>Heading<\/h2>/);
    assert.match(html, /<ul><li>one<\/li><li>two<\/li><\/ul>/);
    assert.match(html, /<blockquote>quote<\/blockquote>/);
    assert.match(html, /<pre><code class="language-go">fmt\.Println\(&quot;ok&quot;\)\n<\/code><\/pre>/);
});

test("renders paragraphs and soft line breaks", () => {
    const html = renderMarkdownBlock("first line\nsecond line\n\nnext");
    assert.equal(html, "<p>first line<br>second line</p><p>next</p>");
});
