import { describe, expect, it } from 'vitest';
import type { Move, Play } from './api';
import {
	applyPlay,
	isTurnComplete,
	legalFroms,
	offTrayPoint,
	playsToDestination,
	type LocalBoard,
	type Side
} from './boardLogic';

function board(
	points: Record<number, number> = {},
	extra: Partial<Omit<LocalBoard, 'points'>> = {}
): LocalBoard {
	const pts = Array<number>(25).fill(0);
	for (const [point, count] of Object.entries(points)) pts[Number(point)] = count;
	return { points: pts, barWhite: 0, barBlack: 0, offWhite: 0, offBlack: 0, ...extra };
}

const play = (from: number, to: number): Play => ({ from, to });

describe('applyPlay', () => {
	it.each<{
		name: string;
		side: Side;
		points: Record<number, number>;
		extra?: Partial<LocalBoard>;
		move: Play;
		pointsAfter: Record<number, number>;
		barWhite: number;
		barBlack: number;
		offWhite: number;
		offBlack: number;
	}>([
		{
			name: 'white hits a blot onto the bar',
			side: 'white',
			points: { 8: 1, 5: -1 },
			move: play(8, 5),
			pointsAfter: { 8: 0, 5: 1 },
			barWhite: 0,
			barBlack: 1,
			offWhite: 0,
			offBlack: 0
		},
		{
			name: 'white hits from the bar',
			side: 'white',
			points: { 22: -1 },
			extra: { barWhite: 1 },
			move: play(0, 22),
			pointsAfter: { 22: 1 },
			barWhite: 0,
			barBlack: 1,
			offWhite: 0,
			offBlack: 0
		},
		{
			name: 'white bears a checker off',
			side: 'white',
			points: { 3: 2 },
			extra: { offWhite: 10 },
			move: play(3, 0),
			pointsAfter: { 3: 1 },
			barWhite: 0,
			barBlack: 0,
			offWhite: 11,
			offBlack: 0
		},
		{
			name: 'black hits a blot onto the bar',
			side: 'black',
			points: { 10: -1, 14: 1 },
			move: play(10, 14),
			pointsAfter: { 10: 0, 14: -1 },
			barWhite: 1,
			barBlack: 0,
			offWhite: 0,
			offBlack: 0
		},
		{
			name: 'black bears a checker off',
			side: 'black',
			points: { 22: -3 },
			extra: { offBlack: 4 },
			move: play(22, 0),
			pointsAfter: { 22: -2 },
			barWhite: 0,
			barBlack: 0,
			offWhite: 0,
			offBlack: 5
		}
	])('$name', ({ side, points, extra, move, pointsAfter, barWhite, barBlack, offWhite, offBlack }) => {
		const next = applyPlay(board(points, extra), move, side);
		for (const [point, count] of Object.entries(pointsAfter)) {
			expect(next.points[Number(point)]).toBe(count);
		}
		expect(next).toMatchObject({ barWhite, barBlack, offWhite, offBlack });
	});
});

describe('legal move lists', () => {
	const legal: Move[] = [
		{ plays: [play(13, 8), play(8, 6)] },
		{ plays: [play(13, 11), play(24, 19)] },
		{ plays: [play(8, 5), play(6, 4)] }
	];

	it.each<[string, Play[], number[]]>([
		['no plays yet', [], [13, 8]],
		['after 13/8', [play(13, 8)], [8]],
		['after 13/11', [play(13, 11)], [24]],
		['after a finished move', [play(13, 8), play(8, 6)], []]
	])('legalFroms %s', (_name, partial, froms) => {
		expect(legalFroms(legal, partial)).toEqual(froms);
	});

	it('legalFroms is empty when there is no legal list', () => {
		expect(legalFroms(undefined, [])).toEqual([]);
	});

	it.each<[string, Play[], number, number, Play[] | null]>([
		['single hop', [], 13, 8, [play(13, 8)]],
		['both dice with the same checker', [], 13, 6, [play(13, 8), play(8, 6)]],
		['second hop after a partial move', [play(13, 11)], 24, 19, [play(24, 19)]],
		['destination that is not the next hop', [], 24, 19, null],
		['unrelated squares', [], 6, 1, null]
	])('playsToDestination %s', (_name, partial, from, to, expected) => {
		expect(playsToDestination(legal, partial, from, to)).toEqual(expected);
	});

	it('playsToDestination is null when there is no legal list', () => {
		expect(playsToDestination(undefined, [], 13, 8)).toBeNull();
	});

	it.each<[string, Play[], number | null]>([
		['nothing played', [], null],
		['only the first hop', [play(13, 8)], null],
		['both hops of the first move', [play(13, 8), play(8, 6)], 0],
		['the second legal move', [play(13, 11), play(24, 19)], 1],
		['the third legal move', [play(8, 5), play(6, 4)], 2]
	])('isTurnComplete %s', (_name, partial, index) => {
		expect(isTurnComplete(legal, partial)).toEqual(index === null ? null : legal[index]);
	});

	it('isTurnComplete stays open when a shorter move is a prefix of a longer one', () => {
		const ambiguous: Move[] = [
			{ plays: [play(8, 5)] },
			{ plays: [play(8, 5), play(6, 4)] }
		];
		expect(isTurnComplete(ambiguous, [play(8, 5)])).toBeNull();
		expect(isTurnComplete(ambiguous, [play(8, 5), play(6, 4)])).toBe(ambiguous[1]);
	});

	it('isTurnComplete is null when there is no legal list', () => {
		expect(isTurnComplete(undefined, [])).toBeNull();
	});
});

describe('offTrayPoint', () => {
	it('uses the white tray id only when White can bear off', () => {
		expect(offTrayPoint('white', [0, 4], 'white')).toBe(25);
		expect(offTrayPoint('white', [4], 'white')).toBeNull();
		expect(offTrayPoint('white', [0], 'black')).toBeNull();
	});

	it('uses that same id for the black tray only when Black can bear off', () => {
		expect(offTrayPoint('black', [0, 22], 'black')).toBe(25);
		expect(offTrayPoint('black', [22], 'black')).toBeNull();
		expect(offTrayPoint('black', [0], 'white')).toBeNull();
	});
});
