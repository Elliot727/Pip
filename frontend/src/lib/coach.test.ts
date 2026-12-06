import { describe, expect, it } from 'vitest';
import { classifyMove, isRace, prettyTag } from './coach';
import { startingBoard, type LocalBoard } from './boardLogic';

function board(
	points: Record<number, number> = {},
	extra: Partial<Omit<LocalBoard, 'points'>> = {}
): LocalBoard {
	const pts = Array<number>(25).fill(0);
	for (const [point, count] of Object.entries(points)) pts[Number(point)] = count;
	return { points: pts, barWhite: 0, barBlack: 0, offWhite: 0, offBlack: 0, ...extra };
}

describe('isRace', () => {
	it.each<[string, LocalBoard, boolean]>([
		['the opening', startingBoard(), false],
		['checkers still in contact', board({ 8: 1, 5: -1 }), false],
		['both sides past each other', board({ 6: 3, 2: 2, 19: -4, 22: -1 }), true],
		['a separated position with white on the bar', board({ 4: 1, 20: -1 }, { barWhite: 1 }), false],
		['a separated position with black on the bar', board({ 4: 1, 20: -1 }, { barBlack: 1 }), false]
	])('%s', (_name, position, race) => {
		expect(isRace(position)).toBe(race);
	});
});

describe('prettyTag', () => {
	it('title-cases coach tags', () => {
		expect(prettyTag('HIT')).toBe('Hit');
		expect(prettyTag('MAKE A POINT')).toBe('Make A Point');
	});
});

describe('classifyMove', () => {
	it.each<[string, LocalBoard, { from: number; to: number }[], [number, number]]>([
		['HIT', board({ 8: 1, 5: -1 }), [{ from: 8, to: 5 }], [3, 1]],
		['MAKE A POINT', board({ 8: 1, 6: 1, 1: -1 }), [{ from: 8, to: 6 }], [2, 1]],
		['ENTER FROM BAR', board({}, { barWhite: 1 }), [{ from: 0, to: 20 }], [5, 2]],
		['BEAR OFF', board({ 4: 1, 1: -2 }, { offWhite: 14 }), [{ from: 4, to: 0 }], [4, 2]]
	])('tags %s', (tag, position, plays, dice) => {
		expect(classifyMove(position, plays, 'white', dice)).toContain(tag);
	});
});
