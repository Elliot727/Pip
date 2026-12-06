import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import { BOTS } from '$lib/bots';
import BotPicker from './BotPicker.svelte';

const TIER_TAB: Record<number, string> = {
	1: 'Base',
	2: 'Mid',
	3: 'Strong',
	4: 'Adv',
	5: 'Expert',
	6: 'Elite'
};

async function openMenu(name: RegExp) {
	await fireEvent.click(screen.getByRole('button', { name }));
}

describe('BotPicker', () => {
	it('lists every ladder bot across strength tabs', async () => {
		render(BotPicker, {
			props: { value: 'ply2-full', onChange: vi.fn() }
		});

		await openMenu(/2-Ply Standard/);

		const listed = new Set<string>();
		for (const tab of Object.values(TIER_TAB)) {
			await fireEvent.click(screen.getByRole('tab', { name: tab }));
			for (const option of screen.getAllByRole('option')) {
				listed.add(option.textContent ?? '');
			}
		}

		for (const bot of BOTS) {
			expect([...listed].some((text) => text.includes(bot.name))).toBe(true);
		}
	});

	it('calls onChange with the selected bot id', async () => {
		const onChange = vi.fn();
		render(BotPicker, {
			props: { value: 'ply2-full', onChange }
		});

		await openMenu(/2-Ply Standard/);
		await fireEvent.click(screen.getByRole('tab', { name: 'Elite' }));
		const option = screen
			.getAllByRole('option')
			.find((el) => el.textContent?.includes('3-Ply + Rollout'));
		expect(option).toBeTruthy();
		await fireEvent.click(option!);

		expect(onChange).toHaveBeenCalledTimes(1);
		expect(onChange).toHaveBeenCalledWith('ply3-rollout');
		expect(screen.queryByRole('listbox')).toBeNull();
	});

	it('does not open when disabled', async () => {
		render(BotPicker, {
			props: { value: 'ply2-full', onChange: vi.fn(), disabled: true }
		});

		await openMenu(/2-Ply Standard/);
		expect(screen.queryByRole('listbox')).toBeNull();
	});
});
