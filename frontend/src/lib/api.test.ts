import { afterEach, describe, expect, it, vi } from 'vitest';
import {
	ApiError,
	describeApiError,
	fetchHumanRatingHistory,
	historyListPath,
	HUMAN_RATING_HISTORY_LIMIT,
	humanRatingHistoryPath,
	NETWORK_ERROR_MESSAGE,
	startGame
} from './api';

describe('historyListPath', () => {
	it('omits empty filters', () => {
		expect(historyListPath()).toBe('/api/v1/history');
		expect(historyListPath({})).toBe('/api/v1/history');
		expect(historyListPath({ bot: '', result: undefined })).toBe('/api/v1/history');
	});
});

describe('humanRatingHistoryPath', () => {
	it('omits limit unless asked', () => {
		expect(humanRatingHistoryPath()).toBe('/api/v1/ratings/human/history');
		expect(humanRatingHistoryPath(HUMAN_RATING_HISTORY_LIMIT)).toBe(
			'/api/v1/ratings/human/history?limit=200'
		);
	});
});

describe('fetchHumanRatingHistory', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
		vi.restoreAllMocks();
	});

	it('reads the JSON array from GET /api/v1/ratings/human/history', async () => {
		const row = {
			gameId: 'g1',
			playedAt: 1700000000,
			bot: 'basic',
			result: 'win',
			rating: 1510.25,
			rd: 300
		};
		vi.stubGlobal(
			'fetch',
			async (url: string) => {
				expect(url).toBe('/api/v1/ratings/human/history?limit=200');
				return new Response(JSON.stringify([row]), {
					status: 200,
					headers: { 'Content-Type': 'application/json' }
				});
			}
		);
		await expect(fetchHumanRatingHistory()).resolves.toEqual([row]);
	});

	it('treats a null body as an empty series', async () => {
		vi.stubGlobal('fetch', async () => new Response('null', { status: 200 }));
		await expect(fetchHumanRatingHistory()).resolves.toEqual([]);
	});
});

describe('historyListPath filters', () => {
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

describe('API errors', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
		vi.restoreAllMocks();
	});

	it('classifies a network failure separately from HTTP errors', async () => {
		vi.stubGlobal('fetch', async () => {
			throw new TypeError('Failed to fetch');
		});
		await expect(startGame()).rejects.toMatchObject({
			name: 'ApiError',
			kind: 'network',
			message: NETWORK_ERROR_MESSAGE
		});
		expect(describeApiError(new TypeError('Failed to fetch'))).toBe(NETWORK_ERROR_MESSAGE);
	});

	it('keeps the server message for a 4xx JSON body', async () => {
		vi.stubGlobal(
			'fetch',
			async () =>
				new Response(JSON.stringify({ error: 'bad difficulty' }), {
					status: 400,
					statusText: 'Bad Request',
					headers: { 'Content-Type': 'application/json' }
				})
		);
		const err = await startGame().then(
			() => {
				throw new Error('expected startGame to reject');
			},
			(e: unknown) => e
		);
		expect(err).toBeInstanceOf(ApiError);
		expect(err).toMatchObject({ kind: 'http', status: 400, message: 'bad difficulty' });
		expect(describeApiError(err)).toBe('bad difficulty');
		expect(describeApiError(err)).not.toBe(NETWORK_ERROR_MESSAGE);
	});

	it('keeps the 404 rebuild hint for a non-JSON body', async () => {
		vi.stubGlobal(
			'fetch',
			async () => new Response('404 page not found', { status: 404, statusText: 'Not Found' })
		);
		await expect(startGame()).rejects.toThrow(/restart the Go backend/);
	});

	it('treats an empty Vite proxy 502 as unreachable, not as a 4xx', async () => {
		vi.stubGlobal('fetch', async () => new Response('', { status: 502, statusText: 'Bad Gateway' }));
		await expect(startGame()).rejects.toMatchObject({
			kind: 'network',
			message: NETWORK_ERROR_MESSAGE
		});
	});

	it('keeps a JSON 502 from the API as an HTTP error', async () => {
		vi.stubGlobal(
			'fetch',
			async () =>
				new Response(JSON.stringify({ error: 'engine crashed' }), {
					status: 502,
					statusText: 'Bad Gateway',
					headers: { 'Content-Type': 'application/json' }
				})
		);
		await expect(startGame()).rejects.toMatchObject({
			kind: 'http',
			status: 502,
			message: 'engine crashed'
		});
	});
});
