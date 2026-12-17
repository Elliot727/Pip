import { render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import type { GameState } from '$lib/api';
import ResultCard from './ResultCard.svelte';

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

describe('ResultCard', () => {
	it('shows the story, stats, and actions', () => {
		render(ResultCard, {
			props: {
				game,
				story: 'You converted the position for the win.',
				seedCopied: false,
				resultBusy: false,
				onClose: vi.fn(),
				onReview: vi.fn(),
				onDrill: vi.fn(),
				onCopySeed: vi.fn(),
				onShare: vi.fn(),
				onNewGame: vi.fn(),
				onRematch: vi.fn()
			}
		});

		expect(screen.getByRole('heading', { name: 'You won', hidden: true })).toBeTruthy();
		expect(screen.getByText('You converted the position for the win.')).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Close result', hidden: true })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Review this game', hidden: true })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Drill its misses', hidden: true })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Copy seed', hidden: true })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Export result card', hidden: true })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'New game', hidden: true })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Rematch (same dice)', hidden: true })).toBeTruthy();
	});
});
