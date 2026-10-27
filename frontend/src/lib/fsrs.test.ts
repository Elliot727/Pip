import { describe, expect, it } from 'vitest';
import { newFsrsCard, ratingFromLoss, review, type Rating } from './fsrs';

const T0 = 1_700_000_000_000;

describe('newFsrsCard', () => {
	it('starts due now and unreviewed', () => {
		expect(newFsrsCard(T0)).toEqual({
			due: T0,
			stability: 0,
			difficulty: 0,
			elapsedDays: 0,
			scheduledDays: 0,
			reps: 0,
			lapses: 0,
			state: 'new',
			lastReview: 0
		});
	});
});

describe('review', () => {
	it('grows the interval on Good and shrinks it on Again', () => {
		const first = review(newFsrsCard(T0), 3, T0);
		expect(first.state).toBe('review');
		expect(first.reps).toBe(1);
		expect(first.scheduledDays).toBeGreaterThan(1);

		const second = review(first, 3, first.due);
		expect(second.state).toBe('review');
		expect(second.reps).toBe(2);
		expect(second.stability).toBeGreaterThan(first.stability);
		expect(second.scheduledDays).toBeGreaterThan(first.scheduledDays);

		const again = review(second, 1, second.due);
		expect(again.state).toBe('relearning');
		expect(again.lapses).toBe(1);
		expect(again.reps).toBe(3);
		expect(again.scheduledDays).toBe(0);
		expect(again.scheduledDays).toBeLessThan(second.scheduledDays);
		expect(again.stability).toBeLessThan(second.stability);
		expect(again.due).toBe(second.due);
	});
});

describe('ratingFromLoss', () => {
	it.each<[number, number, Rating]>([
		[-1, 100, 3],
		[0, 100, 3],
		[9, 100, 3],
		[10, 100, 2],
		[19, 100, 2],
		[20, 100, 2],
		[49, 100, 2],
		[50, 100, 1],
		[20, 30, 1],
		[80, 80, 1]
	])('loss %i against original %i is rating %i', (lossMilli, originalLossMilli, rating) => {
		expect(ratingFromLoss(lossMilli, originalLossMilli)).toBe(rating);
	});
});
