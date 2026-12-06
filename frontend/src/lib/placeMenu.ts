/** Viewport-aware `position: fixed` placement for chrome dropdowns. */

export type PlaceMenuOpts = {
	/** Preferred menu width in CSS pixels. Capped to the viewport. */
	width?: number;
	/** Floor for max-height so a short leftover strip still scrolls. */
	minHeight?: number;
	gap?: number;
	pad?: number;
};

export function placeFixedMenu(trigger: HTMLElement, opts: PlaceMenuOpts = {}): string {
	const pad = opts.pad ?? 8;
	const gap = opts.gap ?? 6;
	const minHeight = opts.minHeight ?? 140;
	const r = trigger.getBoundingClientRect();
	const vw = window.innerWidth;
	const vh = window.innerHeight;
	const menuW = Math.min(opts.width ?? 240, Math.max(0, vw - pad * 2));

	let left = r.left;
	if (left + menuW > vw - pad) left = Math.max(pad, vw - pad - menuW);
	if (left < pad) left = pad;

	const spaceBelow = vh - r.bottom - gap - pad;
	const spaceAbove = r.top - gap - pad;
	const openBelow = spaceBelow >= minHeight || spaceBelow >= spaceAbove;
	const maxH = Math.max(0, Math.floor(openBelow ? spaceBelow : spaceAbove));
	const horiz = `left:${Math.round(left)}px;right:auto;width:${Math.round(menuW)}px;max-height:${maxH}px;overflow-y:auto;`;
	if (openBelow) {
		return `top:${Math.round(r.bottom + gap)}px;bottom:auto;${horiz}`;
	}
	return `top:auto;bottom:${Math.round(vh - r.top + gap)}px;${horiz}`;
}
