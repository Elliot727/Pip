import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import FormatPicker from './FormatPicker.svelte';

const MONEY =
	'Standalone game. No target score. Cube active. Gammons 2×, backgammons 3×.';
const MATCH = 'Match to 7. Score affects cube. Crawford applies.';

describe('FormatPicker', () => {
	it('explains Money and 7-pt on the buttons', () => {
		render(FormatPicker, {
			props: { value: 0, onChange: vi.fn() }
		});

		const money = screen.getByRole('button', { name: 'Money' });
		const match = screen.getByRole('button', { name: '7-pt' });
		expect(money.getAttribute('title')).toBe(MONEY);
		expect(match.getAttribute('title')).toBe(MATCH);
		expect(money.getAttribute('aria-describedby')).toBe('pip-fmt-money-hint');
		expect(match.getAttribute('aria-describedby')).toBe('pip-fmt-match-hint');
		expect(document.getElementById('pip-fmt-money-hint')?.textContent).toBe(MONEY);
		expect(document.getElementById('pip-fmt-match-hint')?.textContent).toBe(MATCH);
		expect(money.getAttribute('aria-pressed')).toBe('true');
		expect(match.getAttribute('aria-pressed')).toBe('false');
	});

	it('calls onChange with the selected match length', async () => {
		const onChange = vi.fn();
		render(FormatPicker, {
			props: { value: 0, onChange }
		});

		await fireEvent.click(screen.getByRole('button', { name: '7-pt' }));
		expect(onChange).toHaveBeenCalledTimes(1);
		expect(onChange).toHaveBeenCalledWith(7);
	});

	it('disables both format buttons', () => {
		render(FormatPicker, {
			props: { value: 7, onChange: vi.fn(), disabled: true }
		});

		for (const name of ['Money', '7-pt']) {
			expect((screen.getByRole('button', { name }) as HTMLButtonElement).disabled).toBe(true);
		}
	});
});
