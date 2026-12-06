import { describe, expect, it, vi } from 'vitest';
import { ApiError, NETWORK_ERROR_MESSAGE } from './api';
import { encodeXGID, startingBoard } from './boardLogic';
import type { BlunderBank, BlunderCard } from './blunderBank';
import { newFsrsCard } from './fsrs';
import {
	afterQuizAnswer,
	applyGradeToQuizHud,
	fetchQuizBoard,
	fetchQuizNext,
	lastQuizChange,
	parseQuizGrade,
	parseQuizNext,
	cubeQuizAnswerBody,
	cubeQuizNextPath,
	cubeQuizPlayPrompt,
	fetchCubeQuizNext,
	parseCubeQuizNext,
	quizAnswerBody,
	quizHudCopy,
	quizMovesRequest,
	quizBoardEmptyStatus,
	quizEmptyCopy,
	quizLoadingCopy,
	quizNextPath,
	quizPlayPrompt,
	quizTagLabel,
	parseQuizSource,
	parseQuizTag,
	emptyQuizBankCopy,
	QUIZ_FAMILIES,
	QUIZ_LOADING,
	ratingForQuizGrade,
	rememberMineAnswer,
	scheduleMineCard,
	submitCubeQuizAnswer,
	submitQuizAnswer,
	type CubeQuizPosition,
	type QuizGrade,
	type QuizPosition
} from './quiz';

const position: QuizPosition = { xgid: 'XGID=abc', dice: [3, 1] };

function jsonResponse(status: number, body: unknown) {
	const text = body == null ? '' : JSON.stringify(body);
	return new Response(text, { status, headers: { 'Content-Type': 'application/json' } });
}

describe('quiz API', () => {
	it('asks for a known quiz source', () => {
		expect(quizNextPath()).toBe('/api/v1/quiz/next?source=ranked');
		expect(quizNextPath('mine')).toBe('/api/v1/quiz/next?source=mine');
		expect(quizNextPath('bot')).toBe('/api/v1/quiz/next?source=bot');
		expect(quizNextPath('mixed')).toBe('/api/v1/quiz/next?source=mixed');
		expect(quizNextPath('mine', { tag: 'HIT' })).toBe('/api/v1/quiz/next?source=mine&tag=HIT');
		expect(quizNextPath('bot', { tag: 'MAKE A POINT' })).toBe(
			'/api/v1/quiz/next?source=bot&tag=MAKE+A+POINT'
		);
		expect(quizNextPath('ranked', { tag: 'HIT' })).toBe('/api/v1/quiz/next?source=ranked');
		expect(quizNextPath('ranked', { family: 'holding' })).toBe(
			'/api/v1/quiz/next?source=ranked&family=holding'
		);
		expect(quizNextPath('ranked', { tier: 'core' })).toBe('/api/v1/quiz/next?source=ranked&tier=core');
		expect(quizNextPath('ranked', { tier: 'advanced' })).toBe(
			'/api/v1/quiz/next?source=ranked&tier=advanced'
		);
		expect(quizNextPath('ranked', { tier: 'core', family: 'holding' })).toBe(
			'/api/v1/quiz/next?source=ranked&tier=core&family=holding'
		);
		expect(quizNextPath('ranked', {})).toBe('/api/v1/quiz/next?source=ranked');
		expect(() => quizNextPath('tag')).toThrow(/want mine, bot, mixed, or ranked/);
		expect(() => quizNextPath('ranked', { tier: 'expert' })).toThrow(/want core or advanced/);
		expect(quizNextPath('ranked', 'core')).toBe('/api/v1/quiz/next?source=ranked&tier=core');
		expect(quizNextPath('ranked', 'advanced')).toBe('/api/v1/quiz/next?source=ranked&tier=advanced');
		expect(quizNextPath('ranked', '')).toBe('/api/v1/quiz/next?source=ranked');
		expect(() => quizNextPath('ranked', 'expert')).toThrow(/want core or advanced/);
		expect(quizNextPath('ranked', { family: 'opening' })).toBe(
			'/api/v1/quiz/next?source=ranked&family=opening'
		);
		expect(quizNextPath('ranked', { tier: 'core', family: 'opening' })).toBe(
			'/api/v1/quiz/next?source=ranked&tier=core&family=opening'
		);
		expect(() => quizNextPath('ranked', { family: 'theme' })).toThrow(
			/want holding, backgame, prime, blitz, race, or opening/
		);
		expect(QUIZ_FAMILIES).toEqual(['holding', 'backgame', 'prime', 'blitz', 'race', 'opening']);
		expect(emptyQuizBankCopy()).toMatch(/ranked quiz bank is empty/);
		expect(emptyQuizBankCopy('core')).toBe('No core positions in the ranked quiz bank.');
		expect(emptyQuizBankCopy('', 'holding')).toBe('No holding positions in the ranked quiz bank.');
		expect(emptyQuizBankCopy('advanced', 'prime')).toBe(
			'No advanced prime positions in the ranked quiz bank.'
		);
		expect(cubeQuizNextPath()).toBe('/api/v1/quiz/next?kind=cube');
	});

	it('reads a cube trainer position and hides the market', () => {
		const cube: CubeQuizPosition = {
			id: 4,
			xgid: 'XGID=abc',
			kind: 'cube',
			prompt: 'double'
		};
		expect(parseCubeQuizNext(200, cube)).toEqual({ kind: 'position', position: cube });
		expect(parseCubeQuizNext(204, null)).toEqual({ kind: 'empty' });
		expect(cubeQuizPlayPrompt(cube)).toBe('Double or no double');
		expect(cubeQuizPlayPrompt({ ...cube, prompt: 'take' })).toBe('Take or drop');
		expect(cubeQuizAnswerBody(cube, 'double')).toEqual({
			id: 4,
			xgid: 'XGID=abc',
			action: 'double'
		});
		expect(() =>
			parseCubeQuizNext(200, { ...cube, noDouble: 0.5, action: 'double-take' })
		).toThrow(/position/);
		expect(() => parseCubeQuizNext(200, { xgid: 'XGID=abc', dice: [3, 1] })).toThrow(/position/);
	});

	it('reads a position and treats 204 as an empty ranked bank', () => {
		expect(parseQuizNext(200, { xgid: 'XGID=abc', dice: [3, 1] })).toEqual({
			kind: 'position',
			position
		});
		expect(parseQuizNext(204, null)).toEqual({ kind: 'empty' });
		expect(() =>
			parseQuizNext(400, { error: 'invalid source "tag": want mine, bot, mixed, or ranked' })
		).toThrow(/want mine, bot, mixed, or ranked/);
		expect(() => parseQuizNext(200, { xgid: 'XGID=abc', dice: [0, 1] })).toThrow(/position/);
	});

	it('posts the played turn and reads the grade', () => {
		const plays = [
			{ from: 13, to: 10 },
			{ from: 24, to: 23 }
		];
		expect(quizAnswerBody(position, plays)).toEqual({
			xgid: 'XGID=abc',
			dice: [3, 1],
			plays
		});
		expect(parseQuizGrade({ rank: 4, loss: 0.042, grade: 'error', best: '8/5 6/5' })).toEqual({
			rank: 4,
			loss: 0.042,
			grade: 'error',
			best: '8/5 6/5'
		});
		expect(
			parseQuizGrade({ rank: 1, loss: 0, grade: 'top', best: '8/5 6/5', rating: 1516, ratingChange: 16 })
		).toMatchObject({ rating: 1516, ratingChange: 16 });
		expect(() => parseQuizGrade({ rank: 0, loss: 0, grade: 'top', best: '' })).toThrow(/grade/);
	});

	it('fetches the next ranked position and submits the answer on the quiz routes', async () => {
		const ranked = { ...position, id: 7 };
		const calls: { url: string; method: string; body?: unknown }[] = [];
		const fetchFn = vi.fn(async (url: string, init?: RequestInit) => {
			calls.push({
				url,
				method: init?.method ?? 'GET',
				body: init?.body ? JSON.parse(String(init.body)) : undefined
			});
			if (url.includes('/api/v1/quiz/next?')) {
				return jsonResponse(200, ranked);
			}
			return jsonResponse(200, { rank: 1, loss: 0, grade: 'top', best: '8/5 6/5' });
		});

		await expect(fetchQuizNext(fetchFn, { tier: 'core' })).resolves.toEqual({
			kind: 'position',
			position: ranked
		});
		await expect(fetchQuizNext(fetchFn, { source: 'bot', tag: 'HIT' })).resolves.toEqual({
			kind: 'position',
			position: ranked
		});
		await expect(submitQuizAnswer(ranked, [{ from: 8, to: 5 }], fetchFn)).resolves.toMatchObject({
			rank: 1,
			grade: 'top'
		});
		expect(calls.map((call) => `${call.method} ${call.url}`)).toEqual([
			'GET /api/v1/quiz/next?source=ranked&tier=core',
			'GET /api/v1/quiz/next?source=bot&tag=HIT',
			'POST /api/v1/quiz/answer'
		]);
		expect(calls[2].body).toEqual({
			id: 7,
			xgid: 'XGID=abc',
			dice: [3, 1],
			plays: [{ from: 8, to: 5 }]
		});
	});

	it('fetches a cube trainer position and submits no-double or double', async () => {
		const cube: CubeQuizPosition = {
			id: 4,
			xgid: 'XGID=abc',
			kind: 'cube',
			prompt: 'double'
		};
		const calls: { url: string; method: string; body?: unknown }[] = [];
		const fetchFn = vi.fn(async (url: string, init?: RequestInit) => {
			calls.push({
				url,
				method: init?.method ?? 'GET',
				body: init?.body ? JSON.parse(String(init.body)) : undefined
			});
			if (url.endsWith('/api/v1/quiz/next?kind=cube')) {
				return jsonResponse(200, cube);
			}
			return jsonResponse(200, { rank: 1, loss: 0, grade: 'top', best: 'double' });
		});

		await expect(fetchCubeQuizNext(fetchFn)).resolves.toEqual({ kind: 'position', position: cube });
		await expect(submitCubeQuizAnswer(cube, 'double', fetchFn)).resolves.toMatchObject({
			rank: 1,
			best: 'double'
		});
		expect(calls.map((call) => `${call.method} ${call.url}`)).toEqual([
			'GET /api/v1/quiz/next?kind=cube',
			'POST /api/v1/quiz/answer'
		]);
		expect(calls[1].body).toEqual({ id: 4, xgid: 'XGID=abc', action: 'double' });
	});

	it('asks ranked next for a position pack', async () => {
		const ranked = { ...position, id: 7 };
		const fetchFn = vi.fn(async (url: string) => {
			if (url.endsWith('/api/v1/quiz/next?source=ranked&family=holding')) {
				return jsonResponse(200, ranked);
			}
			return jsonResponse(204, null);
		});
		await expect(fetchQuizNext(fetchFn, { family: 'holding' })).resolves.toEqual({
			kind: 'position',
			position: ranked
		});
		expect(fetchFn).toHaveBeenCalledWith(
			'/api/v1/quiz/next?source=ranked&family=holding',
			expect.objectContaining({ headers: { 'Content-Type': 'application/json' } })
		);
	});

	it('treats 204 as no miss and surfaces the server error', async () => {
		await expect(fetchQuizNext(async () => new Response(null, { status: 204 }))).resolves.toEqual({
			kind: 'empty'
		});
		const clientErr = await fetchQuizNext(async () =>
			jsonResponse(400, { error: 'invalid source "tag": want mine, bot, mixed, or ranked' })
		).then(
			() => {
				throw new Error('expected fetchQuizNext to reject');
			},
			(e: unknown) => e
		);
		expect(clientErr).toBeInstanceOf(ApiError);
		expect(clientErr).toMatchObject({
			kind: 'http',
			status: 400,
			message: 'invalid source "tag": want mine, bot, mixed, or ranked'
		});
	});

	it('asks /quiz/next with the requested source', async () => {
		const fetchFn = vi.fn(async (url: string) => {
			expect(url).toBe('/api/v1/quiz/next?source=mine');
			return jsonResponse(200, position);
		});
		await expect(fetchQuizNext(fetchFn, 'mine')).resolves.toEqual({ kind: 'position', position });
	});

	it('classifies a dropped quiz fetch as a network error', async () => {
		await expect(
			fetchQuizNext(async () => {
				throw new TypeError('Failed to fetch');
			})
		).rejects.toMatchObject({ kind: 'network', message: NETWORK_ERROR_MESSAGE });
	});

	it('treats an empty proxy 502 as unreachable', async () => {
		await expect(fetchQuizNext(async () => new Response('', { status: 502, statusText: 'Bad Gateway' }))).rejects.toMatchObject(
			{
				kind: 'network',
				message: NETWORK_ERROR_MESSAGE
			}
		);
	});

	it('loads legal moves with the quiz dice, not the dice baked into the XGID', async () => {
		const points = Array<number>(25).fill(0);
		points[6] = 1;
		const fetchFn = vi.fn(async (url: string, init?: RequestInit) => {
			if (url.endsWith('/api/v1/position/parse')) {
				return jsonResponse(200, {
					position: { points, barWhite: 0, barBlack: 0, offWhite: 0, offBlack: 0, turn: 'white', dice: [6, 6] }
				});
			}
			return jsonResponse(200, { legalMoves: [{ plays: [{ from: 6, to: 3 }] }] });
		});
		const loaded = await fetchQuizBoard({ xgid: 'XGID=opening', dice: [3, 1] }, fetchFn);
		expect(loaded.legalMoves).toEqual([{ plays: [{ from: 6, to: 3 }] }]);
		const movesCall = fetchFn.mock.calls[1];
		expect(String(movesCall[0])).toBe('/api/v1/moves');
		expect(JSON.parse(String(movesCall[1]?.body))).toEqual(
			quizMovesRequest(
				{ points, barWhite: 0, barBlack: 0, offWhite: 0, offBlack: 0, turn: 'white' },
				[3, 1]
			)
		);
	});
});

describe('ranked quiz chrome', () => {
	it('asks for the best play instead of a missed drill card', () => {
		expect(quizPlayPrompt(position)).toBe('Find the best play · 3–1');
		expect(quizPlayPrompt({ xgid: 'XGID=abc', dice: [6, 5] })).toBe('Find the best play · 6–5');
		expect(QUIZ_LOADING).toBe('Loading a ranked position…');
		expect(`${quizPlayPrompt(position)} ${QUIZ_LOADING}`).not.toMatch(/missed/i);
		expect(quizNextPath()).toBe('/api/v1/quiz/next?source=ranked');
		expect(quizNextPath('ranked', { tier: 'advanced' })).toBe(
			'/api/v1/quiz/next?source=ranked&tier=advanced'
		);
		expect(quizNextPath('ranked', 'advanced')).toBe('/api/v1/quiz/next?source=ranked&tier=advanced');
		expect(quizNextPath('ranked', { tier: 'core', family: 'holding' })).toBe(
			'/api/v1/quiz/next?source=ranked&tier=core&family=holding'
		);
		expect(quizEmptyCopy('ranked', '', 'advanced', 'prime')).toBe(
			'No advanced prime positions in the ranked quiz bank.'
		);
	});

	it('maps source and tag onto the existing chrome copy', () => {
		expect(parseQuizSource('bot')).toBe('bot');
		expect(parseQuizSource('tag')).toBe('ranked');
		expect(parseQuizTag('HIT')).toBe('HIT');
		expect(parseQuizTag('tag')).toBe('');
		expect(quizTagLabel('MAKE A POINT')).toBe('Make A Point');
		expect(quizEmptyCopy('ranked')).toBe(
			'The ranked quiz bank is empty. Curated positions will appear here once the bank is populated.'
		);
		expect(quizEmptyCopy('ranked', '', 'core')).toBe('No core positions in the ranked quiz bank.');
		expect(quizEmptyCopy('mine')).toBe('No saved decisions yet. Play a bot and miss a move, then come back.');
		expect(quizEmptyCopy('bot', 'HIT')).toBe('No saved bot decisions tagged Hit yet. Play a bot, then come back.');
		expect(quizEmptyCopy('mixed', 'PRIME')).toBe(
			'No saved decisions tagged Prime yet. Play a bot, then come back.'
		);
		expect(quizLoadingCopy('mine')).toBe('Loading one of your misses…');
		expect(quizLoadingCopy('bot')).toBe('Loading a bot position…');
		expect(quizLoadingCopy('mixed')).toBe('Loading a saved position…');
		expect(quizBoardEmptyStatus('ranked')).toBe('No ranked positions stored');
		expect(quizBoardEmptyStatus('bot')).toBe('No bot decisions stored');
		expect(quizBoardEmptyStatus('mine')).toBe('No saved decisions stored');
	});

	it('shows the live rating in the HUD and the last change after an answer', () => {
		expect(quizHudCopy(null, null)).toEqual({ primary: 'Quiz rating', secondary: '—' });
		expect(quizHudCopy(1500, null)).toEqual({ primary: 'Quiz rating', secondary: '1500.0' });
		expect(quizHudCopy(1516.4, 16.4)).toEqual({ primary: 'Quiz rating', secondary: '1516.4 · +16.4' });
		expect(quizHudCopy(1482, -18)).toEqual({ primary: 'Quiz rating', secondary: '1482.0 · -18.0' });
		expect(lastQuizChange([])).toBeNull();
		expect(
			lastQuizChange([
				{ ratingBefore: 1500, ratingAfter: 1510 },
				{ ratingBefore: 1510, ratingAfter: 1494.5 }
			])
		).toBe(-15.5);
		expect(applyGradeToQuizHud({ rating: 1500, lastChange: null }, { rank: 1, loss: 0, grade: 'top', best: '8/5' })).toEqual({
			rating: 1500,
			lastChange: null
		});
		expect(
			applyGradeToQuizHud(
				{ rating: 1500, lastChange: null },
				{ rank: 1, loss: 0, grade: 'top', best: '8/5', rating: 1516, ratingChange: 16 }
			)
		).toEqual({ rating: 1516, lastChange: 16 });
	});
});

describe('mine card schedule', () => {
	const grade: QuizGrade = { rank: 1, loss: 0, grade: 'top', best: '8/5 6/5' };

	function card(id: string, reps = 0): BlunderCard {
		return {
			id,
			board: startingBoard(),
			dice: [3, 1],
			best: [{ from: 8, to: 5 }],
			played: [{ from: 13, to: 10 }],
			lossMilli: 40,
			candidates: [],
			tags: [],
			gameId: 'g1',
			eventIndex: 0,
			fsrs: { ...newFsrsCard(1_000), reps },
			reviews: []
		};
	}

	it('maps a server grade onto the drill ratings', () => {
		const graded = (rank: number, loss: number, label: string): QuizGrade => ({
			rank,
			loss,
			grade: label,
			best: '8/5 6/5'
		});
		expect(ratingForQuizGrade(graded(1, 0, 'top'), 0, 40)).toBe(3);
		expect(ratingForQuizGrade(graded(1, 0, 'top'), 2, 40)).toBe(4);
		expect(ratingForQuizGrade(graded(2, 0.015, 'good'), 1, 40)).toBe(2);
		expect(ratingForQuizGrade(graded(3, 0.03, 'doubtful'), 1, 80)).toBe(2);
		expect(ratingForQuizGrade(graded(4, 0.09, 'blunder'), 3, 40)).toBe(1);
	});

	it('reviews the matching miss and leaves every other card alone', () => {
		const mine = card('mine', 2);
		const other = card('other');
		other.dice = [6, 5];
		const bank: BlunderBank = { version: 1, cards: [mine, other], harvested: [] };
		const xgid = encodeXGID(mine.board, 'white', mine.dice);
		const next = scheduleMineCard(bank, { xgid, dice: mine.dice }, grade, 5_000);
		expect(next.cards[0].fsrs.reps).toBe(3);
		expect(next.cards[0].fsrs.state).toBe('review');
		expect(next.cards[0].reviews).toEqual([{ at: 5_000, rating: 4, lossMilli: 0 }]);
		expect(next.cards[1]).toBe(other);
		expect(scheduleMineCard(bank, { xgid: 'XGID=nope', dice: [3, 1] }, grade, 5_000)).toBe(bank);
	});

	it('writes the matching card only for the mine source', () => {
		const mine = card('mine', 2);
		const bank: BlunderBank = { version: 1, cards: [mine], harvested: [] };
		const xgid = encodeXGID(mine.board, 'white', mine.dice);
		const store = new Map<string, string>([['pip-blunder-bank-v1', JSON.stringify(bank)]]);
		vi.stubGlobal('localStorage', {
			getItem: (key: string) => store.get(key) ?? null,
			setItem: (key: string, value: string) => {
				store.set(key, value);
			}
		});
		try {
			afterQuizAnswer('ranked', { xgid, dice: mine.dice }, grade, 5_000);
			expect(JSON.parse(store.get('pip-blunder-bank-v1')!).cards[0].fsrs.reps).toBe(2);
			afterQuizAnswer('mine', { xgid, dice: mine.dice }, grade, 5_000);
			expect(JSON.parse(store.get('pip-blunder-bank-v1')!).cards[0].fsrs.reps).toBe(3);
			rememberMineAnswer({ xgid: 'XGID=nope', dice: [3, 1] }, grade, 6_000);
			expect(JSON.parse(store.get('pip-blunder-bank-v1')!).cards[0].reviews.at(-1)).toEqual({
				at: 5_000,
				rating: 4,
				lossMilli: 0
			});
		} finally {
			vi.unstubAllGlobals();
		}
	});
});
