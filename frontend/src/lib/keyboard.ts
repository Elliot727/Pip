/** Live-play / quiz keys. Menus keep their own Escape / arrows. */

export type PlayShortcut = 'escape' | 'undo' | 'spectator-prev' | 'spectator-next';

export function typingInField(target: EventTarget | null | undefined): boolean {
	if (!target || typeof target !== 'object') return false;
	const el = target as { tagName?: string; isContentEditable?: boolean };
	if (el.isContentEditable) return true;
	const tag = typeof el.tagName === 'string' ? el.tagName.toUpperCase() : '';
	return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT';
}

type ShortcutEvent = {
	key: string;
	target?: EventTarget | null;
	ctrlKey?: boolean;
	metaKey?: boolean;
	altKey?: boolean;
};

/** Map a keydown to a play action, or null if it should be left alone. */
export function playShortcut(e: ShortcutEvent): PlayShortcut | null {
	if (typingInField(e.target)) return null;
	if (e.ctrlKey || e.metaKey || e.altKey) return null;
	if (e.key === 'Escape') return 'escape';
	const letter = e.key.length === 1 ? e.key.toLowerCase() : e.key;
	if (letter === 'u' || letter === 'z') return 'undo';
	if (e.key === 'ArrowLeft') return 'spectator-prev';
	if (e.key === 'ArrowRight') return 'spectator-next';
	return null;
}
