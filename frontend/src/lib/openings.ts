import type { Play } from './api';
import { applyPlays, formatPlay, startingBoard, type LocalBoard } from './boardLogic';

export type OpeningLesson = {
	dice: [number, number];
	preferred: Play[];
	alternatives?: Play[][];
	note: string;
};

export type OpeningGradeKind = 'preferred' | 'alternative' | 'miss';

export type OpeningGrade = {
	kind: OpeningGradeKind;
	label: string;
	preferred: Play[];
	matched?: Play[];
};

/** Non-double openings are stored high die first (3–1, not 1–3). */
export function sortedOpeningDice(dice: [number, number]): [number, number] {
	return dice[0] >= dice[1] ? [dice[0], dice[1]] : [dice[1], dice[0]];
}

export function openingRollLabel(dice: [number, number]): string {
	const [hi, lo] = sortedOpeningDice(dice);
	return `${hi}–${lo}`;
}

export function formatOpeningPlays(plays: Play[]): string {
	return plays.map((play) => formatPlay(play)).join(' · ');
}

export function openingPoints(plays: Play[]): number[] {
	return [...new Set(plays.flatMap((play) => [play.from, play.to]).filter((point) => point > 0))];
}

function sameBoard(a: LocalBoard, b: LocalBoard): boolean {
	return (
		a.barWhite === b.barWhite &&
		a.barBlack === b.barBlack &&
		a.offWhite === b.offWhite &&
		a.offBlack === b.offBlack &&
		a.points.every((value, i) => value === b.points[i])
	);
}

/** True when both play lists reach the same opening position, ignoring hop order. */
export function sameOpeningPlays(a: Play[], b: Play[]): boolean {
	return sameBoard(applyPlays(startingBoard(), a), applyPlays(startingBoard(), b));
}

export function gradeOpening(lesson: OpeningLesson, plays: Play[]): OpeningGrade {
	if (sameOpeningPlays(plays, lesson.preferred)) {
		return { kind: 'preferred', label: 'preferred', preferred: lesson.preferred };
	}
	for (const alternative of lesson.alternatives ?? []) {
		if (sameOpeningPlays(plays, alternative)) {
			return {
				kind: 'alternative',
				label: 'sound alternative',
				preferred: lesson.preferred,
				matched: alternative
			};
		}
	}
	return { kind: 'miss', label: 'not in the book', preferred: lesson.preferred };
}

export function openingGradeLine(grade: OpeningGrade): string {
	const preferred = formatOpeningPlays(grade.preferred);
	if (grade.kind === 'preferred') return `Correct · preferred · ${preferred}`;
	if (grade.kind === 'alternative') return `Sound alternative · Preferred: ${preferred}`;
	return `Not in the book · Preferred: ${preferred}`;
}

export function openingResultBanner(grade: OpeningGrade, note: string): string {
	return `${openingGradeLine(grade)} · ${note}`;
}

export function nextOpeningIndex(index: number, count: number): number {
	if (count <= 0) return 0;
	return ((index % count) + count + 1) % count;
}
