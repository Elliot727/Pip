import { describe, expect, it } from 'vitest';
import {
	blendOver,
	contrastRatio,
	parseHex,
	relativeLuminance,
	roundRatio
} from './contrast';

describe('parseHex', () => {
	it('reads #rgb and #rrggbb', () => {
		expect(parseHex('#000')).toEqual({ r: 0, g: 0, b: 0, a: 1 });
		expect(parseHex('#fff')).toEqual({ r: 255, g: 255, b: 255, a: 1 });
		expect(parseHex('#000000')).toEqual({ r: 0, g: 0, b: 0, a: 1 });
		expect(parseHex('#ffffff')).toEqual({ r: 255, g: 255, b: 255, a: 1 });
		expect(parseHex('#777777')).toEqual({ r: 119, g: 119, b: 119, a: 1 });
	});

	it('reads 8-digit alpha', () => {
		expect(parseHex('#00000099').a).toBeCloseTo(0x99 / 255, 6);
		expect(parseHex('#ffffff80')).toEqual({ r: 255, g: 255, b: 255, a: 0x80 / 255 });
	});
});

describe('contrastRatio', () => {
	it('is 21 for black on white', () => {
		expect(contrastRatio('#000000', '#ffffff')).toBe(21);
		expect(contrastRatio('#000', '#fff')).toBe(21);
		expect(contrastRatio('#ffffff', '#000000')).toBe(21);
	});

	it('is 4.48 for #777777 on white (±0.01)', () => {
		expect(contrastRatio('#777777', '#ffffff')).toBeCloseTo(4.48, 2);
		expect(Math.abs(contrastRatio('#777777', '#ffffff') - 4.48)).toBeLessThanOrEqual(0.01);
	});

	it('blends alpha onto the paired background', () => {
		const blended = blendOver(parseHex('#ffffff80'), parseHex('#000000'));
		expect(blended).toEqual({ r: 128, g: 128, b: 128, a: 1 });
		expect(contrastRatio('#ffffff80', '#000000')).toBeCloseTo(
			contrastRatio('#808080', '#000000'),
			2
		);
	});

	it('treats translucent backgrounds by their RGB (paired bg)', () => {
		expect(contrastRatio('#ffffff', '#00000099')).toBe(21);
	});

	it('maps white luminance to 1', () => {
		expect(relativeLuminance('#ffffff')).toBe(1);
		expect(relativeLuminance('#000000')).toBe(0);
		expect(roundRatio(4.477)).toBe(4.48);
	});
});
