import "./api.js";
import {applyStoredTheme} from "./themes.js";

applyStoredTheme();
const label = document.querySelector("[data-edge-tooltip]");
window.shirashiEdgeTooltipApply = (value) => {
    label.textContent = String(value || "").trim();
};
window.shirashiEdgeTooltipApply(new URLSearchParams(location.search).get("text") || "");
