import assert from "node:assert/strict";
import {readFile} from "node:fs/promises";
import test from "node:test";

const distURL = new URL("../dist/", import.meta.url);

test("window settings expose snapping and independent edge auto-hide switches", async () => {
    const settings = await readFile(new URL("assets/js/settings.js", distURL), "utf8");
    const api = await readFile(new URL("assets/js/api.js", distURL), "utf8");
    assert.match(settings, /id="windowSnapEnabled"/);
    assert.match(settings, /id="dockEdgeAutoHideEnabled"/);
    assert.match(settings, /id="stickyEdgeAutoHideEnabled"/);
    assert.match(settings, /id="edgeRevealMode"/);
    assert.match(settings, /value="click"[\s\S]*?value="hover"/);
    assert.match(settings, /WindowSnapEnabled:\s*windowSnapEnabled/);
    assert.match(settings, /DockEdgeAutoHideEnabled:\s*dockEdgeAutoHideEnabled/);
    assert.match(settings, /StickyEdgeAutoHideEnabled:\s*stickyEdgeAutoHideEnabled/);
    assert.match(settings, /EdgeRevealMode:\s*edgeRevealMode/);
    assert.match(settings, /autoHide\.disabled\s*=\s*!event\.currentTarget\.checked/);
    assert.match(api, /WindowSnapEnabled:\s*true/);
    assert.match(api, /DockEdgeAutoHideEnabled:\s*false/);
    assert.match(api, /StickyEdgeAutoHideEnabled:\s*true/);
    assert.match(api, /EdgeRevealMode:\s*"click"/);
    assert.doesNotMatch(settings, /鼠标靠近叶子标签时/);
});

test("settings navigation separates window behavior, appearance, notifications, and display aids", async () => {
    const settings = await readFile(new URL("assets/js/settings.js", distURL), "utf8");
    for (const tab of ["general", "windows", "appearance", "notifications", "accessibility", "system"]) {
        assert.match(settings, new RegExp(`\\["${tab}"`));
    }
    assert.match(settings, /function windowsTab\(\)/);
    assert.match(settings, /function appearanceTab\(\)/);
    assert.match(settings, /function notificationsTab\(\)/);
});

test("dock and sticky windows share the edge-peek controller", async () => {
    const [controller, sticky] = await Promise.all([
        readFile(new URL("assets/js/edge_assist.js", distURL), "utf8"),
        readFile(new URL("assets/js/sticky.js", distURL), "utf8"),
    ]);
    assert.match(controller, /bindWindowSurface\(assistedWindowName\)/);
    assert.match(controller, /window\.addEventListener\("shirashi-edge-peek"/);
    assert.match(controller, /call\("WindowAssistState", assistedWindowName\)/);
    assert.match(controller, /addEventListener\("click"[\s\S]*?call\("RevealEdgeWindow", assistedWindowName\)/);
    assert.match(controller, /addEventListener\("pointerover"[\s\S]*?revealMode !== "hover"[\s\S]*?RevealEdgeWindow/);
    assert.match(controller, /relatedTarget[\s\S]*?tab\.contains/);
    assert.match(controller, /addEventListener\("shirashi-settings-change", refreshEdgeState\)/);
    assert.match(controller, /class="edge-peek-mascot"/);
    assert.match(controller, /class="edge-peek-eye"/);
    assert.match(controller, /export function setEdgePeekTooltip/);
    assert.match(sticky, /setEdgePeekTooltip\(content\.title\)/);
    assert.match(controller, /BeginEdgePeekDrag/);
    assert.match(controller, /MoveEdgePeekDrag/);
    assert.match(controller, /EndEdgePeekDrag/);
    assert.match(controller, /revealMode !== "click"/);
    assert.match(controller, /EDGE_PEEK_LONG_PRESS_MS/);
    assert.match(controller, /function edgePeekTarget\(event\)[\s\S]*?closest\?\.\("\.edge-peek-tab"\)/);
    assert.match(controller, /addEventListener\("click"[\s\S]*?edgePeekTarget\(event\)/);
    assert.match(controller, /function beginEdgePeekPress\(event\)[\s\S]*?edgePeekTarget\(event\)/);
    assert.doesNotMatch(controller, /Math\.hypot\(|distance\s*>\s*8/);
    assert.match(controller, /BeginEdgePeekDrag", assistedWindowName, Math\.round\(peekPress\.startX\), Math\.round\(peekPress\.startY\)/);
    assert.match(controller, /if \(!peekPress \|\| peekPress\.token !== token\) \{[\s\S]*?EndEdgePeekDrag/);
    assert.match(controller, /async function runEdgePeekDragLoop\(token\)[\s\S]*?while \(peekDragActive[\s\S]*?MoveEdgePeekDrag", assistedWindowName, Math\.round\(point\.x\), Math\.round\(point\.y\)/);
    const moveHandler = controller.match(/function moveEdgePeekPress\(event\) \{[\s\S]*?\n\}/)?.[0] || "";
    assert.doesNotMatch(moveHandler, /MoveEdgePeekDrag/);
    assert.match(moveHandler, /peekPress\.lastX = event\.screenX[\s\S]*?peekPress\.lastY = event\.screenY/);
    assert.doesNotMatch(controller, /icon\("leaf"/);

    for (const file of ["assets/js/dock.js", "assets/js/sticky.js"]) {
        const source = await readFile(new URL(file, distURL), "utf8");
        assert.match(source, /edgePeekMarkup/);
        assert.match(source, /installEdgeAssist/);
    }
});

test("image preview supports fullscreen and independent light or dark viewing", async () => {
    const [frontend, backend, css, html] = await Promise.all([
        readFile(new URL("../dist/assets/js/image_preview.js", import.meta.url), "utf8"),
        readFile(new URL("../../images.go", import.meta.url), "utf8"),
        readFile(new URL("../dist/assets/css/app.css", import.meta.url), "utf8"),
        readFile(new URL("../dist/image-preview.html", import.meta.url), "utf8"),
    ]);
    assert.match(frontend, /data-action="fullscreen"/);
    assert.match(frontend, /ToggleImagePreviewFullscreen/);
    assert.match(frontend, /data-image-title-drag/);
    assert.match(frontend, /titleDrag\?\.addEventListener\("dblclick"/);
    assert.match(frontend, /ExitImagePreviewFullscreenAt/);
    assert.match(frontend, /beginWindowDrag/);
    assert.match(frontend, /data-action="preview-mode"/);
    assert.match(frontend, /dataImagePreviewMode|imagePreviewMode/);
    assert.match(html, /<html[^>]*class="image-preview-root"/);
    assert.match(backend, /func \(a \*App\) ToggleImagePreviewFullscreen\(\) bool/);
    assert.match(backend, /func \(a \*App\) ExitImagePreviewFullscreenAt\(screenX, screenY, anchorPermille, anchorY int\) bool/);
    assert.match(css, /html\.image-preview-root,[\s\S]*?background:\s*transparent;/);
    assert.match(css, /\.image-preview-page\s*\{[^}]*padding:\s*12px;/s);
    assert.match(css, /\.image-preview-page \.image-preview-window\s*\{[^}]*box-shadow:\s*0 1px 2px[^}]*0 3px 8px/s);
    assert.match(css, /data-image-preview-mode="light"/);
    assert.match(css, /data-image-preview-mode="dark"/);
    assert.match(css, /data-image-preview-mode="dark"[^}]*\.image-preview-window\s*\{[^}]*background:\s*var\(--preview-toolbar\)[^}]*border-color:/s);
    assert.match(css, /image-preview-fullscreen/);
});

test("capsule tooltip uses a dedicated monitor-clamped window instead of browser title", async () => {
    const [controller, backend, html] = await Promise.all([
        readFile(new URL("assets/js/edge_assist.js", distURL), "utf8"),
        readFile(new URL("../../edge_tooltip.go", import.meta.url), "utf8"),
        readFile(new URL("edge-tooltip.html", distURL), "utf8"),
    ]);
    assert.match(controller, /ShowEdgeTooltip", tooltipLabel\(\), Math\.round\(event\.screenX\), Math\.round\(event\.screenY\)/);
    assert.match(controller, /call\("HideEdgeTooltip"\)/);
    assert.doesNotMatch(controller, /class="edge-peek-tab"[^>]*title=/);
    assert.match(backend, /ScreenNearestDipPoint/);
    assert.match(backend, /clampEdgeTooltipBounds/);
    assert.match(backend, /edgeTooltipWidth\(title\)/);
    assert.match(backend, /SetURL\("\/edge-tooltip\.html\?text=" \+ url\.QueryEscape\(title\)\)/);
    assert.match(html, /data-edge-tooltip/);
});

test("entering capsule mode clears all application window attachments", async () => {
    const [backend, platform, stub] = await Promise.all([
        readFile(new URL("../../window_assist.go", import.meta.url), "utf8"),
        readFile(new URL("../../../platform/window_attachment_windows.go", import.meta.url), "utf8"),
        readFile(new URL("../../../platform/window_assist_stub.go", import.meta.url), "utf8"),
    ]);
    assert.match(backend, /ClearAttachedWindowRelations\(hwnd\)[\s\S]*?state\.hidden = true/);
    assert.match(platform, /func ClearAttachedWindowRelations\(hwnd uintptr\)/);
    assert.match(stub, /func ClearAttachedWindowRelations\(_ uintptr\)/);
});

test("reopening a sticky clears stale capsule state before showing it", async () => {
    const sticky = await readFile(new URL("../../sticky.go", import.meta.url), "utf8");
    assert.match(sticky, /activateWindowAssistState\(/);
    assert.match(sticky, /platform\.ClearWindowRegion\(hwnd\)/);
    assert.match(sticky, /platform\.DetachAttachedWindow\(hwnd\)/);
    assert.match(sticky, /scheduleEdgeWindowHide\(name, stickyReactivateDelay\)/);
});

test("image preview closes through the reusable auxiliary-window API", async () => {
    const [frontend, backend] = await Promise.all([
        readFile(new URL("assets/js/image_preview.js", distURL), "utf8"),
        readFile(new URL("../../app.go", import.meta.url), "utf8"),
    ]);
    assert.match(frontend, /action === "close"[\s\S]*?HideAuxWindow", "image-preview"/);
    assert.match(backend, /case "editor", "recurring-editor", "settings", "image-preview":/);
});

test("failed native snap installation remains retryable after the surface becomes ready", async () => {
    const backend = await readFile(new URL("../../window_assist.go", import.meta.url), "utf8");
    assert.match(backend, /if !state\.nativeSnapInstalled \{[\s\S]*?InstallWindowMoveSnap/);
    assert.match(backend, /if installed \{[\s\S]*?state\.snapUninstall = uninstall[\s\S]*?\} else \{[\s\S]*?state\.snapUninstall = nil/);
    assert.match(backend, /UpdateWindowSurfaceInsets[\s\S]*?retryWindowAssistSnap/);
});

test("edge-peek styling covers every outer screen edge", async () => {
    const css = await readFile(new URL("assets/css/app.css", distURL), "utf8");
    assert.match(css, /\.edge-peek-active/);
    assert.match(css, /\.edge-peek-tab/);
    for (const edge of ["left", "right", "top", "bottom"]) {
        assert.match(css, new RegExp(`edge-peek-active\\[data-edge-peek="${edge}"\\]`));
    }
    assert.match(css, /data-edge-peek="left"[^}]*\.edge-peek-tab,[\s\S]*?height:\s*52px[^}]*width:\s*30px/s);
    assert.match(css, /data-edge-peek="top"[^}]*\.edge-peek-tab,[\s\S]*?height:\s*30px[^}]*width:\s*52px/s);
    assert.match(css, /edge-peek-active \.window-capture-target\s*\{[^}]*overflow:\s*hidden !important/s);
    assert.match(css, /data-edge-peek="left"[^}]*\.edge-peek-tab\s*\{[^}]*right:\s*9px/s);
    assert.match(css, /data-edge-peek="left"[^}]*\.edge-peek-tab:hover\s*\{[^}]*translateX\(7px\)/s);
    assert.match(css, /\.edge-peek-mascot svg\s*\{[^}]*height:\s*18px[^}]*width:\s*18px/s);
    assert.match(css, /\.edge-peek-tab\s*\{[^}]*cursor:\s*default/s);
    assert.doesNotMatch(css, /\.edge-peek-tab(?:\.dragging)?\s*\{[^}]*cursor:\s*grabb?ing?/s);
    assert.match(css, /\.edge-peek-tab::before\s*\{[^}]*background:[^}]*transparent[^}]*opacity:\s*1/s);
    assert.match(css, /\.edge-peek-mascot,\s*\.edge-peek-sparkle\s*\{[^}]*opacity:\s*1/s);
});

test("simulated window surfaces report their real shadow-free insets", async () => {
    const api = await readFile(new URL("assets/js/api.js", distURL), "utf8");
    assert.match(api, /target\.getBoundingClientRect\(\)/);
    assert.match(api, /window\.innerWidth - rect\.right/);
    assert.match(api, /window\.innerHeight - rect\.bottom/);
    assert.match(api, /call\("UpdateWindowSurfaceInsets", name, left, top, right, bottom\)/);
    assert.doesNotMatch(api, /UpdateWindowTitleSafeTop|titleSafeTop/);

    const sticky = await readFile(new URL("assets/js/sticky.js", distURL), "utf8");
    assert.match(sticky, /class="sticky-titlebar" data-window-drag-safe/);

    const windows = [
        ["assets/js/main.js", 'bindWindowResizeHandles(document, "main")'],
        ["assets/js/editor.js", 'bindWindowResizeHandles(document, "editor")'],
        ["assets/js/recurring.js", 'bindWindowResizeHandles(document, "recurring-editor")'],
        ["assets/js/settings.js", 'bindWindowResizeHandles(document, "settings")'],
        ["assets/js/sticky.js", "bindWindowResizeHandles(document, `sticky-${todoID}`)"],
        ["assets/js/reminder.js", 'bindWindowSurface("reminder")'],
        ["assets/js/confirm.js", "bindWindowSurface(`confirm-${confirmId}`)"],
    ];
    for (const [file, binding] of windows) {
        const source = await readFile(new URL(file, distURL), "utf8");
        assert.ok(source.includes(binding), file);
    }
});

test("all simulated windows replace the native top constraint after showing", async () => {
    const frame = await readFile(new URL("../../window_frame.go", import.meta.url), "utf8");
    const run = await readFile(new URL("../../run.go", import.meta.url), "utf8");
    const app = await readFile(new URL("../../app.go", import.meta.url), "utf8");
    const sticky = await readFile(new URL("../../sticky.go", import.meta.url), "utf8");
    const reminder = await readFile(new URL("../../notifier.go", import.meta.url), "utf8");
    const trayMenu = await readFile(new URL("../../tray_menu.go", import.meta.url), "utf8");
    const dockMenu = await readFile(new URL("../../dock_menu.go", import.meta.url), "utf8");
    const platform = await readFile(new URL("../../../platform/win_win.go", import.meta.url), "utf8");
    const platformAssist = await readFile(new URL("../../../platform/window_assist_windows.go", import.meta.url), "utf8");

    assert.match(frame, /ApplySimulatedWindowFrame\(hwnd, resizable\)/);
    assert.match(frame, /InstallWindowTopConstraint\(hwnd\)/);
    assert.match(frame, /events\.Common\.WindowShow[\s\S]*?applySimulatedWindowFrame\(win, resizable\)/);
    assert.match(run, /bindSimulatedWindowFrame\(mainWindow, true\)/);
    assert.match(app, /bindSimulatedWindowFrame\(win, true\)/);
    assert.match(app, /bindSimulatedWindowFrame\(win, false\)/);
    assert.match(sticky, /win\.Show\(\)\s*applySimulatedWindowFrame\(win, true\)/);
    assert.match(reminder, /bindSimulatedWindowFrame\(win, false\)/);
    assert.match(app, /win\.Show\(\)\s*a\.registerWindowAssist\("taskdock", win\)\s*a\.RefreshWindowHitArea\("taskdock"\)/);
    assert.match(trayMenu, /win\.Show\(\)[\s\S]*?ApplyDockBorderlessTransparent\(hwnd, nil\)/);
    assert.match(dockMenu, /menuWin\.Show\(\)[\s\S]*?ApplyDockBorderlessTransparent\(hwnd, nil\)/);
    assert.match(platform, /style \|= uintptr\(wsPopup\)/);
    assert.match(platformAssist, /windowSurfaces\[hwnd\] = insets/);
    assert.match(platformAssist, /reportedWindowSurfaceInsets\(hwnd\)/);
    assert.match(platformAssist, /pointOutsideInsetSurface/);
    assert.doesNotMatch(platformAssist, /titleSafeTop|SetTitleSafeTop/);
});

test("dock hit testing and click activation keep the magnetic move subclass installed", async () => {
    const dock = await readFile(new URL("../../../platform/dock_subclass_windows.go", import.meta.url), "utf8");
    const activate = await readFile(new URL("../../../platform/click_activate_windows.go", import.meta.url), "utf8");
    for (const source of [dock, activate]) {
        assert.match(source, /procSetWindowSubclass\.Call/);
        assert.match(source, /procDefSubclassProc\.Call/);
        assert.match(source, /procRemoveWindowSubclass\.Call/);
        assert.doesNotMatch(source, /SetWindowLongPtr|GWLP_WNDPROC|oldProc/);
    }
    assert.match(dock, /dockHitSubclassID/);
    assert.match(activate, /clickActivateSubclassID/);
});

test("the simulated top boundary owns the final WM_MOVING coordinates", async () => {
    const source = await readFile(new URL("../../../platform/window_assist_windows.go", import.meta.url), "utf8");
    const moving = source.slice(source.indexOf("if msg == wmMovingAssist"), source.indexOf("if msg == wmExitSizeMoveAssist"));
    const passThrough = moving.indexOf("procDefSubclassProc.Call");
    const adjust = moving.indexOf("state.snapMovingRect");
    assert.ok(passThrough >= 0 && adjust > passThrough, "default processing must finish before applying the simulated boundary");
    assert.match(moving, /state\.snapMovingRect\(hwnd, lparam\)[\s\S]*?return movingMessageResult\(result, true\)/);
});
