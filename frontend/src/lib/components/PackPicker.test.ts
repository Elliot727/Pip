import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import { PACKS } from '$lib/packs';
import PackPicker from './PackPicker.svelte';

describe('PackPicker', () => {
	it('lists every position pack and not board colours', async () => {
		render(PackPicker, {
			props: { value: '', onChange: vi.fn() }
		});

		await fireEvent.click(screen.getByRole('button', { name: /All packs/ }));

		expect(screen.getByText('Position packs, not board colours.')).toBeTruthy();
		const names = screen.getAllByRole('option').map((el) => el.textContent ?? '');
		for (const pack of PACKS) {
			expect(names.some((text) => text.includes(pack.name))).toBe(true);
		}
		expect(names.some((text) => /olive|tournament|ebony/i.test(text))).toBe(false);
	});

	it('calls onChange with the selected pack id', async () => {
		const onChange = vi.fn();
		render(PackPicker, {
			props: { value: '', onChange }
		});

		await fireEvent.click(screen.getByRole('button', { name: /All packs/ }));
		const option = screen.getAllByRole('option').find((el) => el.textContent?.includes('Holding'));
		expect(option).toBeTruthy();
		await fireEvent.click(option!);

		expect(onChange).toHaveBeenCalledTimes(1);
		expect(onChange).toHaveBeenCalledWith('holding');
		expect(screen.queryByRole('listbox')).toBeNull();
	});
});
