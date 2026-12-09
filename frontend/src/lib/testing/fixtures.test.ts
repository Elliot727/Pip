import { describe, expect, it } from 'vitest';
import { startingBoard } from '$lib/boardLogic';
import {
	blunderCard,
	checkerEvent,
	cubeEvent,
	gameState,
	historyDetail,
	historyEvent,
	historySummary,
	humanAsBlack,
	localBoard
} from './fixtures';

describe('historyEvent', () => {
	it('defaults to a White checker play and applies overrides', () => {
		expect(historyEvent()).toMatchObject({ kind: 1, side: 1 });
		expect(historyEvent({ kind: 3, winner: 2 })).toMatchObject({ kind: 3, winner: 2, side: 1 });
	});
});

describe('checkerEvent', () => {
	it('is a White 3–1 decision with a best candidate', () => {
		const ev = checkerEvent({ plays: [{ from: 8, to: 5 }], lossMilli: 40 });
		expect(ev).toMatchObject({
			kind: 1,
			side: 1,
			decision: true,
			d1: 3,
			d2: 1,
			plays: [{ from: 8, to: 5 }],
			lossMilli: 40
		});
		expect(ev.candidates?.length).toBe(1);
		expect(checkerEvent({ lossMilli: undefined }).lossMilli).toBeUndefined();
	});
});

describe('cubeEvent', () => {
	it('defaults to a double and maps cubeAction onto kind', () => {
		expect(cubeEvent()).toMatchObject({ kind: 4, side: 1 });
		expect(cubeEvent({ cubeAction: 'take' }).kind).toBe(5);
		expect(cubeEvent({ cubeAction: 'drop' }).kind).toBe(6);
		expect(cubeEvent({ cubeAction: 'no double' }).kind).toBe(7);
		expect(cubeEvent({ kind: 5, cube: 2, owner: 2 })).toMatchObject({
			kind: 5,
			cube: 2,
			owner: 2
		});
	});
});

describe('historySummary', () => {
	it('is a finished Ply-2 money row and applies overrides', () => {
		expect(historySummary()).toMatchObject({
			id: 'g1',
			status: 'finished',
			botName: 'Ply-2',
			first: 'white',
			plyCount: 0
		});
		expect(historySummary({ id: 'g9', winner: 'black' })).toMatchObject({
			id: 'g9',
			winner: 'black'
		});
	});
});

describe('historyDetail', () => {
	it('stores events under a v6 header and accepts match / cube', () => {
		const ev = checkerEvent({ plays: [{ from: 8, to: 5 }] });
		const detail = historyDetail([ev], {
			id: 'ok',
			cubeValue: 2,
			cubeOwner: 'black',
			match: {
				length: 7,
				scoreWhite: 3,
				scoreBlack: 2,
				crawford: true,
				game: 6,
				over: false
			}
		});
		expect(detail.id).toBe('ok');
		expect(detail.log.header.version).toBe(6);
		expect(detail.log.events).toEqual([ev]);
		expect(detail.plyCount).toBe(1);
		expect(detail.cubeValue).toBe(2);
		expect(detail.match?.length).toBe(7);
		expect(
			historyDetail([], { log: { header: { version: 5 } } }).log.header.version
		).toBe(5);
	});
});

describe('localBoard', () => {
	it('defaults to the opening and builds a sparse board from a points map', () => {
		expect(localBoard()).toEqual(startingBoard());
		expect(localBoard({ barWhite: 1 }).barWhite).toBe(1);
		expect(localBoard({ points: { 8: 2, 6: 5 } }).points[8]).toBe(2);
		expect(localBoard({ points: { 8: 2, 6: 5 } }).points[24]).toBe(0);
	});
});

describe('gameState', () => {
	it('is a live opening money game, White to play', () => {
		const g = gameState({ id: 'live' });
		expect(g).toMatchObject({
			id: 'live',
			turn: 'white',
			humanColor: 'white',
			gameOver: false,
			cubeValue: 1,
			cubeOwner: 'centre',
			pipWhite: 167,
			pipBlack: 167
		});
		expect(g.points).toEqual(startingBoard().points);
	});
});

describe('blunderCard', () => {
	it('has a valid FSRS card and applies overrides', () => {
		const card = blunderCard({ id: 'hit', tags: ['HIT'], lossMilli: 55 });
		expect(card.fsrs.state).toBe('new');
		expect(card.fsrs.due).toBe(1_000);
		expect(card).toMatchObject({ id: 'hit', tags: ['HIT'], lossMilli: 55, gameId: 'g1' });
		expect(card.dice).toEqual([3, 1]);
	});
});

describe('humanAsBlack', () => {
	it('mirrors first, winner, cube owner, match scores, and event sides', () => {
		const white = historyDetail(
			[
				checkerEvent({ side: 1, plays: [{ from: 8, to: 5 }] }),
				cubeEvent({ kind: 5, side: 2, cube: 2, owner: 2 }),
				historyEvent({ kind: 3, winner: 1 })
			],
			{
				first: 'white',
				winner: 'white',
				cubeOwner: 'black',
				match: {
					length: 7,
					scoreWhite: 3,
					scoreBlack: 2,
					crawford: false,
					game: 2,
					over: false
				}
			}
		);
		const black = humanAsBlack(white);
		expect(black.first).toBe('black');
		expect(black.winner).toBe('black');
		expect(black.cubeOwner).toBe('white');
		expect(black.match).toMatchObject({ scoreWhite: 2, scoreBlack: 3, length: 7 });
		expect(black.log.header.first).toBe(2);
		expect(black.log.events.map((ev) => ev.side)).toEqual([2, 1, 2]);
		expect(black.log.events[1]?.owner).toBe(1);
		expect(black.log.events[2]?.winner).toBe(2);
	});
});
