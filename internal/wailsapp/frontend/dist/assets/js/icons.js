const paths = {
    archive: '<path d="M3 7h18"/><path d="M5 7l1 12h12l1-12"/><path d="M8 7V4h8v3"/>',
    bell: '<path d="M18 8a6 6 0 0 0-12 0c0 7-3 7-3 7h18s-3 0-3-7"/><path d="M10 19a2 2 0 0 0 4 0"/>',
    calendar: '<path d="M8 2v4"/><path d="M16 2v4"/><rect x="3" y="4" width="18" height="18" rx="2"/><path d="M3 10h18"/>',
    check: '<path d="M20 6 9 17l-5-5"/>',
    circle: '<circle cx="12" cy="12" r="8"/>',
    clock: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>',
    close: '<path d="M18 6 6 18"/><path d="M6 6l12 12"/>',
    edit: '<path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z"/>',
    export: '<path d="M12 3v12"/><path d="m7 10 5 5 5-5"/><path d="M5 21h14"/>',
    flag: '<path d="M4 21V4"/><path d="M4 4h12l-1 5 1 5H4"/>',
    gift: '<rect x="3" y="8" width="18" height="13" rx="2"/><path d="M12 8v13"/><path d="M3 12h18"/><path d="M12 8c-3 0-5-1-5-3a2 2 0 0 1 4 0c0 2 1 3 1 3Z"/><path d="M12 8c3 0 5-1 5-3a2 2 0 0 0-4 0c0 2-1 3-1 3Z"/>',
    import: '<path d="M12 21V9"/><path d="m7 14 5-5 5 5"/><path d="M5 3h14"/>',
    layout: '<rect x="3" y="3" width="18" height="18" rx="2"/><path d="M9 3v18"/><path d="M3 9h6"/>',
    list: '<path d="M8 6h13"/><path d="M8 12h13"/><path d="M8 18h13"/><path d="M3 6h.01"/><path d="M3 12h.01"/><path d="M3 18h.01"/>',
    maximize: '<path d="M15 3h6v6"/><path d="m21 3-7 7"/><path d="M9 21H3v-6"/><path d="m3 21 7-7"/>',
    minimize: '<path d="M5 12h14"/>',
    palette: '<path d="M12 22a10 10 0 1 1 10-10c0 1.7-1 2.7-2.5 2.7h-1.4c-.9 0-1.5.6-1.5 1.5 0 .4.2.8.4 1.1.3.4.5.8.5 1.3 0 1.9-2.2 3.4-5.5 3.4Z"/><circle cx="7.5" cy="10.5" r="1"/><circle cx="10.5" cy="7.5" r="1"/><circle cx="14.5" cy="7.5" r="1"/><circle cx="16.5" cy="11.5" r="1"/>',
    pin: '<path d="M12 17v5"/><path d="M5 17h14"/><path d="M16 3l5 5-4 4v5H7v-5L3 8l5-5Z"/>',
    pinOff: '<path d="M2 2l20 20"/><path d="M12 17v5"/><path d="M5 17h14"/><path d="M16 3l5 5-2.5 2.5"/><path d="M14 17H7v-5L3 8l3-3"/>',
    pointer: '<path d="M7 4v16l4-4 3 5 2-1-3-5 5-1Z"/>',
    pointerOff: '<path d="M2 2l20 20"/><path d="M7 4v16l4-4 3 5 2-1-3-5 5-1"/>',
    plus: '<path d="M12 5v14"/><path d="M5 12h14"/>',
    reset: '<path d="M3 12a9 9 0 1 0 3-6.7"/><path d="M3 4v6h6"/>',
    search: '<circle cx="11" cy="11" r="7"/><path d="m20 20-3.5-3.5"/>',
    settings: '<path d="M12 15.5a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7Z"/><path d="M19.4 15a1.8 1.8 0 0 0 .4 2l.1.1a2.1 2.1 0 0 1-3 3l-.1-.1a1.8 1.8 0 0 0-2-.4 1.8 1.8 0 0 0-1 1.6V21a2.1 2.1 0 0 1-4.2 0v-.2a1.8 1.8 0 0 0-1-1.6 1.8 1.8 0 0 0-2 .4l-.1.1a2.1 2.1 0 0 1-3-3l.1-.1a1.8 1.8 0 0 0 .4-2 1.8 1.8 0 0 0-1.6-1H3a2.1 2.1 0 0 1 0-4.2h.2a1.8 1.8 0 0 0 1.6-1 1.8 1.8 0 0 0-.4-2l-.1-.1a2.1 2.1 0 0 1 3-3l.1.1a1.8 1.8 0 0 0 2 .4 1.8 1.8 0 0 0 1-1.6V3a2.1 2.1 0 0 1 4.2 0v.2a1.8 1.8 0 0 0 1 1.6 1.8 1.8 0 0 0 2-.4l.1-.1a2.1 2.1 0 0 1 3 3l-.1.1a1.8 1.8 0 0 0-.4 2 1.8 1.8 0 0 0 1.6 1h.2a2.1 2.1 0 0 1 0 4.2h-.2a1.8 1.8 0 0 0-1.6 1Z"/>',
    sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2"/><path d="M12 20v2"/><path d="m4.9 4.9 1.4 1.4"/><path d="m17.7 17.7 1.4 1.4"/><path d="M2 12h2"/><path d="M20 12h2"/><path d="m4.9 19.1 1.4-1.4"/><path d="m17.7 6.3 1.4-1.4"/>',
    moon: '<path d="M20 14.7A8.5 8.5 0 0 1 9.3 4a7 7 0 1 0 10.7 10.7Z"/>',
    trash: '<path d="M3 6h18"/><path d="M8 6V4h8v2"/><path d="M19 6l-1 14H6L5 6"/>',
    warn: '<circle cx="12" cy="12" r="9"/><path d="M12 8v5"/><path d="M12 16h.01"/>',
    float: '<path d="M8 7h12m0 0-4-4m4 4-4 4m0 6H4m0 0 4 4-4-4 4-4"/>',
};

export function icon(name, size = 18) {
    return `<svg aria-hidden="true" width="${size}" height="${size}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">${paths[name] || paths.circle}</svg>`;
}

export function mascotIcon(size = 20) {
    return `<svg aria-hidden="true" width="${size}" height="${size}" viewBox="0 0 24 24" fill="none">
    <path d="M12 2C11.5 2 11 3 11 4.5C11 7 13 9 13 11C13 13 11 15 8 15C5 15 3 13.5 3 11.5C3 10.5 4 10 5 10.5C6 11 7 12 7 12C7 12 6.5 9 8 7C9.5 5 12 2 12 2Z" fill="#9ED2C6"/>
    <path d="M12 2C12.5 2 13 3 13 4.5C13 7 11 9 11 11C11 13 13 15 16 15C19 15 21 13.5 21 11.5C21 10.5 20 10 19 10.5C18 11 17 12 17 12C17 12 17.5 9 16 7C14.5 5 12 2 12 2Z" fill="#88C4B6"/>
    <path d="M12 22V10" stroke="#6B4F4F" stroke-width="2" stroke-linecap="round"/>
    <path d="M12 22C11 20 9 18 6 18" stroke="#6B4F4F" stroke-width="2" stroke-linecap="round"/>
    <path d="M12 19C13.5 17.5 16 17 18 18" stroke="#6B4F4F" stroke-width="2" stroke-linecap="round"/>
  </svg>`;
}
