const paths = {
    archive: '<path d="M3 7h18"/><path d="M5 7l1 12h12l1-12"/><path d="M8 7V4h8v3"/>',
    accessibility: '<circle cx="12" cy="4" r="2"/><path d="M5 8h14"/><path d="m12 6v7"/><path d="m8 22 4-9 4 9"/>',
    alarm: '<circle cx="12" cy="13" r="8"/><path d="M12 9v5l3 2"/><path d="m5 3-3 3"/><path d="m19 3 3 3"/>',
    bell: '<path d="M18 8a6 6 0 0 0-12 0c0 7-3 7-3 7h18s-3 0-3-7"/><path d="M10 19a2 2 0 0 0 4 0"/>',
    calendar: '<path d="M8 2v4"/><path d="M16 2v4"/><rect x="3" y="4" width="18" height="18" rx="2"/><path d="M3 10h18"/>',
    check: '<path d="M20 6 9 17l-5-5"/>',
    checkCircle: '<circle cx="12" cy="12" r="9"/><path d="m8 12 2.5 2.5L16 9"/>',
    chevronLeft: '<path d="m15 18-6-6 6-6"/>',
    chevronRight: '<path d="m9 18 6-6-6-6"/>',
    circle: '<circle cx="12" cy="12" r="8"/>',
    clock: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>',
    cloud: '<path d="M17.5 19H7a5 5 0 1 1 1.7-9.7A6 6 0 0 1 20 12a3.5 3.5 0 0 1-2.5 7Z"/>',
    close: '<path d="M18 6 6 18"/><path d="M6 6l12 12"/>',
    edit: '<path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z"/>',
    flame: '<path d="M12 22c4 0 7-3 7-7 0-3-2-6-5-9 0 3-1 5-3 6 0-4-2-7-4-9 0 5-2 7-2 11 0 5 3 8 7 8Z"/>',
    fold: '<path d="m7 10 5-5 5 5"/><path d="m7 14 5 5 5-5"/>',
    folder: '<path d="M3 6.5A2.5 2.5 0 0 1 5.5 4H10l2 2h6.5A2.5 2.5 0 0 1 21 8.5v8A2.5 2.5 0 0 1 18.5 19h-13A2.5 2.5 0 0 1 3 16.5Z"/>',
    export: '<path d="M12 3v12"/><path d="m7 10 5 5 5-5"/><path d="M5 21h14"/>',
    flag: '<path d="M4 21V4"/><path d="M4 4h12l-1 5 1 5H4"/>',
    gift: '<rect x="3" y="8" width="18" height="13" rx="2"/><path d="M12 8v13"/><path d="M3 12h18"/><path d="M12 8c-3 0-5-1-5-3a2 2 0 0 1 4 0c0 2 1 3 1 3Z"/><path d="M12 8c3 0 5-1 5-3a2 2 0 0 0-4 0c0 2-1 3-1 3Z"/>',
    leaf: '<path d="M20 4c-8 0-14 4-14 11 0 3 2 5 5 5 7 0 9-8 9-16Z"/><path d="M4 21c3-6 7-9 12-12"/>',
    import: '<path d="M12 21V9"/><path d="m7 14 5-5 5 5"/><path d="M5 3h14"/>',
    image: '<rect x="3" y="4" width="18" height="16" rx="2"/><circle cx="8.5" cy="9" r="1.5"/><path d="m21 15-5-5L5 20"/>',
    layout: '<rect x="3" y="3" width="18" height="18" rx="2"/><path d="M9 3v18"/><path d="M3 9h6"/>',
    list: '<path d="M8 6h13"/><path d="M8 12h13"/><path d="M8 18h13"/><path d="M3 6h.01"/><path d="M3 12h.01"/><path d="M3 18h.01"/>',
    maximize: '<path d="M15 3h6v6"/><path d="m21 3-7 7"/><path d="M9 21H3v-6"/><path d="m3 21 7-7"/>',
    fullscreenExit: '<path d="M9 3v6H3"/><path d="m3 9 6-6"/><path d="M15 21v-6h6"/><path d="m21 15-6 6"/>',
    minimize: '<path d="M5 12h14"/>',
    minus: '<path d="M5 12h14"/>',
    more: '<circle cx="5" cy="12" r="1.45" fill="currentColor" stroke="none"/><circle cx="12" cy="12" r="1.45" fill="currentColor" stroke="none"/><circle cx="19" cy="12" r="1.45" fill="currentColor" stroke="none"/>',
    moreVertical: '<circle cx="12" cy="5" r="1.45" fill="currentColor" stroke="none"/><circle cx="12" cy="12" r="1.45" fill="currentColor" stroke="none"/><circle cx="12" cy="19" r="1.45" fill="currentColor" stroke="none"/>',
    note: '<path d="M5 3h10l4 4v14H5Z"/><path d="M14 3v5h5"/><path d="M8 13h8"/><path d="M8 17h5"/>',
    palette: '<path d="M12 22a10 10 0 1 1 10-10c0 1.7-1 2.7-2.5 2.7h-1.4c-.9 0-1.5.6-1.5 1.5 0 .4.2.8.4 1.1.3.4.5.8.5 1.3 0 1.9-2.2 3.4-5.5 3.4Z"/><circle cx="7.5" cy="10.5" r="1"/><circle cx="10.5" cy="7.5" r="1"/><circle cx="14.5" cy="7.5" r="1"/><circle cx="16.5" cy="11.5" r="1"/>',
    pin: '<path d="M12 17v5"/><path d="M5 17h14"/><path d="M16 3l5 5-4 4v5H7v-5L3 8l5-5Z"/>',
    pinOff: '<path d="M2 2l20 20"/><path d="M12 17v5"/><path d="M5 17h14"/><path d="M16 3l5 5-2.5 2.5"/><path d="M14 17H7v-5L3 8l3-3"/>',
    pointer: '<path d="M7 4v16l4-4 3 5 2-1-3-5 5-1Z"/>',
    pointerOff: '<path d="M2 2l20 20"/><path d="M7 4v16l4-4 3 5 2-1-3-5 5-1"/>',
    plug: '<path d="M8 2v6"/><path d="M16 2v6"/><path d="M6 8h12v3a6 6 0 0 1-12 0Z"/><path d="M12 17v5"/>',
    plus: '<path d="M12 5v14"/><path d="M5 12h14"/>',
    reset: '<path d="M3 12a9 9 0 1 0 3-6.7"/><path d="M3 4v6h6"/>',
    repeat: '<path d="m17 2 4 4-4 4"/><path d="M3 11V9a3 3 0 0 1 3-3h15"/><path d="m7 22-4-4 4-4"/><path d="M21 13v2a3 3 0 0 1-3 3H3"/>',
    restore: '<path d="M3 12a9 9 0 1 0 3-6.7"/><path d="M3 4v6h6"/>',
    search: '<circle cx="11" cy="11" r="7"/><path d="m20 20-3.5-3.5"/>',
    settings: '<path d="M12 15.5a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7Z"/><path d="M19.4 15a1.8 1.8 0 0 0 .4 2l.1.1a2.1 2.1 0 0 1-3 3l-.1-.1a1.8 1.8 0 0 0-2-.4 1.8 1.8 0 0 0-1 1.6V21a2.1 2.1 0 0 1-4.2 0v-.2a1.8 1.8 0 0 0-1-1.6 1.8 1.8 0 0 0-2 .4l-.1.1a2.1 2.1 0 0 1-3-3l.1-.1a1.8 1.8 0 0 0 .4-2 1.8 1.8 0 0 0-1.6-1H3a2.1 2.1 0 0 1 0-4.2h.2a1.8 1.8 0 0 0 1.6-1 1.8 1.8 0 0 0-.4-2l-.1-.1a2.1 2.1 0 0 1 3-3l.1.1a1.8 1.8 0 0 0 2 .4 1.8 1.8 0 0 0 1-1.6V3a2.1 2.1 0 0 1 4.2 0v.2a1.8 1.8 0 0 0 1 1.6 1.8 1.8 0 0 0 2-.4l.1-.1a2.1 2.1 0 0 1 3 3l-.1.1a1.8 1.8 0 0 0-.4 2 1.8 1.8 0 0 0 1.6 1h.2a2.1 2.1 0 0 1 0 4.2h-.2a1.8 1.8 0 0 0-1.6 1Z"/>',
    sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2"/><path d="M12 20v2"/><path d="m4.9 4.9 1.4 1.4"/><path d="m17.7 17.7 1.4 1.4"/><path d="M2 12h2"/><path d="M20 12h2"/><path d="m4.9 19.1 1.4-1.4"/><path d="m17.7 6.3 1.4-1.4"/>',
    snowflake: '<path d="M12 2v20"/><path d="m4.9 6 14.2 12"/><path d="m4.9 18 14.2-12"/><path d="m9 4 3 3 3-3"/><path d="m9 20 3-3 3 3"/>',
    sparkles: '<path d="m12 3 1.2 3.8L17 8l-3.8 1.2L12 13l-1.2-3.8L7 8l3.8-1.2Z"/><path d="m19 14 .8 2.2L22 17l-2.2.8L19 20l-.8-2.2L16 17l2.2-.8Z"/><path d="m5 13 .7 2.3L8 16l-2.3.7L5 19l-.7-2.3L2 16l2.3-.7Z"/>',
    skull: '<path d="M5 11a7 7 0 1 1 14 0c0 3-1 5-3 6v3H8v-3c-2-1-3-3-3-6Z"/><circle cx="9.5" cy="11" r="1"/><circle cx="14.5" cy="11" r="1"/><path d="M12 14v2"/><path d="M10 20v-2M14 20v-2"/>',
    droplet: '<path d="M12 2S5 10 5 15a7 7 0 0 0 14 0c0-5-7-13-7-13Z"/>',
    window: '<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18"/><path d="M7 6.5h.01"/><path d="M10 6.5h.01"/>',
    moon: '<path d="M20 14.7A8.5 8.5 0 0 1 9.3 4a7 7 0 1 0 10.7 10.7Z"/>',
    trash: '<path d="M3 6h18"/><path d="M8 6V4h8v2"/><path d="M19 6l-1 14H6L5 6"/>',
    unfold: '<path d="m7 8 5 5 5-5"/><path d="m7 20 5-5 5 5"/>',
    warn: '<circle cx="12" cy="12" r="9"/><path d="M12 8v5"/><path d="M12 16h.01"/>',
    float: '<path d="M8 7h12m0 0-4-4m4 4-4 4m0 6H4m0 0 4 4-4-4 4-4"/>',
};

export function icon(name, size = 18) {
    return `<svg aria-hidden="true" width="${size}" height="${size}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">${paths[name] || paths.circle}</svg>`;
}

export function emojiIcon(glyph, size = 18) {
    const normalizedSize = Math.max(10, Math.min(32, Number(size) || 18));
    return `<span class="emoji-icon" aria-hidden="true" style="--emoji-size:${normalizedSize}px">${glyph}</span>`;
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
