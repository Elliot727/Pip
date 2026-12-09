import { parseXgid, type Position } from './api';
import { cloneBoard, encodeXGID, startingBoard, type LocalBoard, type Side } from './boardLogic';
import { CUBE_MAX, cubeOwnerOf, type CubeOwner } from './cube';

/** Money-cube values XGID encodes as exponent 0–6. PIP-217 UI will import this. @public */
export type CubeValue = 1 | 2 | 4 | 8 | 16 | 32 | 64;

export type EditorSlot = number | 'bar' | 'off';

/**
 * Hand-built position. Cube owner uses Pip's `centre` spelling; `setCube`
 * also accepts the ticket's `center`.
 */
export type EditorState = {
	board: LocalBoard;
	turn: Side;
	dice: [number, number] | null;
	cubeValue: CubeValue;
	cubeOwner: CubeOwner;
	matchLength: number;
	scoreWhite: number;
	scoreBlack: number;
	crawford: boolean;
	/** XGID money rules bits: 0 none, 1 Jacoby, 2 beavers, 3 both. Ignored in a match. */
	rules: number;
};

export type ValidationCode =
	| 'too-few-checkers-white'
	| 'too-few-checkers-black'
	| 'too-many-checkers-white'
	| 'too-many-checkers-black'
	| 'both-colors-on-point'
	| 'dice-out-of-range'
	| 'cube-of-1-owned'
	| 'invalid-cube'
	| 'score-at-or-beyond-match'
	| 'crawford-not-1-away'
	| 'negative-score'
	| 'negative-match-length'
	| 'invalid-match-length'
	| 'invalid-money-rules'
	| 'negative-bar-or-off';

export type ValidationProblem = { code: ValidationCode };

/** Parse JSON plus the cube/match fields `/position/parse` actually returns. */
export type ParsedPosition = Position & {
	cubeValue?: number;
	cubeOwner?: string;
	matchLength?: number;
	scoreWhite?: number;
	scoreBlack?: number;
	crawford?: boolean;
	rules?: number;
};

const CUBE_VALUES: readonly CubeValue[] = [1, 2, 4, 8, 16, 32, 64];

export const VALIDATION_CODES: readonly ValidationCode[] = [
	'too-few-checkers-white',
	'too-few-checkers-black',
	'too-many-checkers-white',
	'too-many-checkers-black',
	'both-colors-on-point',
	'dice-out-of-range',
	'cube-of-1-owned',
	'invalid-cube',
	'score-at-or-beyond-match',
	'crawford-not-1-away',
	'negative-score',
	'negative-match-length',
	'invalid-match-length',
	'invalid-money-rules',
	'negative-bar-or-off'
];

/** Mirrors `bg.ValidMatchLength`: money 0 or a match the MET can score (1–25). PIP-217 UI will import this. @public */
export const MAX_MATCH_LENGTH = 25;

function emptyBoard(): LocalBoard {
	return {
		points: Array(25).fill(0),
		barWhite: 0,
		barBlack: 0,
		offWhite: 0,
		offBlack: 0
	};
}

function copyDice(dice: [number, number] | null): [number, number] | null {
	return dice ? [dice[0], dice[1]] : null;
}

function cloneState(state: EditorState): EditorState {
	return {
		board: cloneBoard(state.board),
		turn: state.turn,
		dice: copyDice(state.dice),
		cubeValue: state.cubeValue,
		cubeOwner: state.cubeOwner,
		matchLength: state.matchLength,
		scoreWhite: state.scoreWhite,
		scoreBlack: state.scoreBlack,
		crawford: state.crawford,
		rules: state.rules
	};
}

function isCubeValue(value: number): value is CubeValue {
	return (CUBE_VALUES as readonly number[]).includes(value) && value <= CUBE_MAX;
}

function ownerFrom(owner: string): CubeOwner {
	if (owner === 'center') return 'centre';
	return cubeOwnerOf(owner);
}

export function startingPosition(): EditorState {
	return {
		board: startingBoard(),
		turn: 'white',
		dice: null,
		cubeValue: 1,
		cubeOwner: 'centre',
		matchLength: 0,
		scoreWhite: 0,
		scoreBlack: 0,
		crawford: false,
		rules: 0
	};
}

/** Empty board, white to play, centred 1-cube, money. Does not mutate `state`. */
export function clear(state: EditorState): EditorState {
	const next = cloneState(state);
	next.board = emptyBoard();
	next.turn = 'white';
	next.dice = null;
	next.cubeValue = 1;
	next.cubeOwner = 'centre';
	next.matchLength = 0;
	next.scoreWhite = 0;
	next.scoreBlack = 0;
	next.crawford = false;
	next.rules = 0;
	return next;
}

export function addChecker(state: EditorState, side: Side, slot: EditorSlot): EditorState {
	const next = cloneState(state);
	if (slot === 'bar') {
		if (side === 'white') next.board.barWhite += 1;
		else next.board.barBlack += 1;
		return next;
	}
	if (slot === 'off') {
		if (side === 'white') next.board.offWhite += 1;
		else next.board.offBlack += 1;
		return next;
	}
	if (slot < 1 || slot > 24 || !Number.isInteger(slot)) return next;
	const v = next.board.points[slot] ?? 0;
	if (typeof v !== 'number' || !Number.isInteger(v)) return next;
	if (side === 'white') {
		if (v < 0) return next;
		next.board.points[slot] = v + 1;
	} else {
		if (v > 0) return next;
		next.board.points[slot] = v - 1;
	}
	return next;
}

export function removeChecker(state: EditorState, side: Side, slot: EditorSlot): EditorState {
	const next = cloneState(state);
	if (slot === 'bar') {
		if (side === 'white' && next.board.barWhite > 0) next.board.barWhite -= 1;
		if (side === 'black' && next.board.barBlack > 0) next.board.barBlack -= 1;
		return next;
	}
	if (slot === 'off') {
		if (side === 'white' && next.board.offWhite > 0) next.board.offWhite -= 1;
		if (side === 'black' && next.board.offBlack > 0) next.board.offBlack -= 1;
		return next;
	}
	if (slot < 1 || slot > 24 || !Number.isInteger(slot)) return next;
	const v = next.board.points[slot] ?? 0;
	if (typeof v !== 'number' || !Number.isInteger(v)) return next;
	if (side === 'white' && v > 0) next.board.points[slot] = v - 1;
	if (side === 'black' && v < 0) next.board.points[slot] = v + 1;
	return next;
}

export function setTurn(state: EditorState, turn: Side): EditorState {
	const next = cloneState(state);
	next.turn = turn;
	return next;
}

export function setDice(state: EditorState, dice: [number, number] | null): EditorState {
	const next = cloneState(state);
	next.dice = copyDice(dice);
	return next;
}

export function setCube(state: EditorState, value: number, owner: CubeOwner | 'center'): EditorState {
	const next = cloneState(state);
	next.cubeValue = value as CubeValue;
	next.cubeOwner = ownerFrom(owner);
	return next;
}

export function setMatch(
	state: EditorState,
	match: {
		matchLength: number;
		scoreWhite: number;
		scoreBlack: number;
		crawford: boolean;
		rules?: number;
	}
): EditorState {
	const next = cloneState(state);
	next.matchLength = match.matchLength;
	next.scoreWhite = match.scoreWhite;
	next.scoreBlack = match.scoreBlack;
	next.crawford = match.crawford;
	if (match.rules !== undefined) next.rules = match.rules;
	return next;
}

function pointIsMixed(value: unknown): boolean {
	if (value != null && typeof value === 'object') {
		const rec = value as { white?: number; black?: number };
		return (rec.white ?? 0) > 0 && (rec.black ?? 0) > 0;
	}
	return typeof value !== 'number' || !Number.isFinite(value) || !Number.isInteger(value);
}

function checkerCount(board: LocalBoard, side: Side): number {
	let n = side === 'white' ? board.barWhite + board.offWhite : board.barBlack + board.offBlack;
	for (let p = 1; p <= 24; p++) {
		const v = board.points[p];
		if (typeof v !== 'number' || !Number.isFinite(v)) continue;
		if (side === 'white' && v > 0) n += v;
		else if (side === 'black' && v < 0) n += -v;
	}
	return n;
}

export function validate(state: EditorState): ValidationProblem[] {
	const problems: ValidationProblem[] = [];
	const board = state.board;
	if (board.barWhite < 0 || board.barBlack < 0 || board.offWhite < 0 || board.offBlack < 0) {
		problems.push({ code: 'negative-bar-or-off' });
	}
	for (let p = 1; p <= 24; p++) {
		if (pointIsMixed(board.points[p])) {
			problems.push({ code: 'both-colors-on-point' });
			break;
		}
	}
	const white = checkerCount(board, 'white');
	const black = checkerCount(board, 'black');
	if (white < 15) problems.push({ code: 'too-few-checkers-white' });
	if (white > 15) problems.push({ code: 'too-many-checkers-white' });
	if (black < 15) problems.push({ code: 'too-few-checkers-black' });
	if (black > 15) problems.push({ code: 'too-many-checkers-black' });

	if (state.dice) {
		const [d1, d2] = state.dice;
		if (d1 < 1 || d1 > 6 || d2 < 1 || d2 > 6 || !Number.isInteger(d1) || !Number.isInteger(d2)) {
			problems.push({ code: 'dice-out-of-range' });
		}
	}

	if (!isCubeValue(state.cubeValue)) {
		problems.push({ code: 'invalid-cube' });
	} else if (state.cubeValue === 1 && state.cubeOwner !== 'centre') {
		problems.push({ code: 'cube-of-1-owned' });
	}

	if (state.matchLength < 0 || !Number.isFinite(state.matchLength)) {
		problems.push({ code: 'negative-match-length' });
	} else if (!Number.isInteger(state.matchLength) || state.matchLength > MAX_MATCH_LENGTH) {
		problems.push({ code: 'invalid-match-length' });
	}
	const scoresBad =
		!Number.isFinite(state.scoreWhite) ||
		!Number.isFinite(state.scoreBlack) ||
		state.scoreWhite < 0 ||
		state.scoreBlack < 0;
	if (scoresBad) problems.push({ code: 'negative-score' });
	if (
		state.matchLength > 0 &&
		Number.isFinite(state.scoreWhite) &&
		Number.isFinite(state.scoreBlack) &&
		(state.scoreWhite >= state.matchLength || state.scoreBlack >= state.matchLength)
	) {
		problems.push({ code: 'score-at-or-beyond-match' });
	}
	if (
		state.crawford &&
		state.matchLength > 0 &&
		state.scoreWhite !== state.matchLength - 1 &&
		state.scoreBlack !== state.matchLength - 1
	) {
		problems.push({ code: 'crawford-not-1-away' });
	}
	if (
		state.matchLength === 0 &&
		(!Number.isInteger(state.rules) || state.rules < 0 || state.rules > 3)
	) {
		problems.push({ code: 'invalid-money-rules' });
	}
	return problems;
}

function cubeExponent(value: number): number {
	if (!Number.isFinite(value) || value < 1) return 0;
	let exp = 0;
	let v = Math.floor(value);
	while (v > 1 && v % 2 === 0) {
		v /= 2;
		exp += 1;
	}
	return exp;
}

function cubeOwnerField(owner: CubeOwner): number {
	if (owner === 'white') return 1;
	if (owner === 'black') return -1;
	return 0;
}

/**
 * Encode via `encodeXGID` for the 26-char position, turn, and dice, then splice
 * cube and match fields the cubeless encoder leaves as money defaults.
 */
export function toXGID(state: EditorState): string {
	const encoded = encodeXGID(state.board, state.turn, state.dice);
	const parts = encoded.replace(/^XGID=/i, '').split(':');
	const pos = parts[0] ?? '';
	const turn = parts[3] ?? (state.turn === 'black' ? '-1' : '1');
	const dice = parts[4] ?? '00';
	const rules = state.matchLength > 0 ? (state.crawford ? 1 : 0) : state.rules;
	return `XGID=${pos}:${cubeExponent(state.cubeValue)}:${cubeOwnerField(state.cubeOwner)}:${turn}:${dice}:${state.scoreWhite}:${state.scoreBlack}:${rules}:${state.matchLength}:10`;
}

export function stateFromParsed(position: ParsedPosition): EditorState {
	const points = Array(25).fill(0);
	for (let i = 0; i < Math.min(position.points?.length ?? 0, 25); i++) {
		points[i] = position.points[i] ?? 0;
	}
	const d0 = position.dice?.[0] ?? 0;
	const d1 = position.dice?.[1] ?? 0;
	const cube = position.cubeValue ?? 1;
	return {
		board: {
			points,
			barWhite: position.barWhite,
			barBlack: position.barBlack,
			offWhite: position.offWhite,
			offBlack: position.offBlack
		},
		turn: position.turn === 'black' ? 'black' : 'white',
		dice: d0 >= 1 && d1 >= 1 ? [d0, d1] : null,
		cubeValue: cube as CubeValue,
		cubeOwner: ownerFrom(position.cubeOwner ?? 'centre'),
		matchLength: position.matchLength ?? 0,
		scoreWhite: position.scoreWhite ?? 0,
		scoreBlack: position.scoreBlack ?? 0,
		crawford: !!position.crawford,
		rules: position.rules ?? 0
	};
}

/** Server-side check: never treat `toXGID` as authoritative on its own. */
export function confirmWithServer(xgid: string) {
	return parseXgid(xgid);
}
