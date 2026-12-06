import { describe, expect, it } from 'vitest';
import { BOTS, formatBotRating, mergeBotRatings } from './bots';

describe('formatBotRating', () => {
	it('matches the HUD elo ±rd string', () => {
		expect(formatBotRating(1800, 80)).toBe('1800 ±80');
		expect(formatBotRating(1670, 255)).toBe('1670 ±255');
	});
});

describe('mergeBotRatings', () => {
	it('keeps static labels when live data is missing', () => {
		expect(mergeBotRatings(BOTS, null)).toBe(BOTS);
		expect(mergeBotRatings(BOTS, undefined)).toBe(BOTS);
		expect(mergeBotRatings(BOTS, [])).toBe(BOTS);
		expect(mergeBotRatings(BOTS, null).every((b) => b.elo == null && b.rd == null)).toBe(true);
	});

	it('attaches rounded Glicko by ladder id', () => {
		const merged = mergeBotRatings(BOTS, [
			{ id: 'ply2-full', label: '8. 2-Ply Standard', rating: 1800.4, rd: 79.6 },
			{ id: 'random', label: '1. Random', rating: 700, rd: 80 }
		]);
		expect(merged.find((b) => b.id === 'ply2-full')).toMatchObject({ elo: 1800, rd: 80 });
		expect(merged.find((b) => b.id === 'random')).toMatchObject({ elo: 700, rd: 80 });
		expect(merged.find((b) => b.id === 'basic')?.elo).toBeUndefined();
		expect(merged.find((b) => b.id === 'ply2-full')?.name).toBe('2-Ply Standard');
		expect(merged.find((b) => b.id === 'ply2-full')?.ply).toBe('2-ply · standard beam');
	});

	it('ignores unknown ids and non-finite ratings', () => {
		const merged = mergeBotRatings(BOTS, [
			{ id: 'not-a-bot', label: 'x', rating: 1, rd: 1 },
			{ id: 'random', label: '1. Random', rating: Number.NaN, rd: 80 },
			{ id: 'basic', label: '2. 0-Ply Basic', rating: 950, rd: Number.POSITIVE_INFINITY }
		]);
		expect(merged).toBe(BOTS);
		expect(merged.every((b) => b.elo == null && b.rd == null)).toBe(true);
	});
});
