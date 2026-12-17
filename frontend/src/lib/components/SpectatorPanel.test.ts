import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import type { SpectatorMatch } from '$lib/api';
import SpectatorPanel from './SpectatorPanel.svelte';

const spectator = {
	whiteName: 'Beginner',
	blackName: 'Random',
	winner: 'white',
	matchLength: 0,
	frames: [
		{
			points: [],
			barWhite: 0,
			barBlack: 0,
			offWhite: 0,
			offBlack: 0,
			side: 'white',
			dice: [3, 1],
			plays: [],
			pipWhite: 167,
			pipBlack: 167
		}
	]
} as SpectatorMatch;

describe('SpectatorPanel', () => {
	it('shows names, turn, and replay controls', async () => {
		const onStep = vi.fn();
		const onExit = vi.fn();
		render(SpectatorPanel, {
			props: {
				spectator,
				spectatorIndex: 0,
				spectatorPlaying: false,
				spectatorSpeed: 700,
				onStep,
				onExit
			}
		});

		expect(screen.getByText('Spectator')).toBeTruthy();
		expect(screen.getByText('Beginner vs Random')).toBeTruthy();
		expect(screen.getByText(/Turn 1\/1/)).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Next turn' }));
		expect(onStep).toHaveBeenCalledWith(1);
		await fireEvent.click(screen.getByRole('button', { name: 'Exit spectator' }));
		expect(onExit).toHaveBeenCalledTimes(1);
	});
});
