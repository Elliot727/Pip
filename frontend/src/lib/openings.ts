import type { Play } from './api';
import { applyPlays, formatPlay, startingBoard, type LocalBoard } from './boardLogic';

export type OpeningLesson = {
	dice: [number, number];
	preferred: Play[];
	alternatives?: Play[][];
	explanation: string;
};

export type OpeningGradeKind = 'preferred' | 'alternative' | 'miss';

export type OpeningGrade = {
	kind: OpeningGradeKind;
	label: string;
	preferred: Play[];
	matched?: Play[];
};

// Curated money-play opening moves. Alternatives are deliberately limited to
// sound, commonly taught choices rather than every legal move.
export const OPENINGS: OpeningLesson[] = [
	{ dice: [2, 1], preferred: [{ from: 13, to: 11 }, { from: 6, to: 5 }], alternatives: [[{ from: 24, to: 23 }, { from: 13, to: 11 }]], explanation: 'Splits a back checker and brings a builder down. The slotting play is the more ambitious alternative.' },
	{ dice: [3, 1], preferred: [{ from: 8, to: 5 }, { from: 6, to: 5 }], explanation: 'Makes the 5-point, the most valuable point in your inner board.' },
	{ dice: [3, 2], preferred: [{ from: 24, to: 21 }, { from: 13, to: 11 }], explanation: 'Splits the back checkers and develops a builder from the midpoint.' },
	{ dice: [4, 1], preferred: [{ from: 24, to: 23 }, { from: 13, to: 9 }], alternatives: [[{ from: 13, to: 9 }, { from: 6, to: 5 }]], explanation: 'Splits safely while bringing down a useful builder. Slotting the 5-point is the aggressive alternative.' },
	{ dice: [4, 2], preferred: [{ from: 8, to: 4 }, { from: 6, to: 4 }], explanation: 'Makes the 4-point and strengthens your home board immediately.' },
	{ dice: [4, 3], preferred: [{ from: 24, to: 21 }, { from: 13, to: 9 }], explanation: 'Combines a back-checker split with development from the midpoint.' },
	{ dice: [5, 1], preferred: [{ from: 24, to: 23 }, { from: 13, to: 8 }], explanation: 'Splits a back checker and adds another checker to the useful 8-point.' },
	{ dice: [5, 2], preferred: [{ from: 13, to: 8 }, { from: 13, to: 11 }], alternatives: [[{ from: 24, to: 22 }, { from: 13, to: 8 }]], explanation: 'Brings two builders down efficiently; splitting with the 2 is also a sound strategic choice.' },
	{ dice: [5, 3], preferred: [{ from: 8, to: 3 }, { from: 6, to: 3 }], explanation: 'Makes the 3-point, giving you a second home-board point.' },
	{ dice: [5, 4], preferred: [{ from: 24, to: 20 }, { from: 13, to: 8 }], explanation: 'Splits to the opponent’s 5-point and develops a checker to the 8-point.' },
	{ dice: [6, 1], preferred: [{ from: 13, to: 7 }, { from: 8, to: 7 }], explanation: 'Makes the bar point, extending your prime and controlling a key landing point.' },
	{ dice: [6, 2], preferred: [{ from: 24, to: 18 }, { from: 13, to: 11 }], explanation: 'Runs one back checker to safety while developing a builder.' },
	{ dice: [6, 3], preferred: [{ from: 24, to: 18 }, { from: 13, to: 10 }], explanation: 'Runs one back checker and brings a checker into the outer board.' },
	{ dice: [6, 4], preferred: [{ from: 24, to: 18 }, { from: 13, to: 9 }], explanation: 'Runs a back checker and develops a builder from the midpoint.' },
	{ dice: [6, 5], preferred: [{ from: 24, to: 18 }, { from: 18, to: 13 }], explanation: 'Uses both dice to run one back checker all the way to the midpoint.' }
];

export function openingKey(dice: [number, number]) {
	return `${dice[0]}-${dice[1]}`;
}

/** Non-double openings are stored high die first (3–1, not 1–3). */
export function sortedOpeningDice(dice: [number, number]): [number, number] {
	return dice[0] >= dice[1] ? [dice[0], dice[1]] : [dice[1], dice[0]];
}

export function openingRollLabel(dice: [number, number]): string {
	const [hi, lo] = sortedOpeningDice(dice);
	return `${hi}–${lo}`;
}

export function findOpening(dice: [number, number]): OpeningLesson | undefined {
	const key = openingKey(sortedOpeningDice(dice));
	return OPENINGS.find((lesson) => openingKey(lesson.dice) === key);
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

export function openingResultBanner(grade: OpeningGrade, explanation: string): string {
	return `${openingGradeLine(grade)} · ${explanation}`;
}

export function nextOpeningIndex(index: number, count = OPENINGS.length): number {
	if (count <= 0) return 0;
	return ((index % count) + count + 1) % count;
}
