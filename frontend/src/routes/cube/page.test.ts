import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { NETWORK_ERROR_MESSAGE } from '$lib/api';
import { startingBoard } from '$lib/boardLogic';
import {
	CUBE_QUIZ_ACTIONS,
	CUBE_QUIZ_LOADING,
	cubeActionLabel,
	cubeQuizAnswerBody,
	cubeQuizBanner,
	cubeQuizNextPath,
	cubeQuizPrompt,
	type CubeQuizPosition
} from '$lib/cubeQuiz';
import CubePage from './+page.svelte';

vi.mock('$app/navigation', () => ({
	goto: vi.fn(async () => {})
}));

const offer: CubeQuizPosition = { id: 3, xgid: 'XGID=offer-cube', role: 'offer' };
const respond: CubeQuizPosition = { id: 4, xgid: 'XGID=respond-cube', role: 'respond' };
const emptyBankCopy =
	'The cube quiz bank is empty. Curated cube positions will appear here once the bank is populated.';

const gradeBody = { rank: 1, loss: 0, grade: 'top', best: 'double' };

function jsonResponse(status: number, body: unknown) {
	if (status === 204 || body == null) return new Response(null, { status });
	return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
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
			turn: 'white',
			dice: [0, 0] as [number, number],
			cubeValue: 1,
			cubeOwner: 'centre'
		}
	};
}

function mockFetch(opts?: { next?: (url: string) => Response | Promise<Response> }) {
	return vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
		const url = String(input);
		if (url.includes('/api/v1/quiz/next')) {
			if (opts?.next) return opts.next(url);
			return jsonResponse(200, { ...offer, kind: 'cube', prompt: 'double' });
		}
		if (url.includes('/api/v1/position/parse')) {
			return jsonResponse(200, parseBody());
		}
		if (url.includes('/api/v1/quiz/answer')) {
			return jsonResponse(200, gradeBody);
		}
		return jsonResponse(404, { error: `unmocked ${url} ${init?.method ?? 'GET'}` });
	});
}

function expectText(text: string) {
	expect(screen.getAllByText(text).length).toBeGreaterThan(0);
}

function actionNames() {
	return screen
		.getAllByRole('button')
		.map((el) => el.getAttribute('aria-label') ?? el.textContent ?? '')
		.filter((name) => CUBE_QUIZ_ACTIONS.some((action) => name === cubeActionLabel(action)));
}

async function renderOffer(fetchMock = mockFetch()) {
	vi.stubGlobal('fetch', fetchMock);
	const view = render(CubePage);
	await waitFor(() => {
		expectText(cubeQuizPrompt('offer'));
	});
	return view;
}

describe('cube page', () => {
	afterEach(() => {
		cleanup();
		vi.unstubAllGlobals();
	});

	it('shows loading copy then offer actions No-double and Double', async () => {
		let release!: (value: Response) => void;
		const blocked = new Promise<Response>((resolve) => {
			release = resolve;
		});
		const fetchMock = mockFetch({ next: () => blocked });
		vi.stubGlobal('fetch', fetchMock);

		render(CubePage);
		expectText(CUBE_QUIZ_LOADING);

		release(jsonResponse(200, { ...offer, kind: 'cube', prompt: 'double' }));
		await waitFor(() => {
			expectText(cubeQuizPrompt('offer'));
		});
		expect(screen.getByRole('button', { name: 'No-double' })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Double' })).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Take' })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Drop' })).toBeNull();
		expect(String(fetchMock.mock.calls[0]?.[0])).toContain(cubeQuizNextPath());
	});

	it('shows Take and Drop on a respond position', async () => {
		const fetchMock = mockFetch({
			next: () => jsonResponse(200, { ...respond, kind: 'cube', prompt: 'take' })
		});
		vi.stubGlobal('fetch', fetchMock);
		render(CubePage);
		await waitFor(() => {
			expectText(cubeQuizPrompt('respond'));
		});
		expect(screen.getByRole('button', { name: 'Take' })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Drop' })).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'No-double' })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Double' })).toBeNull();
	});

	it('posts cubeQuizAnswerBody, shows the grade banner, and Next loads another', async () => {
		let nextCount = 0;
		const second: CubeQuizPosition = { id: 9, xgid: 'XGID=second-cube', role: 'respond' };
		const fetchMock = mockFetch({
			next: () => {
				nextCount += 1;
				if (nextCount === 1) return jsonResponse(200, { ...offer, kind: 'cube', prompt: 'double' });
				return jsonResponse(200, { ...second, kind: 'cube', prompt: 'take' });
			}
		});
		await renderOffer(fetchMock);

		await fireEvent.click(screen.getByRole('button', { name: 'Double' }));
		await waitFor(() => {
			expectText(cubeQuizBanner({ rank: 1, loss: 0, grade: 'top', best: 'double' }));
		});

		const answerCall = fetchMock.mock.calls.find((call) => String(call[0]).includes('/api/v1/quiz/answer'));
		expect(answerCall).toBeTruthy();
		expect(answerCall?.[1]?.method).toBe('POST');
		expect(JSON.parse(String(answerCall?.[1]?.body))).toEqual(cubeQuizAnswerBody(offer, 'double'));

		await fireEvent.click(screen.getByRole('button', { name: 'Next cube quiz' }));
		await waitFor(() => {
			expectText(cubeQuizPrompt('respond'));
		});
		expect(nextCount).toBe(2);
	});

	it('shows the empty-bank message when quiz/next returns 204', async () => {
		const fetchMock = mockFetch({ next: () => jsonResponse(204, null) });
		vi.stubGlobal('fetch', fetchMock);
		render(CubePage);
		await waitFor(() => {
			expectText(emptyBankCopy);
		});
		expect(screen.getByRole('button', { name: 'Next cube quiz' })).toBeTruthy();
		expect(screen.getByText('No cube positions stored')).toBeTruthy();
	});

	it('shows a network error and Retry loads a position', async () => {
		let fail = true;
		const fetchMock = mockFetch({
			next: () => {
				if (fail) throw new TypeError('Failed to fetch');
				return jsonResponse(200, { ...offer, kind: 'cube', prompt: 'double' });
			}
		});
		vi.stubGlobal('fetch', fetchMock);
		render(CubePage);
		await waitFor(() => {
			expectText(NETWORK_ERROR_MESSAGE);
		});
		fail = false;
		await fireEvent.click(screen.getAllByRole('button', { name: 'Retry cube quiz' })[0]);
		await waitFor(() => {
			expectText(cubeQuizPrompt('offer'));
		});
	});

	it('never offers beaver; only CUBE_QUIZ_ACTIONS labels appear', async () => {
		await renderOffer();
		expect(actionNames().sort()).toEqual(['Double', 'No-double']);
		expect(screen.queryByRole('button', { name: /beaver/i })).toBeNull();

		cleanup();
		const fetchMock = mockFetch({
			next: () => jsonResponse(200, { ...respond, kind: 'cube', prompt: 'take' })
		});
		vi.stubGlobal('fetch', fetchMock);
		render(CubePage);
		await waitFor(() => {
			expectText(cubeQuizPrompt('respond'));
		});
		expect(actionNames().sort()).toEqual(['Drop', 'Take']);
		expect(screen.queryByRole('button', { name: /beaver/i })).toBeNull();
		expect(CUBE_QUIZ_ACTIONS).toEqual(['no-double', 'double', 'take', 'drop']);
	});
});
