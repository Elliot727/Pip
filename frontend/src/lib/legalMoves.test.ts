import { describe, expect, it } from 'vitest';
import type { Move, Play } from './api';
import { applyPlays, startingBoard, type LocalBoard, type Side } from './boardLogic';
import { legalMoves } from './legalMoves';
import fixtureJson from './testdata/legal_moves.json';

type FixtureCase = {
	board: LocalBoard;
	side: Side;
	dice: [number, number];
	moves: Play[][];
};

const fixture = fixtureJson as { cases: FixtureCase[] };

function playKey(plays: Play[]): string {
	return plays.map((p) => `${p.from}>${p.to}`).join(';');
}

function moveSet(moves: Move[]): string[] {
	return [...new Set(moves.map((m) => playKey(m.plays)))].sort();
}

function fixtureSet(moves: Play[][]): string[] {
	return [...new Set(moves.map(playKey))].sort();
}

function isStarting(board: LocalBoard): boolean {
	const s = startingBoard();
	if (board.barWhite !== 0 || board.barBlack !== 0 || board.offWhite !== 0 || board.offBlack !== 0) {
		return false;
	}
	for (let i = 0; i < 25; i++) {
		if ((board.points[i] ?? 0) !== (s.points[i] ?? 0)) return false;
	}
	return true;
}

function diePairKey(dice: [number, number]): string {
	const a = dice[0] <= dice[1] ? dice[0] : dice[1];
	const b = dice[0] <= dice[1] ? dice[1] : dice[0];
	return `${a}-${b}`;
}

describe('legalMoves Go parity', () => {
	it('has at least 400 fixture cases', () => {
		expect(fixture.cases.length).toBeGreaterThanOrEqual(400);
	});

	it('matches every fixture as a set of play lists and resulting positions', () => {
		const t0 = Date.now();
		for (const c of fixture.cases) {
			const got = legalMoves(c.board, c.side, c.dice);
			expect(moveSet(got), `${c.side} ${c.dice}`).toEqual(fixtureSet(c.moves));
			const gotPos = new Set(
				got.map((m) => JSON.stringify(applyPlays(c.board, m.plays, c.side)))
			);
			const wantPos = new Set(
				c.moves.map((plays) => JSON.stringify(applyPlays(c.board, plays, c.side)))
			);
			expect([...gotPos].sort(), `${c.side} ${c.dice} positions`).toEqual([...wantPos].sort());
		}
		expect(Date.now() - t0).toBeLessThan(3000);
	});

	it('covers every starting roll for both sides', () => {
		const white = new Set<string>();
		const black = new Set<string>();
		for (const c of fixture.cases) {
			if (!isStarting(c.board)) continue;
			if (c.side === 'white') white.add(diePairKey(c.dice));
			else black.add(diePairKey(c.dice));
		}
		const want = new Set<string>();
		for (let d1 = 1; d1 <= 6; d1++) {
			for (let d2 = d1; d2 <= 6; d2++) want.add(`${d1}-${d2}`);
		}
		expect(white).toEqual(want);
		expect(black).toEqual(want);
	});

	it('includes a bar-entry case with a blocked point', () => {
		const hit = fixture.cases.some((c) => {
			if (c.side !== 'white' || c.board.barWhite < 1) return false;
			const blocked = (c.board.points[24] ?? 0) <= -2;
			const enters = c.moves.some((plays) => plays.some((p) => p.from === 0 && p.to !== 24));
			return blocked && enters;
		});
		expect(hit).toBe(true);
	});

	it('includes a bear-off overshoot case', () => {
		const hit = fixture.cases.some((c) =>
			c.moves.some((plays) => {
				const dieA = c.dice[0];
				const dieB = c.dice[1];
				return plays.some((p) => {
					if (p.to !== 0) return false;
					if (c.side === 'white') return p.from !== dieA && p.from !== dieB;
					const exactA = 25 - dieA;
					const exactB = 25 - dieB;
					return p.from !== exactA && p.from !== exactB;
				});
			})
		);
		expect(hit).toBe(true);
	});

	it('includes a case where only one die can be played', () => {
		const hit = fixture.cases.some((c) => {
			if (c.dice[0] === c.dice[1]) return false;
			if (c.moves.length === 0) return false;
			if (c.moves.every((plays) => plays.length === 0)) return false;
			return c.moves.every((plays) => plays.length === 1);
		});
		expect(hit).toBe(true);
	});

	it('does not mutate the input board', () => {
		const board = startingBoard();
		const before = JSON.stringify(board);
		legalMoves(board, 'white', [3, 1]);
		expect(JSON.stringify(board)).toBe(before);
	});

	it('returns a pass when nothing can be played', () => {
		const points = Array(25).fill(0);
		for (let p = 19; p <= 24; p++) points[p] = -2;
		const board: LocalBoard = {
			points,
			barWhite: 1,
			barBlack: 0,
			offWhite: 14,
			offBlack: 3
		};
		expect(legalMoves(board, 'white', [3, 1])).toEqual([{ plays: [] }]);
	});
});
