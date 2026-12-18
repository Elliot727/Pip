import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import { formatEquity } from '$lib/boardLogic';
import type { EquitySeries } from '$lib/replay';
import EquityGraph from './EquityGraph.svelte';

const series: EquitySeries = {
	values: [0, 0.25, -0.1, 0.5],
	measured: [false, true, true, true],
	min: -0.1,
	max: 0.5,
	yMin: -1,
	yMax: 1,
	hasData: true
};

describe('EquityGraph', () => {
	it('renders a series at the current index', () => {
		render(EquityGraph, {
			props: { series, current: 1, onJump: vi.fn() }
		});

		const slider = screen.getByRole('slider', { name: 'White cubeless equity' });
		expect(slider.getAttribute('aria-valuenow')).toBe('1');
		expect(slider.getAttribute('aria-valuemax')).toBe('3');
		expect(slider.getAttribute('aria-valuetext')).toBe(formatEquity(0.25));
		expect(screen.getByText('you')).toBeTruthy();
		expect(screen.getByText('bot')).toBeTruthy();
		expect(screen.getAllByText(formatEquity(0.25)).length).toBeGreaterThan(0);
		expect(document.querySelector('.eq-svg path')).toBeTruthy();
	});

	it('calls onJump from the keyboard', async () => {
		const onJump = vi.fn();
		render(EquityGraph, {
			props: { series, current: 1, onJump }
		});

		const slider = screen.getByRole('slider', { name: 'White cubeless equity' });
		await fireEvent.keyDown(slider, { key: 'ArrowRight' });
		expect(onJump).toHaveBeenCalledWith(2);

		onJump.mockClear();
		await fireEvent.keyDown(slider, { key: 'Home' });
		expect(onJump).toHaveBeenCalledWith(0);

		onJump.mockClear();
		await fireEvent.keyDown(slider, { key: 'End' });
		expect(onJump).toHaveBeenCalledWith(3);
	});

	it('does not jump when disabled', async () => {
		const onJump = vi.fn();
		render(EquityGraph, {
			props: { series, current: 1, disabled: true, onJump }
		});

		const slider = screen.getByRole('slider', { name: 'White cubeless equity' });
		await fireEvent.keyDown(slider, { key: 'ArrowRight' });
		expect(onJump).not.toHaveBeenCalled();
	});

	it('draws the point marker as an unstretched HTML circle', () => {
		render(EquityGraph, {
			props: { series, current: 1, onJump: vi.fn() }
		});

		expect(document.querySelector('svg circle')).toBeNull();
		const svg = document.querySelector('.eq-svg');
		expect(svg?.getAttribute('preserveAspectRatio')).toBe('none');

		const dot = document.querySelector('[data-testid="eq-dot"]') as HTMLDivElement | null;
		expect(dot).toBeTruthy();
		expect(dot?.tagName).toBe('DIV');
		expect(dot?.classList.contains('eq-dot')).toBe(true);
		expect(dot?.style.width).toBe(dot?.style.height);
		expect(dot?.style.borderRadius).toBe('50%');
		expect(dot?.style.left).toMatch(/%$/);
		expect(dot?.style.top).toMatch(/%$/);
		expect(dot?.getAttribute('aria-hidden')).toBe('true');
	});
});
