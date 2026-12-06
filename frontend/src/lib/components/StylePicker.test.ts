import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import StylePicker from './StylePicker.svelte';

describe('StylePicker', () => {
	it('calls onChange with the selected style', async () => {
		const onChange = vi.fn();
		render(StylePicker, {
			props: { value: 'standard', onChange }
		});

		await fireEvent.click(screen.getByRole('button', { name: 'Prime' }));
		expect(onChange).toHaveBeenCalledTimes(1);
		expect(onChange).toHaveBeenCalledWith('prime');
	});

	it('disables every style button', () => {
		render(StylePicker, {
			props: { value: 'race', onChange: vi.fn(), disabled: true }
		});

		for (const name of ['Std', 'Prime', 'Race', 'Contact']) {
			expect((screen.getByRole('button', { name }) as HTMLButtonElement).disabled).toBe(true);
		}
	});
});
