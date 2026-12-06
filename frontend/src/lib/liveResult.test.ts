import { describe, expect, it } from 'vitest';
import { isResignedResult, resultHeadline, resultShareTitle, resultStoryLead } from './liveResult';

describe('resigned result copy', () => {
	it('treats history result === resigned as a resign', () => {
		expect(isResignedResult('resigned')).toBe(true);
		expect(isResignedResult({ winner: 'black', points: 1 })).toBe(false);
		expect(isResignedResult(undefined, 'You resigned.')).toBe(true);
		expect(isResignedResult(undefined, 'You resigned. Match 0–7.')).toBe(true);
		expect(isResignedResult(undefined, 'Bot wins the match, 0–7.')).toBe(false);
	});

	it('does not call a resigned game a bot win', () => {
		const resigned = { result: 'resigned' as const, winner: 'black', botName: 'Ply-2' };
		expect(resultHeadline(resigned)).toBe('You resigned');
		expect(resultStoryLead(resigned)).toBe('You resigned.');
		expect(resultShareTitle(resigned)).toBe('Resigned');
	});

	it('keeps bear-off wins and losses', () => {
		expect(resultHeadline({ winner: 'white', botName: 'Ply-2' })).toBe('You won');
		expect(resultHeadline({ winner: 'black', botName: 'Ply-2' })).toBe('Ply-2 won');
		expect(resultStoryLead({ winner: 'white' })).toBe('You converted the position for the win.');
		expect(resultShareTitle({ winner: 'white' })).toBe('Victory');
		expect(resultShareTitle({ winner: 'black' })).toBe('Game complete');
	});

	it('treats a Black-seat win as yours', () => {
		expect(resultHeadline({ winner: 'black', humanColor: 'black', botName: 'Ply-2' })).toBe('You won');
		expect(resultHeadline({ winner: 'white', humanColor: 'black', botName: 'Ply-2' })).toBe('Ply-2 won');
		expect(resultShareTitle({ winner: 'black', humanColor: 'black' })).toBe('Victory');
	});
});
