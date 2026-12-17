import { afterEach, describe, expect, it } from 'vitest';
import {
	announceBotMove,
	announceLive,
	barAriaLabel,
	botMoveLiveText,
	diceLiveText,
	gradeLiveText,
	pointAriaLabel,
	prefersReducedMotion,
	trayAriaLabel
} from './a11y';
import { startingBoard } from './boardLogic';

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

describe('botMoveLiveText', () => {
	it('announces a normal two-checker play', () => {
		expect(botMoveLiveText([{ from: 13, to: 7 }, { from: 8, to: 7 }], 'white', [])).toBe(
			'Bot played 13/7 8/7'
		);
	});

	it('lists every hop of a double', () => {
		expect(
			botMoveLiveText(
				[
					{ from: 13, to: 7 },
					{ from: 13, to: 7 },
					{ from: 8, to: 5 },
					{ from: 6, to: 5 }
				],
				'black',
				[]
			)
		).toBe('Bot played 13/7 13/7 8/5 6/5');
	});

	it('names bar entry', () => {
		expect(botMoveLiveText([{ from: 0, to: 22 }, { from: 0, to: 23 }], 'black', [])).toBe(
			'Bot played bar/22 bar/23'
		);
	});

	it('names bear-offs', () => {
		expect(botMoveLiveText([{ from: 6, to: 0 }, { from: 3, to: 0 }], 'white', [])).toBe(
			'Bot played 6/off 3/off'
		);
	});

	it('appends hits', () => {
		expect(botMoveLiveText([{ from: 13, to: 7 }, { from: 8, to: 7 }], 'white', [7])).toBe(
			'Bot played 13/7 8/7, hits on 7'
		);
		expect(botMoveLiveText([{ from: 24, to: 18 }, { from: 13, to: 7 }], 'black', [18, 7])).toBe(
			'Bot played 24/18 13/7, hits on 18 and 7'
		);
	});

	it('announces a forced pass', () => {
		expect(botMoveLiveText([], 'white', [])).toBe('Bot passed');
	});
});

describe('gradeLiveText', () => {
	it('speaks the band and equity loss in points', () => {
		expect(gradeLiveText('doubtful', 42)).toBe('Doubtful, lost 0.042');
		expect(gradeLiveText('blunder', 120)).toBe('Blunder, lost 0.120');
		expect(gradeLiveText('good', 15)).toBe('Good, lost 0.015');
	});

	it('omits a zero loss and top-band loss', () => {
		expect(gradeLiveText('top', 0)).toBe('Top');
		expect(gradeLiveText('top', 5)).toBe('Top');
		expect(gradeLiveText('error', 0)).toBe('Error');
	});
});

function mediaWindow(matches: boolean): Window {
	return {
		matchMedia: (query: string) => ({
			matches: query.includes('prefers-reduced-motion: reduce') && matches,
			media: query,
			addEventListener() {},
			removeEventListener() {}
		})
	} as unknown as Window;
}

describe('announceLive', () => {
	afterEach(() => {
		document.getElementById('pip-sr-live')?.remove();
	});

	it('writes into a polite live region', () => {
		announceLive('Bot passed');
		const el = document.getElementById('pip-sr-live');
		expect(el?.getAttribute('aria-live')).toBe('polite');
		expect(el?.textContent).toBe('Bot passed');
		announceLive('Top');
		expect(el?.textContent).toBe('Top');
	});

	it('names hits from the position', () => {
		const board = startingBoard();
		board.points[7] = -1;
		announceBotMove([{ from: 13, to: 7 }, { from: 8, to: 7 }], 'white', board);
		expect(document.getElementById('pip-sr-live')?.textContent).toBe(
			'Bot played 13/7 8/7, hits on 7'
		);
	});
});

describe('prefersReducedMotion', () => {
	it('is false when matchMedia is missing or does not match', () => {
		expect(prefersReducedMotion({} as Window)).toBe(false);
		expect(prefersReducedMotion(mediaWindow(false))).toBe(false);
	});

	it('is true when the OS reduce setting matches', () => {
		expect(prefersReducedMotion(mediaWindow(true))).toBe(true);
	});
});
