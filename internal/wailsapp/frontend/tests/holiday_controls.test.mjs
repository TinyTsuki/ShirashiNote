import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import test from "node:test";

const main = readFileSync(new URL("../dist/assets/js/main.js", import.meta.url), "utf8");
const css = readFileSync(new URL("../dist/assets/css/app.css", import.meta.url), "utf8");

test("holiday year month week and day selectors share the same control shell", () => {
    assert.match(main, /holiday-period-field/);
    assert.match(main, /holiday-period-year/);
    assert.match(main, /holiday-period-month/);
    assert.match(css, /\.holiday-period-field\s*\{/);
    assert.match(css, /height:\s*30px/);
});
