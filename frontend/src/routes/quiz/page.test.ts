import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { NETWORK_ERROR_MESSAGE } from '$lib/api';
import { encodeXGID, startingBoard } from '$lib/boardLogic';
import { loadBank, saveBank, type BlunderCard } from '$lib/blunderBank';
import { newFsrsCard } from '$lib/fsrs';
import { packEmptyMessage } from '$lib/packs';
import {
	emptyQuizBankCopy,
	quizEmptyCopy,
	quizNextPath,
	quizPlayPrompt,
	QUIZ_LOADING,
	type QuizPosition
} from '$lib/quiz';
import QuizPage from './+page.svelte';

const position: QuizPosition = { id: 7, xgid: 'XGID=opening-quiz', dice: [3, 1] };

function jsonResponse(status: number, body: unknown) {
	if (status === 204 || body == null) return new Response(null, { status });
	return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
}

function expectText(text: string) {
	expect(screen.getAllByText(text).length).toBeGreaterThan(0);
}

function parseBody() {
	const board = startingBoard();
	return {
		position: {
			points: board.points,
			barWhite: board.barWhite,
			barBlack: board.barBlack,
			offWhite: board.offWhite,
			offBlack: board.offBlack,
			turn: 'white'
		}
	};
}

const gradeBody = {
	rank: 1,
	loss: 0,
	grade: 'top',
	best: '8/5',
	rating: 1516,
	ratingChange: 16
};

function mockFetch(opts?: { next?: (url: string) => Response | Promise<Response> }) {
	return vi.fn(async (input: RequestInfo | URL) => {
		const url = String(input);
		if (url.includes('/api/v1/quiz/rating')) {
			return jsonResponse(200, { rating: 1500, attempts: [] });
		}
		if (url.includes('/api/v1/quiz/next')) {
			if (opts?.next) return opts.next(url);
			return jsonResponse(200, position);
		}
		if (url.includes('/api/v1/position/parse')) {
			return jsonResponse(200, parseBody());
		}
		if (url.includes('/api/v1/moves')) {
			return jsonResponse(200, { legalMoves: [{ plays: [{ from: 8, to: 5 }] }] });
		}
		if (url.includes('/api/v1/quiz/answer')) {
			return jsonResponse(200, gradeBody);
		}
		if (url.includes('/api/v1/analyze')) {
			return jsonResponse(200, { equityType: 'cubeless', candidates: [], bestIndex: 0 });
		}
		return jsonResponse(404, { error: `unmocked ${url}` });
	});
}

function nextUrls(fetchMock: ReturnType<typeof mockFetch>): string[] {
	return fetchMock.mock.calls.map((call) => String(call[0])).filter((url) => url.includes('/api/v1/quiz/next'));
}

async function renderLoaded(fetchMock = mockFetch()) {
	vi.stubGlobal('fetch', fetchMock);
	const view = render(QuizPage);
	await waitFor(() => {
		expect(screen.getByText(quizPlayPrompt(position))).toBeTruthy();
	});
	return view;
}

function mineCard(reps = 2): BlunderCard {
	return {
		id: 'mine',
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

describe('quiz page', () => {
	beforeEach(() => {
		localStorage.clear();
	});

	afterEach(() => {
		cleanup();
		vi.unstubAllGlobals();
		vi.useRealTimers();
	});

	it('shows the loading copy then a ranked position', async () => {
		let release!: (value: Response) => void;
		const blocked = new Promise<Response>((resolve) => {
			release = resolve;
		});
		const fetchMock = mockFetch({ next: () => blocked });
		vi.stubGlobal('fetch', fetchMock);

		render(QuizPage);
		expectText(QUIZ_LOADING);

		release(jsonResponse(200, position));
		await waitFor(() => {
			expectText(quizPlayPrompt(position));
		});
		expect(screen.getByLabelText(/Point 8,/)).toBeTruthy();
		expect(nextUrls(fetchMock)[0]).toContain(quizNextPath());
	});

	it('shows empty-bank copy when quiz/next returns 204', async () => {
		const fetchMock = mockFetch({ next: () => jsonResponse(204, null) });
		vi.stubGlobal('fetch', fetchMock);

		render(QuizPage);
		await waitFor(() => {
			expectText(quizEmptyCopy('ranked'));
		});
		expectText(emptyQuizBankCopy());
		expect(screen.getByLabelText('Next quiz')).toBeTruthy();
	});

	it('shows a network error and retries the next position', async () => {
		let fail = true;
		const fetchMock = mockFetch({
			next: () => {
				if (fail) throw new TypeError('Failed to fetch');
				return jsonResponse(200, position);
			}
		});
		vi.stubGlobal('fetch', fetchMock);

		render(QuizPage);
		await waitFor(() => {
			expectText(NETWORK_ERROR_MESSAGE);
		});
		fail = false;
		await fireEvent.click(screen.getAllByRole('button', { name: 'Retry quiz' })[0]);
		await waitFor(() => {
			expectText(quizPlayPrompt(position));
		});
	});

	it('grades a play, updates the HUD, and Next loads another position', async () => {
		let nextCount = 0;
		const second: QuizPosition = { id: 8, xgid: 'XGID=second', dice: [6, 5] };
		const fetchMock = mockFetch({
			next: () => {
				nextCount += 1;
				return jsonResponse(200, nextCount === 1 ? position : second);
			}
		});
		await renderLoaded(fetchMock);

		expect(screen.getByText('1500.0')).toBeTruthy();
		expect(
			fetchMock.mock.calls.some((call) => String(call[0]).includes('/api/v1/quiz/rating?limit=1'))
		).toBe(true);
		await fireEvent.click(screen.getByLabelText(/Point 8,/));
		await fireEvent.click(screen.getByLabelText(/Point 5,/));
		await waitFor(() => {
			expect(screen.getByText(/Correct · top · rank 1 · Best: 8\/5/)).toBeTruthy();
		});
		expect(screen.getByText('1516.0 · +16.0')).toBeTruthy();
		expect(
			fetchMock.mock.calls.some((call) => String(call[0]).includes('/api/v1/quiz/answer'))
		).toBe(true);

		await fireEvent.click(screen.getByRole('button', { name: 'Next quiz' }));
		await waitFor(() => {
			expect(screen.getByText(quizPlayPrompt(second))).toBeTruthy();
		});
		expect(nextCount).toBe(2);
	});

	it('persists the pack and requests quiz/next with that family', async () => {
		const fetchMock = mockFetch({
			next: (url) => {
				if (url.includes('family=holding')) return jsonResponse(204, null);
				return jsonResponse(200, position);
			}
		});
		await renderLoaded(fetchMock);

		await fireEvent.click(screen.getByRole('button', { name: /All packs/ }));
		const holding = screen.getAllByRole('option').find((el) => el.textContent?.includes('Holding'));
		expect(holding).toBeTruthy();
		await fireEvent.click(holding!);

		await waitFor(() => {
			expectText(packEmptyMessage('holding'));
		});
		expect(localStorage.getItem('pip-quiz-pack-v1')).toBe('holding');
		expect(nextUrls(fetchMock).some((url) => url.includes(quizNextPath('ranked', { family: 'holding' })))).toBe(
			true
		);
	});

	it('requests quiz/next with the chosen tier', async () => {
		const fetchMock = mockFetch({
			next: (url) => {
				if (url.includes('tier=core')) return jsonResponse(204, null);
				return jsonResponse(200, position);
			}
		});
		await renderLoaded(fetchMock);

		await fireEvent.change(screen.getByRole('combobox', { name: 'Quiz difficulty' }), {
			target: { value: 'core' }
		});
		await waitFor(() => {
			expectText(emptyQuizBankCopy('core'));
		});
		expect(nextUrls(fetchMock).some((url) => url.includes(quizNextPath('ranked', { tier: 'core' })))).toBe(
			true
		);
	});

	it('switches ranked/mine/bot/mixed through quizNextPath and persists source and tag', async () => {
		const fetchMock = mockFetch();
		await renderLoaded(fetchMock);

		const source = screen.getByRole('combobox', { name: 'Quiz source' });
		for (const value of ['mine', 'bot', 'mixed', 'ranked'] as const) {
			await fireEvent.change(source, { target: { value } });
			await waitFor(() => {
				expect(nextUrls(fetchMock).some((url) => url.includes(quizNextPath(value)))).toBe(true);
			});
			expect(localStorage.getItem('pip-quiz-source-v1')).toBe(value);
		}

		await fireEvent.change(source, { target: { value: 'mine' } });
		await waitFor(() => {
			expect((screen.getByRole('combobox', { name: 'Skill tag' }) as HTMLSelectElement).disabled).toBe(
				false
			);
		});
		await fireEvent.change(screen.getByRole('combobox', { name: 'Skill tag' }), {
			target: { value: 'ESCAPE' }
		});
		expect(localStorage.getItem('pip-quiz-tag-v1')).toBe('ESCAPE');
		await waitFor(() => {
			expect(
				nextUrls(fetchMock).some((url) => url.includes(quizNextPath('mine', { tag: 'ESCAPE' })))
			).toBe(true);
		});
	});

	it('updates the local FSRS card after a mine answer', async () => {
		const card = mineCard(2);
		const xgid = encodeXGID(card.board, 'white', card.dice);
		saveBank({ version: 1, cards: [card], harvested: [] });
		localStorage.setItem('pip-quiz-source-v1', 'mine');
		const minePosition: QuizPosition = { id: 9, xgid, dice: [3, 1] };
		const fetchMock = mockFetch({ next: () => jsonResponse(200, minePosition) });
		vi.stubGlobal('fetch', fetchMock);

		render(QuizPage);
		await waitFor(() => {
			expect(screen.getByText(quizPlayPrompt(minePosition))).toBeTruthy();
		});
		expect(nextUrls(fetchMock)[0]).toContain(quizNextPath('mine'));

		await fireEvent.click(screen.getByLabelText(/Point 8,/));
		await fireEvent.click(screen.getByLabelText(/Point 5,/));
		await waitFor(() => {
			expect(screen.getByText(/Correct · top/)).toBeTruthy();
		});

		const updated = loadBank().cards[0];
		expect(updated.fsrs.reps).toBe(3);
		expect(updated.reviews).toHaveLength(1);
	});
});
