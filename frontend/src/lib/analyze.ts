import type { Play } from './api';
import type { LocalBoard } from './boardLogic';
import { cubeFromXgid, type CubeOwner } from './cube';
import { gradeFromLoss, type GradeLabel } from './grades';

/** One ranked line from POST /api/v1/analyze, with plays always an array. */
type RankedCandidate = {
	plays: Play[];
	notation: string;
	equity: number;
	loss: number;
	win: number;
	gammon: number;
	backgammon: number;
	grade: string;
};

export type AnalysisView = {
	equityType: string;
	candidates: RankedCandidate[];
	bestIndex: number;
	playedIndex?: number;
	rating?: number;
	ratingChange?: number;
};

/** Plain text for a graded answer. Empty when this response did not rate it, or the rating did not change. */
export function quizRatingText(rating?: number, change?: number): string {
	if (typeof rating !== 'number' || typeof change !== 'number' || change === 0) return '';
	const sign = change >= 0 ? '+' : '';
	return ` · rating ${rating.toFixed(1)} (${sign}${change.toFixed(1)})`;
}

type RawCandidate = Omit<RankedCandidate, 'plays'> & { plays: Play[] | null };

/** Grade label from the shared bands. Loss cutoffs live only in that module. */
export function moveGrade(loss: number): GradeLabel {
	return gradeFromLoss(loss);
}

export function dicePair(a: number, b: number): [number, number] | null {
	if (!Number.isInteger(a) || !Number.isInteger(b)) return null;
	if (a < 1 || a > 6 || b < 1 || b > 6) return null;
	return [a, b];
}

/** Dice from an XGID's dice field, or null when that field is missing or 00. */
export function diceFromXgid(xgid: string): [number, number] | null {
	const raw = xgid.trim().replace(/^XGID=/i, '');
	const fields = raw.split(':');
	if (fields.length < 5 || fields[0].length !== 26) return null;
	const dice = fields[4];
	if (dice.length < 2) return null;
	return dicePair(Number(dice[0]), Number(dice[1]));
}

/** Cube, match, and score as `POST /api/v1/game/xgid` (`LoadXGID` + `adoptMatch`) applies them. */
export type XgidFields = {
	dice: [number, number] | null;
	cubeValue: number | null;
	cubeOwner: CubeOwner | null;
	matchLength: number | null;
	scoreWhite: number | null;
	scoreBlack: number | null;
	crawford: boolean;
	/** One toast: dice plus what loadXGID applies. Empty when the id does not parse. */
	message: string;
};

const emptyXgidFields = (): XgidFields => ({
	dice: null,
	cubeValue: null,
	cubeOwner: null,
	matchLength: null,
	scoreWhite: null,
	scoreBlack: null,
	crawford: false,
	message: ''
});

/** MET max; `ValidMatchLength` rejects anything above this, so we do not claim it applied. */
const XGID_MATCH_MAX = 25;

function xgidNonNeg(raw: string | undefined): number | null {
	if (raw == null || raw === '') return 0;
	if (!/^\d+$/.test(raw)) return null;
	return Number(raw);
}

function cubePlace(owner: CubeOwner): string {
	if (owner === 'white') return 'on White';
	if (owner === 'black') return 'on Black';
	return 'centred';
}

/**
 * Dice plus cube/match as the live load actually applies them.
 * Cube value/owner and match score land on the session (`ParseXGID`, `adoptMatch`).
 * Money (match length 0) drops the match HUD, so a money score is ignored.
 * Max cube is ignored on read and is not mentioned.
 */
export function describeXgidFields(xgid: string): XgidFields {
	const raw = xgid.trim().replace(/^XGID=/i, '');
	const fields = raw.split(':');
	if (fields.length < 5 || fields[0].length !== 26) return emptyXgidFields();

	const dice = diceFromXgid(xgid);
	const cube = cubeFromXgid(xgid);
	if (!cube) return emptyXgidFields();
	const scoreWhite = xgidNonNeg(fields[5]);
	const scoreBlack = xgidNonNeg(fields[6]);
	const rules = xgidNonNeg(fields[7]);
	const matchLength = xgidNonNeg(fields[8]);
	if (scoreWhite == null || scoreBlack == null || rules == null || matchLength == null) {
		return emptyXgidFields();
	}
	if (matchLength > XGID_MATCH_MAX) return emptyXgidFields();

	let crawford = false;
	if (matchLength > 0) {
		if (rules !== 0 && rules !== 1) return emptyXgidFields();
		if (rules === 1 && scoreWhite !== matchLength - 1 && scoreBlack !== matchLength - 1) {
			return emptyXgidFields();
		}
		crawford = rules === 1;
	} else if (rules > 3) {
		return emptyXgidFields();
	}

	const parts: string[] = [];
	if (dice) parts.push(`Dice ${dice[0]}–${dice[1]}`);
	if (cube.value !== 1 || cube.owner !== 'centre') {
		parts.push(`cube ${cube.value} ${cubePlace(cube.owner)} applied`);
	}
	if (matchLength > 0) {
		let match = `${matchLength}-pt ${scoreWhite}–${scoreBlack}`;
		if (crawford) match += ' Crawford';
		parts.push(`${match} applied`);
	} else {
		parts.push('money applied');
		if (scoreWhite > 0 || scoreBlack > 0) {
			parts.push(`score ${scoreWhite}–${scoreBlack} ignored`);
		}
	}

	return {
		dice,
		cubeValue: cube.value,
		cubeOwner: cube.owner,
		matchLength,
		scoreWhite,
		scoreBlack,
		crawford,
		message: parts.join(' · ')
	};
}

export type AnalyzeKind = 'checkers' | 'cube';

export type CubeView = {
	equityType: string;
	noDouble: number;
	doubleTake: number;
	doublePass: number;
	action: string;
};

export type AnalyzeBody = {
	xgid: string;
	dice: [number, number];
	played?: { plays: Play[] };
	ranked?: boolean;
	mode?: 'cube';
	depth?: string;
};

export type CubeAnalyzeBody = {
	xgid: string;
	dice: [number, number];
	mode: 'cube';
};

/** Body for POST /api/v1/analyze. Cube mode is before the roll (dice 00). An empty played list is omitted. */
export function analyzePayload(
	xgid: string,
	dice: [number, number],
	played: Play[] | null | undefined,
	ranked: boolean,
	mode: 'cube'
): CubeAnalyzeBody;
export function analyzePayload(
	xgid: string,
	dice: [number, number],
	played?: Play[] | null | undefined,
	ranked?: boolean,
	mode?: 'cube',
	depth?: string
): AnalyzeBody;
export function analyzePayload(
	xgid: string,
	dice: [number, number],
	played?: Play[] | null | undefined,
	ranked = false,
	mode?: 'cube',
	depth?: string
): AnalyzeBody | CubeAnalyzeBody {
	if (mode === 'cube') {
		return { xgid: xgid.trim(), dice: [0, 0], mode: 'cube' };
	}
	const body: AnalyzeBody = {
		xgid: xgid.trim(),
		dice: [dice[0], dice[1]]
	};
	if (played && played.length > 0) {
		body.played = { plays: played.map((p) => ({ from: p.from, to: p.to })) };
	}
	if (ranked) body.ranked = true;
	const id = depth?.trim();
	if (id) body.depth = id;
	return body;
}

export function normalizeCube(result: {
	equityType: string;
	noDouble: number;
	doubleTake: number;
	doublePass: number;
	action: string;
}): CubeView {
	return {
		equityType: result.equityType,
		noDouble: result.noDouble,
		doubleTake: result.doubleTake,
		doublePass: result.doublePass,
		action: result.action
	};
}

/** Money: stake units. Match: match-winning chance as a percent. */
export function formatCubeValue(n: number, equityType: string): string {
	if (equityType === 'cubeful-match') return `${(n * 100).toFixed(1)}%`;
	return n.toFixed(3);
}

export function cubeKindLabel(equityType: string): string {
	if (equityType === 'cubeful-match') return 'Match winning chance';
	return 'Money, current stake';
}

export function cubeActionLabel(action: string): string {
	switch (action) {
		case 'no double':
			return 'No double';
		case 'double-take':
			return 'Take';
		case 'double-pass':
			return 'Pass';
		case 'too good':
			return 'Too good';
		default:
			return action;
	}
}

/** Which market row the action points at. Too good is a no-double. Beavers stay off. */
export function cubeHighlight(action: string): 'noDouble' | 'take' | 'pass' | null {
	if (action === 'double-take') return 'take';
	if (action === 'double-pass') return 'pass';
	if (action === 'no double' || action === 'too good') return 'noDouble';
	return null;
}

export function normalizeLegalMoves(
	moves: { plays: Play[] | null | undefined }[] | null | undefined
): { plays: Play[] }[] {
	return (moves ?? []).map((m) => ({ plays: m.plays ?? [] }));
}

/** Plays to send as `played`, or null when the turn was not a real checker move. */
export function playedPlays(done: { plays: Play[] } | null): Play[] | null {
	if (!done || done.plays.length === 0) return null;
	return done.plays;
}

export function normalizeAnalysis(result: {
	equityType: string;
	candidates: RawCandidate[] | null;
	bestIndex: number;
	playedIndex?: number;
	rating?: number;
	ratingChange?: number;
}): AnalysisView {
	return {
		equityType: result.equityType,
		bestIndex: result.bestIndex,
		playedIndex: result.playedIndex,
		rating: result.rating,
		ratingChange: result.ratingChange,
		candidates: (result.candidates ?? []).map((c) => ({ ...c, plays: c.plays ?? [] }))
	};
}

export function boardFromPosition(position: {
	points: number[];
	barWhite: number;
	barBlack: number;
	offWhite: number;
	offBlack: number;
}): LocalBoard {
	return {
		points: [...position.points],
		barWhite: position.barWhite,
		barBlack: position.barBlack,
		offWhite: position.offWhite,
		offBlack: position.offBlack
	};
}

/** Row to mark as the user's move. Out-of-range indexes are not a highlight. */
export function highlightedRank(playedIndex: number | null | undefined, count: number): number | null {
	if (playedIndex == null || !Number.isInteger(playedIndex)) return null;
	if (playedIndex < 0 || playedIndex >= count) return null;
	return playedIndex;
}

/**
 * Plays for POST /api/v1/apply.
 * An empty ranking is a forced pass, so the body plays are empty.
 */
export function continuePlays(
	candidates: { plays: Play[] | null | undefined }[],
	chosenIndex: number
): Play[] {
	if (candidates.length === 0) return [];
	const index = chosenIndex >= 0 && chosenIndex < candidates.length ? chosenIndex : 0;
	return [...(candidates[index].plays ?? [])];
}
