import { describe, expect, it } from 'vitest';
import { gradeMixDots, gradeMixTitle, historyResultLabel, historyRowMeta } from './historyRows';

describe('historyResultLabel', () => {
	it('keeps You won / Bot won for a finished checker game', () => {
		expect(historyResultLabel({ status: 'finished', winner: 'white' })).toBe('You won');
		expect(historyResultLabel({ status: 'finished', winner: 'black' })).toBe('Bot won');
	});

	it('says You won when the human played Black and won', () => {
		expect(
			historyResultLabel({ status: 'finished', winner: 'black', humanSide: 'black' })
		).toBe('You won');
		expect(
			historyResultLabel({ status: 'finished', winner: 'white', humanSide: 'black' })
		).toBe('Bot won');
	});

	it('labels a human resign as Resigned, not Bot won', () => {
		expect(
			historyResultLabel({ status: 'finished', winner: 'black', result: 'resigned' })
		).toBe('Resigned');
	});

	it('keeps Current game and unknown status', () => {
		expect(historyResultLabel({ status: 'playing' })).toBe('Current game');
		expect(historyResultLabel({ status: 'abandoned' })).toBe('abandoned');
		expect(historyResultLabel({ status: 'finished' })).toBe('Done');
	});
});

describe('historyRowMeta', () => {
	it('prefixes the existing plies/equity line with the bot', () => {
		expect(historyRowMeta({ botName: '2-Ply Standard', plyCount: 42, equity: -0.156 })).toBe(
			'vs 2-Ply Standard · 42 plies · eq -0.16'
		);
	});

	it('omits vs when the bot name is missing', () => {
		expect(historyRowMeta({ botName: '', plyCount: 8, equity: 1 })).toBe('8 plies · eq 1.00');
	});

	it('marks imported match files', () => {
		expect(
			historyRowMeta({ botName: 'Black', plyCount: 4, equity: 0.5, source: 'import' })
		).toBe('Imported · vs Black · 4 plies · eq 0.50');
	});
});

describe('gradeMixDots', () => {
	it('returns only bands with counts, in insights order', () => {
		expect(
			gradeMixDots({ top: 3, good: 0, doubtful: 1, error: 0, blunder: 2 })
		).toEqual([
			{ key: 'top', label: 'Top', count: 3 },
			{ key: 'doubtful', label: 'Doubtful', count: 1 },
			{ key: 'blunder', label: 'Blunder', count: 2 }
		]);
		expect(gradeMixTitle(gradeMixDots({ top: 3, good: 0, doubtful: 1, error: 0, blunder: 2 }))).toBe(
			'Top 3 · Doubtful 1 · Blunder 2'
		);
	});

	it('is empty when counts are missing or all zero', () => {
		expect(gradeMixDots(undefined)).toEqual([]);
		expect(gradeMixDots({ top: 0, good: 0, doubtful: 0, error: 0, blunder: 0 })).toEqual([]);
	});
});
