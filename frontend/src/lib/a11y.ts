/** Labels and a small focus trap for board points, dice, and modal chrome. */

import type { Play } from './api';
import type { Side } from './boardLogic';
import { gradeWord } from './grades';

const FOCUSABLE =
	'a[href], button:not([disabled]), input:not([disabled]):not([type="hidden"]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

export function pointAriaLabel(point: number, count: number, color: 'w' | 'b'): string {
	if (count <= 0) return `Point ${point}, empty`;
	const who = color === 'w' ? 'white' : 'black';
	return `Point ${point}, ${count} ${who}`;
}

export function barAriaLabel(barWhite: number, barBlack: number): string {
	const bits: string[] = [];
	if (barWhite > 0) bits.push(`${barWhite} white`);
	if (barBlack > 0) bits.push(`${barBlack} black`);
	if (!bits.length) return 'Bar, empty';
	return `Bar, ${bits.join(', ')}`;
}

export function trayAriaLabel(side: 'you' | 'bot', off: number): string {
	const who = side === 'you' ? 'You' : 'Bot';
	return `${who} off tray, ${off} of 15`;
}

export function diceLiveText(
	dice: number[],
	used: boolean[] = [],
	turn?: string,
	humanColor?: string
): string {
	const faces = dice.filter((d) => d >= 1 && d <= 6);
	if (faces.length < 2) return 'No dice';
	const you = humanColor === 'black' ? 'black' : 'white';
	const who =
		turn === 'black' || turn === 'white'
			? turn === you
				? 'You roll'
				: 'Bot rolls'
			: 'You roll';
	const usedBit = used.some(Boolean)
		? `, ${used.filter(Boolean).length} used`
		: '';
	return `${who} ${faces[0]} and ${faces[1]}${usedBit}`;
}

function slashPlay(play: Play): string {
	const from = play.from === 0 ? 'bar' : String(play.from);
	const to = play.to === 0 ? 'off' : String(play.to);
	return `${from}/${to}`;
}

function andList(items: string[]): string {
	if (items.length <= 1) return items[0] ?? '';
	if (items.length === 2) return `${items[0]} and ${items[1]}`;
	return `${items.slice(0, -1).join(', ')} and ${items[items.length - 1]}`;
}

/** Screen-reader line after a bot turn. `side` is the mover; notation is absolute points. */
export function botMoveLiveText(plays: Play[], side: Side, hits: number[]): string {
	void side;
	if (!plays.length) return 'Bot passed';
	const moves = plays.map(slashPlay).join(' ');
	const hitPts = hits.filter((p) => p > 0);
	if (!hitPts.length) return `Bot played ${moves}`;
	return `Bot played ${moves}, hits on ${andList(hitPts.map(String))}`;
}

/** Screen-reader line for the live grade. `lossMilli` is equity loss ×1000. */
export function gradeLiveText(label: string, lossMilli: number): string {
	const word = gradeWord(label.toLowerCase());
	if (label.toLowerCase() === 'top' || !(lossMilli > 0)) return word;
	return `${word}, lost ${(lossMilli / 1000).toFixed(3)}`;
}

export function prefersReducedMotion(win?: Window): boolean {
	const w = win ?? (typeof window === 'undefined' ? undefined : window);
	if (!w || typeof w.matchMedia !== 'function') return false;
	try {
		return w.matchMedia('(prefers-reduced-motion: reduce)').matches;
	} catch {
		return false;
	}
}

function visibleFocusable(root: HTMLElement): HTMLElement[] {
	return [...root.querySelectorAll<HTMLElement>(FOCUSABLE)].filter((el) => {
		if (el.getAttribute('aria-hidden') === 'true') return false;
		return el.getClientRects().length > 0;
	});
}

/** Trap Tab inside root. Escape calls onEscape. Restores prior focus on cleanup. */
export function trapFocus(root: HTMLElement, onEscape?: () => void): () => void {
	const prev = document.activeElement instanceof HTMLElement ? document.activeElement : null;

	queueMicrotask(() => {
		const first = visibleFocusable(root)[0];
		first?.focus();
	});

	function onKey(e: KeyboardEvent) {
		if (e.key === 'Escape') {
			e.preventDefault();
			onEscape?.();
			return;
		}
		if (e.key !== 'Tab') return;
		const els = visibleFocusable(root);
		if (!els.length) return;
		const first = els[0];
		const last = els[els.length - 1];
		if (e.shiftKey && document.activeElement === first) {
			e.preventDefault();
			last.focus();
		} else if (!e.shiftKey && document.activeElement === last) {
			e.preventDefault();
			first.focus();
		}
	}

	root.addEventListener('keydown', onKey);
	return () => {
		root.removeEventListener('keydown', onKey);
		prev?.focus?.();
	};
}
