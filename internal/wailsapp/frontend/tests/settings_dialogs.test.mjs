import assert from "node:assert/strict";
import {readFile} from "node:fs/promises";
import test from "node:test";

const distURL = new URL("../dist/", import.meta.url);

test("daily quote belongs to general settings without the temporary-dismiss hint", async () => {
    const source = await readFile(new URL("assets/js/settings.js", distURL), "utf8");
    const general = source.slice(source.indexOf("function generalTab()"), source.indexOf("function overlayTab()"));
    const accessibility = source.slice(source.indexOf("function accessibilityTab()"), source.indexOf("function systemTab()"));
    assert.match(general, /id="showDailyQuote"/);
    assert.doesNotMatch(accessibility, /showDailyQuote|辅助内容/);
    assert.doesNotMatch(source, /show_daily_quote_hint|卡片叉号只隐藏当天/);
});

test("log settings default to info and expose the log directory action", async () => {
    const source = await readFile(new URL("assets/js/settings.js", distURL), "utf8");
    const api = await readFile(new URL("assets/js/api.js", distURL), "utf8");
    assert.match(source, /settingValue\(settings, "LogLevel", "log_level", "info"\)/);
    assert.match(source, /data-settings-action="open-log-directory"/);
    assert.match(source, /call\("OpenLogDirectory"\)/);
    assert.doesNotMatch(source, /settings\.log_hint|日志能极佳地定位/);
    assert.match(api, /LogLevel:\s*"info"/);
});

test("custom theme and independent confirm windows use themed controls", async () => {
    const main = await readFile(new URL("assets/js/main.js", distURL), "utf8");
    const confirm = await readFile(new URL("assets/js/confirm.js", distURL), "utf8");
    const css = await readFile(new URL("assets/css/app.css", distURL), "utf8");
    const backend = await readFile(new URL("../../app.go", import.meta.url), "utf8");
    assert.doesNotMatch(main, /class="modal-close-btn"/);
    assert.match(main, /class="cancel-btn" data-action="custom-theme-cancel"/);
    assert.match(main, /id="customThemeName" type="text"/);
    assert.match(css, /\.custom-theme-name input\[type="text"\]/);
    assert.match(confirm, /class="confirm-dialog-head"/);
    assert.match(confirm, /class="confirm-action secondary"/);
    assert.match(confirm, /await call\("ConfirmReady", confirmId\)/);
    assert.match(css, /\.confirm-action\.primary/);
    assert.match(css, /\.confirm-action:focus-visible/);
    assert.match(css, /\.confirm-dialog-actions\s*\{[^}]*background:\s*transparent[^}]*border-top:\s*0/s);
    assert.match(css, /\.confirm-action\s*\{[^}]*border-radius:\s*999px/s);
    assert.match(css, /\.confirm-dialog-head/);
    const openWindow = backend.slice(backend.indexOf("func (a *App) openConfirmWindow"), backend.indexOf("// ExportBackup"));
    assert.doesNotMatch(openWindow, /win\.Show\(\)/);
    assert.match(openWindow, /Name:\s+confirmWindowName\(slot\.id\)/);
    assert.doesNotMatch(backend, /confirmQueue|promoteConfirmLocked/);
    assert.match(backend, /func \(a \*App\) ConfirmReady\([^)]*\)[\s\S]*?win\.Show\(\)/);
});
