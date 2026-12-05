import { describe, expect, it } from 'vitest';
import { historyListPath } from './api';

describe('historyListPath', () => {
	it('omits empty filters', () => {
		expect(historyListPath()).toBe('/api/v1/history');
		expect(historyListPath({})).toBe('/api/v1/history');
		expect(historyListPath({ bot: '', result: undefined })).toBe('/api/v1/history');
	});

	it('encodes bot, result, dates, minGrade, limit, and cursor', () => {
		expect(
			historyListPath({
				bot: 'ply2-full',
				result: 'win',
				from: '2026-01-05',
				to: '2026-01-06',
				minGrade: 'blunder',
				limit: 200,
				cursor: 'abc+def'
			})
		).toBe(
			'/api/v1/history?limit=200&cursor=abc%2Bdef&bot=ply2-full&result=win&from=2026-01-05&to=2026-01-06&minGrade=blunder'
		);
	});
});
