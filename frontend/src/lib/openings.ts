import type { Play } from './api';

export type OpeningLesson = {
	dice: [number, number];
	preferred: Play[];
	alternatives?: Play[][];
	explanation: string;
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

export function openingKey(dice: [number, number]) { return `${dice[0]}-${dice[1]}`; }
