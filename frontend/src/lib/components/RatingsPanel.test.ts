import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
	fetchHumanRatingHistory,
	fetchQuizRating,
	fetchRatings,
	type PairStat,
	type PlayerRating
} from '$lib/api';
import RatingsPanel from './RatingsPanel.svelte';

vi.mock('$lib/api', async (importOriginal) => {
	const actual = await importOriginal<typeof import('$lib/api')>();
	return {
		...actual,
		fetchRatings: vi.fn(),
		fetchQuizRating: vi.fn(),
		fetchHumanRatingHistory: vi.fn()
	};
});

const fetchRatingsMock = vi.mocked(fetchRatings);
const fetchQuizRatingMock = vi.mocked(fetchQuizRating);
const fetchHistoryMock = vi.mocked(fetchHumanRatingHistory);

function player(
	over: Partial<PlayerRating> & Pick<PlayerRating, 'id' | 'kind' | 'name'>
): PlayerRating {
	return {
		rating: 1500,
		rd: 80,
		volatility: 0.06,
		games: 1,
		wins: 1,
		losses: 0,
		updatedAt: 1,
		elo: 1500,
		...over
	};
}

function pair(
	over: Partial<PairStat> & Pick<PairStat, 'playerA' | 'playerB' | 'nameA' | 'nameB'>
): PairStat {
	return {
		games: 1,
		aWins: 1,
		bWins: 0,
		aWinRate: 1,
		...over
	};
}

const players: PlayerRating[] = [
	player({ id: 'human', kind: 'human', name: 'You' }),
	player({ id: 'bot:random', kind: 'bot', name: '1. Random' }),
	player({ id: 'bot:basic', kind: 'bot', name: '2. 0-Ply Basic' })
];

function humanPairs(count: number): PairStat[] {
	return Array.from({ length: count }, (_, i) =>
		pair({
			playerA: 'human',
			playerB: `bot:${i}`,
			nameA: 'You',
			nameB: `Ladder ${i}`,
			games: count - i
		})
	);
}

const botPair = pair({
	playerA: 'bot:random',
	playerB: 'bot:basic',
	nameA: '1. Random',
	nameB: '2. 0-Ply Basic',
	games: 900
});

async function openPanel() {
	render(RatingsPanel, { props: { open: true, onClose: vi.fn() } });
	await waitFor(() => {
		expect(screen.getByRole('dialog', { name: 'Ratings' })).toBeTruthy();
	});
}

async function openH2H() {
	await openPanel();
	await fireEvent.click(screen.getByRole('tab', { name: 'H2H' }));
}

describe('RatingsPanel H2H', () => {
	beforeEach(() => {
		fetchRatingsMock.mockResolvedValue({
			players,
			pairs: [botPair, ...humanPairs(41)]
		});
		fetchQuizRatingMock.mockResolvedValue({ rating: 1500, total: 0, attempts: [] });
		fetchHistoryMock.mockResolvedValue([]);
	});

	afterEach(() => {
		cleanup();
		vi.clearAllMocks();
	});

	it('renders every human-vs-bot row first and collapses bot-vs-bot', async () => {
		await openH2H();

		const items = screen.getAllByRole('listitem').map((el) => el.textContent ?? '');
		expect(items).toHaveLength(42);
		expect(items.slice(0, 41).every((text) => text.includes('You vs'))).toBe(true);
		expect(items[40]).toContain('Ladder 40');
		expect(items[41]).toContain('1. Random');
		expect(items[41]).toContain('2. 0-Ply Basic');

		const group = screen.getByText('Bot vs bot').closest('details');
		expect(group).toBeTruthy();
		expect(group!.open).toBe(false);
		expect(group!.textContent).toContain('1. Random');
	});

	it('shows an inline error when quiz rating fails and still renders ratings', async () => {
		fetchQuizRatingMock.mockRejectedValue(new Error('quiz down'));
		await openPanel();

		await waitFor(() => {
			expect(screen.getByText('Could not load quiz rating.')).toBeTruthy();
		});
		expect(screen.getByRole('cell', { name: 'You' })).toBeTruthy();
		expect(screen.queryByText('quiz down')).toBeNull();
	});

	it('names both quiz and history when those fetches reject', async () => {
		fetchQuizRatingMock.mockRejectedValue(new Error('quiz down'));
		fetchHistoryMock.mockRejectedValue(new Error('history down'));
		await openPanel();

		await waitFor(() => {
			expect(screen.getByText('Could not load quiz rating and rating history.')).toBeTruthy();
		});
		expect(screen.getByRole('cell', { name: 'You' })).toBeTruthy();
	});
});
