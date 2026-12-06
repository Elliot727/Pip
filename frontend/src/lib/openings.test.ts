import { describe, expect, it } from 'vitest';
import { applyPlays, startingBoard } from './boardLogic';
import {
	formatOpeningPlays,
	gradeOpening,
	nextOpeningIndex,
	openingGradeLine,
	openingPoints,
	openingResultBanner,
	openingRollLabel,
	sameOpeningPlays,
	sortedOpeningDice,
	type OpeningLesson
} from './openings';

const threeOne: OpeningLesson = {
	dice: [3, 1],
	preferred: [
		{ from: 8, to: 5 },
		{ from: 6, to: 5 }
	],
	note: 'Makes the 5-point, the most valuable point in your inner board.'
};

const twoOne: OpeningLesson = {
	dice: [2, 1],
	preferred: [
		{ from: 13, to: 11 },
		{ from: 6, to: 5 }
	],
	alternatives: [
		[
			{ from: 24, to: 23 },
			{ from: 13, to: 11 }
		]
	],
	note: 'Splits a back checker and brings a builder down. The slotting play is the more ambitious alternative.'
};

const sixFive: OpeningLesson = {
	dice: [6, 5],
	preferred: [
		{ from: 24, to: 18 },
		{ from: 18, to: 13 }
	],
	note: 'Uses both dice to run one back checker all the way to the midpoint.'
};

describe('opening book display', () => {
	it('labels rolls high die first', () => {
		expect(sortedOpeningDice([1, 3])).toEqual([3, 1]);
		expect(openingRollLabel([1, 3])).toBe('3–1');
	});

	it('grades preferred even when the hops are in the other order', () => {
		const reversed = [...threeOne.preferred].reverse();
		expect(sameOpeningPlays(reversed, threeOne.preferred)).toBe(true);
		expect(gradeOpening(threeOne, reversed)).toMatchObject({ kind: 'preferred', label: 'preferred' });
		expect(openingGradeLine(gradeOpening(threeOne, reversed))).toBe(
			`Correct · preferred · ${formatOpeningPlays(threeOne.preferred)}`
		);
	});

	it('grades a taught alternative and anything else as a miss', () => {
		const alt = gradeOpening(twoOne, twoOne.alternatives![0]);
		expect(alt.kind).toBe('alternative');
		expect(alt.label).toBe('sound alternative');
		expect(openingGradeLine(alt)).toContain('Preferred:');
		const miss = gradeOpening(twoOne, [
			{ from: 13, to: 11 },
			{ from: 13, to: 12 }
		]);
		expect(miss.kind).toBe('miss');
		expect(openingResultBanner(miss, twoOne.note)).toBe(
			`Not in the book · Preferred: ${formatOpeningPlays(twoOne.preferred)} · ${twoOne.note}`
		);
	});

	it('treats the 6-5 run as one checker to the midpoint', () => {
		expect(gradeOpening(sixFive, sixFive.preferred).kind).toBe('preferred');
		expect(openingPoints(sixFive.preferred).sort((a, b) => a - b)).toEqual([13, 18, 24]);
		const after = applyPlays(startingBoard(), sixFive.preferred);
		expect(after.points[24]).toBe(1);
		expect(after.points[18]).toBe(0);
		expect(after.points[13]).toBe(6);
	});

	it('walks the book in order and wraps', () => {
		expect(nextOpeningIndex(0, 15)).toBe(1);
		expect(nextOpeningIndex(14, 15)).toBe(0);
		expect(nextOpeningIndex(-1, 15)).toBe(0);
	});
});
