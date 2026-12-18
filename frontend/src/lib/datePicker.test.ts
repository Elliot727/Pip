import { describe, expect, it } from 'vitest';
import {
	ISO_DATE,
	WEEKDAYS,
	addDaysIso,
	compareIso,
	daysInMonth,
	formatDisplayDate,
	formatIsoDate,
	formatMonthHeading,
	isIsoDate,
	lastNDaysRange,
	monthGrid,
	parseIsoDate,
	shiftMonth,
	todayIso
} from './datePicker';

describe('parseIsoDate / formatIsoDate', () => {
	it('round-trips a valid local calendar date', () => {
		expect(parseIsoDate('2026-12-18')).toEqual({ y: 2026, m: 12, d: 18 });
		expect(formatIsoDate(2026, 12, 18)).toBe('2026-12-18');
		expect(isIsoDate('2026-02-28')).toBe(true);
	});

	it('rejects invalid calendar dates and junk', () => {
		expect(parseIsoDate('2026-02-29')).toBeNull();
		expect(parseIsoDate('2026-13-01')).toBeNull();
		expect(parseIsoDate('18/12/2026')).toBeNull();
		expect(parseIsoDate('')).toBeNull();
		expect(isIsoDate('2026-12-18T00:00:00Z')).toBe(false);
	});
});

describe('todayIso and ranges', () => {
	it('formats the local calendar day of the given now', () => {
		expect(todayIso(new Date(2026, 11, 18, 23, 15))).toBe('2026-12-18');
	});

	it('adds days across month and year boundaries', () => {
		expect(addDaysIso('2026-12-31', 1)).toBe('2027-01-01');
		expect(addDaysIso('2026-03-01', -1)).toBe('2026-02-28');
	});

	it('builds an inclusive last-N-days window', () => {
		expect(lastNDaysRange(7, new Date(2026, 11, 18))).toEqual({
			from: '2026-12-12',
			to: '2026-12-18'
		});
		expect(lastNDaysRange(30, new Date(2026, 0, 10))).toEqual({
			from: '2025-12-12',
			to: '2026-01-10'
		});
	});
});

describe('monthGrid', () => {
	it('starts Monday 29 Dec 2025 for January 2026', () => {
		const cells = monthGrid(2026, 1);
		expect(cells).toHaveLength(42);
		expect(cells[0]).toEqual({ iso: '2025-12-29', day: 29, inMonth: false });
		expect(cells[3]).toEqual({ iso: '2026-01-01', day: 1, inMonth: true });
		expect(WEEKDAYS[0]).toBe('Mo');
		expect(cells.filter((c) => c.inMonth)).toHaveLength(31);
	});
});

describe('shiftMonth and daysInMonth', () => {
	it('walks months and years', () => {
		expect(shiftMonth(2026, 12, 1)).toEqual({ year: 2027, month: 1 });
		expect(shiftMonth(2026, 1, -1)).toEqual({ year: 2025, month: 12 });
		expect(daysInMonth(2026, 2)).toBe(28);
		expect(daysInMonth(2024, 2)).toBe(29);
	});
});

describe('display helpers', () => {
	it('formats a heading and a short date in en-GB', () => {
		expect(formatMonthHeading(2026, 12, 'en-GB')).toBe('December 2026');
		expect(formatDisplayDate('2026-12-18', 'en-GB')).toBe('18 Dec 2026');
		expect(formatDisplayDate('nope')).toBe('');
	});

	it('compares ISO dates lexicographically', () => {
		expect(compareIso('2026-01-02', '2026-01-02')).toBe(0);
		expect(compareIso('2026-01-01', '2026-01-02')).toBe(-1);
		expect(compareIso('2026-02-01', '2026-01-31')).toBe(1);
		expect(ISO_DATE.test('2026-01-05')).toBe(true);
	});
});
