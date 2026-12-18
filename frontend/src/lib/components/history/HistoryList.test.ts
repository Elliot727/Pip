import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import HistoryList from './HistoryList.svelte';
import type { HistorySummary } from '$lib/api';

const empty: HistorySummary[] = [];

function renderList(
	overrides: Partial<{
		filterFrom: string;
		filterTo: string;
		onFilterFrom: (v: string) => void;
		onFilterTo: (v: string) => void;
	}> = {}
) {
	return render(HistoryList, {
		props: {
			games: empty,
			filterBot: '',
			filterResult: '',
			filterFrom: '',
			filterTo: '',
			filterMinGrade: '',
			hasFilters: false,
			nextCursor: '',
			loadingMore: false,
			onFilterBot: vi.fn(),
			onFilterResult: vi.fn(),
			onFilterFrom: vi.fn(),
			onFilterTo: vi.fn(),
			onFilterMinGrade: vi.fn(),
			onClearFilters: vi.fn(),
			onOpenGame: vi.fn(),
			onLoadMore: vi.fn(),
			showRows: true,
			showTabs: false,
			insightsOpen: false,
			onGamesTab: vi.fn(),
			onInsightsTab: vi.fn(),
			err: null,
			...overrides
		}
	});
}

describe('HistoryList date filters', () => {
	it('uses Pip date pickers instead of native date inputs', async () => {
		renderList();
		expect(document.querySelector('input[type="date"]')).toBeNull();
		expect(screen.getByRole('button', { name: 'From, any date' })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'To, any date' })).toBeTruthy();
	});

	it('keeps From and To filtering and clearing', async () => {
		const onFilterFrom = vi.fn();
		const onFilterTo = vi.fn();
		renderList({
			filterFrom: '2026-12-01',
			filterTo: '2026-12-18',
			onFilterFrom,
			onFilterTo
		});

		await fireEvent.click(screen.getByRole('button', { name: /From, / }));
		await fireEvent.click(screen.getByRole('button', { name: 'Clear' }));
		expect(onFilterFrom).toHaveBeenCalledWith('');

		await fireEvent.click(screen.getByRole('button', { name: /To, / }));
		await fireEvent.click(screen.getByRole('button', { name: 'Last 7 days' }));
		expect(onFilterFrom).toHaveBeenCalled();
		expect(onFilterTo).toHaveBeenCalled();
		const from = onFilterFrom.mock.calls.at(-1)?.[0] as string;
		const to = onFilterTo.mock.calls.at(-1)?.[0] as string;
		expect(from).toMatch(/^\d{4}-\d{2}-\d{2}$/);
		expect(to).toMatch(/^\d{4}-\d{2}-\d{2}$/);
	});
});
