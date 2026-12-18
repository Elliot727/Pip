/** Local-calendar helpers for the History From/To picker. Values are YYYY-MM-DD. */

export const ISO_DATE = /^(\d{4})-(\d{2})-(\d{2})$/;

export const WEEKDAYS = ['Mo', 'Tu', 'We', 'Th', 'Fr', 'Sa', 'Su'] as const;

/** Monday-first, matching UK / European calendars. */
export const WEEK_START = 1;

export type IsoParts = { y: number; m: number; d: number };

export type CalendarCell = {
	iso: string;
	day: number;
	inMonth: boolean;
};

export function pad2(n: number): string {
	return n < 10 ? `0${n}` : String(n);
}

export function formatIsoDate(y: number, m: number, d: number): string {
	return `${String(y).padStart(4, '0')}-${pad2(m)}-${pad2(d)}`;
}

export function parseIsoDate(raw: string): IsoParts | null {
	const match = ISO_DATE.exec(raw.trim());
	if (!match) return null;
	const y = Number(match[1]);
	const m = Number(match[2]);
	const d = Number(match[3]);
	const dt = new Date(y, m - 1, d);
	if (dt.getFullYear() !== y || dt.getMonth() !== m - 1 || dt.getDate() !== d) return null;
	return { y, m, d };
}

export function isIsoDate(raw: string): boolean {
	return parseIsoDate(raw) != null;
}

export function todayIso(now = new Date()): string {
	return formatIsoDate(now.getFullYear(), now.getMonth() + 1, now.getDate());
}

export function addDaysIso(iso: string, days: number): string {
	const parts = parseIsoDate(iso);
	if (!parts) return iso;
	const dt = new Date(parts.y, parts.m - 1, parts.d);
	dt.setDate(dt.getDate() + days);
	return formatIsoDate(dt.getFullYear(), dt.getMonth() + 1, dt.getDate());
}

/** Inclusive last-N-days window in the local calendar (today counts as day 1). */
export function lastNDaysRange(n: number, now = new Date()): { from: string; to: string } {
	const to = todayIso(now);
	const from = addDaysIso(to, -(Math.max(1, n) - 1));
	return { from, to };
}

export function shiftMonth(
	year: number,
	month1: number,
	delta: number
): { year: number; month: number } {
	const dt = new Date(year, month1 - 1 + delta, 1);
	return { year: dt.getFullYear(), month: dt.getMonth() + 1 };
}

export function daysInMonth(year: number, month1: number): number {
	return new Date(year, month1, 0).getDate();
}

export function monthGrid(
	year: number,
	month1: number,
	weekStart = WEEK_START
): CalendarCell[] {
	const first = new Date(year, month1 - 1, 1);
	const offset = (first.getDay() - weekStart + 7) % 7;
	const start = new Date(year, month1 - 1, 1 - offset);
	const cells: CalendarCell[] = [];
	for (let i = 0; i < 42; i++) {
		const dt = new Date(start.getFullYear(), start.getMonth(), start.getDate() + i);
		const iso = formatIsoDate(dt.getFullYear(), dt.getMonth() + 1, dt.getDate());
		cells.push({
			iso,
			day: dt.getDate(),
			inMonth: dt.getMonth() === month1 - 1
		});
	}
	return cells;
}

export function formatDisplayDate(iso: string, locale?: string): string {
	const parts = parseIsoDate(iso);
	if (!parts) return '';
	return new Date(parts.y, parts.m - 1, parts.d).toLocaleDateString(locale, {
		day: 'numeric',
		month: 'short',
		year: 'numeric'
	});
}

export function formatMonthHeading(year: number, month1: number, locale?: string): string {
	return new Date(year, month1 - 1, 1).toLocaleDateString(locale, {
		month: 'long',
		year: 'numeric'
	});
}

export function compareIso(a: string, b: string): number {
	if (a === b) return 0;
	return a < b ? -1 : 1;
}
