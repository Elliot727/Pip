import { describe, expect, it } from 'vitest';
import { GRADE_BANDS, bandMinMilli, gradeFromLoss, gradeFromMilli, gradeWord } from './grades';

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
});
