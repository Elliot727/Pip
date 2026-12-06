import { describe, expect, it, vi } from 'vitest';
import { ApiError, NETWORK_ERROR_MESSAGE } from './api';
import {
	CUBE_QUIZ_ACTIONS,
	CUBE_QUIZ_LOADING,
	cubeActionLabel,
	cubeBoardFromParse,
	cubeQuizActions,
	cubeQuizAnswerBody,
	cubeQuizBanner,
	cubeQuizNextPath,
	cubeQuizPrompt,
	fetchCubeQuizNext,
	isCubeQuizAction,
	parseCubeQuizNext,
	submitCubeQuizAnswer
} from './cubeQuiz';

const offer = { xgid: 'XGID=offer', role: 'offer' as const };
const respond = { id: 4, xgid: 'XGID=respond', role: 'respond' as const };

function jsonResponse(status: number, body: unknown) {
	const text = body == null ? '' : JSON.stringify(body);
	return new Response(text, { status, headers: { 'Content-Type': 'application/json' } });
}

describe('cube quiz API shape', () => {
	it('asks GET /quiz/next?kind=cube', () => {
		expect(cubeQuizNextPath()).toBe('/api/v1/quiz/next?kind=cube');
	});

	it('hides the cube market on next', () => {
		expect(parseCubeQuizNext(204, { action: 'double', noDouble: 0.4 })).toEqual({ kind: 'empty' });
		expect(
			parseCubeQuizNext(200, {
				id: 3,
				xgid: 'XGID=hidden',
				role: 'offer',
				noDouble: 0.51,
				doubleTake: 0.4,
				doublePass: 1,
				action: 'double'
			})
		).toEqual({ kind: 'position', position: { id: 3, xgid: 'XGID=hidden', role: 'offer' } });
	});

	it('maps PIP-115 prompt take to respond', () => {
		expect(
			parseCubeQuizNext(200, {
				id: 9,
				xgid: 'XGID=take',
				kind: 'cube',
				prompt: 'take'
			})
		).toEqual({
			kind: 'position',
			position: { id: 9, xgid: 'XGID=take', role: 'respond' }
		});
		expect(cubeQuizActions('respond')).toEqual(['take', 'drop']);
		expect(
			parseCubeQuizNext(200, {
				id: 8,
				xgid: 'XGID=double',
				kind: 'cube',
				prompt: 'double'
			})
		).toEqual({
			kind: 'position',
			position: { id: 8, xgid: 'XGID=double', role: 'offer' }
		});
	});

	it('reads offer vs respond without requiring dice', () => {
		expect(parseCubeQuizNext(200, { xgid: 'XGID=a', role: 'respond' })).toEqual({
			kind: 'position',
			position: { xgid: 'XGID=a', role: 'respond' }
		});
		expect(parseCubeQuizNext(200, { xgid: 'XGID=b', pendingDouble: 'black' })).toEqual({
			kind: 'position',
			position: { xgid: 'XGID=b', role: 'respond', pendingDouble: 'black' }
		});
		expect(parseCubeQuizNext(200, { xgid: 'XGID=c' })).toEqual({
			kind: 'position',
			position: { xgid: 'XGID=c', role: 'offer' }
		});
		expect(() => parseCubeQuizNext(200, { role: 'offer' })).toThrow(/cube quiz position/);
	});

	it('posts only no-double, double, take, or drop', () => {
		expect(CUBE_QUIZ_ACTIONS).toEqual(['no-double', 'double', 'take', 'drop']);
		expect(isCubeQuizAction('beaver')).toBe(false);
		expect(cubeQuizActions('offer')).toEqual(['no-double', 'double']);
		expect(cubeQuizActions('respond')).toEqual(['take', 'drop']);
		expect(cubeQuizAnswerBody(offer, 'double')).toEqual({ xgid: 'XGID=offer', action: 'double' });
		expect(cubeQuizAnswerBody(respond, 'take')).toEqual({
			id: 4,
			xgid: 'XGID=respond',
			action: 'take'
		});
		expect(() => cubeQuizAnswerBody(offer, 'take')).toThrow(/offer/);
		expect(() => cubeQuizAnswerBody(respond, 'double')).toThrow(/respond/);
	});
});

describe('cube quiz chrome copy', () => {
	it('asks double/no-double or take/drop, then reveals the grade', () => {
		expect(cubeQuizPrompt('offer')).toBe('Double or no-double?');
		expect(cubeQuizPrompt('respond')).toBe('Take or drop?');
		expect(cubeActionLabel('no-double')).toBe('No-double');
		expect(cubeActionLabel('double')).toBe('Double');
		expect(CUBE_QUIZ_LOADING).toBe('Loading a cube position…');
		expect(cubeQuizBanner({ rank: 1, loss: 0, grade: 'top', best: 'double' })).toBe(
			'Correct · top · rank 1 · Best: double'
		);
		expect(cubeQuizBanner({ rank: 2, loss: 0.042, grade: 'error', best: 'take' })).toBe(
			'error · loss 0.042 · rank 2 · Best: take'
		);
	});
});

describe('cube quiz fetches', () => {
	it('loads next and grades an action on the quiz routes', async () => {
		const calls: { url: string; method: string; body?: unknown }[] = [];
		const fetchFn = vi.fn(async (url: string, init?: RequestInit) => {
			calls.push({
				url,
				method: init?.method ?? 'GET',
				body: init?.body ? JSON.parse(String(init.body)) : undefined
			});
			if (String(url).endsWith('/api/v1/quiz/next?kind=cube')) {
				return jsonResponse(200, { id: 8, xgid: 'XGID=offer', role: 'offer' });
			}
			return jsonResponse(200, { rank: 1, loss: 0, grade: 'top', best: 'no-double' });
		});
		await expect(fetchCubeQuizNext(fetchFn)).resolves.toEqual({
			kind: 'position',
			position: { id: 8, xgid: 'XGID=offer', role: 'offer' }
		});
		await expect(submitCubeQuizAnswer(offer, 'no-double', fetchFn)).resolves.toMatchObject({
			rank: 1,
			best: 'no-double'
		});
		expect(calls.map((call) => `${call.method} ${call.url}`)).toEqual([
			'GET /api/v1/quiz/next?kind=cube',
			'POST /api/v1/quiz/answer'
		]);
		expect(calls[1].body).toEqual({ xgid: 'XGID=offer', action: 'no-double' });
	});

	it('treats 204 as an empty bank and a dropped fetch as a network error', async () => {
		await expect(fetchCubeQuizNext(async () => new Response(null, { status: 204 }))).resolves.toEqual({
			kind: 'empty'
		});
		await expect(
			fetchCubeQuizNext(async () => {
				throw new TypeError('Failed to fetch');
			})
		).rejects.toMatchObject({ kind: 'network', message: NETWORK_ERROR_MESSAGE });
		const err = await fetchCubeQuizNext(async () =>
			jsonResponse(400, { error: 'invalid kind' })
		).then(
			() => {
				throw new Error('expected fetchCubeQuizNext to reject');
			},
			(e: unknown) => e
		);
		expect(err).toBeInstanceOf(ApiError);
		expect(err).toMatchObject({ kind: 'http', status: 400, message: 'invalid kind' });
	});
});

describe('cube quiz board', () => {
	it('marks a pending double when the role is respond', () => {
		const points = Array<number>(25).fill(0);
		points[24] = 2;
		const parsed = {
			points,
			barWhite: 0,
			barBlack: 0,
			offWhite: 0,
			offBlack: 0,
			turn: 'white',
			dice: [0, 0] as [number, number],
			cubeValue: 2,
			cubeOwner: 'black'
		};
		expect(cubeBoardFromParse(respond, parsed)).toMatchObject({
			turn: 'white',
			cubeValue: 2,
			cubeOwner: 'black',
			pendingDouble: 'white'
		});
		const takeNext = parseCubeQuizNext(200, {
			id: 9,
			xgid: 'XGID=take',
			kind: 'cube',
			prompt: 'take'
		});
		if (takeNext.kind !== 'position') throw new Error('expected take position');
		expect(cubeBoardFromParse(takeNext.position, parsed).pendingDouble).toBe('white');
		expect(cubeBoardFromParse(offer, { ...parsed, cubeValue: 0, cubeOwner: undefined })).toMatchObject({
			cubeValue: 1,
			cubeOwner: 'centre',
			pendingDouble: ''
		});
	});
});
