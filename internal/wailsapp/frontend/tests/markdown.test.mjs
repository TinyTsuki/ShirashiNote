import assert from "node:assert/strict";
import test from "node:test";

import {renderMarkdownBlock, renderMarkdownInline} from "../dist/assets/js/markdown.mjs";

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
    const html = renderMarkdownInline('<img src=x onerror=alert(1)> [bad](javascript:alert(1)) [safe](https://example.com)');
    assert.doesNotMatch(html, /<img/i);
    assert.match(html, /&lt;img/);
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
    assert.match(html, /<th>A<\/th>/);
    assert.match(html, /<td>1<\/td>/);
    assert.match(html, /<blockquote>\s*<p>quote<\/p>\s*<\/blockquote>/);
    assert.match(html, /<pre><code class="language-go">fmt\.Println\(&quot;ok&quot;\)\n<\/code><\/pre>/);
});

test("renders paragraphs and soft line breaks", () => {
    const html = renderMarkdownBlock("first line\nsecond line\n\nnext");
    assert.match(html, /<p>first line<br\s*\/?>(?:\n)?second line<\/p>/);
    assert.match(html, /<p>next<\/p>/);
});
