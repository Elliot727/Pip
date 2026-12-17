import { describe, expect, it } from 'vitest';
import { careerFromDetails, checkerPR, checkerPerformance, mixPct, type GradeMix } from './analytics';
import { checkerEvent, cubeEvent, historyDetail, historyEvent, humanAsBlack } from './testing/fixtures';
import { HUMAN_BLACK, HUMAN_WHITE } from './humanSide';

const EMPTY_MIX: GradeMix = { top: 0, good: 0, doubtful: 0, error: 0, blunder: 0 };

describe('mixPct', () => {
	it('returns 0 when the mix is empty', () => {
		expect(mixPct(EMPTY_MIX, 'top')).toBe(0);
		expect(mixPct(EMPTY_MIX, 'blunder')).toBe(0);
	});

	it('is each band as a percent of the mix total', () => {
		const mix: GradeMix = { top: 1, good: 1, doubtful: 0, error: 0, blunder: 2 };
		expect(mixPct(mix, 'top')).toBe(25);
		expect(mixPct(mix, 'good')).toBe(25);
		expect(mixPct(mix, 'doubtful')).toBe(0);
		expect(mixPct(mix, 'blunder')).toBe(50);
	});
});

describe('careerFromDetails', () => {
	it('starts empty', () => {
		expect(careerFromDetails([])).toEqual({
			games: 0,
			wins: 0,
			losses: 0,
			decisions: 0,
			avgLoss: 0,
			pr: 0,
			errorRate: 0,
			blunderRate: 0,
			luck: 0,
			mix: EMPTY_MIX,
			byBot: []
		});
	});

	it('skips unfinished games', () => {
		const open = historyDetail([checkerEvent({ lossMilli: 5 })], { status: 'in_progress' });
		expect(careerFromDetails([open])).toMatchObject({ games: 0, decisions: 0 });
	});

	it('counts White-human checker decisions and skips bot, cube, and incomplete rows', () => {
		const game = historyDetail(
			[
				checkerEvent({ lossMilli: 5, luckMilli: 100 }),
				checkerEvent({ lossMilli: 15, luckMilli: 200 }),
				checkerEvent({ lossMilli: 30 }),
				checkerEvent({ lossMilli: 50 }),
				checkerEvent({ lossMilli: 100 }),
				checkerEvent({ side: 2, lossMilli: 80 }),
				cubeEvent({ lossMilli: 40, decision: true, candidates: [{ plays: [], equityMilli: 0, lossMilli: 0 }] }),
				historyEvent({ kind: 1, side: 1, decision: true, lossMilli: 9 }),
				historyEvent({ kind: 1, side: 1, decision: false, lossMilli: 9, candidates: [] })
			],
			{ winner: 'white', botName: 'Ply-2' }
		);
		const stats = careerFromDetails([game]);
		expect(stats.games).toBe(1);
		expect(stats.wins).toBe(1);
		expect(stats.losses).toBe(0);
		expect(stats.decisions).toBe(5);
		expect(stats.mix).toEqual({ top: 1, good: 1, doubtful: 1, error: 1, blunder: 1 });
		expect(stats.pr).toBeCloseTo(40);
		expect(stats.avgLoss).toBeCloseTo(0.04);
		expect(stats.errorRate).toBeCloseTo(0.4);
		expect(stats.blunderRate).toBeCloseTo(0.2);
		expect(stats.luck).toBeCloseTo(0.15);
		expect(stats.byBot).toEqual([
			{ name: 'Ply-2', games: 1, wins: 1, losses: 0, decisions: 5, avgLoss: expect.closeTo(0.04) }
		]);
	});

	it('does not treat humanAsBlack as Black-human without humanSide (PIP-131)', () => {
		const flipped = humanAsBlack(
			historyDetail([checkerEvent({ lossMilli: 5 })], { winner: 'white' })
		);
		expect(flipped.humanSide).toBeUndefined();
		expect(flipped.log.header.humanSide).toBeUndefined();
		expect(flipped.log.events[0].side).toBe(2);
		expect(flipped.winner).toBe('black');

		const stats = careerFromDetails([flipped]);
		expect(stats.games).toBe(1);
		expect(stats.wins).toBe(0);
		expect(stats.losses).toBe(1);
		expect(stats.decisions).toBe(0);
		expect(stats.mix).toEqual(EMPTY_MIX);
	});

	it('counts Black-human checker decisions when humanSide is set (PIP-131)', () => {
		const black = {
			...humanAsBlack(historyDetail([checkerEvent({ lossMilli: 5, luckMilli: 50 })], { winner: 'white' })),
			humanSide: 'black' as const
		};
		const stats = careerFromDetails([black]);
		expect(stats.games).toBe(1);
		expect(stats.wins).toBe(1);
		expect(stats.losses).toBe(0);
		expect(stats.decisions).toBe(1);
		expect(stats.mix.top).toBe(1);
		expect(stats.luck).toBeCloseTo(0.05);
	});

	it('sorts byBot by games then average loss', () => {
		const ply2 = historyDetail([checkerEvent({ lossMilli: 20 })], {
			id: 'a',
			botName: 'Ply-2',
			winner: 'white'
		});
		const basicA = historyDetail([checkerEvent({ lossMilli: 40 })], {
			id: 'b',
			botName: 'Basic',
			winner: 'black'
		});
		const basicB = historyDetail([checkerEvent({ lossMilli: 10 })], {
			id: 'c',
			botName: 'Basic',
			winner: 'white'
		});
		expect(careerFromDetails([ply2, basicA, basicB]).byBot.map((row) => row.name)).toEqual([
			'Basic',
			'Ply-2'
		]);
		expect(careerFromDetails([ply2, basicA, basicB]).byBot[0]).toMatchObject({
			name: 'Basic',
			games: 2,
			wins: 1,
			losses: 1,
			decisions: 2
		});
	});
});

describe('checkerPR', () => {
	it('returns null when there are no checker decisions', () => {
		expect(checkerPR([])).toBeNull();
		expect(checkerPR(undefined)).toBeNull();
		expect(checkerPR([cubeEvent({ lossMilli: 40, decision: true, candidates: [{ plays: [], equityMilli: 0, lossMilli: 0 }] })])).toBeNull();
		expect(checkerPR([checkerEvent({ side: 2, lossMilli: 80 })])).toBeNull();
		expect(checkerPR([historyEvent({ kind: 1, side: 1, decision: true, lossMilli: 9 })])).toBeNull();
		expect(checkerPR([historyEvent({ kind: 1, side: 1, decision: false, lossMilli: 9, candidates: [] })])).toBeNull();
	});

	it('is the average lossMilli of analysed human checker decisions (History score)', () => {
		const events = [
			checkerEvent({ lossMilli: 5 }),
			checkerEvent({ lossMilli: 15 }),
			checkerEvent({ lossMilli: 30 }),
			checkerEvent({ lossMilli: 50 }),
			checkerEvent({ lossMilli: 100 }),
			checkerEvent({ side: 2, lossMilli: 80 }),
			cubeEvent({ lossMilli: 40, decision: true, candidates: [{ plays: [], equityMilli: 0, lossMilli: 0 }] })
		];
		expect(checkerPR(events)).toBe(40);
		expect(checkerPR(events)?.toFixed(1)).toBe('40.0');
		expect(checkerPerformance(events)).toMatchObject({
			decisions: 5,
			score: 40,
			proper: true
		});
	});

	it('treats perfect play as 0, not null', () => {
		expect(checkerPR([checkerEvent({ lossMilli: 0 })])).toBe(0);
	});

	it('falls back to legacy deltaMilli when no candidate analysis exists', () => {
		const legacy = [
			historyEvent({ kind: 1, side: 1, decision: true, deltaMilli: -20 }),
			historyEvent({ kind: 1, side: 1, decision: true, deltaMilli: 5 })
		];
		expect(checkerPR(legacy)).toBe(10);
		expect(checkerPerformance(legacy).proper).toBe(false);
	});

	it('prefers analysed candidates over legacy swings', () => {
		const mixed = [
			checkerEvent({ lossMilli: 8 }),
			historyEvent({ kind: 1, side: 1, decision: true, deltaMilli: -90 })
		];
		expect(checkerPR(mixed)).toBe(8);
		expect(checkerPerformance(mixed).proper).toBe(true);
	});

	it('counts Black-human checker decisions when human is Black', () => {
		const black = humanAsBlack(historyDetail([checkerEvent({ lossMilli: 12 })]));
		expect(checkerPR(black.log.events, HUMAN_WHITE)).toBeNull();
		expect(checkerPR(black.log.events, HUMAN_BLACK)).toBe(12);
	});
});
