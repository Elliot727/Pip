import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import FormatPicker from './FormatPicker.svelte';

describe('FormatPicker', () => {
	it('renders Money and 7-pt without on-screen format explainers', () => {
		const { container } = render(FormatPicker, { props: { value: 0, onChange: vi.fn() } });

		const money = screen.getByRole('button', { name: 'Money' });
		const match = screen.getByRole('button', { name: '7-pt' });
		expect(money.getAttribute('aria-pressed')).toBe('true');
		expect(match.getAttribute('aria-pressed')).toBe('false');
		expect(container.textContent).not.toMatch(/standalone game with no target score/i);
		expect(container.textContent).not.toMatch(/Crawford/);
		expect(container.querySelector('.rules')).toBeNull();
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
