import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import PlayHeader from './PlayHeader.svelte';

const base = {
	spectatorOpen: false,
	trainerOpen: false,
	analyzeOpen: false,
	spectator: null,
	spectatorIndex: 0,
	spectatorPlaying: false,
	spectatorSpeed: 700,
	onSpectatorStep: vi.fn(),
	onSpectatorExit: vi.fn(),
	drillDue: 0,
	game: null,
	onOpenRatings: vi.fn(),
	analyzeBoard: null,
	analyzeKind: 'checkers' as const,
	analyzeTurn: 'white' as const,
	drillBank: { cards: [], version: 1 as const, harvested: [] },
	drillErr: 0,
	drillCard: null,
	drillCardErr: 0,
	local: null,
	pipYou: 167,
	pipYouPct: 50,
	pipBotN: 167,
	raceText: 'Even race',
	liveEquity: 0,
	liveWinPct: 50,
	liveGammon: undefined,
	liveBg: undefined,
	liveYou: 'white' as const,
	partial: [],
	drillTag: '',
	drillTagOptions: [],
	bankListOpen: false,
	trainerResult: null,
	drillEmpty: '',
	animating: false,
	loading: false,
	errMsg: null,
	onUndoPartial: vi.fn(),
	onNextTrainer: vi.fn(),
	onCloseTrainer: vi.fn(),
	analyzePartial: [],
	analyzeResult: null,
	analyzeBusy: false,
	analyzeGameOver: false,
	analyzeDepth: '',
	onAnalyzeDepth: vi.fn(),
	onUndoAnalyze: vi.fn(),
	onRunAnalyze: vi.fn(),
	onContinueAnalyze: vi.fn(),
	onCloseAnalyze: vi.fn(),
	liveCanDouble: false,
	liveAwaitingRoll: false,
	liveCanResignBackgammon: false,
	resignArmed: false,
	onDouble: vi.fn(),
	onRoll: vi.fn(),
	onResign: vi.fn(),
	onNewGame: vi.fn(),
	moreOpen: false,
	themeId: 'tournament' as const,
	onTheme: vi.fn(),
	onSpectate: vi.fn(),
	onStartTrainer: vi.fn(),
	onOpenAnalyze: vi.fn(),
	onOpenHistory: vi.fn(),
	onToggleXgid: vi.fn(),
	matchLength: 0,
	humanColor: 'white' as const,
	difficulty: 'ply2-full' as const,
	botStyle: 'standard' as const,
	onMatchLength: vi.fn(),
	onSeat: vi.fn(),
	onBot: vi.fn(),
	onStyle: vi.fn()
};

describe('PlayHeader', () => {
	it('opens the more menu with trainer links', async () => {
		render(PlayHeader, { props: { ...base, moreOpen: false } });

		await fireEvent.click(screen.getByTitle('More'));
		expect(screen.getByRole('menuitem', { name: 'Quiz' })).toBeTruthy();
		expect(screen.getByRole('menuitem', { name: 'Spectator mode' })).toBeTruthy();
		expect(screen.getByRole('menuitem', { name: 'Analyze' })).toBeTruthy();
		expect(screen.getByRole('menuitem', { name: 'History' })).toBeTruthy();
	});

	it('explains Money and 7-pt in the game-type picker', async () => {
		const onMatchLength = vi.fn();
		render(PlayHeader, { props: { ...base, matchLength: 0, onMatchLength } });

		const money = screen.getByRole('button', { name: 'Money' });
		const match = screen.getByRole('button', { name: '7-pt' });
		expect(money.getAttribute('title')).toMatch(/Standalone game/i);
		expect(match.getAttribute('title')).toMatch(/Crawford/i);
		expect(money.getAttribute('aria-pressed')).toBe('true');

		await fireEvent.click(match);
		expect(onMatchLength).toHaveBeenCalledWith(7);
	});

	it('shows Sign in in chrome and the more menu when signed out', async () => {
		const onOpenAccount = vi.fn();
		render(PlayHeader, { props: { ...base, accountHandle: null, onOpenAccount } });

		await fireEvent.click(screen.getByRole('button', { name: 'Sign in' }));
		expect(onOpenAccount).toHaveBeenCalled();

		await fireEvent.click(screen.getByTitle('More'));
		expect(screen.getByRole('menuitem', { name: 'Sign in' })).toBeTruthy();
		expect(screen.queryByRole('menuitem', { name: 'Account' })).toBeNull();
	});

	it('shows the signed-in handle and opens the profile', async () => {
		const onOpenProfile = vi.fn();
		render(PlayHeader, {
			props: { ...base, accountHandle: 'pip_ok', onOpenProfile }
		});

		expect(screen.queryByRole('button', { name: 'Sign in' })).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Account pip_ok' }));
		expect(onOpenProfile).toHaveBeenCalled();

		await fireEvent.click(screen.getByTitle('More'));
		expect(screen.getByRole('menuitem', { name: 'Account' })).toBeTruthy();
	});

	it('shows analyze chrome', () => {
		render(PlayHeader, {
			props: {
				...base,
				analyzeOpen: true,
				analyzeBoard: {
					points: new Array(25).fill(0),
					barWhite: 0,
					barBlack: 0,
					offWhite: 0,
					offBlack: 0
				}
			}
		});

		expect(screen.getByRole('button', { name: 'Analyze' })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Continue' })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Exit' })).toBeTruthy();
	});
});
