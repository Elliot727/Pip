import { afterEach, describe, expect, it, vi } from 'vitest';
import {
	ApiError,
	describeApiError,
	fetchGradeBands,
	fetchHumanRatingHistory,
	fetchQuizRating,
	historyListPath,
	quizRatingPath,
	QUIZ_RATING_HUD_LIMIT,
	QUIZ_RATING_PANEL_LIMIT,
	HUMAN_RATING_HISTORY_LIMIT,
	humanRatingHistoryPath,
	importMat,
	importXG,
	liveCopyXGID,
	looksLikeMat,
	NETWORK_ERROR_MESSAGE,
	parseDiceSeed,
	readJsonSeed,
	resignGame,
	spectatePayload,
	startGame,
	startGameBody,
	startGamePayload
} from './api';

function jsonResponse(status: number, body: unknown | string) {
	const text = typeof body === 'string' ? body : body == null ? '' : JSON.stringify(body);
	return new Response(text, { status, headers: { 'Content-Type': 'application/json' } });
}

describe('quizRatingPath', () => {
	it('omits limit unless asked', () => {
		expect(quizRatingPath()).toBe('/api/v1/quiz/rating');
		expect(quizRatingPath(QUIZ_RATING_HUD_LIMIT)).toBe('/api/v1/quiz/rating?limit=1');
		expect(quizRatingPath(QUIZ_RATING_PANEL_LIMIT)).toBe('/api/v1/quiz/rating?limit=200');
	});
});

describe('fetchQuizRating', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
		vi.restoreAllMocks();
	});

	it('reads rating, total, and attempts from GET /api/v1/quiz/rating', async () => {
		const body = { rating: 1534.2, total: 4213, attempts: [] };
		vi.stubGlobal('fetch', async (url: string) => {
			expect(url).toBe('/api/v1/quiz/rating?limit=1');
			return jsonResponse(200, body);
		});
		await expect(fetchQuizRating(QUIZ_RATING_HUD_LIMIT)).resolves.toEqual(body);
	});
});

describe('fetchGradeBands', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
		vi.restoreAllMocks();
	});

	it('reads label and maxLoss from GET /api/v1/config/grades', async () => {
		const bands = [
			{ label: 'top', maxLoss: 0.01 },
			{ label: 'good', maxLoss: 0.02 },
			{ label: 'doubtful', maxLoss: 0.04 },
			{ label: 'error', maxLoss: 0.08 },
			{ label: 'blunder', maxLoss: null }
		];
		vi.stubGlobal('fetch', async (url: string) => {
			expect(url).toBe('/api/v1/config/grades');
			return jsonResponse(200, bands);
		});
		await expect(fetchGradeBands()).resolves.toEqual(bands);
	});

	it('classifies a dropped grades fetch as a network error', async () => {
		vi.stubGlobal('fetch', async () => {
			throw new TypeError('Failed to fetch');
		});
		await expect(fetchGradeBands()).rejects.toMatchObject({
			kind: 'network',
			message: NETWORK_ERROR_MESSAGE
		});
	});
});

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

	it('appends the request id from a JSON error body', async () => {
		vi.stubGlobal(
			'fetch',
			async () =>
				new Response(JSON.stringify({ error: 'internal error', requestId: 'test-req-1' }), {
					status: 500,
					statusText: 'Internal Server Error',
					headers: { 'Content-Type': 'application/json' }
				})
		);
		const err = await startGame().then(
			() => {
				throw new Error('expected startGame to reject');
			},
			(e: unknown) => e
		);
		expect(err).toMatchObject({
			kind: 'http',
			status: 500,
			message: 'internal error',
			requestId: 'test-req-1'
		});
		expect(describeApiError(err)).toBe('internal error (test-req-1)');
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

describe('startGame payload', () => {
	it('omits seed unless one is passed, including zero', () => {
		expect(startGameBody('ply2-full')).toEqual({ difficulty: 'ply2-full' });
		expect(startGameBody('basic', {})).toEqual({ difficulty: 'basic' });
		expect(startGameBody('basic', { seed: 0 })).toEqual({ difficulty: 'basic', seed: '0' });
		expect(startGameBody('random', { seed: -11 })).toEqual({ difficulty: 'random', seed: '-11' });
		expect(JSON.parse(startGamePayload('ply2-full'))).toEqual({ difficulty: 'ply2-full' });
		expect(startGamePayload('random', { seed: -11 })).toBe('{"difficulty":"random","seed":-11}');
		expect(startGamePayload('random', { humanColor: 'black' })).toBe(
			'{"difficulty":"random","humanColor":"black"}'
		);
		expect(startGamePayload('ply2-full', { seed: 7, matchLength: 7, humanColor: 'black' })).toBe(
			'{"difficulty":"ply2-full","seed":7,"matchLength":7,"humanColor":"black"}'
		);
		expect(startGamePayload('basic', { style: 'prime' })).toBe(
			'{"difficulty":"basic","style":"prime"}'
		);
		expect(startGameBody('basic', { style: 'standard' })).toEqual({ difficulty: 'basic' });
		expect(startGameBody('basic', { style: 'race' })).toEqual({
			difficulty: 'basic',
			style: 'race'
		});
	});

	it('emits an int64 seed as a JSON number, not a rounded JS number', () => {
		const seed = '-345633306070204338';
		expect(startGamePayload('ply2-full', { seed })).toBe(
			`{"difficulty":"ply2-full","seed":${seed}}`
		);
		expect(startGamePayload('ply2-full', { seed })).not.toContain(String(Number(seed)));
	});
});

describe('spectate payload', () => {
	it('omits seed and matchLength unless passed', () => {
		expect(spectatePayload('random', 'ply2-full')).toBe(
			'{"whiteDifficulty":"random","blackDifficulty":"ply2-full"}'
		);
		expect(spectatePayload('basic', 'random', { seed: 42, matchLength: 7 })).toBe(
			'{"whiteDifficulty":"basic","blackDifficulty":"random","seed":42,"matchLength":7}'
		);
		expect(spectatePayload('random', 'ply2-full', { seed: '-345633306070204338' })).toBe(
			'{"whiteDifficulty":"random","blackDifficulty":"ply2-full","seed":-345633306070204338}'
		);
	});
});

describe('parseDiceSeed', () => {
	it('keeps signed integer digits, including values beyond MAX_SAFE_INTEGER', () => {
		expect(parseDiceSeed('')).toBeUndefined();
		expect(parseDiceSeed(' 42 ')).toBe('42');
		expect(parseDiceSeed('0')).toBe('0');
		expect(parseDiceSeed('-11')).toBe('-11');
		expect(parseDiceSeed('abc')).toBeUndefined();
		expect(parseDiceSeed('1.5')).toBeUndefined();
		expect(parseDiceSeed('-345633306070204338')).toBe('-345633306070204338');
		expect(parseDiceSeed('9007199254740993')).toBe('9007199254740993');
	});
});

describe('readJsonSeed', () => {
	it('reads the raw decimal before JSON.parse rounds it', () => {
		const raw = '{"id":"g1","seed":-345633306070204338,"gameOver":false}';
		expect(readJsonSeed(raw)).toBe('-345633306070204338');
		expect(String(JSON.parse(raw).seed)).not.toBe('-345633306070204338');
	});
});

describe('startGame / resignGame', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('posts seed on start and resigns the live game', async () => {
		const calls: { url: string; method?: string; body?: unknown }[] = [];
		vi.stubGlobal(
			'fetch',
			async (url: string, init?: RequestInit) => {
				calls.push({
					url,
					method: init?.method,
					body: init?.body ? String(init.body) : undefined
				});
				if (String(url).endsWith('/resign')) {
					return jsonResponse(200, {
						id: 'g1',
						seed: 42,
						gameOver: true,
						winner: 'black',
						message: 'You resigned.'
					});
				}
				return jsonResponse(200, { id: 'g1', seed: 42, gameOver: false });
			}
		);

		await expect(startGame('ply2-full', { seed: 42 })).resolves.toMatchObject({
			id: 'g1',
			seed: '42'
		});
		await expect(resignGame('g1')).resolves.toMatchObject({
			gameOver: true,
			message: 'You resigned.',
			seed: '42'
		});
		expect(calls).toEqual([
			{ url: '/api/v1/game/start', method: 'POST', body: '{"difficulty":"ply2-full","seed":42}' },
			{ url: '/api/v1/game/g1/resign', method: 'POST', body: '{"level":1}' }
		]);
	});

	it('posts an explicit resign level', async () => {
		const calls: { url: string; body?: unknown }[] = [];
		vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
			calls.push({ url, body: init?.body ? String(init.body) : undefined });
			return jsonResponse(200, { id: 'g1', gameOver: true });
		});
		await resignGame('g1', 3);
		expect(calls).toEqual([{ url: '/api/v1/game/g1/resign', body: '{"level":3}' }]);
	});

	it('preserves an int64 seed from the start response', async () => {
		const seed = '-345633306070204338';
		vi.stubGlobal('fetch', async () =>
			jsonResponse(200, `{"id":"g1","seed":${seed},"gameOver":false}`)
		);
		await expect(startGame('random', { seed })).resolves.toMatchObject({ seed });
	});
});

describe('liveCopyXGID', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
		vi.restoreAllMocks();
	});

	it('POSTs /api/v1/xgid/encode when game.id exists', async () => {
		const server =
			'XGID=-b----E-C---eE---c-e----B-:1:-1:1:00:3:2:1:7:10';
		const calls: { url: string; method?: string; body?: unknown }[] = [];
		vi.stubGlobal(
			'fetch',
			async (url: string, init?: RequestInit) => {
				calls.push({
					url,
					method: init?.method,
					body: init?.body ? String(init.body) : undefined
				});
				return jsonResponse(200, { xgid: server });
			}
		);
		await expect(liveCopyXGID({ id: 'g1', xgid: 'XGID=stale-client' })).resolves.toBe(server);
		expect(calls).toEqual([
			{ url: '/api/v1/xgid/encode', method: 'POST', body: '{"id":"g1"}' }
		]);
	});

	it('does not encode when there is no live game id', async () => {
		const fetchFn = vi.fn();
		vi.stubGlobal('fetch', fetchFn);
		await expect(liveCopyXGID({ xgid: 'XGID=client-only' })).resolves.toBe('XGID=client-only');
		await expect(liveCopyXGID(null)).resolves.toBeNull();
		expect(fetchFn).not.toHaveBeenCalled();
	});
});

describe('importXG', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
		vi.restoreAllMocks();
	});

	it('POSTs the dump to /api/v1/import/xg', async () => {
		vi.stubGlobal(
			'fetch',
			async (url: string, init?: RequestInit) => {
				expect(url).toBe('/api/v1/import/xg');
				expect(init?.method).toBe('POST');
				expect(init?.body).toBe(JSON.stringify({ text: 'XGID=abc' }));
				return jsonResponse(200, { id: 'imp1', botName: 'XG import', plyCount: 1 });
			}
		);
		await expect(importXG('XGID=abc')).resolves.toMatchObject({ id: 'imp1', botName: 'XG import' });
	});
});

describe('importMat', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
		vi.restoreAllMocks();
	});

	it('POSTs the .mat text to /api/v1/import/mat', async () => {
		vi.stubGlobal(
			'fetch',
			async (url: string, init?: RequestInit) => {
				expect(url).toBe('/api/v1/import/mat');
				expect(init?.method).toBe('POST');
				expect(init?.body).toBe(JSON.stringify({ text: '1 point match' }));
				return jsonResponse(200, { games: [{ id: 'm1', source: 'import', botName: 'Black' }] });
			}
		);
		await expect(importMat('1 point match')).resolves.toMatchObject({
			games: [{ id: 'm1', source: 'import' }]
		});
	});

	it('detects GNU .mat text', () => {
		expect(looksLikeMat(' 1 point match\n\n Game 1')).toBe(true);
		expect(looksLikeMat('XGID=-b----E-C---eE---c-e----B-:0:0:1:31:0:0:1:0:10')).toBe(false);
	});
});
