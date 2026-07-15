import assert from "node:assert/strict";
import {createHash} from "node:crypto";
import {readFile} from "node:fs/promises";
import test from "node:test";

import {emojiIcon} from "../dist/assets/js/icons.js";

const cssURL = new URL("../dist/assets/css/app.css", import.meta.url);
const fontURL = new URL("../dist/assets/fonts/NotoColorEmoji-v2.051.ttf", import.meta.url);
const licenseURL = new URL("../dist/assets/fonts/NotoColorEmoji-OFL-1.1.txt", import.meta.url);

test("bundles the pinned Noto Color Emoji font and license", async () => {
    const [css, font, license] = await Promise.all([
        readFile(cssURL, "utf8"),
        readFile(fontURL),
        readFile(licenseURL, "utf8"),
    ]);
    assert.equal(font.readUInt32BE(0), 0x00010000);
    assert.ok(font.length > 10_000_000);
    assert.equal(createHash("sha256").update(font).digest("hex"), "72a635cb3d2f3524c51620cdde406b217204e8a6a06c6a096ff8ed4b5fd6e27b");
    assert.match(license, /SIL OPEN FONT LICENSE Version 1\.1/);
    assert.match(css, /@font-face\s*\{[^}]*font-family:\s*"Shirashi Color Emoji"[^}]*NotoColorEmoji-v2\.051\.ttf/s);
});

test("emoji icons use the bundled font hook with bounded sizing", () => {
    assert.equal(emojiIcon("🌱", 16), '<span class="emoji-icon" aria-hidden="true" style="--emoji-size:16px">🌱</span>');
    assert.match(emojiIcon("✨", 100), /--emoji-size:32px/);
});
