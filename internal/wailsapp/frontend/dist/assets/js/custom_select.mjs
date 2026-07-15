import {icon} from "./icons.js";

const installedDocuments = new WeakSet();

export function installCustomSelects(doc = globalThis.document) {
    if (!doc || installedDocuments.has(doc)) return;
    installedDocuments.add(doc);
    const enhanceTree = (root) => {
        if (root?.matches?.("select")) enhanceSelect(root, doc);
        root?.querySelectorAll?.("select").forEach((select) => enhanceSelect(select, doc));
    };
    enhanceTree(doc);
    new MutationObserver((records) => records.forEach((record) => record.addedNodes.forEach(enhanceTree)))
        .observe(doc.documentElement, {childList: true, subtree: true});
    doc.addEventListener("pointerdown", (event) => {
        if (!event.target.closest?.(".custom-select-control,.custom-select-popover")) closeCustomSelect(doc);
    });
    doc.addEventListener("keydown", (event) => {
        if (event.key === "Escape") closeCustomSelect(doc, true);
    });
    globalThis.addEventListener?.("resize", () => closeCustomSelect(doc));
}

export function enhanceSelect(select, doc = select?.ownerDocument) {
    if (!select || !doc || select.dataset.customSelectReady === "true" || select.multiple || select.size > 1) return;
    select.dataset.customSelectReady = "true";
    const wrapper = doc.createElement("span");
    wrapper.className = "custom-select";
    select.parentNode.insertBefore(wrapper, select);
    wrapper.appendChild(select);
    select.classList.add("custom-select-native");
    const button = doc.createElement("button");
    button.className = "custom-select-control";
    button.type = "button";
    button.innerHTML = `<span data-custom-select-label></span><span class="custom-select-chevron" aria-hidden="true"></span>`;
    button.setAttribute("aria-haspopup", "listbox");
    button.setAttribute("aria-expanded", "false");
    wrapper.appendChild(button);

    const sync = () => {
        button.querySelector("[data-custom-select-label]").textContent = select.selectedOptions[0]?.textContent || "";
        button.disabled = select.disabled;
    };
    button.addEventListener("click", (event) => {
        event.preventDefault();
        event.stopPropagation();
        if (!select.disabled) openCustomSelect(select, button, doc);
    });
    button.addEventListener("keydown", (event) => {
        if (!["ArrowDown", "ArrowUp", "Enter", " "].includes(event.key)) return;
        event.preventDefault();
        if (!doc.querySelector(".custom-select-popover")) openCustomSelect(select, button, doc);
    });
    select.addEventListener("change", sync);
    sync();
}

export function closeCustomSelect(doc = globalThis.document, restoreFocus = false) {
    const popover = doc?.querySelector?.(".custom-select-popover");
    const owner = popover?._ownerButton;
    popover?.remove();
    owner?.setAttribute?.("aria-expanded", "false");
    if (restoreFocus) owner?.focus?.();
}

function openCustomSelect(select, button, doc) {
    closeCustomSelect(doc);
    const popover = doc.createElement("div");
    popover.className = "custom-select-popover";
    popover.setAttribute("role", "listbox");
    popover._ownerButton = button;
    popover.innerHTML = Array.from(select.options).map((option, index) => `
      <button class="custom-select-option${option.selected ? " selected" : ""}" data-option-index="${index}" type="button" role="option" aria-selected="${option.selected ? "true" : "false"}" ${option.disabled ? "disabled" : ""}>
        <span>${escapeHTML(option.textContent)}</span><b aria-hidden="true">${option.selected ? icon("check", 14) : ""}</b>
      </button>`).join("");
    doc.body.appendChild(popover);
    const rect = button.getBoundingClientRect();
    const width = Math.max(rect.width, 150);
    popover.style.width = `${width}px`;
    popover.style.left = `${Math.max(8, Math.min(rect.left, globalThis.innerWidth - width - 8))}px`;
    const maxHeight = Math.min(280, globalThis.innerHeight - 16);
    popover.style.maxHeight = `${maxHeight}px`;
    const below = globalThis.innerHeight - rect.bottom;
    if (below >= Math.min(220, maxHeight) || rect.top < below) popover.style.top = `${rect.bottom + 5}px`;
    else popover.style.bottom = `${globalThis.innerHeight - rect.top + 5}px`;
    button.setAttribute("aria-expanded", "true");
    popover.querySelectorAll("[data-option-index]").forEach((optionButton) => optionButton.addEventListener("click", () => {
        const option = select.options[Number(optionButton.dataset.optionIndex)];
        if (!option || option.disabled) return;
        select.value = option.value;
        select.dispatchEvent(new Event("change", {bubbles: true}));
        closeCustomSelect(doc, true);
    }));
    const active = popover.querySelector(".selected:not(:disabled)") || popover.querySelector("button:not(:disabled)");
    active?.scrollIntoView?.({block: "nearest"});
    active?.focus?.();
}

function escapeHTML(value) {
    return String(value ?? "").replace(/[&<>"']/g, (char) => ({"&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"}[char]));
}
