import { describe, expect, it } from 'vitest';
import type { Move, Play } from './api';
import {
	applyPlay,
	canResignBackgammon,
	encodeXGID,
	dropTargetFromSlot,
	isTurnComplete,
	legalFroms,
	offTrayPoint,
	playsToDestination,
	pointFromSlot,
	startingBoard,
	trayLabel,
	usedDiceForPlays,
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

describe('trayLabel', () => {
	it('keeps YOU on White in live play', () => {
		expect(trayLabel('white', 'white')).toBe('YOU');
		expect(trayLabel('black', 'white')).toBe('BOT');
		expect(trayLabel('white', 'black')).toBe('YOU');
		expect(trayLabel('black', 'black')).toBe('BOT');
	});

	it('puts YOU on the side to move when youOnRoll is set', () => {
		expect(trayLabel('white', 'white', true)).toBe('YOU');
		expect(trayLabel('black', 'white', true)).toBe('BOT');
		expect(trayLabel('white', 'black', true)).toBe('BOT');
		expect(trayLabel('black', 'black', true)).toBe('YOU');
	});
});

describe('canResignBackgammon', () => {
	it('is true at the opening: both sides still have back checkers', () => {
		const open = startingBoard();
		expect(canResignBackgammon(open, 'white')).toBe(true);
		expect(canResignBackgammon(open, 'black')).toBe(true);
	});

	it('is true when that side is on the bar', () => {
		expect(canResignBackgammon(board({}, { barWhite: 1 }), 'white')).toBe(true);
		expect(canResignBackgammon(board({}, { barBlack: 1 }), 'black')).toBe(true);
	});

	it('is false when that side has none in the opponent home or on the bar', () => {
		const raced = board({ 6: 15, 19: -15 });
		expect(canResignBackgammon(raced, 'white')).toBe(false);
		expect(canResignBackgammon(raced, 'black')).toBe(false);
	});
});

describe('pointFromSlot', () => {
	it.each<[string | null | undefined, number | null]>([
		['p-13', 13],
		['p-1', 1],
		['p-24', 24],
		['bar-w', 0],
		['bar-b', 0],
		['off-w', 25],
		['off-b', 25],
		['p-0', null],
		['p-25', null],
		['p-foo', null],
		['mid', null],
		['', null],
		[null, null],
		[undefined, null]
	])('%s → %s', (slot, expected) => {
		expect(pointFromSlot(slot)).toBe(expected);
	});
});

describe('dropTargetFromSlot', () => {
	it('maps a pointed slot only when that point is a legal destination', () => {
		expect(dropTargetFromSlot('p-8', [8, 6, 0])).toBe(8);
		expect(dropTargetFromSlot('p-6', [8, 6, 0])).toBe(6);
		expect(dropTargetFromSlot('p-24', [8, 6, 0])).toBeNull();
	});

	it('maps either off tray to the tray click id when bear-off is legal', () => {
		expect(dropTargetFromSlot('off-w', [8, 0])).toBe(25);
		expect(dropTargetFromSlot('off-b', [0])).toBe(25);
		expect(dropTargetFromSlot('off-w', [8, 6])).toBeNull();
	});

	it('never treats the bar as a drop (0 in legal tos means bear off)', () => {
		expect(dropTargetFromSlot('bar-w', [0, 20])).toBeNull();
		expect(dropTargetFromSlot('bar-b', [0])).toBeNull();
		expect(dropTargetFromSlot('bar-w', [20])).toBeNull();
	});

	it('rejects empty and unknown slots', () => {
		expect(dropTargetFromSlot(null, [8])).toBeNull();
		expect(dropTargetFromSlot(undefined, [8])).toBeNull();
		expect(dropTargetFromSlot('dice', [8])).toBeNull();
	});
});

describe('usedDiceForPlays', () => {
	it.each<[string, Play[], number[], Side, boolean[]]>([
		['no plays yet', [], [4, 4], 'white', [false, false]],
		['one of four double moves', [play(13, 9)], [4, 4], 'white', [false, false]],
		['two of four double moves', [play(13, 9), play(9, 5)], [4, 4], 'white', [true, false]],
		['three of four double moves', [play(13, 9), play(9, 5), play(8, 4)], [4, 4], 'white', [true, false]],
		['all four double moves', [play(13, 9), play(9, 5), play(8, 4), play(6, 2)], [4, 4], 'white', [true, true]],
		['a double bear-off still spends one half', [play(2, 0)], [4, 4], 'white', [false, false]],
		['two double bear-offs spend one face', [play(2, 0), play(3, 0)], [4, 4], 'white', [true, false]],
		['a non-double uses one face per play', [play(13, 8)], [5, 3], 'white', [true, false]],
		['a non-double uses both faces', [play(13, 8), play(8, 5)], [5, 3], 'white', [true, true]],
		['a repeated non-double does not invent extra uses', [play(13, 8), play(8, 3)], [5, 2], 'white', [true, false]],
		['bear-off prefers the exact die over an earlier larger one', [play(3, 0)], [6, 3], 'white', [false, true]],
		['bear-off uses the smallest die larger than the distance', [play(2, 0)], [6, 3], 'white', [false, true]],
		['bear-off uses the only larger die', [play(4, 0)], [6, 3], 'white', [true, false]],
		['bear-off keeps the exact die when it is listed first', [play(3, 0)], [3, 6], 'white', [true, false]],
		['bear-off picks 5 rather than 6', [play(4, 0)], [6, 5], 'white', [false, true]],
		['black bear-off uses the exact shorter die', [play(22, 0)], [6, 3], 'black', [false, true]],
		['black bar entry uses the point as the die', [play(0, 4)], [6, 4], 'black', [false, true]],
		['black bar entry does not consume 25 minus the point', [play(0, 19)], [6, 4], 'black', [false, false]],
		['white bar entry still counts down from 25', [play(0, 21)], [6, 4], 'white', [false, true]]
	])('%s', (_name, plays, dice, side, expected) => {
		expect(usedDiceForPlays(plays, dice, side)).toEqual(expected);
	});
});

describe('encodeXGID', () => {
	it('defaults to Jacoby money with a centred 1-cube', () => {
		expect(encodeXGID(startingBoard(), 'white', [3, 1])).toMatch(/:0:0:1:31:0:0:1:0:10$/);
	});

	it('writes cube owner, match score, and Crawford', () => {
		const id = encodeXGID(startingBoard(), 'white', null, {
			cubeValue: 2,
			cubeOwner: 'black',
			match: { length: 7, scoreWhite: 3, scoreBlack: 2, crawford: true }
		});
		expect(id).toMatch(/:1:-1:1:00:3:2:1:7:10$/);
	});
});
