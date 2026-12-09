import { describe, expect, it } from 'vitest';
import {
	HUMAN_BLACK,
	HUMAN_WHITE,
	botWon,
	humanSideName,
	humanSideOf,
	humanWon,
	isHumanEventSide,
	youOrBot
} from './humanSide';

describe('humanSideOf', () => {
	it('defaults unknown and White to 1', () => {
		expect(humanSideOf(undefined)).toBe(HUMAN_WHITE);
		expect(humanSideOf({})).toBe(HUMAN_WHITE);
		expect(humanSideOf({ humanSide: 0 })).toBe(HUMAN_WHITE);
		expect(humanSideOf({ humanSide: 1 })).toBe(HUMAN_WHITE);
		expect(humanSideOf({ humanSide: 'white' })).toBe(HUMAN_WHITE);
		expect(humanSideOf({ log: { header: { humanSide: 0 } } })).toBe(HUMAN_WHITE);
	});

	it('reads Black from the summary or the log header', () => {
		expect(humanSideOf({ humanSide: 'black' })).toBe(HUMAN_BLACK);
		expect(humanSideOf({ humanSide: 2 })).toBe(HUMAN_BLACK);
		expect(humanSideOf({ log: { header: { humanSide: 2 } } })).toBe(HUMAN_BLACK);
		expect(humanSideOf({ log: { header: { humanSide: 'black' } } })).toBe(HUMAN_BLACK);
	});
});

describe('result helpers', () => {
	it('treats a Black-human win as You won', () => {
		expect(humanWon('black', HUMAN_BLACK)).toBe(true);
		expect(botWon('white', HUMAN_BLACK)).toBe(true);
		expect(humanWon('white', HUMAN_WHITE)).toBe(true);
		expect(humanWon('black', HUMAN_WHITE)).toBe(false);
		expect(humanWon(2, HUMAN_BLACK)).toBe(true);
	});

	it('labels the human event side You', () => {
		expect(youOrBot(2, HUMAN_BLACK)).toBe('You');
		expect(youOrBot(1, HUMAN_BLACK)).toBe('Bot');
		expect(isHumanEventSide(2, HUMAN_BLACK)).toBe(true);
		expect(humanSideName(HUMAN_BLACK)).toBe('black');
	});
});
