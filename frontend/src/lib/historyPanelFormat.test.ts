import { afterEach, describe, expect, it, vi } from 'vitest';
import { HUMAN_BLACK, HUMAN_WHITE } from './humanSide';
import {
	fmtTime,
	gradeLoss,
	kindLabel,
	mdCell,
	playLabel,
	sideLabel,
	wgbLabel
} from './historyPanelFormat';

afterEach(() => {
	vi.useRealTimers();
});

describe('fmtTime', () => {
	it('formats a unix timestamp with the local locale', () => {
		expect(fmtTime(0)).toBe(new Date(0).toLocaleString());
	});
});

describe('mdCell', () => {
	it('escapes pipes and flattens newlines', () => {
		expect(mdCell('a|b\nc')).toBe('a\\|b c');
	});
});

describe('gradeLoss', () => {
	it('returns null when missing and maps top to optimal', () => {
		expect(gradeLoss(undefined)).toBeNull();
		expect(gradeLoss(0)).toBe('optimal');
	});
});

describe('playLabel', () => {
	it('joins hops and uses bar/off for empty points', () => {
		expect(playLabel([{ from: 13, to: 7 }])).toBe('13→7');
		expect(playLabel([{ from: 0, to: 0 }])).toBe('bar→off');
	});
});

describe('wgbLabel', () => {
	it('is empty without winMilli and otherwise prints W/G/BG percents', () => {
		expect(wgbLabel({})).toBe('');
		expect(wgbLabel({ winMilli: 5000, gammonMilli: 1000, bgMilli: 200 })).toBe(
			' · W 500% G 100% BG 20%'
		);
	});
});

describe('kindLabel', () => {
	it('names move, pass, end, and unknown kinds', () => {
		expect(kindLabel(1)).toBe('move');
		expect(kindLabel(2)).toBe('pass');
		expect(kindLabel(3)).toBe('end');
		expect(kindLabel(99)).toBe('k99');
	});
});

describe('sideLabel', () => {
	it('labels the human side as You and the other as Bot', () => {
		expect(sideLabel(1, HUMAN_WHITE)).toBe('You');
		expect(sideLabel(2, HUMAN_WHITE)).toBe('Bot');
		expect(sideLabel(2, HUMAN_BLACK)).toBe('You');
		expect(sideLabel(1, HUMAN_BLACK)).toBe('Bot');
		expect(sideLabel(0, HUMAN_WHITE)).toBe('');
		expect(sideLabel(undefined, HUMAN_WHITE)).toBe('');
	});
});
