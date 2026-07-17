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

test("settings tabs keep their scroll position and accept horizontal wheel navigation", async () => {
    const source = await readFile(new URL("assets/js/settings.js", distURL), "utf8");
    const clickHandler = source.slice(source.indexOf('document.querySelectorAll("[data-settings-tab]")'), source.indexOf('document.querySelector("#autostart")'));
    assert.match(source, /let tabScrollPosition = \{left: 0, top: 0\}/);
    assert.match(source, /function bindTabScroller\(\)[\s\S]*?addEventListener\("wheel"[\s\S]*?tabs\.scrollLeft \+= delta[\s\S]*?passive: false/);
    assert.match(clickHandler, /rememberTabScrollPosition\(\)[\s\S]*?render\(\{preserveScroll: false\}\)/);
    assert.match(source, /bindWindowResizeHandles\(document, "settings"\);\s*restoreTabScrollPosition\(\)/);
});

test("main close choice reuses the confirm card styling and keeps decoration away from the corner", async () => {
    const main = await readFile(new URL("assets/js/main.js", distURL), "utf8");
    const css = await readFile(new URL("assets/css/app.css", distURL), "utf8");
    const closeChoice = main.slice(main.indexOf("function showCloseChoice"), main.indexOf("async function handleAction"));
    assert.match(closeChoice, /class="confirm-dialog confirm-window-card close-dialog"/);
    assert.match(closeChoice, /class="confirm-dialog-head"/);
    assert.match(closeChoice, /class="confirm-action secondary"/);
    assert.match(closeChoice, /class="confirm-action danger"/);
    assert.doesNotMatch(closeChoice, /class="(?:cancel|outline|danger)-btn"/);
    assert.match(css, /\.confirm-window-page \.confirm-dialog\.confirm-window-card,\s*\.close-choice \.confirm-dialog\.confirm-window-card/);
    assert.match(css, /radial-gradient\(circle at calc\(100% - 78px\) 48px/);
    assert.doesNotMatch(css, /radial-gradient\(circle at calc\(100% - 28px\) 26px/);
});

test("prewarmed settings reload their persisted state before reuse", async () => {
    const [app, settings] = await Promise.all([
        readFile(new URL("../../app.go", import.meta.url), "utf8"),
        readFile(new URL("../dist/assets/js/settings.js", import.meta.url), "utf8"),
    ]);
    assert.match(app, /name == "settings"[\s\S]*?shirashi-reload-settings/);
    assert.match(settings, /addEventListener\("shirashi-reload-settings"[\s\S]*?reloadSettingsViewState/);
    assert.match(settings, /async function reloadSettingsViewState[\s\S]*?callWithTimeout\("SettingsViewState", 5000\)/);
});

test("storage paths expose deferred data migration, immediate log selection, and restart state", async () => {
    const [settings, api, backend] = await Promise.all([
        readFile(new URL("../dist/assets/js/settings.js", import.meta.url), "utf8"),
        readFile(new URL("../dist/assets/js/api.js", import.meta.url), "utf8"),
        readFile(new URL("../../app.go", import.meta.url), "utf8"),
    ]);
    assert.match(settings, /data-settings-action="choose-data-directory"/);
    assert.match(settings, /\["storage"/);
    assert.match(settings, /function storageTab\(\)/);
    assert.match(settings, /data-settings-action="open-data-directory"/);
    assert.match(settings, /call\("OpenDataDirectory"\)/);
    assert.match(settings, /data-settings-action="choose-log-directory"/);
    assert.match(settings, /call\("ChooseDataDirectory"\)/);
    assert.match(settings, /cancelLabel:\s*t\("settings\.not_now", "现在不"\)/);
    assert.match(settings, /call\("RestartApp"\)/);
    assert.match(settings, /settings\.restart_pending[\s\S]*等待应用重启/);
    assert.match(api, /className = "storage-restart-badge"/);
    assert.match(api, /数据路径将在下次启动时迁移并生效/);
    assert.match(backend, /func \(a \*App\) StoragePathState/);
    assert.match(backend, /func \(a \*App\) OpenDataDirectory/);
    assert.match(backend, /func \(a \*App\) ChooseDataDirectory/);
    assert.match(backend, /func \(a \*App\) RestartApp/);
});

test("all browser windows suppress the default context menu through the shared API", async () => {
    const [api, htmlFiles] = await Promise.all([
        readFile(new URL("../dist/assets/js/api.js", import.meta.url), "utf8"),
        Promise.resolve([
            "confirm", "dock", "dockmenu", "editor", "image_preview", "main",
            "recurring", "reminder", "settings", "sticky", "traymenu",
        ]),
    ]);
    assert.match(api, /document\.addEventListener\("contextmenu",[\s\S]*?preventDefault\(\)/);
    for (const name of htmlFiles) {
        const source = await readFile(new URL(`../dist/assets/js/${name}.js`, import.meta.url), "utf8");
        assert.match(source, /api\.js/, `${name}.js must load the shared browser guard`);
    }
});
