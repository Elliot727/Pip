import { describe, expect, it } from 'vitest';
import { placeFixedMenu } from './placeMenu';

function triggerAt(box: { left: number; top: number; width: number; height: number }) {
	return {
		getBoundingClientRect: () => ({
			left: box.left,
			top: box.top,
			right: box.left + box.width,
			bottom: box.top + box.height,
			width: box.width,
			height: box.height,
			x: box.left,
			y: box.top,
			toJSON() {
				return this;
			}
		})
	} as HTMLElement;
}

describe('placeFixedMenu', () => {
	it('keeps the menu inside the viewport on the right edge', () => {
		const prev = { innerWidth: window.innerWidth, innerHeight: window.innerHeight };
		Object.defineProperty(window, 'innerWidth', { configurable: true, value: 375 });
		Object.defineProperty(window, 'innerHeight', { configurable: true, value: 812 });

		const css = placeFixedMenu(triggerAt({ left: 300, top: 40, width: 44, height: 32 }), {
			width: 240
		});

		Object.defineProperty(window, 'innerWidth', { configurable: true, value: prev.innerWidth });
		Object.defineProperty(window, 'innerHeight', { configurable: true, value: prev.innerHeight });

		expect(css).toMatch(/left:127px/);
		expect(css).toMatch(/width:240px/);
		expect(css).toMatch(/top:78px/);
		expect(css).toMatch(/overflow-y:auto/);
	});

	it('opens above the trigger when there is no room below', () => {
		const prev = { innerWidth: window.innerWidth, innerHeight: window.innerHeight };
		Object.defineProperty(window, 'innerWidth', { configurable: true, value: 390 });
		Object.defineProperty(window, 'innerHeight', { configurable: true, value: 700 });

		const css = placeFixedMenu(triggerAt({ left: 16, top: 620, width: 160, height: 40 }), {
			width: 240,
			minHeight: 140
		});

		Object.defineProperty(window, 'innerWidth', { configurable: true, value: prev.innerWidth });
		Object.defineProperty(window, 'innerHeight', { configurable: true, value: prev.innerHeight });

		expect(css).toMatch(/top:auto/);
		expect(css).toMatch(/bottom:86px/);
	});

	it('does not grow max-height past the leftover viewport', () => {
		const prev = { innerWidth: window.innerWidth, innerHeight: window.innerHeight };
		Object.defineProperty(window, 'innerWidth', { configurable: true, value: 1280 });
		Object.defineProperty(window, 'innerHeight', { configurable: true, value: 800 });

		const css = placeFixedMenu(triggerAt({ left: 1000, top: 420, width: 160, height: 36 }), {
			width: 240,
			minHeight: 140
		});

		Object.defineProperty(window, 'innerWidth', { configurable: true, value: prev.innerWidth });
		Object.defineProperty(window, 'innerHeight', { configurable: true, value: prev.innerHeight });

		expect(css).toMatch(/max-height:330px/);
	});
});
