import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import FormatPicker from './FormatPicker.svelte';

describe('FormatPicker', () => {
	it('explains both Money and 7-pt in visible text', () => {
		render(FormatPicker, { props: { value: 0, onChange: vi.fn() } });

		const money = screen.getByRole('button', { name: 'Money' });
		const match = screen.getByRole('button', { name: '7-pt' });

		const moneyHint = document.getElementById(money.getAttribute('aria-describedby') ?? '');
		const matchHint = document.getElementById(match.getAttribute('aria-describedby') ?? '');
		expect(moneyHint?.textContent).toMatch(/standalone game with no target score/i);
		expect(moneyHint?.textContent).toMatch(/gammons count double/i);
		expect(matchHint?.textContent).toMatch(/reaches 7 points/i);
		expect(matchHint?.textContent).toMatch(/Crawford/);
		expect(moneyHint?.closest('.rules')).toBeTruthy();

		expect(money.getAttribute('aria-pressed')).toBe('true');
		expect(match.getAttribute('aria-pressed')).toBe('false');
	});

	it('calls onChange with the chosen format, including the current one', async () => {
		const onChange = vi.fn();
		render(FormatPicker, { props: { value: 0, onChange } });

		await fireEvent.click(screen.getByRole('button', { name: '7-pt' }));
		expect(onChange).toHaveBeenLastCalledWith(7);
		await fireEvent.click(screen.getByRole('button', { name: 'Money' }));
		expect(onChange).toHaveBeenLastCalledWith(0);
	});

	it('disables both format buttons', () => {
		render(FormatPicker, { props: { value: 7, onChange: vi.fn(), disabled: true } });
		for (const name of ['Money', '7-pt']) {
			expect((screen.getByRole('button', { name }) as HTMLButtonElement).disabled).toBe(true);
		}
	});
});
