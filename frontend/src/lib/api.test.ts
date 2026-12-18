import { afterEach, describe, expect, it, vi } from 'vitest';
import {
	ApiError,
	describeApiError,
	fetchGradeBands,
	fetchHumanRatingHistory,
	fetchQuizRating,
	getHistory,
	historyDetailsPath,
	historyListPath,
	HISTORY_DETAILS_PAGE_SIZE,
	listAllHistoryDetails,
	quizRatingPath,
	QUIZ_RATING_HUD_LIMIT,
	QUIZ_RATING_PANEL_LIMIT,
	HUMAN_RATING_HISTORY_LIMIT,
	humanRatingHistoryPath,
	importMat,
	importXG,
	fetchAuthMe,
	fetchMyProfile,
	fetchPublicProfile,
	getGame,
	liveCopyXGID,
	looksLikeMat,
	signIn,
	signOut,
	signUp,
	updateMyProfile,
	BUSY_ERROR_MESSAGE,
	NETWORK_ERROR_MESSAGE,
	parseDiceSeed,
	readJsonSeed,
	resignGame,
	spectatePayload,
	startGame,
	startGameBody,
	startGamePayload,
	type HistoryDetail
} from './api';
import { careerFromDetails } from './analytics';
import { summarizeSkills, tagGame } from './coach';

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

	it('encodes match id', () => {
		expect(historyListPath({ match: 'abc' })).toBe('/api/v1/history?match=abc');
	});
});

describe('historyDetailsPath', () => {
	it('uses /history/details with the same query as the list', () => {
		expect(historyDetailsPath()).toBe('/api/v1/history/details');
		expect(
			historyDetailsPath({
				bot: 'basic',
				result: 'loss',
				minGrade: 'error',
				limit: 100,
				cursor: 'page-2'
			})
		).toBe('/api/v1/history/details?limit=100&cursor=page-2&bot=basic&result=loss&minGrade=error');
	});
});

function fakeHistoryDetail(id: string, lossMilli: number): HistoryDetail {
	return {
		id,
		createdAt: 1,
		status: 'finished',
		botName: '1. Random',
		botLevel: 1,
		first: 'white',
		winner: 'white',
		plyCount: 1,
		equity: 0.1,
		openW: 6,
		openB: 5,
		log: {
			header: { version: 4, first: 1, botLevel: 1, openW: 6, openB: 5 },
			events: [
				{
					kind: 1,
					side: 1,
					d1: 3,
					d2: 1,
					decision: true,
					lossMilli,
					plays: [
						{ from: 8, to: 5 },
						{ from: 6, to: 5 }
					],
					candidates: [
						{
							plays: [
								{ from: 8, to: 5 },
								{ from: 6, to: 5 }
							],
							equityMilli: 0,
							lossMilli
						}
					]
				}
			]
		}
	};
}

describe('listAllHistoryDetails', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
		vi.restoreAllMocks();
	});

	it('walks nextCursor instead of one request per game', async () => {
		const page1 = Array.from({ length: HISTORY_DETAILS_PAGE_SIZE }, (_, i) =>
			fakeHistoryDetail(`g${i}`, 0)
		);
		const page2 = [fakeHistoryDetail('last', 80)];
		const urls: string[] = [];
		vi.stubGlobal('fetch', async (url: string) => {
			urls.push(url);
			if (url.includes('cursor=p2')) {
				return jsonResponse(200, { games: page2 });
			}
			return jsonResponse(200, { games: page1, nextCursor: 'p2' });
		});
		const games = await listAllHistoryDetails({ bot: 'basic' });
		expect(urls).toEqual([
			`/api/v1/history/details?limit=${HISTORY_DETAILS_PAGE_SIZE}&bot=basic`,
			`/api/v1/history/details?limit=${HISTORY_DETAILS_PAGE_SIZE}&cursor=p2&bot=basic`
		]);
		expect(games).toHaveLength(HISTORY_DETAILS_PAGE_SIZE + 1);
		expect(games.at(-1)?.id).toBe('last');
	});

	it('matches career stats and skill summaries from per-game getHistory', async () => {
		const fixtures = [fakeHistoryDetail('a', 0), fakeHistoryDetail('b', 100)];
		vi.stubGlobal('fetch', async (url: string) => {
			if (url.startsWith('/api/v1/history/details')) {
				return jsonResponse(200, { games: fixtures });
			}
			const id = url.split('/').pop() ?? '';
			const one = fixtures.find((g) => g.id === id);
			if (!one) return jsonResponse(404, { error: 'missing' });
			return jsonResponse(200, one);
		});
		const bulk = await listAllHistoryDetails();
		const per = await Promise.all(bulk.map((g) => getHistory(g.id)));
		expect(careerFromDetails(bulk)).toEqual(careerFromDetails(per));
		expect(summarizeSkills(bulk.flatMap(tagGame))).toEqual(summarizeSkills(per.flatMap(tagGame)));
	});
});

describe('API errors', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
		vi.restoreAllMocks();
		vi.useRealTimers();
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

	it('shows the restart hint for route_not_found', async () => {
		vi.stubGlobal(
			'fetch',
			async () => jsonResponse(404, { error: 'unknown route', code: 'route_not_found' })
		);
		await expect(startGame()).rejects.toThrow(/restart the Go backend/);
	});

	it('keeps a game-not-found 404 as the server message', async () => {
		vi.stubGlobal('fetch', async () => jsonResponse(404, { error: 'game not found' }));
		const err = await getGame('missing').then(
			() => {
				throw new Error('expected getGame to reject');
			},
			(e: unknown) => e
		);
		expect(err).toMatchObject({ kind: 'http', status: 404, message: 'game not found' });
		expect(describeApiError(err)).toBe('game not found');
		expect(describeApiError(err)).not.toMatch(/restart the Go backend/);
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

	it('maps a JSON 503 to a busy message', async () => {
		vi.stubGlobal(
			'fetch',
			async () =>
				new Response(JSON.stringify({ error: 'server busy, try again' }), {
					status: 503,
					statusText: 'Service Unavailable',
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
			status: 503,
			message: BUSY_ERROR_MESSAGE
		});
		expect(describeApiError(err)).toBe(BUSY_ERROR_MESSAGE);
		expect(describeApiError(err)).not.toBe(NETWORK_ERROR_MESSAGE);
	});

	it('treats an empty Vite proxy 503 as unreachable', async () => {
		vi.stubGlobal(
			'fetch',
			async () => new Response('', { status: 503, statusText: 'Service Unavailable' })
		);
		await expect(startGame()).rejects.toMatchObject({
			kind: 'network',
			message: NETWORK_ERROR_MESSAGE
		});
	});

	it('waits Retry-After before retrying a busy 503', async () => {
		vi.useFakeTimers();
		let n = 0;
		vi.stubGlobal('fetch', async () => {
			n += 1;
			if (n === 1) {
				return new Response(JSON.stringify({ error: 'server busy, try again' }), {
					status: 503,
					statusText: 'Service Unavailable',
					headers: { 'Content-Type': 'application/json', 'Retry-After': '2' }
				});
			}
			return jsonResponse(200, { id: 'g1' });
		});
		const p = startGame();
		await vi.advanceTimersByTimeAsync(1999);
		expect(n).toBe(1);
		await vi.advanceTimersByTimeAsync(1);
		await expect(p).resolves.toMatchObject({ id: 'g1' });
		expect(n).toBe(2);
	});

	it('does not retry a second 503 immediately', async () => {
		vi.useFakeTimers();
		let n = 0;
		vi.stubGlobal('fetch', async () => {
			n += 1;
			return new Response(JSON.stringify({ error: 'server busy, try again' }), {
				status: 503,
				statusText: 'Service Unavailable',
				headers: { 'Content-Type': 'application/json', 'Retry-After': '2' }
			});
		});
		const p = startGame().then(
			() => {
				throw new Error('expected startGame to reject');
			},
			(e: unknown) => e
		);
		await vi.advanceTimersByTimeAsync(2000);
		const err = await p;
		expect(n).toBe(2);
		expect(err).toMatchObject({
			kind: 'http',
			status: 503,
			message: BUSY_ERROR_MESSAGE,
			retryAfterMs: 2000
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

const sampleAccount = { id: 'a1', handle: 'pip_ok', createdAt: '2026-12-18T12:00:00.000Z' };
const sampleProfile = {
	handle: 'pip_ok',
	joinedAt: '2026-12-18T12:00:00.000Z',
	avatarId: 'pip',
	online: { rating: null, leagueTier: null, gamesPlayed: 0 }
};

describe('auth and profile API', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
		vi.restoreAllMocks();
	});

	it('sends the session cookie on every request', async () => {
		let credentials: RequestCredentials | undefined;
		vi.stubGlobal('fetch', async (_url: string, init?: RequestInit) => {
			credentials = init?.credentials;
			return jsonResponse(200, { account: sampleAccount });
		});
		await fetchAuthMe();
		expect(credentials).toBe('include');
	});

	it('POSTs signup without empty email and unwraps account', async () => {
		const calls: { url: string; method?: string; body?: string }[] = [];
		vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
			calls.push({ url, method: init?.method, body: init?.body ? String(init.body) : undefined });
			return jsonResponse(201, { account: sampleAccount });
		});
		await expect(signUp({ handle: 'pip_ok', password: 'abcdefghij' })).resolves.toEqual(
			sampleAccount
		);
		await expect(
			signUp({ handle: 'pip_ok', password: 'abcdefghij', email: '  ' })
		).resolves.toEqual(sampleAccount);
		await expect(
			signUp({ handle: 'pip_ok', password: 'abcdefghij', email: 'a@b.c' })
		).resolves.toEqual(sampleAccount);
		expect(calls[0]).toEqual({
			url: '/api/auth/signup',
			method: 'POST',
			body: JSON.stringify({ handle: 'pip_ok', password: 'abcdefghij' })
		});
		expect(calls[1]?.body).toBe(JSON.stringify({ handle: 'pip_ok', password: 'abcdefghij' }));
		expect(calls[2]?.body).toBe(
			JSON.stringify({ handle: 'pip_ok', password: 'abcdefghij', email: 'a@b.c' })
		);
	});

	it('POSTs signin and signout, and GETs me', async () => {
		const calls: { url: string; method?: string }[] = [];
		vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
			calls.push({ url, method: init?.method });
			if (String(url).endsWith('/signout')) return new Response(null, { status: 204 });
			if (String(url).endsWith('/me')) return jsonResponse(200, { account: sampleAccount });
			return jsonResponse(200, { account: sampleAccount });
		});
		await expect(signIn({ handle: 'pip_ok', password: 'abcdefghij' })).resolves.toEqual(
			sampleAccount
		);
		await expect(signOut()).resolves.toBeUndefined();
		await expect(fetchAuthMe()).resolves.toEqual(sampleAccount);
		expect(calls.map((c) => `${c.method ?? 'GET'} ${c.url}`)).toEqual([
			'POST /api/auth/signin',
			'POST /api/auth/signout',
			'GET /api/auth/me'
		]);
	});

	it('treats 401 and 404 on /me as signed out', async () => {
		vi.stubGlobal('fetch', async () => jsonResponse(401, { error: 'unauthorized' }));
		await expect(fetchAuthMe()).resolves.toBeNull();
		vi.stubGlobal('fetch', async () => jsonResponse(404, { error: 'unknown route', code: 'route_not_found' }));
		await expect(fetchAuthMe()).resolves.toBeNull();
	});

	it('reads and patches the authenticated profile, and loads a public handle', async () => {
		const calls: { url: string; method?: string; body?: string }[] = [];
		vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
			calls.push({ url, method: init?.method, body: init?.body ? String(init.body) : undefined });
			return jsonResponse(200, sampleProfile);
		});
		await expect(fetchMyProfile()).resolves.toEqual(sampleProfile);
		await expect(updateMyProfile({ handle: 'new_ok', country: 'GB', avatarId: 'cube' })).resolves.toEqual(
			sampleProfile
		);
		await expect(fetchPublicProfile('pip_ok')).resolves.toEqual(sampleProfile);
		expect(calls).toEqual([
			{ url: '/api/profiles/me', method: undefined, body: undefined },
			{
				url: '/api/profiles/me',
				method: 'PATCH',
				body: JSON.stringify({ handle: 'new_ok', country: 'GB', avatarId: 'cube' })
			},
			{ url: '/api/profiles/pip_ok', method: undefined, body: undefined }
		]);
	});

	it('keeps a taken-handle 409 as the server message', async () => {
		vi.stubGlobal('fetch', async () => jsonResponse(409, { error: 'handle taken' }));
		const err = await signUp({ handle: 'taken', password: 'abcdefghij' }).then(
			() => {
				throw new Error('expected signUp to reject');
			},
			(e: unknown) => e
		);
		expect(err).toMatchObject({ kind: 'http', status: 409, message: 'handle taken' });
	});
});
