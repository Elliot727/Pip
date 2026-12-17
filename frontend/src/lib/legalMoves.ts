import type { Move, Play } from './api';
import type { LocalBoard, Side } from './boardLogic';

type Work = {
	points: number[];
	barWhite: number;
	barBlack: number;
	offWhite: number;
	offBlack: number;
	turn: Side;
};

/**
 * Legal complete turns for `side` with this roll, matching Go `Board.LegalMoves`.
 * Play order inside a move matches the server; the returned list is a set.
 */
export function legalMoves(board: LocalBoard, side: Side, dice: [number, number]): Move[] {
	const d1 = dice[0] | 0;
	const d2 = dice[1] | 0;
	if ((side !== 'white' && side !== 'black') || d1 < 1 || d2 < 1) {
		return [];
	}
	const n0 = d1 === d2 ? 4 : 2;
	const rem = d1 === d2 ? [d1, d1, d1, d1] : [d1, d2];
	const working: Work = {
		points: board.points.slice(),
		barWhite: board.barWhite,
		barBlack: board.barBlack,
		offWhite: board.offWhite,
		offBlack: board.offBlack,
		turn: side
	};
	const plays: Play[] = [];
	let best: Play[][] = [];
	let bestLen = 0;

	const save = () => {
		const n = plays.length;
		if (n < bestLen) return;
		if (n > bestLen) {
			bestLen = n;
			best = [];
		}
		best.push(plays.map((p) => ({ from: p.from, to: p.to })));
	};

	const rec = (n: number) => {
		let advanced = false;
		for (let i = 0; i < n; i++) {
			const die = rem[i];
			let skip = false;
			for (let j = 0; j < i; j++) {
				if (rem[j] === die) {
					skip = true;
					break;
				}
			}
			if (skip) continue;
			const opts = partialPlays(working, die);
			if (opts.length === 0) continue;
			advanced = true;
			const tmp = rem[i];
			rem[i] = rem[n - 1];
			rem[n - 1] = tmp;
			for (const pl of opts) {
				const hit = applyPlay(working, pl);
				plays.push(pl);
				if (n === 1) save();
				else rec(n - 1);
				plays.pop();
				undoPlay(working, pl, hit);
			}
			rem[n - 1] = rem[i];
			rem[i] = tmp;
		}
		if (!advanced && plays.length > 0) save();
	};
	rec(n0);

	if (n0 === 2 && rem[0] !== rem[1] && bestLen === 1) {
		const hi = rem[0] > rem[1] ? rem[0] : rem[1];
		const filtered = best.filter((p) => dieUsed(p[0]) === hi);
		if (filtered.length > 0) best = filtered;
	}

	const seen = new Set<string>();
	const out: Move[] = [];
	for (const p of best) {
		const key = moveKey(p);
		if (seen.has(key)) continue;
		seen.add(key);
		out.push({ plays: p });
	}
	if (out.length === 0) return [{ plays: [] }];
	return out;
}

function dieUsed(p: Play): number {
	if (p.from === 0) {
		if (p.to >= 19) return 25 - p.to;
		return p.to;
	}
	if (p.to === 0) {
		if (p.from <= 6) return p.from;
		return 25 - p.from;
	}
	if (p.from > p.to) return p.from - p.to;
	return p.to - p.from;
}

function moveKey(plays: Play[]): string {
	let s = '';
	for (const p of plays) s += `${p.from}>${p.to};`;
	return s;
}

function partialPlays(b: Work, die: number): Play[] {
	const c = b.turn;
	if (bar(b, c) > 0) return enterPlays(b, die);
	const plays: Play[] = [];
	if (canBearOff(b, c)) plays.push(...bearOffPlays(b, die));
	for (let p = 1; p <= 24; p++) {
		if (checkersOn(b, p, c) === 0) continue;
		const to = destPoint(c, p, die);
		if (to < 1 || to > 24) continue;
		if (canLand(b, c, to)) plays.push({ from: p, to });
	}
	return plays;
}

function destPoint(c: Side, from: number, die: number): number {
	return c === 'white' ? from - die : from + die;
}

function enterPlays(b: Work, die: number): Play[] {
	const to = b.turn === 'white' ? 25 - die : die;
	if (canLand(b, b.turn, to)) return [{ from: 0, to }];
	return [];
}

function canLand(b: Work, c: Side, to: number): boolean {
	if (to < 1 || to > 24) return false;
	const v = b.points[to] ?? 0;
	if (c === 'white') return v > -2;
	return v < 2;
}

function canBearOff(b: Work, c: Side): boolean {
	if (bar(b, c) > 0) return false;
	if (c === 'white') {
		let home = 0;
		for (let p = 1; p <= 6; p++) {
			if ((b.points[p] ?? 0) > 0) home += b.points[p];
		}
		for (let p = 7; p <= 24; p++) {
			if ((b.points[p] ?? 0) > 0) return false;
		}
		return home + b.offWhite === 15;
	}
	let home = 0;
	for (let p = 19; p <= 24; p++) {
		if ((b.points[p] ?? 0) < 0) home += -b.points[p];
	}
	for (let p = 1; p <= 18; p++) {
		if ((b.points[p] ?? 0) < 0) return false;
	}
	return home + b.offBlack === 15;
}

function bearOffPlays(b: Work, die: number): Play[] {
	const plays: Play[] = [];
	if (b.turn === 'white') {
		const from = die;
		if (from >= 1 && from <= 6 && (b.points[from] ?? 0) > 0) {
			plays.push({ from, to: 0 });
			return plays;
		}
		if (die >= 1 && die <= 6) {
			for (let p = die + 1; p <= 6; p++) {
				if ((b.points[p] ?? 0) > 0) return [];
			}
			for (let p = die; p >= 1; p--) {
				if ((b.points[p] ?? 0) > 0) {
					plays.push({ from: p, to: 0 });
					break;
				}
			}
		}
		return plays;
	}
	const exact = 25 - die;
	if (exact >= 19 && exact <= 24 && (b.points[exact] ?? 0) < 0) {
		plays.push({ from: exact, to: 0 });
		return plays;
	}
	if (die >= 1 && die <= 6 && exact >= 19 && exact <= 24) {
		for (let p = 19; p < exact; p++) {
			if ((b.points[p] ?? 0) < 0) return [];
		}
		for (let p = exact; p <= 24; p++) {
			if ((b.points[p] ?? 0) < 0) {
				plays.push({ from: p, to: 0 });
				break;
			}
		}
	}
	return plays;
}

function checkersOn(b: Work, p: number, c: Side): number {
	if (p < 1 || p > 24) return 0;
	const v = b.points[p] ?? 0;
	if (c === 'white') return v > 0 ? v : 0;
	return v < 0 ? -v : 0;
}

function bar(b: Work, c: Side): number {
	return c === 'white' ? b.barWhite : b.barBlack;
}

function applyPlay(b: Work, pl: Play): boolean {
	const c = b.turn;
	if (pl.from === 0) {
		if (c === 'white') b.barWhite -= 1;
		else b.barBlack -= 1;
	} else if (c === 'white') {
		b.points[pl.from] -= 1;
	} else {
		b.points[pl.from] += 1;
	}
	if (pl.to === 0) {
		if (c === 'white') b.offWhite += 1;
		else b.offBlack += 1;
		return false;
	}
	let hit = false;
	if (c === 'white' && b.points[pl.to] === -1) {
		b.points[pl.to] = 0;
		b.barBlack += 1;
		hit = true;
	} else if (c === 'black' && b.points[pl.to] === 1) {
		b.points[pl.to] = 0;
		b.barWhite += 1;
		hit = true;
	}
	if (c === 'white') b.points[pl.to] += 1;
	else b.points[pl.to] -= 1;
	return hit;
}

function undoPlay(b: Work, pl: Play, hit: boolean) {
	const c = b.turn;
	if (pl.to === 0) {
		if (c === 'white') b.offWhite -= 1;
		else b.offBlack -= 1;
	} else {
		if (c === 'white') b.points[pl.to] -= 1;
		else b.points[pl.to] += 1;
		if (hit) {
			if (c === 'white') {
				b.points[pl.to] = -1;
				b.barBlack -= 1;
			} else {
				b.points[pl.to] = 1;
				b.barWhite -= 1;
			}
		}
	}
	if (pl.from === 0) {
		if (c === 'white') b.barWhite += 1;
		else b.barBlack += 1;
	} else if (c === 'white') {
		b.points[pl.from] += 1;
	} else {
		b.points[pl.from] -= 1;
	}
}
