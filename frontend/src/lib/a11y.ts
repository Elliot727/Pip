/** Labels and a small focus trap for board points, dice, and modal chrome. */

import type { Play } from './api';
import { applyPlay, type LocalBoard, type Side } from './boardLogic';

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

export function botMoveLiveText(plays: Play[], side: Side, hits: number[]): string {
	void side;
	if (!plays.length) return 'Bot passed';
	const s = `Bot played ${plays.map((p) => `${p.from || 'bar'}/${p.to || 'off'}`).join(' ')}`;
	return hits.length ? `${s}, hits on ${hits.length === 2 ? hits[0] + ' and ' + hits[1] : hits.join(', ')}` : s;
}

export function gradeLiveText(label: string, lossMilli: number): string {
	const word = (label[0] || 'B').toUpperCase() + label.slice(1).toLowerCase();
	return label.toLowerCase() === 'top' || lossMilli <= 0 ? word : `${word}, lost ${(lossMilli / 1000).toFixed(3)}`;
}

export function announceLive(t: string) {
	let el = document.getElementById('pip-sr-live');
	if (!el) {
		el = document.createElement('div');
		el.id = 'pip-sr-live';
		el.setAttribute('role', 'status');
		el.setAttribute('aria-live', 'polite');
		el.setAttribute('aria-atomic', 'true');
		el.style.cssText =
			'position:fixed;clip:rect(0,0,0,0);width:1px;height:1px;overflow:hidden;pointer-events:none';
		document.body.appendChild(el);
	}
	el.textContent = t;
}

export function announceBotMove(plays: Play[], side: Side, board?: LocalBoard) {
	const hits: number[] = [];
	if (board) {
		const blot = side === 'white' ? -1 : 1;
		let b = board;
		for (const p of plays) {
			if (p.to && b.points[p.to] === blot) hits.push(p.to);
			b = applyPlay(b, p, side);
		}
	}
	announceLive(botMoveLiveText(plays, side, hits));
}

export function announceGrade(g: { label: string; loss: number }) {
	announceLive(gradeLiveText(g.label, Math.round(g.loss * 1000)));
}

export function prefersReducedMotion(win?: Window): boolean {
	try {
		return (win ?? window).matchMedia('(prefers-reduced-motion: reduce)').matches;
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
