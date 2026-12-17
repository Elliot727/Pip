import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import AnalyzePanel from './AnalyzePanel.svelte';

describe('AnalyzePanel', () => {
	it('prompts to analyze checkers when there is no result', () => {
		render(AnalyzePanel, {
			props: {
				section: 'pane',
				kind: 'checkers',
				listCollapsed: false,
				cubeView: null,
				result: null,
				chosen: 0,
				playedRank: null
			}
		});

		expect(screen.getByLabelText('Ranked moves')).toBeTruthy();
		expect(screen.getByText('Play a move on the board, or analyze the position.')).toBeTruthy();
	});

	it('shows cube market rows', async () => {
		render(AnalyzePanel, {
			props: {
				section: 'pane',
				kind: 'cube',
				listCollapsed: false,
				cubeView: {
					equityType: 'cubeful-money',
					noDouble: 0.1,
					doubleTake: 0.2,
					doublePass: 0.3,
					action: 'double-take'
				},
				result: null,
				chosen: 0,
				playedRank: null
			}
		});

		expect(screen.getByLabelText('Cube market')).toBeTruthy();
		expect(screen.getAllByText('Take').length).toBeGreaterThan(0);
		expect(screen.getByText('No double')).toBeTruthy();
		expect(screen.getByText('Pass')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Hide cube' }));
	});
});
