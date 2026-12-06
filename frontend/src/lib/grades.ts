/** Canonical move-grade bands, matching GET /api/v1/config/grades.
 * A loss strictly below maxLoss takes that label. Blunder has no ceiling.
 */
export const GRADE_BANDS = [
	{ label: 'top', maxLoss: 0.01 },
	{ label: 'good', maxLoss: 0.02 },
	{ label: 'doubtful', maxLoss: 0.04 },
	{ label: 'error', maxLoss: 0.08 },
	{ label: 'blunder', maxLoss: null }
] as const;

export type GradeLabel = (typeof GRADE_BANDS)[number]['label'];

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
