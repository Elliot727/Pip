import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import DatePicker from './DatePicker.svelte';

describe('DatePicker', () => {
	it('does not render a native date input', async () => {
		render(DatePicker, {
			props: { label: 'From', value: '', onChange: vi.fn() }
		});
		await fireEvent.click(screen.getByRole('button', { name: 'From, any date' }));
		expect(document.querySelector('input[type="date"]')).toBeNull();
		expect(screen.getByPlaceholderText('YYYY-MM-DD')).toBeTruthy();
	});

	it('selects a day and reports YYYY-MM-DD', async () => {
		const onChange = vi.fn();
		render(DatePicker, {
			props: { label: 'From', value: '2026-12-01', onChange }
		});

		await fireEvent.click(screen.getByRole('button', { name: /From, / }));
		const day = screen.getByRole('gridcell', { name: formatName(15, 11, 2026) });
		await fireEvent.click(day);

		expect(onChange).toHaveBeenCalledWith('2026-12-15');
		expect(screen.queryByRole('dialog')).toBeNull();
	});

	it('clears the value', async () => {
		const onChange = vi.fn();
		render(DatePicker, {
			props: { label: 'To', value: '2026-12-18', onChange }
		});

		await fireEvent.click(screen.getByRole('button', { name: /To, / }));
		await fireEvent.click(screen.getByRole('button', { name: 'Clear' }));
		expect(onChange).toHaveBeenCalledWith('');
	});

	it('applies last-7-days range presets', async () => {
		const onChange = vi.fn();
		const onRange = vi.fn();
		render(DatePicker, {
			props: { label: 'From', value: '', onChange, onRange }
		});

		await fireEvent.click(screen.getByRole('button', { name: 'From, any date' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Last 7 days' }));
		expect(onRange).toHaveBeenCalledTimes(1);
		const [from, to] = onRange.mock.calls[0] as [string, string];
		expect(from).toMatch(/^\d{4}-\d{2}-\d{2}$/);
		expect(to).toMatch(/^\d{4}-\d{2}-\d{2}$/);
		expect(from <= to).toBe(true);
	});

	it('accepts a typed ISO date and keyboard Escape', async () => {
		const onChange = vi.fn();
		render(DatePicker, {
			props: { label: 'From', value: '', onChange }
		});

		await fireEvent.click(screen.getByRole('button', { name: 'From, any date' }));
		const typed = screen.getByPlaceholderText('YYYY-MM-DD');
		await fireEvent.input(typed, { target: { value: '2026-01-05' } });
		expect(onChange).toHaveBeenCalledWith('2026-01-05');

		await fireEvent.keyDown(screen.getByRole('dialog'), { key: 'Escape' });
		expect(screen.queryByRole('dialog')).toBeNull();
	});

	it('moves the calendar month from the keyboard', async () => {
		render(DatePicker, {
			props: { label: 'From', value: '2026-12-18', onChange: vi.fn() }
		});
		await fireEvent.click(screen.getByRole('button', { name: /From, / }));
		expect(screen.getByText('December 2026')).toBeTruthy();
		await fireEvent.keyDown(screen.getByRole('dialog'), { key: 'PageDown' });
		expect(screen.getByText('January 2027')).toBeTruthy();
	});

	it('moves the day cursor with arrow keys', async () => {
		render(DatePicker, {
			props: { label: 'From', value: '2026-12-18', onChange: vi.fn() }
		});
		await fireEvent.click(screen.getByRole('button', { name: /From, / }));
		await fireEvent.keyDown(screen.getByRole('dialog'), { key: 'ArrowRight' });
		const cursorBtn = document.querySelector('button.day[tabindex="0"]');
		expect(cursorBtn?.getAttribute('data-iso')).toBe('2026-12-19');
	});
});

function formatName(day: number, monthIndex: number, year: number) {
	return new Date(year, monthIndex, day).toLocaleDateString(undefined, {
		day: 'numeric',
		month: 'short',
		year: 'numeric'
	});
}
