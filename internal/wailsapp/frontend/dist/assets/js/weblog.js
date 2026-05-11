import {call, isDesktopRuntime} from "./api.js";

/**
 * 全局错误上报：同步写入后端 logx（桌面）或落到控制台（浏览器 mock）。
 * @param {string} page 页面标识，如 main、dock、editor
 */
export function installWebErrorReporting(page) {
    const report = (source, msg, stack) => {
        const m = String(msg ?? "").slice(0, 8000);
        const s = String(stack ?? "").slice(0, 16000);
        if (!isDesktopRuntime()) {
            console.warn("[shirashi web]", page, source, m, s || undefined);
            return;
        }
        call("LogWebError", page, m, s).catch((err) => {
            console.warn("[shirashi] LogWebError IPC failed", err);
        });
    };

    window.addEventListener(
        "error",
        (ev) => {
            const stack = ev.error?.stack || `${ev.filename || ""}:${ev.lineno || 0}:${ev.colno || 0}`;
            report("error", ev.message, stack);
        },
        true,
    );

    window.addEventListener("unhandledrejection", (ev) => {
        const reason = ev.reason;
        const msg = reason instanceof Error ? reason.message : String(reason);
        const stack = reason instanceof Error ? reason.stack || "" : "";
        report("unhandledrejection", msg, stack);
    });
}
