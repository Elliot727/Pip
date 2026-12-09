import { afterEach, describe, expect, it } from 'vitest';
import {
	FALLBACK_GRADE_BANDS,
	GRADE_BANDS,
	bandMinMilli,
	gradeFromLoss,
	gradeFromMilli,
	gradeWord,
	setGradeBands
} from './grades';

afterEach(() => {
	setGradeBands(FALLBACK_GRADE_BANDS);
});

describe('grade bands', () => {
	it('maps losses to the same labels on either side of each threshold', () => {
		expect(GRADE_BANDS.map((band) => band.label)).toEqual([
			'top',
			'good',
			'doubtful',
			'error',
			'blunder'
		]);
		expect(gradeFromLoss(0)).toBe(GRADE_BANDS[0].label);
		expect(gradeFromMilli(0)).toBe(GRADE_BANDS[0].label);

		for (let i = 0; i < GRADE_BANDS.length; i++) {
			const band = GRADE_BANDS[i];
			if (band.maxLoss == null) {
				const floor = GRADE_BANDS[i - 1].maxLoss as number;
				expect(gradeFromLoss(floor)).toBe(band.label);
				expect(gradeFromMilli(Math.round(floor * 1000))).toBe(band.label);
				continue;
			}
			const next = GRADE_BANDS[i + 1].label;
			const milli = Math.round(band.maxLoss * 1000);
			expect(gradeFromLoss(band.maxLoss)).toBe(next);
			expect(gradeFromMilli(milli)).toBe(next);
			expect(gradeFromMilli(milli - 1)).toBe(band.label);
			expect(bandMinMilli(next)).toBe(milli);
		}
	});

	it('capitalizes the candidate-list grade word', () => {
		expect(gradeWord('top')).toBe('Top');
		expect(gradeWord('good')).toBe('Good');
		expect(gradeWord('doubtful')).toBe('Doubtful');
		expect(gradeWord('error')).toBe('Error');
		expect(gradeWord('blunder')).toBe('Blunder');
	});

	it('uses server bands when setGradeBands accepts a valid payload', () => {
		expect(
			setGradeBands([
				{ label: 'top', maxLoss: 0.005 },
				{ label: 'good', maxLoss: 0.03 },
				{ label: 'doubtful', maxLoss: 0.05 },
				{ label: 'error', maxLoss: 0.1 },
				{ label: 'blunder', maxLoss: null }
			])
		).toBe(true);
		expect(gradeFromLoss(0.004)).toBe('top');
		expect(gradeFromLoss(0.008)).toBe('good');
		expect(gradeFromLoss(0.015)).toBe('good');
	});

	it('keeps the fallback when the API is down so 0.015 is still good', () => {
		expect(gradeFromLoss(0.015)).toBe('good');
	});

	it('rejects unsorted, missing blunder, and NaN payloads and keeps the fallback', () => {
		const unsorted = [
			{ label: 'top', maxLoss: 0.04 },
			{ label: 'good', maxLoss: 0.02 },
			{ label: 'doubtful', maxLoss: 0.05 },
			{ label: 'error', maxLoss: 0.08 },
			{ label: 'blunder', maxLoss: null }
		];
		const missingBlunder = [
			{ label: 'top', maxLoss: 0.01 },
			{ label: 'good', maxLoss: 0.02 },
			{ label: 'doubtful', maxLoss: 0.04 },
			{ label: 'error', maxLoss: 0.08 }
		];
		const nanLoss = [
			{ label: 'top', maxLoss: 0.01 },
			{ label: 'good', maxLoss: Number.NaN },
			{ label: 'doubtful', maxLoss: 0.04 },
			{ label: 'error', maxLoss: 0.08 },
			{ label: 'blunder', maxLoss: null }
		];
		expect(setGradeBands(unsorted)).toBe(false);
		expect(setGradeBands(missingBlunder)).toBe(false);
		expect(setGradeBands(nanLoss)).toBe(false);
		expect(gradeFromLoss(0.015)).toBe('good');
		expect(GRADE_BANDS.map((band) => band.maxLoss)).toEqual(
			FALLBACK_GRADE_BANDS.map((band) => band.maxLoss)
		);
	});
});
