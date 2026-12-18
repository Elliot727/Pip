import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { fetchBots } from '$lib/api';
import { BOTS } from '$lib/bots';
import BotPicker from './BotPicker.svelte';

vi.mock('$lib/api', async (importOriginal) => {
	const actual = await importOriginal<typeof import('$lib/api')>();
	return {
		...actual,
		fetchBots: vi.fn()
	};
});

const fetchBotsMock = vi.mocked(fetchBots);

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
	beforeEach(() => {
		fetchBotsMock.mockResolvedValue([]);
	});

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

	it('shows only rung and name on the closed trigger', () => {
		render(BotPicker, {
			props: { value: 'ply2-full', onChange: vi.fn() }
		});

		const trigger = screen.getByRole('button', { name: /2-Ply Standard/ });
		expect(trigger.getAttribute('aria-expanded')).toBe('false');
		expect(trigger.textContent).toContain('8');
		expect(trigger.textContent).toContain('2-Ply Standard');
		expect(trigger.textContent).not.toContain('2-ply · standard beam');
		expect(trigger.textContent).not.toMatch(/±/);
	});

	it('keeps live ratings in the open list, not on the closed trigger', async () => {
		fetchBotsMock.mockResolvedValue([
			{ id: 'ply2-full', label: '2-Ply Standard', rating: 1670, rd: 80 }
		]);
		render(BotPicker, {
			props: { value: 'ply2-full', onChange: vi.fn() }
		});

		const trigger = screen.getByRole('button', { name: /2-Ply Standard/ });
		await waitFor(() => expect(fetchBotsMock).toHaveBeenCalled());
		expect(trigger.textContent).not.toContain('1670');
		expect(trigger.textContent).not.toMatch(/±80/);

		await openMenu(/2-Ply Standard/);
		const option = screen
			.getAllByRole('option')
			.find((el) => el.textContent?.includes('2-Ply Standard'));
		expect(option).toBeTruthy();
		await waitFor(() => {
			expect(option!.textContent).toContain('1670');
			expect(option!.textContent).toContain('±80');
		});
	});
});
