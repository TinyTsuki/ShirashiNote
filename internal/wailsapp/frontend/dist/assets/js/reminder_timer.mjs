export function reminderCountdown(now, deadline, duration) {
    const total = Math.max(1, Number(duration) || 1);
    const remainingMs = Math.max(0, Number(deadline) - Number(now));
    return {
        remainingMs,
        seconds: Math.ceil(remainingMs / 1000),
        progress: Math.min(1, remainingMs / total),
    };
}
