import assert from "node:assert/strict";
import test from "node:test";

import {
    isSystemNotificationBlocked,
    normalizeSystemNotificationStatus,
    systemNotificationMessage,
} from "../dist/assets/js/notification_status.mjs";

const translate = (_key, fallback) => fallback;

test("normalizes backend notification status shapes", () => {
    assert.deepEqual(normalizeSystemNotificationStatus({state: "enabled"}), {state: "enabled"});
    assert.deepEqual(normalizeSystemNotificationStatus({State: "disabled_for_user"}), {state: "disabled_for_user"});
    assert.deepEqual(normalizeSystemNotificationStatus({state: "unexpected"}), {state: "unknown"});
});

test("distinguishes blocked Windows notification states", () => {
    assert.equal(isSystemNotificationBlocked({state: "enabled"}), false);
    assert.equal(isSystemNotificationBlocked({state: "unknown"}), false);
    assert.equal(isSystemNotificationBlocked({state: "disabled_for_application"}), true);
    assert.equal(isSystemNotificationBlocked({state: "disabled_for_user"}), true);
    assert.equal(isSystemNotificationBlocked({state: "disabled_by_group_policy"}), true);
    assert.equal(isSystemNotificationBlocked({state: "disabled_by_manifest"}), true);
});

test("shows guidance only when status needs attention", () => {
    assert.equal(systemNotificationMessage({state: "enabled"}, translate), null);
    assert.equal(systemNotificationMessage({state: "unsupported"}, translate), null);
    assert.match(systemNotificationMessage({state: "disabled_for_user"}, translate).detail, /获取来自应用/);
    assert.match(systemNotificationMessage({state: "unknown"}, translate).title, /无法读取/);
});
