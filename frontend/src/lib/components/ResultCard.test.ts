import { cleanup, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { GameState } from '$lib/api';
import ResultCard from './ResultCard.svelte';
import { checkerEvent, historyDetail } from '$lib/testing/fixtures';

const game = {
	id: 'g1',
	points: [],
	barWhite: 0,
	barBlack: 0,
	offWhite: 15,
	offBlack: 12,
	turn: 'white',
	dice: [1, 2],
	remaining: [],
	legalMoves: [],
	botName: 'Beginner',
	gameOver: true,
	winner: 'white',
	pipWhite: 0,
	pipBlack: 8,
	humanColor: 'white',
	result: { winner: 'white', points: 1 },
	deltaElo: 4,
	seed: '42'
} as GameState;

const actions = {
	onClose: vi.fn(),
	onReview: vi.fn(),
	onDrill: vi.fn(),
	onCopySeed: vi.fn(),
	onShare: vi.fn(),
	onNewGame: vi.fn(),
	onRematch: vi.fn()
};

function jsonResponse(status: number, body: unknown) {
	return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
}

function mockHistory(opts?: { id?: string; status?: number; body?: unknown }) {
	const want = `/api/v1/history/${opts?.id ?? 'g1'}`;
	return vi.fn(async (input: RequestInfo | URL) => {
		const url = String(input);
		if (url.includes(want)) {
			if (opts?.status && opts.status >= 400) return jsonResponse(opts.status, opts.body ?? { error: 'missing' });
			return jsonResponse(200, opts?.body ?? historyDetail([checkerEvent({ lossMilli: 12 })]));
		}
		return jsonResponse(404, { error: `unmocked ${url}` });
	});
}

function renderCard(over: Partial<GameState> = {}) {
	return render(ResultCard, {
		props: {
			game: { ...game, ...over },
			story: 'You converted the position for the win.',
			seedCopied: false,
			resultBusy: false,
			...actions
		}
	});
}

afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});

describe('ResultCard', () => {
	it('shows the story, stats, and actions', () => {
		vi.stubGlobal('fetch', mockHistory({ status: 404 }));
		renderCard();

		expect(screen.getByRole('heading', { name: 'You won', hidden: true })).toBeTruthy();
		expect(screen.getByText('You converted the position for the win.')).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Close result', hidden: true })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Review this game', hidden: true })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Drill its misses', hidden: true })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Copy seed', hidden: true })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Export result card', hidden: true })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'New game', hidden: true })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Rematch (same dice)', hidden: true })).toBeTruthy();
		expect(screen.getByText('PR')).toBeTruthy();
		expect(screen.getByText('—')).toBeTruthy();
	});

	it('shows PR x.x from history for this game id', async () => {
		const fetchMock = mockHistory({
			id: 'match-game-3',
			body: historyDetail([checkerEvent({ lossMilli: 5 }), checkerEvent({ lossMilli: 15 })], {
				id: 'match-game-3'
			})
		});
		vi.stubGlobal('fetch', fetchMock);
		renderCard({ id: 'match-game-3' });

		await waitFor(() => {
			expect(screen.getByText('10.0')).toBeTruthy();
		});
		expect(screen.getByText('PR')).toBeTruthy();
		expect(String(fetchMock.mock.calls[0]?.[0])).toContain('/api/v1/history/match-game-3');
	});

	it('shows an em dash when history is missing', async () => {
		vi.stubGlobal('fetch', mockHistory({ status: 404 }));
		renderCard();
		await waitFor(() => {
			expect(screen.getByText('—')).toBeTruthy();
		});
		expect(screen.getByText('PR')).toBeTruthy();
		expect(screen.queryByText('NaN')).toBeNull();
	});

	it('shows an em dash when the game has no checker decisions', async () => {
		vi.stubGlobal('fetch', mockHistory({ body: historyDetail([]) }));
		renderCard();
		await waitFor(() => {
			expect(screen.getByText('—')).toBeTruthy();
		});
		expect(screen.queryByText('NaN')).toBeNull();
	});
});
