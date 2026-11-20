import { describe, expect, it, vi } from 'vitest';
import { encodeXGID, startingBoard } from './boardLogic';
import type { BlunderBank, BlunderCard } from './blunderBank';
import { newFsrsCard } from './fsrs';
import {
	fetchQuizBoard,
	fetchQuizNext,
	parseQuizGrade,
	parseQuizNext,
	quizAnswerBody,
	quizMovesRequest,
	quizNextPath,
	ratingForQuizGrade,
	scheduleMineCard,
	submitQuizAnswer,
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
		expect(() => quizNextPath('tag')).toThrow(/want mine, bot, mixed, or ranked/);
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
			if (url.endsWith('/api/v1/quiz/next?source=ranked')) {
				return jsonResponse(200, ranked);
			}
			return jsonResponse(200, { rank: 1, loss: 0, grade: 'top', best: '8/5 6/5' });
		});

		await expect(fetchQuizNext(fetchFn)).resolves.toEqual({ kind: 'position', position: ranked });
		await expect(submitQuizAnswer(ranked, [{ from: 8, to: 5 }], fetchFn)).resolves.toMatchObject({
			rank: 1,
			grade: 'top'
		});
		expect(calls.map((call) => `${call.method} ${call.url}`)).toEqual([
			'GET /api/v1/quiz/next?source=ranked',
			'POST /api/v1/quiz/answer'
		]);
		expect(calls[1].body).toEqual({
			id: 7,
			xgid: 'XGID=abc',
			dice: [3, 1],
			plays: [{ from: 8, to: 5 }]
		});
	});

	it('treats 204 as no miss and surfaces the server error', async () => {
		await expect(fetchQuizNext(async () => new Response(null, { status: 204 }))).resolves.toEqual({
			kind: 'empty'
		});
		await expect(
			fetchQuizNext(async () =>
				jsonResponse(400, { error: 'invalid source "tag": want mine, bot, mixed, or ranked' })
			)
		).rejects.toThrow(/want mine, bot, mixed, or ranked/);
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
});
