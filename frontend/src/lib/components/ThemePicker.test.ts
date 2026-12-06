import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import { THEMES } from '$lib/themes';
import ThemePicker from './ThemePicker.svelte';

describe('ThemePicker', () => {
	it('lists every theme', async () => {
		render(ThemePicker, {
			props: { value: 'tournament', onChange: vi.fn() }
		});

		await fireEvent.click(screen.getByRole('button', { name: /Tournament/ }));

		const names = screen.getAllByRole('option').map((el) => el.textContent ?? '');
		for (const theme of THEMES) {
			expect(names.some((text) => text.includes(theme.name))).toBe(true);
		}
	});

	it('calls onChange with the selected theme id', async () => {
		const onChange = vi.fn();
		render(ThemePicker, {
			props: { value: 'tournament', onChange }
		});

		await fireEvent.click(screen.getByRole('button', { name: /Tournament/ }));
		const option = screen
			.getAllByRole('option')
			.find((el) => el.textContent?.includes('Ebony & Scarlet'));
		expect(option).toBeTruthy();
		await fireEvent.click(option!);

		expect(onChange).toHaveBeenCalledTimes(1);
		expect(onChange).toHaveBeenCalledWith('ebony');
		expect(screen.queryByRole('listbox')).toBeNull();
	});
});
