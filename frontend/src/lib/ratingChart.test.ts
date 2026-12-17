import { describe, expect, it } from 'vitest';
import type { HumanRatingPoint } from './api';
import {
	HUMAN_RATING_PRIOR,
	groupH2HPairs,
	h2hPairKind,
	humanRatingChange,
	ratingChartRange,
	ratingDelta,
	ratingPolylinePoints
} from './ratingChart';

function point(over: Partial<HumanRatingPoint> & { rating: number }): HumanRatingPoint {
	return {
		gameId: over.gameId ?? 'g',
		playedAt: over.playedAt ?? 1,
		bot: over.bot ?? 'basic',
		result: over.result ?? 'win',
		rating: over.rating,
		rd: over.rd ?? 300
	};
}

describe('ratingPolylinePoints', () => {
	it('is empty when there are no ratings', () => {
		expect(ratingPolylinePoints([])).toBe('');
	});

	it('centers a single point in the 1400–1600 band', () => {
		expect(ratingChartRange([1500])).toEqual({ min: 1400, max: 1600 });
		expect(ratingPolylinePoints([1500])).toBe('50,50');
	});

	it('maps the padded band to the top and bottom of the viewBox', () => {
		expect(ratingPolylinePoints([1400, 1600])).toBe('0,100 100,0');
	});
});

describe('humanRatingChange', () => {
	it('measures the first game against the Glicko prior', () => {
		expect(HUMAN_RATING_PRIOR).toBe(1500);
		expect(humanRatingChange([point({ rating: 1510 })], 0)).toBe('+10.0');
	});

	it('measures later games against the previous history row', () => {
		const history = [point({ rating: 1510, gameId: 'a' }), point({ rating: 1500, gameId: 'b' })];
		expect(humanRatingChange(history, 1)).toBe('-10.0');
		expect(ratingDelta(1500, 1510)).toBe('-10.0');
	});
});

describe('groupH2HPairs', () => {
	const players = [
		{ id: 'human', kind: 'human' },
		{ id: 'bot:random', kind: 'bot' },
		{ id: 'bot:basic', kind: 'bot' }
	];

	it('classifies human-vs-bot as kind human', () => {
		expect(h2hPairKind({ playerA: 'human', playerB: 'bot:basic' }, players)).toBe('human');
		expect(h2hPairKind({ playerA: 'bot:random', playerB: 'bot:basic' }, players)).toBe('bot');
	});

	it('puts every human-vs-bot pair first and keeps relative order', () => {
		const pairs = [
			{ playerA: 'bot:random', playerB: 'bot:basic', id: 'bb1' },
			{ playerA: 'human', playerB: 'bot:basic', id: 'hb1' },
			{ playerA: 'bot:random', playerB: 'bot:basic', id: 'bb2' },
			{ playerA: 'bot:random', playerB: 'human', id: 'hb2' }
		];
		const grouped = groupH2HPairs(pairs, players);
		expect(grouped.human.map((p) => p.id)).toEqual(['hb1', 'hb2']);
		expect(grouped.bot.map((p) => p.id)).toEqual(['bb1', 'bb2']);
	});

	it('does not cap human-vs-bot rows', () => {
		const pairs = Array.from({ length: 41 }, (_, i) => ({
			playerA: 'human',
			playerB: `bot:${i}`,
			id: `h${i}`
		}));
		pairs.unshift({ playerA: 'bot:random', playerB: 'bot:basic', id: 'bb' });
		const grouped = groupH2HPairs(pairs, players);
		expect(grouped.human).toHaveLength(41);
		expect(grouped.bot).toHaveLength(1);
	});
});
