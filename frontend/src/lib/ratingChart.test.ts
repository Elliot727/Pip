import { describe, expect, it } from 'vitest';
import type { HumanRatingPoint } from './api';
import {
	HUMAN_RATING_PRIOR,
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
