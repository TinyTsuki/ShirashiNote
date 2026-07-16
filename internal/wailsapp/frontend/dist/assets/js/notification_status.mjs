const knownStates = new Set([
    "checking",
    "enabled",
    "disabled_for_application",
    "disabled_for_user",
    "disabled_by_group_policy",
    "disabled_by_manifest",
    "unsupported",
    "unknown",
]);

export function normalizeSystemNotificationStatus(value) {
    const state = String(value?.state ?? value?.State ?? value ?? "unknown").trim().toLowerCase();
    return {state: knownStates.has(state) ? state : "unknown"};
}

export function isSystemNotificationBlocked(value) {
    return normalizeSystemNotificationStatus(value).state.startsWith("disabled_");
}

export function systemNotificationMessage(value, translate) {
    const state = normalizeSystemNotificationStatus(value).state;
    const t = typeof translate === "function" ? translate : (_key, fallback) => fallback;
    switch (state) {
        case "disabled_for_user":
            return {
                title: t("settings.notification_disabled_user", "Windows 已关闭通知"),
                detail: t("settings.notification_disabled_user_hint", "请开启“获取来自应用和其他发送者的通知”，否则白芷笺无法显示系统通知。"),
            };
        case "disabled_for_application":
            return {
                title: t("settings.notification_disabled_app", "Windows 已关闭白芷笺通知"),
                detail: t("settings.notification_disabled_app_hint", "请在通知设置中允许白芷笺发送通知。"),
            };
        case "disabled_by_group_policy":
            return {
                title: t("settings.notification_disabled_policy", "系统策略已禁用通知"),
                detail: t("settings.notification_disabled_policy_hint", "该设置由系统管理员控制，可打开 Windows 通知设置查看当前限制。"),
            };
        case "disabled_by_manifest":
            return {
                title: t("settings.notification_disabled_install", "当前安装方式不允许系统通知"),
                detail: t("settings.notification_disabled_install_hint", "请重新安装正式版本，或打开 Windows 通知设置确认应用权限。"),
            };
        case "unknown":
            return {
                title: t("settings.notification_status_unknown", "暂时无法读取 Windows 通知状态"),
                detail: t("settings.notification_status_unknown_hint", "仍可发送测试通知，也可以直接打开 Windows 通知设置检查。"),
            };
        default:
            return null;
    }
}
