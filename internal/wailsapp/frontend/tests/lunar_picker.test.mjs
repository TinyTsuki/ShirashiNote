import test from "node:test";
import assert from "node:assert/strict";
import {datePart, mergeSolarDate, openSolarPicker} from "../dist/assets/js/lunar_picker.mjs";

test("datePart reads date and mergeSolarDate keeps local time", () => {
    assert.equal(datePart("2026-07-15T09:30"), "2026-07-15");
    assert.equal(mergeSolarDate("2026-07-15T09:30", "2026-02-17"), "2026-02-17T09:30");
    assert.equal(mergeSolarDate("", "2026-02-17"), "2026-02-17");
});

test("opens the native solar date or datetime picker", () => {
    let opened = 0;
    let focused = 0;
    openSolarPicker({showPicker: () => opened++, focus: () => focused++});
    assert.equal(opened, 1);
    assert.equal(focused, 0);

    openSolarPicker({showPicker: () => { throw new Error("unsupported"); }, focus: () => focused++});
    assert.equal(focused, 1);
});
