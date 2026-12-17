import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import XgidBar from './XgidBar.svelte';

describe('XgidBar', () => {
	it('loads a live XGID and can close', async () => {
		const onLoad = vi.fn();
		const onClose = vi.fn();
		render(XgidBar, {
			props: {
				variant: 'live',
				xgid: 'XGID=abc',
				seed: '1',
				message: null,
				loading: false,
				animating: false,
				hasGame: true,
				onLoad,
				onCopy: vi.fn(),
				onPlaySeed: vi.fn(),
				onClose
			}
		});

		await fireEvent.click(screen.getByRole('button', { name: 'Load' }));
		expect(onLoad).toHaveBeenCalledTimes(1);
		await fireEvent.click(screen.getByRole('button', { name: 'Close' }));
		expect(onClose).toHaveBeenCalledTimes(1);
		expect(screen.getByRole('button', { name: 'Copy' })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Play seed' })).toBeTruthy();
	});

	it('toasts live-paste dice before Load', async () => {
		const pos = '-'.repeat(26);
		render(XgidBar, {
			props: {
				variant: 'live',
				xgid: '',
				seed: '',
				message: null,
				loading: false,
				animating: false,
				hasGame: false,
				onLoad: vi.fn(),
				onCopy: vi.fn(),
				onPlaySeed: vi.fn(),
				onClose: vi.fn()
			}
		});

		const input = screen.getByPlaceholderText('Paste XGID=… here');
		await fireEvent.paste(input, {
			clipboardData: { getData: () => `XGID=${pos}:0:0:1:31:0:0:0:0:10` }
		});
		expect(screen.getByText('Dice 3–1 · money applied')).toBeTruthy();
	});

	it('shows analyze dice and load', async () => {
		const onLoad = vi.fn();
		render(XgidBar, {
			props: {
				variant: 'analyze',
				xgid: 'XGID=abc',
				kind: 'checkers',
				busy: false,
				d1: 3,
				d2: 1,
				onKindChange: vi.fn(),
				onDieChange: vi.fn(),
				onPaste: vi.fn(),
				onLoad
			}
		});

		expect(screen.getByLabelText('First die')).toBeTruthy();
		expect(screen.getByLabelText('Second die')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Load' }));
		expect(onLoad).toHaveBeenCalledTimes(1);
	});
});
