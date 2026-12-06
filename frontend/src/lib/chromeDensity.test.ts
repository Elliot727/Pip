import { describe, expect, it } from 'vitest';
import {
	chromeDensity,
	chromeShowsColor,
	chromeShowsMatch,
	chromeShowsPlayExtras,
	chromeShowsQuizFilters,
	chromeShowsStyle
} from './chromeDensity';

describe('chromeDensity', () => {
	it('keeps the full play row at 1280px and above', () => {
		expect(chromeDensity(1280)).toBe('full');
		expect(chromeDensity(1440)).toBe('full');
		expect(chromeShowsStyle('full')).toBe(true);
		expect(chromeShowsColor('full')).toBe(true);
		expect(chromeShowsMatch('full')).toBe(true);
		expect(chromeShowsPlayExtras('full')).toBe(true);
	});

	it('drops style at tablet so New game stays in the row', () => {
		expect(chromeDensity(768)).toBe('mid');
		expect(chromeDensity(1279)).toBe('mid');
		expect(chromeShowsStyle('mid')).toBe(false);
		expect(chromeShowsColor('mid')).toBe(true);
		expect(chromeShowsMatch('mid')).toBe(true);
		expect(chromeShowsPlayExtras('mid')).toBe(true);
	});

	it('keeps bot and New game at phone width; filters go in ···', () => {
		expect(chromeDensity(375)).toBe('narrow');
		expect(chromeDensity(767)).toBe('narrow');
		expect(chromeShowsStyle('narrow')).toBe(false);
		expect(chromeShowsColor('narrow')).toBe(false);
		expect(chromeShowsMatch('narrow')).toBe(false);
		expect(chromeShowsPlayExtras('narrow')).toBe(false);
		expect(chromeShowsQuizFilters('narrow')).toBe(false);
	});
});
