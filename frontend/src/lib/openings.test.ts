import { describe, expect, it } from 'vitest';
import { applyPlays, startingBoard } from './boardLogic';
import {
	OPENINGS,
	findOpening,
	formatOpeningPlays,
	gradeOpening,
	nextOpeningIndex,
	openingGradeLine,
	openingKey,
	openingPoints,
	openingResultBanner,
	openingRollLabel,
	sameOpeningPlays,
	sortedOpeningDice
} from './openings';

describe('opening book', () => {
	it('has the 15 non-double money-play rolls, stored high die first', () => {
		expect(OPENINGS).toHaveLength(15);
		const keys = OPENINGS.map((lesson) => openingKey(lesson.dice));
		expect(new Set(keys).size).toBe(15);
		for (const lesson of OPENINGS) {
			const [d1, d2] = lesson.dice;
			expect(d1).toBeGreaterThan(d2);
			expect(d1).toBeGreaterThanOrEqual(2);
			expect(d1).toBeLessThanOrEqual(6);
			expect(d2).toBeGreaterThanOrEqual(1);
			expect(d2).toBeLessThanOrEqual(5);
			expect(lesson.preferred.length).toBeGreaterThan(0);
			expect(lesson.explanation.length).toBeGreaterThan(0);
		}
	});

	it('looks up a lesson from either die order', () => {
		expect(sortedOpeningDice([1, 3])).toEqual([3, 1]);
		expect(openingRollLabel([1, 3])).toBe('3–1');
		expect(findOpening([1, 3])?.dice).toEqual([3, 1]);
		expect(findOpening([6, 6])).toBeUndefined();
	});

	it('grades preferred even when the hops are in the other order', () => {
		const lesson = findOpening([3, 1]);
		if (!lesson) throw new Error('missing 3-1');
		const reversed = [...lesson.preferred].reverse();
		expect(sameOpeningPlays(reversed, lesson.preferred)).toBe(true);
		expect(gradeOpening(lesson, reversed)).toMatchObject({ kind: 'preferred', label: 'preferred' });
		expect(openingGradeLine(gradeOpening(lesson, reversed))).toBe(
			`Correct · preferred · ${formatOpeningPlays(lesson.preferred)}`
		);
	});

	it('grades a taught alternative and anything else as a miss', () => {
		const lesson = findOpening([2, 1]);
		if (!lesson?.alternatives?.[0]) throw new Error('missing 2-1 alternative');
		const alt = gradeOpening(lesson, lesson.alternatives[0]);
		expect(alt.kind).toBe('alternative');
		expect(alt.label).toBe('sound alternative');
		expect(openingGradeLine(alt)).toContain('Preferred:');
		const miss = gradeOpening(lesson, [
			{ from: 13, to: 11 },
			{ from: 13, to: 12 }
		]);
		expect(miss.kind).toBe('miss');
		expect(openingResultBanner(miss, lesson.explanation)).toBe(
			`Not in the book · Preferred: ${formatOpeningPlays(lesson.preferred)} · ${lesson.explanation}`
		);
	});

	it('treats the 6-5 run as one checker to the midpoint', () => {
		const lesson = findOpening([6, 5]);
		if (!lesson) throw new Error('missing 6-5');
		expect(lesson.preferred).toEqual([
			{ from: 24, to: 18 },
			{ from: 18, to: 13 }
		]);
		expect(gradeOpening(lesson, lesson.preferred).kind).toBe('preferred');
		expect(openingPoints(lesson.preferred).sort((a, b) => a - b)).toEqual([13, 18, 24]);
		const after = applyPlays(startingBoard(), lesson.preferred);
		expect(after.points[24]).toBe(1);
		expect(after.points[18]).toBe(0);
		expect(after.points[13]).toBe(6);
	});

	it('walks the book in order and wraps', () => {
		expect(nextOpeningIndex(0)).toBe(1);
		expect(nextOpeningIndex(OPENINGS.length - 1)).toBe(0);
		expect(nextOpeningIndex(-1)).toBe(0);
	});
});
