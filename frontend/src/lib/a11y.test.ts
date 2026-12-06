import { describe, expect, it } from 'vitest';
import { barAriaLabel, diceLiveText, pointAriaLabel, trayAriaLabel } from './a11y';

describe('pointAriaLabel', () => {
	it('names the point and stack', () => {
		expect(pointAriaLabel(13, 2, 'w')).toBe('Point 13, 2 white');
		expect(pointAriaLabel(6, 5, 'b')).toBe('Point 6, 5 black');
		expect(pointAriaLabel(1, 0, 'w')).toBe('Point 1, empty');
	});
});

describe('barAriaLabel', () => {
	it('lists checkers on the bar', () => {
		expect(barAriaLabel(0, 0)).toBe('Bar, empty');
		expect(barAriaLabel(1, 0)).toBe('Bar, 1 white');
		expect(barAriaLabel(1, 2)).toBe('Bar, 1 white, 2 black');
	});
});

describe('trayAriaLabel', () => {
	it('counts borne-off checkers', () => {
		expect(trayAriaLabel('you', 0)).toBe('You off tray, 0 of 15');
		expect(trayAriaLabel('bot', 12)).toBe('Bot off tray, 12 of 15');
	});
});

describe('diceLiveText', () => {
	it('announces the roll and whose dice they are', () => {
		expect(diceLiveText([3, 1], [], 'white')).toBe('You roll 3 and 1');
		expect(diceLiveText([6, 6], [], 'black')).toBe('Bot rolls 6 and 6');
		expect(diceLiveText([3, 1], [], 'black', 'black')).toBe('You roll 3 and 1');
		expect(diceLiveText([6, 6], [], 'white', 'black')).toBe('Bot rolls 6 and 6');
		expect(diceLiveText([0, 0])).toBe('No dice');
		expect(diceLiveText([5, 2], [true, false], 'white')).toBe('You roll 5 and 2, 1 used');
	});
});
