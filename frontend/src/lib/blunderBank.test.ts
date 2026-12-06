import { describe, expect, it, vi } from 'vitest';
import type { HistoryDetail, HistoryEvent, Play } from './api';
import {
	bankTags,
	cardsMatchingTag,
	deleteCard,
	dueCards,
	exportBankJson,
	extractBlunders,
	gradeAttempt,
	bankForGame,
	harvestFailureNote,
	harvestGames,
	mergeCards,
	parseBankJson,
	pickCard,
	positionKey,
	type BlunderBank,
	type BlunderCard
} from './blunderBank';
import { startingBoard, type LocalBoard } from './boardLogic';
import { newFsrsCard, type FsrsCard, type Rating } from './fsrs';

function detail(events: HistoryEvent[], id = 'g1'): HistoryDetail {
	return {
		id,
		createdAt: 0,
		status: 'done',
		botName: 'bot',
		botLevel: 1,
		first: 'white',
		plyCount: events.length,
		equity: 0,
		openW: 0,
		openB: 0,
		log: {
			header: { version: 1, first: 1, botLevel: 1, openW: 0, openB: 0 },
			events
		}
	};
}

function decision(over: Partial<HistoryEvent> & { lossMilli?: number; plays: Play[] }): HistoryEvent {
	return {
		kind: 1,
		side: 1,
		decision: true,
		d1: 3,
		d2: 1,
		lossMilli: 20,
		candidates: [{ plays: [{ from: 24, to: 23 }, { from: 13, to: 11 }], equityMilli: 0, lossMilli: 0 }],
		...over
	};
}

function pointsBoard(points: Record<number, number> = {}): LocalBoard {
	const pts = Array<number>(25).fill(0);
	for (const [point, count] of Object.entries(points)) pts[Number(point)] = count;
	return { points: pts, barWhite: 0, barBlack: 0, offWhite: 0, offBlack: 0 };
}

function card(over: Partial<BlunderCard> & { id: string }): BlunderCard {
	return {
		board: startingBoard(),
		dice: [3, 1],
		best: [{ from: 24, to: 23 }],
		played: [{ from: 13, to: 10 }],
		lossMilli: 30,
		candidates: [{ plays: [{ from: 24, to: 23 }], lossMilli: 0 }],
		tags: ['SPLIT'],
		gameId: 'g1',
		eventIndex: 0,
		fsrs: newFsrsCard(1_000),
		reviews: [],
		...over
	};
}

function studied(over: Partial<FsrsCard>): FsrsCard {
	return { ...newFsrsCard(1_000), stability: 4, difficulty: 5, state: 'review', ...over };
}

describe('extractBlunders', () => {
	const plays: Play[] = [
		{ from: 8, to: 5 },
		{ from: 6, to: 5 }
	];

	it.each<[string, number | undefined, boolean]>([
		['below the cutoff', 19, false],
		['at the cutoff', 20, true],
		['missing a loss', undefined, false]
	])('%s', (_name, lossMilli, kept) => {
		const cards = extractBlunders(detail([decision({ lossMilli, plays })]));
		expect(cards.map((c) => c.lossMilli)).toEqual(kept ? [lossMilli] : []);
	});

	it('skips black moves, non-decisions, and decisions without candidates', () => {
		const cards = extractBlunders(
			detail([
				decision({ lossMilli: 40, plays, decision: false }),
				{
					kind: 1,
					side: 1,
					decision: true,
					lossMilli: 80,
					plays,
					candidates: []
				},
				{
					kind: 1,
					side: 2,
					decision: true,
					d1: 2,
					d2: 1,
					lossMilli: 90,
					plays: [{ from: 1, to: 2 }],
					candidates: [{ plays: [{ from: 1, to: 2 }], equityMilli: 0, lossMilli: 0 }]
				}
			])
		);
		expect(cards).toEqual([]);
	});

	it('snapshots the board from before the blunder and keys it by position', () => {
		const [card] = extractBlunders(
			detail([
				{ kind: 1, side: 2, plays: [{ from: 1, to: 2 }] },
				decision({ lossMilli: 40, plays, d1: 3, d2: 1 })
			])
		);
		expect(card.eventIndex).toBe(1);
		expect(card.gameId).toBe('g1');
		expect(card.dice).toEqual([3, 1]);
		expect(card.board.points[1]).toBe(-1);
		expect(card.board.points[2]).toBe(-1);
		expect(card.board.points[8]).toBe(3);
		expect(card.id).toBe(positionKey(card.board, [3, 1]));
		expect(card.fsrs.state).toBe('new');
		expect(card.reviews).toEqual([]);
	});
});

describe('mergeCards', () => {
	const dice: [number, number] = [3, 1];
	const board = startingBoard();
	const id = positionKey(board, dice);
	const other = pointsBoard({ 8: 2, 6: 5 });
	const otherId = positionKey(other, dice);

	it('dedupes on the position key, keeps the larger loss, and appends new positions', () => {
		const bank: BlunderBank = {
			version: 1,
			cards: [card({ id, board, dice, lossMilli: 30, played: [{ from: 13, to: 10 }], eventIndex: 2 })],
			harvested: []
		};
		const merged = mergeCards(
			bank,
			[
				card({
					id,
					board,
					dice,
					lossMilli: 55,
					played: [{ from: 8, to: 5 }],
					best: [{ from: 6, to: 5 }],
					candidates: [{ plays: [{ from: 6, to: 5 }], lossMilli: 0 }],
					tags: ['HIT'],
					gameId: 'g2',
					eventIndex: 4
				}),
				card({ id: otherId, board: other, dice, lossMilli: 25, gameId: 'g2' })
			],
			'g2',
			5_000
		);

		expect(merged.cards.map((c) => c.id)).toEqual([id, otherId]);
		expect(merged.harvested).toEqual(['g2']);
		expect(merged.cards[0]).toMatchObject({
			lossMilli: 55,
			played: [{ from: 8, to: 5 }],
			best: [{ from: 6, to: 5 }],
			tags: ['HIT'],
			gameId: 'g2',
			eventIndex: 4
		});

		const quieter = mergeCards(
			merged,
			[card({ id, board, dice, lossMilli: 10, played: [{ from: 6, to: 1 }], gameId: 'g3' })],
			'g3',
			6_000
		);
		expect(quieter.cards).toHaveLength(2);
		expect(quieter.cards[0].lossMilli).toBe(55);
		expect(quieter.cards[0].played).toEqual([{ from: 8, to: 5 }]);
		expect(quieter.harvested).toEqual(['g2', 'g3']);
	});

	it('records an Again review when a studied card shows up in a new game', () => {
		const prev = card({
			id,
			lossMilli: 70,
			played: [{ from: 13, to: 10 }],
			fsrs: studied({ reps: 1, lastReview: 1_000 }),
			reviews: [{ at: 1_000, rating: 3, lossMilli: 0 }]
		});
		const out = mergeCards(
			{ version: 1, cards: [prev], harvested: [] },
			[card({ id, lossMilli: 21, played: [{ from: 8, to: 5 }] })],
			'g9',
			9_000
		);
		expect(out.cards[0].lossMilli).toBe(70);
		expect(out.cards[0].played).toEqual([{ from: 13, to: 10 }]);
		expect(out.cards[0].fsrs.reps).toBe(2);
		expect(out.cards[0].fsrs.lapses).toBe(1);
		expect(out.cards[0].reviews.at(-1)).toEqual({ at: 9_000, rating: 1, lossMilli: 21 });
	});

	it('does not review again when that game was already harvested', () => {
		const prev = card({
			id,
			lossMilli: 30,
			fsrs: studied({ reps: 2, lastReview: 1_000 }),
			reviews: [{ at: 1_000, rating: 3, lossMilli: 0 }]
		});
		const out = mergeCards(
			{ version: 1, cards: [prev], harvested: ['g9'] },
			[card({ id, lossMilli: 80, played: [{ from: 8, to: 5 }], gameId: 'g9' })],
			'g9',
			9_000
		);
		expect(out.cards[0].fsrs.reps).toBe(2);
		expect(out.cards[0].reviews).toHaveLength(1);
		expect(out.cards[0].lossMilli).toBe(80);
		expect(out.harvested).toEqual(['g9']);
	});
});

describe('dueCards', () => {
	const now = 10_000_000;

	function dueCard(id: string, due: number, reviews: { at: number; rating: Rating; lossMilli: number }[]) {
		return card({
			id,
			fsrs: studied({ due, reps: reviews.length, lastReview: reviews.at(-1)?.at ?? 0 }),
			reviews
		});
	}

	it('orders due cards by recent error rate, then by due time', () => {
		const bank: BlunderBank = {
			version: 1,
			harvested: [],
			cards: [
				dueCard('solid', now - 99_999, [
					{ at: 1, rating: 3, lossMilli: 0 },
					{ at: 2, rating: 4, lossMilli: 0 }
				]),
				dueCard('late', now - 10, []),
				dueCard('future', now + 1, []),
				dueCard('shaky', now - 5, [
					{ at: 1, rating: 1, lossMilli: 40 },
					{ at: 2, rating: 3, lossMilli: 0 }
				]),
				dueCard('early', now - 50, [])
			]
		};
		expect(dueCards(bank, now).map((c) => c.id)).toEqual(['early', 'late', 'shaky', 'solid']);
	});
});

describe('bankForGame', () => {
	it('keeps only cards from that game', () => {
		const bank: BlunderBank = {
			version: 1,
			harvested: ['g1', 'g2'],
			cards: [
				card({ id: 'a', gameId: 'g1' }),
				card({ id: 'b', gameId: 'g2' }),
				card({ id: 'c', gameId: 'g1' })
			]
		};
		expect(bankForGame(bank, 'g1').cards.map((c) => c.id)).toEqual(['a', 'c']);
		expect(pickCard(bankForGame(bank, 'g2'))?.id).toBe('b');
		expect(pickCard(bankForGame(bank, 'missing'))).toBeNull();
	});
});

describe('pickCard', () => {
	const now = 10_000_000;

	it('prefers a due card, skipping the excluded one when another is due', () => {
		const bank: BlunderBank = {
			version: 1,
			harvested: [],
			cards: [
				card({ id: 'early', fsrs: studied({ due: now - 50, reps: 0 }) }),
				card({ id: 'late', fsrs: studied({ due: now - 10, reps: 0 }) })
			]
		};
		expect(pickCard(bank, undefined, now)?.id).toBe('early');
		expect(pickCard(bank, 'early', now)?.id).toBe('late');
		expect(pickCard({ version: 1, cards: [bank.cards[0]], harvested: [] }, 'early', now)?.id).toBe('early');
	});

	it('falls back to the unseen card with the largest loss, then null', () => {
		const unseenLow = card({ id: 'low', lossMilli: 30, fsrs: studied({ due: now + 100, reps: 0 }) });
		const unseenHigh = card({ id: 'high', lossMilli: 80, fsrs: studied({ due: now + 50, reps: 0 }) });
		const seen = card({ id: 'seen', lossMilli: 100, fsrs: studied({ due: now + 10, reps: 3 }) });
		const bank: BlunderBank = { version: 1, cards: [unseenLow, seen, unseenHigh], harvested: [] };

		expect(pickCard(bank, undefined, now)?.id).toBe('high');
		expect(pickCard(bank, 'high', now)?.id).toBe('low');
		expect(pickCard({ version: 1, cards: [unseenHigh], harvested: [] }, 'high', now)?.id).toBe('high');
		expect(pickCard({ version: 1, cards: [seen], harvested: [] }, undefined, now)).toBeNull();
	});
});

describe('gradeAttempt', () => {
	const board = pointsBoard({ 8: 1, 6: 1, 13: 2 });
	const best: Play[] = [
		{ from: 8, to: 5 },
		{ from: 6, to: 4 }
	];
	const reordered: Play[] = [
		{ from: 6, to: 4 },
		{ from: 8, to: 5 }
	];
	const good: Play[] = [
		{ from: 13, to: 10 },
		{ from: 13, to: 12 }
	];
	const doubtful: Play[] = [
		{ from: 13, to: 11 },
		{ from: 8, to: 6 }
	];
	const blunder: Play[] = [
		{ from: 8, to: 7 },
		{ from: 6, to: 5 }
	];
	const close: Play[] = [
		{ from: 13, to: 8 },
		{ from: 6, to: 5 }
	];
	const played: Play[] = [
		{ from: 6, to: 3 },
		{ from: 8, to: 7 }
	];
	const unknown: Play[] = [{ from: 13, to: 7 }];

	const base = card({
		id: 'p',
		board,
		dice: [3, 2],
		best,
		played,
		lossMilli: 40,
		candidates: [
			{ plays: best, lossMilli: 0 },
			{ plays: good, lossMilli: 15 },
			{ plays: doubtful, lossMilli: 25 },
			{ plays: blunder, lossMilli: 90 },
			{ plays: close, lossMilli: 5 }
		]
	});

	it.each<[string, Play[], number, { rating: Rating; lossMilli: number; label: string }]>([
		['the best line', best, 0, { rating: 3, lossMilli: 0, label: 'top' }],
		['the best line in the other order', reordered, 0, { rating: 3, lossMilli: 0, label: 'top' }],
		['the best line after two reviews', best, 2, { rating: 4, lossMilli: 0, label: 'top' }],
		['a small loss', good, 0, { rating: 2, lossMilli: 15, label: 'good' }],
		['a near-top candidate', close, 0, { rating: 3, lossMilli: 5, label: 'top' }],
		['a doubtful candidate', doubtful, 0, { rating: 1, lossMilli: 25, label: 'doubtful' }],
		['a blunder candidate', blunder, 0, { rating: 1, lossMilli: 90, label: 'blunder' }],
		['the original played line', played, 0, { rating: 1, lossMilli: 40, label: 'error' }],
		['an unknown line', unknown, 0, { rating: 1, lossMilli: 40, label: 'error' }]
	])('%s', (_name, plays, reps, expected) => {
		const attempt = reps === 0 ? base : { ...base, fsrs: studied({ reps }) };
		expect(gradeAttempt(attempt, plays)).toEqual(expected);
	});

	it('labels the original line a blunder when its loss is at least 80', () => {
		expect(gradeAttempt({ ...base, lossMilli: 80 }, played)).toEqual({
			rating: 1,
			lossMilli: 80,
			label: 'blunder'
		});
	});
});

describe('harvestGames', () => {
	const plays: Play[] = [
		{ from: 8, to: 5 },
		{ from: 6, to: 5 }
	];

	it('merges fulfilled games and reports rejected ids without marking them harvested', async () => {
		const empty: BlunderBank = { version: 1, cards: [], harvested: [] };
		const ok = detail([decision({ lossMilli: 40, plays })], 'ok');
		const { bank, failedIds } = await harvestGames(empty, [{ id: 'ok' }, { id: 'bad' }], async (id) => {
			if (id === 'bad') throw new Error('boom');
			return ok;
		});
		expect(failedIds).toEqual(['bad']);
		expect(bank.harvested).toEqual(['ok']);
		expect(bank.cards).toHaveLength(1);
		expect(harvestFailureNote(failedIds.length)).toBe('Could not load 1 game into the blunder bank.');
	});

	it('skips already harvested games', async () => {
		const bank: BlunderBank = { version: 1, cards: [], harvested: ['g1'] };
		const load = vi.fn(async () => detail([]));
		const result = await harvestGames(bank, [{ id: 'g1' }], load);
		expect(load).not.toHaveBeenCalled();
		expect(result.failedIds).toEqual([]);
		expect(harvestFailureNote(0)).toBe('');
		expect(harvestFailureNote(3)).toBe('Could not load 3 games into the blunder bank.');
	});
});

describe('bank list helpers', () => {
	it('filters by tag, lists unique tags, and deletes a card', () => {
		const hit = card({ id: 'hit', tags: ['HIT'] });
		const split = card({ id: 'split', tags: ['SPLIT', 'HIT'] });
		const race = card({ id: 'race', tags: ['RACE'] });
		const bank: BlunderBank = { version: 1, cards: [hit, split, race], harvested: ['g1'] };

		expect(bankTags(bank)).toEqual(['HIT', 'RACE', 'SPLIT']);
		expect(cardsMatchingTag(bank.cards, '').map((c) => c.id)).toEqual(['hit', 'split', 'race']);
		expect(cardsMatchingTag(bank.cards, 'HIT').map((c) => c.id)).toEqual(['hit', 'split']);

		const next = deleteCard(bank, 'split');
		expect(next.cards.map((c) => c.id)).toEqual(['hit', 'race']);
		expect(next.harvested).toEqual(['g1']);
		expect(bank.cards).toHaveLength(3);
	});

	it('round-trips JSON and rejects junk', () => {
		const bank: BlunderBank = {
			version: 1,
			cards: [card({ id: 'a', tags: ['HIT'] })],
			harvested: ['g1']
		};
		const raw = exportBankJson(bank);
		expect(parseBankJson(raw)).toEqual(bank);
		expect(parseBankJson('{')).toBeNull();
		expect(parseBankJson('{"version":2,"cards":[]}')).toBeNull();
		expect(parseBankJson('{"version":1}')).toBeNull();
	});
});
