/** Fallback move-grade bands, matching GET /api/v1/config/grades.
 * A loss strictly below maxLoss takes that label. Blunder has no ceiling.
 * Live bands start here and update via setGradeBands when the API responds.
 */
export type GradeLabel = 'top' | 'good' | 'doubtful' | 'error' | 'blunder';

export type GradeBand = { label: GradeLabel; maxLoss: number | null };

const GRADE_LABELS: GradeLabel[] = ['top', 'good', 'doubtful', 'error', 'blunder'];

export const FALLBACK_GRADE_BANDS: readonly GradeBand[] = [
	{ label: 'top', maxLoss: 0.01 },
	{ label: 'good', maxLoss: 0.02 },
	{ label: 'doubtful', maxLoss: 0.04 },
	{ label: 'error', maxLoss: 0.08 },
	{ label: 'blunder', maxLoss: null }
];

export const GRADE_BANDS: GradeBand[] = cloneBands(FALLBACK_GRADE_BANDS);

function cloneBands(bands: readonly GradeBand[]): GradeBand[] {
	return bands.map((band) => ({ label: band.label, maxLoss: band.maxLoss }));
}

/** Replace live bands when the payload is ordered and complete. Bad input is ignored. */
export function setGradeBands(bands: unknown): boolean {
	const parsed = parseGradeBands(bands);
	if (!parsed) return false;
	GRADE_BANDS.splice(0, GRADE_BANDS.length, ...parsed);
	return true;
}

function parseGradeBands(bands: unknown): GradeBand[] | null {
	if (!Array.isArray(bands) || bands.length !== GRADE_LABELS.length) return null;
	const out: GradeBand[] = [];
	let prev: number | undefined;
	for (let i = 0; i < bands.length; i++) {
		const row = bands[i];
		if (!row || typeof row !== 'object') return null;
		const label = (row as { label?: unknown }).label;
		const maxLoss = (row as { maxLoss?: unknown }).maxLoss;
		const expected = GRADE_LABELS[i];
		if (label !== expected) return null;
		const last = i === bands.length - 1;
		if (last) {
			if (maxLoss !== null) return null;
			out.push({ label: expected, maxLoss: null });
			continue;
		}
		if (typeof maxLoss !== 'number' || !Number.isFinite(maxLoss)) return null;
		if (prev !== undefined && !(maxLoss > prev)) return null;
		prev = maxLoss;
		out.push({ label: expected, maxLoss });
	}
	return out;
}

export function gradeFromLoss(loss: number): GradeLabel {
	for (const band of GRADE_BANDS) {
		if (band.maxLoss == null || loss < band.maxLoss) return band.label;
	}
	return 'blunder';
}

/** Capitalized label for the analyze / quiz candidate list. */
export function gradeWord(label: string): string {
	switch (label) {
		case 'top':
			return 'Top';
		case 'good':
			return 'Good';
		case 'doubtful':
			return 'Doubtful';
		case 'error':
			return 'Error';
		default:
			return 'Blunder';
	}
}

/** lossMilli is equity loss ×1000, the unit stored on history events. */
export function gradeFromMilli(lossMilli: number): GradeLabel {
	return gradeFromLoss(lossMilli / 1000);
}

/** Smallest lossMilli that still falls in this band. */
export function bandMinMilli(label: GradeLabel): number {
	const index = GRADE_BANDS.findIndex((band) => band.label === label);
	if (index <= 0) return 0;
	const ceiling = GRADE_BANDS[index - 1].maxLoss;
	return ceiling == null ? 0 : Math.round(ceiling * 1000);
}
