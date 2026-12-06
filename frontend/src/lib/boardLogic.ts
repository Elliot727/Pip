import type { GameState, Move, Play } from './api';

/** Local board for painting partial turns. */
export type LocalBoard = {
	points: number[]; // length 25, index 1–24
	barWhite: number;
	barBlack: number;
	offWhite: number;
	offBlack: number;
};

export type Side = 'white' | 'black';

export type FlySpec = {
	id: number;
	play: Play;
	color: 'w' | 'b';
	/**
	 * Undo flight: play is reversed (dest→origin).
	 * Point 0 means OFF when leaving and BAR when arriving (swapped vs normal).
	 */
	reverse?: boolean;
	/** Capture animation: point 0 is the bar destination, not the off tray. */
	toBar?: boolean;
};

export function fromGame(g: GameState): LocalBoard {
	return {
		points: [...g.points],
		barWhite: g.barWhite,
		barBlack: g.barBlack,
		offWhite: g.offWhite,
		offBlack: g.offBlack
	};
}

export function cloneBoard(b: LocalBoard): LocalBoard {
	return {
		points: [...b.points],
		barWhite: b.barWhite,
		barBlack: b.barBlack,
		offWhite: b.offWhite,
		offBlack: b.offBlack
	};
}

/** Standard opening position. */
export function startingBoard(): LocalBoard {
	const points = Array(25).fill(0);
	points[24] = 2;
	points[13] = 5;
	points[8] = 3;
	points[6] = 5;
	points[1] = -2;
	points[12] = -5;
	points[17] = -3;
	points[19] = -5;
	return { points, barWhite: 0, barBlack: 0, offWhite: 0, offBlack: 0 };
}

export function applyPlay(b: LocalBoard, play: Play, side: Side): LocalBoard {
	const points = [...b.points];
	let barWhite = b.barWhite;
	let barBlack = b.barBlack;
	let offWhite = b.offWhite;
	let offBlack = b.offBlack;

	if (side === 'white') {
		if (play.from === 0) barWhite -= 1;
		else points[play.from] -= 1;

		if (play.to === 0) {
			offWhite += 1;
		} else {
			if (points[play.to] === -1) {
				points[play.to] = 0;
				barBlack += 1;
			}
			points[play.to] += 1;
		}
	} else {
		if (play.from === 0) barBlack -= 1;
		else points[play.from] += 1; // remove black checker

		if (play.to === 0) {
			offBlack += 1;
		} else {
			if (points[play.to] === 1) {
				points[play.to] = 0;
				barWhite += 1;
			}
			points[play.to] -= 1;
		}
	}

	return { points, barWhite, barBlack, offWhite, offBlack };
}

export function applyPlays(base: LocalBoard, plays: Play[], side: Side = 'white'): LocalBoard {
	return plays.reduce((acc, p) => applyPlay(acc, p, side), base);
}

export function pipCount(b: LocalBoard, side: Side): number {
	let pips = 0;
	if (side === 'white') {
		pips += b.barWhite * 25;
		for (let p = 1; p <= 24; p++) {
			if (b.points[p] > 0) pips += b.points[p] * p;
		}
	} else {
		pips += b.barBlack * 25;
		for (let p = 1; p <= 24; p++) {
			if (b.points[p] < 0) pips += -b.points[p] * (25 - p);
		}
	}
	return pips;
}

/** Cube, score, and match for a session-less board (analyze, quiz, history). */
export type XGIDFields = {
	cubeValue?: number;
	cubeOwner?: string;
	match?: {
		length: number;
		scoreWhite: number;
		scoreBlack: number;
		crawford?: boolean;
	} | null;
};

function xgidCubeMatch(fields?: XGIDFields): {
	exp: number;
	owner: number;
	scoreWhite: number;
	scoreBlack: number;
	rules: number;
	matchLength: number;
} {
	let value = fields?.cubeValue && fields.cubeValue > 0 ? fields.cubeValue : 1;
	let exp = 0;
	while (value > 1) {
		value = Math.floor(value / 2);
		exp++;
	}
	let owner = 0;
	if (fields?.cubeOwner === 'white') owner = 1;
	else if (fields?.cubeOwner === 'black') owner = -1;

	const match = fields?.match && fields.match.length > 0 ? fields.match : undefined;
	if (match) {
		return {
			exp,
			owner,
			scoreWhite: match.scoreWhite,
			scoreBlack: match.scoreBlack,
			rules: match.crawford ? 1 : 0,
			matchLength: match.length
		};
	}
	return { exp, owner, scoreWhite: 0, scoreBlack: 0, rules: 1, matchLength: 0 };
}

/**
 * eXtreme Gammon position id, same layout as backend EncodeXGID.
 * Index 0 is Black's bar (lowercase), indices 1–24 are points 1–24,
 * index 25 is White's bar (uppercase). Uppercase checkers are White.
 * Pass dice only when that side still has them to play; otherwise the id uses 00.
 * Live games use POST /api/v1/xgid/encode instead. Omitted cube/match is Jacoby money.
 */
export function encodeXGID(
	board: LocalBoard,
	turn: Side,
	dice?: [number, number] | null,
	fields?: XGIDFields
): string {
	const pos = Array<string>(26).fill('-');
	for (let p = 1; p <= 24; p++) {
		const v = board.points[p] ?? 0;
		if (v > 0) pos[p] = String.fromCharCode(65 + v - 1);
		else if (v < 0) pos[p] = String.fromCharCode(97 + -v - 1);
	}
	if (board.barBlack > 0) pos[0] = String.fromCharCode(97 + board.barBlack - 1);
	if (board.barWhite > 0) pos[25] = String.fromCharCode(65 + board.barWhite - 1);

	const turnField = turn === 'black' ? -1 : 1;
	const d1 = dice?.[0] ?? 0;
	const d2 = dice?.[1] ?? 0;
	const diceField = d1 >= 1 && d2 >= 1 ? `${d1}${d2}` : '00';
	const meta = xgidCubeMatch(fields);
	return `XGID=${pos.join('')}:${meta.exp}:${meta.owner}:${turnField}:${diceField}:${meta.scoreWhite}:${meta.scoreBlack}:${meta.rules}:${meta.matchLength}:10`;
}

/**
 * Rough equity from White's view (-1…+1), aligned with the Go heuristic.
 * Used for live updates mid-turn; server equity is authoritative after commits.
 */
export function equityEstimate(b: LocalBoard): number {
	if (b.offWhite >= 15) return 1;
	if (b.offBlack >= 15) return -1;
	let score = 0;
	const wp = pipCount(b, 'white');
	const bp = pipCount(b, 'black');
	score += (bp - wp) * 0.15;
	score += (b.offWhite - b.offBlack) * 4;
	score -= b.barWhite * 8;
	score += b.barBlack * 8;
	// clamp via tanh like the server
	return Math.tanh(score / 40);
}

export function formatEquity(eq: number): string {
	const sign = eq > 0.005 ? '+' : eq < -0.005 ? '' : '';
	return `${sign}${eq.toFixed(2)}`;
}

export function winPctFromEquity(eq: number): number {
	return (eq + 1) * 50;
}

export function formatWGB(win?: number, gammon?: number, bg?: number): string {
	if (win == null) return '';
	const pct = (x: number | undefined) => `${Math.round((x ?? 0) * 100)}%`;
	return `W ${pct(win)} · G ${pct(gammon)} · BG ${pct(bg)}`;
}

export function milliToPct(milli?: number): number | undefined {
	if (milli == null) return undefined;
	return milli / 1000;
}

export function matchingMoves(legal: Move[] | undefined, partial: Play[]): Move[] {
	if (!legal) return [];
	return legal.filter((m) => {
		const plays = m.plays ?? [];
		if (partial.length > plays.length) return false;
		for (let i = 0; i < partial.length; i++) {
			if (partial[i].from !== plays[i].from || partial[i].to !== plays[i].to) return false;
		}
		return true;
	});
}

export function legalFroms(legal: Move[] | undefined, partial: Play[]): number[] {
	const set = new Set<number>();
	for (const m of matchingMoves(legal, partial)) {
		const next = (m.plays ?? [])[partial.length];
		if (next) set.add(next.from);
	}
	return [...set];
}

/**
 * Destinations from `from` (1–24, or 0 = bar): include single-die hops AND
 * further landings if the same checker can use both dice (e.g. 4+5 → highlight 4-away and 9-away).
 * Values: 1–24 or 0 (bear off).
 */
export function legalTos(legal: Move[] | undefined, partial: Play[], from: number): number[] {
	const set = new Set<number>();
	for (const m of matchingMoves(legal, partial)) {
		const rest = (m.plays ?? []).slice(partial.length);
		if (!rest.length) continue;

		// Immediate next hop only if it leaves `from`
		const next = rest[0];
		if (next.from !== from) continue;
		set.add(next.to);

		// Same-checker chain:  from → a → b  (e.g. bar→enter→continue, or 4 then 5)
		let pos = next.to;
		for (let i = 1; i < rest.length; i++) {
			const p = rest[i];
			if (p.from !== pos) break;
			set.add(p.to);
			pos = p.to;
			if (pos === 0) break;
		}
	}
	return [...set];
}

/** Pips a play consumes. Black enters on 1–6, so bar entry is the point itself. */
function playDistance(play: Play, side: Side): number {
	if (play.from === 0) return side === 'white' ? 25 - play.to : play.to;
	if (play.to === 0) return side === 'white' ? play.from : 25 - play.from;
	return side === 'white' ? play.from - play.to : play.to - play.from;
}

/** Exact die first; bearing off may use the smallest die strictly larger than the distance. */
function dieSlotForDistance(
	slots: readonly number[],
	used: readonly boolean[],
	distance: number,
	bearingOff: boolean
): number {
	const exact = slots.findIndex((die, i) => !used[i] && die === distance);
	if (exact >= 0 || !bearingOff) return exact;
	let best = -1;
	for (let i = 0; i < slots.length; i++) {
		if (used[i] || slots[i] <= distance) continue;
		if (best < 0 || slots[i] < slots[best]) best = i;
	}
	return best;
}

/**
 * Mark which rolled dice are consumed by the already-played prefix.
 * A double is four moves on two faces: each face stays available until both of its uses are spent.
 */
export function usedDiceForPlays(plays: Play[], dice: readonly number[], side: Side): boolean[] {
	const doubled = dice.length === 2 && dice[0] === dice[1];
	const slots = doubled ? [dice[0], dice[0], dice[0], dice[0]] : [...dice];
	const used = slots.map(() => false);
	for (const play of plays) {
		const index = dieSlotForDistance(slots, used, playDistance(play, side), play.to === 0);
		if (index >= 0) used[index] = true;
	}
	if (!doubled) return used;
	return [used[0] && used[1], used[2] && used[3]];
}

/**
 * Plays to append after `partial` to go from `from` to `to` (may be multiple hops
 * when both dice are used with the same checker).
 */
export function playsToDestination(
	legal: Move[] | undefined,
	partial: Play[],
	from: number,
	to: number
): Play[] | null {
	const matches = matchingMoves(legal, partial);

	// Prefer a single next hop when possible
	for (const m of matches) {
		const next = (m.plays ?? [])[partial.length];
		if (next && next.from === from && next.to === to) {
			return [next];
		}
	}

	// Multi-hop chain with the same checker
	for (const m of matches) {
		const rest = (m.plays ?? []).slice(partial.length);
		if (!rest.length || rest[0].from !== from) continue;
		const chain: Play[] = [];
		let pos = from;
		for (const p of rest) {
			if (p.from !== pos) break;
			chain.push(p);
			pos = p.to;
			if (p.to === to) return chain;
			if (pos === 0) break;
		}
	}
	return null;
}

export function isTurnComplete(legal: Move[] | undefined, partial: Play[]): Move | null {
	const matches = matchingMoves(legal, partial);
	const done = matches.filter((m) => (m.plays ?? []).length === partial.length);
	if (done.length === 0) return null;
	if (matches.every((m) => (m.plays ?? []).length === partial.length)) return done[0];
	if (done.length === 1 && matches.length === 1) return done[0];
	return null;
}

/**
 * Map a Board `data-slot` to the id `onPoint` already understands:
 * 1–24 for points, 0 for the bar, 25 for either off tray.
 */
export function pointFromSlot(slot: string | null | undefined): number | null {
	if (!slot) return null;
	if (slot.startsWith('p-')) {
		const n = Number(slot.slice(2));
		return Number.isInteger(n) && n >= 1 && n <= 24 ? n : null;
	}
	if (slot === 'bar-w' || slot === 'bar-b') return 0;
	if (slot === 'off-w' || slot === 'off-b') return 25;
	return null;
}

/**
 * Drop id for a slot during a drag, or null if that slot is not a legal destination.
 * 0 in `legalDestinations` means bear off (the trays), never the bar.
 */
export function dropTargetFromSlot(
	slot: string | null | undefined,
	legalDestinations: readonly number[]
): number | null {
	if (slot === 'bar-w' || slot === 'bar-b') return null;
	const id = pointFromSlot(slot);
	if (id === null) return null;
	const dest = id === 25 ? 0 : id;
	return legalDestinations.includes(dest) ? id : null;
}

/**
 * Click id for an off tray, or null when that tray is not the side to move
 * or bear-off is not a legal destination. 25 is the id onPoint maps to off (0),
 * the same id the white tray already sends.
 */
export function offTrayPoint(
	turn: string,
	selectableTo: readonly number[],
	tray: 'white' | 'black'
): number | null {
	const side = turn === 'black' ? 'black' : 'white';
	if (tray !== side || !selectableTo.includes(0)) return null;
	return 25;
}

/** True when `side` has a checker in the opponent's home or on the bar. */
export function canResignBackgammon(b: LocalBoard, side: Side): boolean {
	if (side === 'white') {
		if (b.barWhite > 0) return true;
		for (let p = 19; p <= 24; p++) {
			if (b.points[p] > 0) return true;
		}
		return false;
	}
	if (b.barBlack > 0) return true;
	for (let p = 1; p <= 6; p++) {
		if (b.points[p] < 0) return true;
	}
	return false;
}

/**
 * Live play keeps YOU on White (Play as Black rotates the board instead).
 * Analyze/quiz set `youOnRoll` so YOU is the side to move, without rotating.
 */
export function trayLabel(
	tray: 'white' | 'black',
	turn: string,
	youOnRoll = false
): 'YOU' | 'BOT' {
	const you = youOnRoll && turn === 'black' ? 'black' : 'white';
	return tray === you ? 'YOU' : 'BOT';
}

export function formatPlay(p: Play): string {
	const f = p.from === 0 ? 'bar' : String(p.from);
	const t = p.to === 0 ? 'off' : String(p.to);
	return `${f}→${t}`;
}
