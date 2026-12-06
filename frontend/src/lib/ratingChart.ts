import type { HumanRatingPoint } from './api';

/** Glicko prior for a human with no previous history row. */
export const HUMAN_RATING_PRIOR = 1500;

/** Quiz/You polyline pads empty vertical range to this band. */
export const RATING_CHART_FLOOR = 1400;
export const RATING_CHART_CEIL = 1600;

export function ratingChartRange(values: number[]): { min: number; max: number } {
	const min = Math.min(...values, RATING_CHART_FLOOR);
	const max = Math.max(...values, RATING_CHART_CEIL);
	return { min, max };
}

/** `viewBox="0 0 100 100"` polyline, same mapping as the quiz rating chart. */
export function ratingPolylinePoints(values: number[]): string {
	if (!values.length) return '';
	const { min, max } = ratingChartRange(values);
	const span = Math.max(1, max - min);
	return values
		.map((value, i) => {
			const x = values.length === 1 ? 50 : (i / (values.length - 1)) * 100;
			const y = 100 - ((value - min) / span) * 100;
			return `${x},${y}`;
		})
		.join(' ');
}

export function ratingDelta(after: number, before: number): string {
	const delta = after - before;
	return `${delta >= 0 ? '+' : ''}${delta.toFixed(1)}`;
}

export function ratingDate(at: number): string {
	return new Date(at * 1000).toLocaleDateString(undefined, {
		day: 'numeric',
		month: 'short',
		year: 'numeric'
	});
}

export function humanRatingChange(history: HumanRatingPoint[], index: number): string {
	const point = history[index];
	const before = index > 0 ? history[index - 1].rating : HUMAN_RATING_PRIOR;
	return ratingDelta(point.rating, before);
}
