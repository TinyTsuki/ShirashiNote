import test from "node:test";
import assert from "node:assert/strict";
import {datePart, mergeSolarDate} from "../dist/assets/js/lunar_picker.mjs";

test("datePart reads date and mergeSolarDate keeps local time", () => {
    assert.equal(datePart("2026-07-15T09:30"), "2026-07-15");
    assert.equal(mergeSolarDate("2026-07-15T09:30", "2026-02-17"), "2026-02-17T09:30");
    assert.equal(mergeSolarDate("", "2026-02-17"), "2026-02-17");
});
