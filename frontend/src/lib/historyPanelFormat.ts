import type { HistoryGradeFilter, Play } from '$lib/api';
import type { GradeBand } from '$lib/analytics';
import { gradeFromMilli } from '$lib/grades';
import { isHumanEventSide, type HumanSide } from '$lib/humanSide';
import { cubeEventLabel, isCubeKind } from '$lib/replay';

export const GRADE_FILTERS: { value: HistoryGradeFilter; label: string }[] = [
	{ value: 'top', label: 'Top' },
	{ value: 'good', label: 'Good' },
	{ value: 'doubtful', label: 'Doubtful' },
	{ value: 'error', label: 'Error' },
	{ value: 'blunder', label: 'Blunder' }
];

export const MIX_ORDER: { key: GradeBand; label: string }[] = [
	{ key: 'top', label: 'Top' },
	{ key: 'good', label: 'Good' },
	{ key: 'doubtful', label: 'Doubtful' },
	{ key: 'error', label: 'Error' },
	{ key: 'blunder', label: 'Blunder' }
];

export function fmtTime(unix: number) {
	try {
		return new Date(unix * 1000).toLocaleString();
	} catch {
		return String(unix);
	}
}

export function mdCell(value: string) {
	return value.replaceAll('|', '\\|').replaceAll('\n', ' ');
}

export function gradeLoss(lossMilli?: number) {
	if (lossMilli == null) return null;
	const label = gradeFromMilli(lossMilli);
	// The log has always printed this band as "optimal".
	return label === 'top' ? 'optimal' : label;
}

export function playLabel(plays: Play[]) {
	return plays.map((p) => `${p.from || 'bar'}→${p.to || 'off'}`).join(' ');
}

export function wgbLabel(c: { winMilli?: number; gammonMilli?: number; bgMilli?: number }) {
	if (c.winMilli == null) return '';
	const pct = (m?: number) => `${Math.round((m ?? 0) / 10)}%`;
	return ` · W ${pct(c.winMilli)} G ${pct(c.gammonMilli)} BG ${pct(c.bgMilli)}`;
}

export function kindLabel(k: number) {
	if (k === 1) return 'move';
	if (k === 2) return 'pass';
	if (k === 3) return 'end';
	if (isCubeKind(k)) return cubeEventLabel(k);
	return `k${k}`;
}

export function sideLabel(s: number | undefined, human: HumanSide) {
	if (s !== 1 && s !== 2) return '';
	return isHumanEventSide(s, human) ? 'You' : 'Bot';
}
