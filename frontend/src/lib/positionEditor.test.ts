import { afterEach, describe, expect, it, vi } from 'vitest';
import { startingBoard, type LocalBoard, type Side } from './boardLogic';
import type { CubeOwner } from './cube';
import {
	addChecker,
	clear,
	confirmWithServer,
	removeChecker,
	setCube,
	setDice,
	setMatch,
	setTurn,
	startingPosition,
	stateFromParsed,
	toXGID,
	validate,
	VALIDATION_CODES,
	type EditorState,
	type EditorSlot,
	type ParsedPosition,
	type ValidationCode
} from './positionEditor';

const STARTING_XGID = 'XGID=-b----E-C---eE---c-e----B-:0:0:1:00:0:0:0:0:10';
const OPENING_POS = '-b----E-C---eE---c-e----B-';

function deepFreeze<T>(value: T): T {
	if (value && typeof value === 'object' && !Object.isFrozen(value)) {
		Object.freeze(value);
		for (const child of Object.values(value as object)) deepFreeze(child);
	}
	return value;
}

function frozen(state: EditorState = startingPosition()): EditorState {
	return deepFreeze(state);
}

function codesOf(state: EditorState): ValidationCode[] {
	return validate(state).map((p) => p.code);
}

function emptyPoints(): number[] {
	return Array(25).fill(0);
}

function boardWith(points: Record<number, number>, extra: Partial<LocalBoard> = {}): LocalBoard {
	const pts = emptyPoints();
	for (const [point, count] of Object.entries(points)) pts[Number(point)] = count;
	return { points: pts, barWhite: 0, barBlack: 0, offWhite: 0, offBlack: 0, ...extra };
}

function from(partial: Partial<EditorState> & { board?: LocalBoard }): EditorState {
	const base = startingPosition();
	return {
		...base,
		...partial,
		board: partial.board ? { ...partial.board, points: [...partial.board.points] } : cloneLocal(base.board),
		dice: partial.dice === undefined ? base.dice : partial.dice ? [partial.dice[0], partial.dice[1]] : null
	};
}

function cloneLocal(board: LocalBoard): LocalBoard {
	return {
		points: [...board.points],
		barWhite: board.barWhite,
		barBlack: board.barBlack,
		offWhite: board.offWhite,
		offBlack: board.offBlack
	};
}

/** Loose XGID → editor state for invalid-id spot checks (does not call the server). */
function stateFromXgidString(id: string): EditorState {
	const raw = id.replace(/^XGID=/i, '');
	const parts = raw.split(':');
	const pos = parts[0] ?? '';
	const points = emptyPoints();
	let barWhite = 0;
	let barBlack = 0;
	for (let i = 0; i < pos.length && i < 26; i++) {
		const c = pos[i];
		if (!c || c === '-') continue;
		const code = c.charCodeAt(0);
		let n = 0;
		let white = false;
		if (code >= 65 && code <= 80) {
			n = code - 64;
			white = true;
		} else if (code >= 97 && code <= 112) {
			n = code - 96;
		} else {
			continue;
		}
		if (i === 0) barBlack = n;
		else if (i === 25) barWhite = n;
		else points[i] = white ? n : -n;
	}
	let onW = barWhite;
	let onB = barBlack;
	for (let p = 1; p <= 24; p++) {
		if (points[p] > 0) onW += points[p];
		else if (points[p] < 0) onB += -points[p];
	}
	const cubeExp = Number(parts[1]);
	const ownerN = Number(parts[2]);
	const diceField = parts[4] ?? '00';
	let dice: [number, number] | null = null;
	if (diceField !== '00') {
		dice = [Number(diceField[0] ?? '0'), Number(diceField[1] ?? '0')];
	}
	const matchLength = Number(parts[8] ?? 0);
	const rules = Number(parts[7] ?? 0);
	return {
		board: {
			points,
			barWhite,
			barBlack,
			offWhite: Math.max(0, 15 - onW),
			offBlack: Math.max(0, 15 - onB)
		},
		turn: parts[3] === '-1' ? 'black' : 'white',
		dice,
		cubeValue: (Number.isFinite(cubeExp) ? 2 ** cubeExp : 1) as EditorState['cubeValue'],
		cubeOwner: ownerN === 1 ? 'white' : ownerN === -1 ? 'black' : 'centre',
		matchLength,
		scoreWhite: Number(parts[5] ?? 0),
		scoreBlack: Number(parts[6] ?? 0),
		crawford: matchLength > 0 && rules !== 0,
		rules
	};
}

function parsePayload(state: EditorState): { position: ParsedPosition; pipWhite: number; pipBlack: number } {
	return {
		position: {
			points: [...state.board.points],
			barWhite: state.board.barWhite,
			barBlack: state.board.barBlack,
			offWhite: state.board.offWhite,
			offBlack: state.board.offBlack,
			turn: state.turn,
			dice: state.dice ?? [0, 0],
			cubeValue: state.cubeValue,
			cubeOwner: state.cubeOwner,
			matchLength: state.matchLength,
			scoreWhite: state.scoreWhite,
			scoreBlack: state.scoreBlack,
			crawford: state.crawford,
			rules: state.rules
		},
		pipWhite: 0,
		pipBlack: 0
	};
}

describe('startingPosition and clear', () => {
	it('opens on the standard money position, white to play, no dice', () => {
		const start = startingPosition();
		expect(start.board).toEqual(startingBoard());
		expect(start.turn).toBe('white');
		expect(start.dice).toBeNull();
		expect(start.cubeValue).toBe(1);
		expect(start.cubeOwner).toBe('centre');
		expect(start.matchLength).toBe(0);
		expect(start.scoreWhite).toBe(0);
		expect(start.scoreBlack).toBe(0);
		expect(start.crawford).toBe(false);
		expect(start.rules).toBe(0);
		expect(validate(start)).toEqual([]);
	});

	it('clears checkers, cube, and match without mutating the input', () => {
		const start = frozen(
			setMatch(setCube(startingPosition(), 8, 'black'), {
				matchLength: 7,
				scoreWhite: 3,
				scoreBlack: 2,
				crawford: false
			})
		);
		const emptied = clear(start);
		expect(emptied.board).toEqual(boardWith({}));
		expect(emptied.cubeValue).toBe(1);
		expect(emptied.cubeOwner).toBe('centre');
		expect(emptied.matchLength).toBe(0);
		expect(start.cubeValue).toBe(8);
		expect(start.board.points[24]).toBe(2);
	});
});

describe('addChecker / removeChecker', () => {
	it('places and removes on a point, the bar, and off', () => {
		const empty = frozen(clear(startingPosition()));
		const onPoint = addChecker(empty, 'white', 6);
		expect(onPoint.board.points[6]).toBe(1);
		expect(removeChecker(onPoint, 'white', 6).board.points[6]).toBe(0);

		const onBar = addChecker(empty, 'black', 'bar');
		expect(onBar.board.barBlack).toBe(1);
		expect(removeChecker(onBar, 'black', 'bar').board.barBlack).toBe(0);

		const off = addChecker(empty, 'white', 'off');
		expect(off.board.offWhite).toBe(1);
		expect(removeChecker(off, 'white', 'off').board.offWhite).toBe(0);
	});

	it('does not mix colours on a point or mutate the frozen input', () => {
		const start = frozen();
		const stacked = addChecker(start, 'white', 6);
		expect(stacked.board.points[6]).toBe(6);
		expect(start.board.points[6]).toBe(5);
		const mixedAttempt = addChecker(start, 'black', 6);
		expect(mixedAttempt.board.points[6]).toBe(5);
		expect(removeChecker(start, 'white', 1).board.points[1]).toBe(-2);
	});

	it('no-ops on an empty slot without mutating counts', () => {
		const start = frozen();
		expect(removeChecker(start, 'white', 'bar').board.barWhite).toBe(0);
		expect(removeChecker(start, 'black', 24).board.points[24]).toBe(2);
		expect(addChecker(start, 'white', 0).board.points[0]).toBe(0);
	});
});

describe('setters freeze their inputs', () => {
	it('setTurn, setDice, setCube, and setMatch return new state', () => {
		const start = frozen();
		const dice: [number, number] = [3, 1];
		Object.freeze(dice);
		expect(setTurn(start, 'black').turn).toBe('black');
		expect(start.turn).toBe('white');
		const withDice = setDice(start, dice);
		expect(withDice.dice).toEqual([3, 1]);
		expect(withDice.dice).not.toBe(dice);
		expect(start.dice).toBeNull();
		expect(setCube(start, 2, 'white').cubeOwner).toBe('white');
		expect(setCube(start, 4, 'center').cubeOwner).toBe('centre');
		expect(start.cubeValue).toBe(1);
		const matched = setMatch(start, {
			matchLength: 7,
			scoreWhite: 6,
			scoreBlack: 2,
			crawford: true
		});
		expect(matched.matchLength).toBe(7);
		expect(matched.crawford).toBe(true);
		expect(start.matchLength).toBe(0);
	});
});

describe('validate', () => {
	const blackOnly = boardWith({ 1: -2, 12: -5, 17: -3, 19: -5 });
	const whiteOnly = boardWith({ 24: 2, 13: 5, 8: 3, 6: 5 });

	const cases: { code: ValidationCode; state: EditorState }[] = [
		{
			code: 'too-few-checkers-white',
			state: from({ board: blackOnly })
		},
		{
			code: 'too-few-checkers-black',
			state: from({ board: whiteOnly })
		},
		{
			code: 'too-many-checkers-white',
			state: addChecker(startingPosition(), 'white', 5)
		},
		{
			code: 'too-many-checkers-black',
			state: addChecker(startingPosition(), 'black', 5)
		},
		{
			code: 'both-colors-on-point',
			state: from({
				board: boardWith({
					6: { white: 2, black: 1 } as unknown as number,
					24: 2,
					13: 5,
					8: 3,
					1: -2,
					12: -5,
					17: -3,
					19: -5
				})
			})
		},
		{
			code: 'dice-out-of-range',
			state: setDice(startingPosition(), [7, 1])
		},
		{
			code: 'cube-of-1-owned',
			state: setCube(startingPosition(), 1, 'white')
		},
		{
			code: 'invalid-cube',
			state: setCube(startingPosition(), 3, 'centre')
		},
		{
			code: 'score-at-or-beyond-match',
			state: setMatch(startingPosition(), {
				matchLength: 7,
				scoreWhite: 7,
				scoreBlack: 0,
				crawford: false
			})
		},
		{
			code: 'crawford-not-1-away',
			state: setMatch(startingPosition(), {
				matchLength: 7,
				scoreWhite: 4,
				scoreBlack: 2,
				crawford: true
			})
		},
		{
			code: 'negative-score',
			state: setMatch(startingPosition(), {
				matchLength: 7,
				scoreWhite: -1,
				scoreBlack: 0,
				crawford: false
			})
		},
		{
			code: 'negative-match-length',
			state: setMatch(startingPosition(), {
				matchLength: -3,
				scoreWhite: 0,
				scoreBlack: 0,
				crawford: false
			})
		},
		{
			code: 'invalid-match-length',
			state: setMatch(startingPosition(), {
				matchLength: 26,
				scoreWhite: 0,
				scoreBlack: 0,
				crawford: false
			})
		},
		{
			code: 'invalid-money-rules',
			state: setMatch(startingPosition(), {
				matchLength: 0,
				scoreWhite: 0,
				scoreBlack: 0,
				crawford: false,
				rules: 4
			})
		},
		{
			code: 'negative-bar-or-off',
			state: from({ board: { ...startingBoard(), barWhite: -1 } })
		}
	];

	it('has a table row for every validation code', () => {
		const covered = new Set(cases.map((c) => c.code));
		expect([...VALIDATION_CODES].sort()).toEqual([...covered].sort());
		expect(VALIDATION_CODES).toHaveLength(cases.length);
	});

	it.each(cases)('$code', ({ code, state }) => {
		expect(codesOf(frozen(state))).toContain(code);
	});

	it('accepts a legal Crawford 6-away-from-7 and a real roll', () => {
		const legal = setDice(
			setMatch(startingPosition(), {
				matchLength: 7,
				scoreWhite: 6,
				scoreBlack: 2,
				crawford: true
			}),
			[3, 1]
		);
		expect(validate(legal)).toEqual([]);
	});

	it('treats [0, 0] dice as out of range; null is the 00 roll', () => {
		expect(codesOf(setDice(startingPosition(), [0, 0]))).toContain('dice-out-of-range');
		expect(codesOf(setDice(startingPosition(), null))).not.toContain('dice-out-of-range');
	});
});

describe('toXGID', () => {
	it('round-trips the starting position to the known opening XGID', () => {
		expect(toXGID(startingPosition())).toBe(STARTING_XGID);
	});

	it('splices turn, dice, cube, and match onto encodeXGID', () => {
		const withDice = setDice(startingPosition(), [3, 1]);
		expect(toXGID(withDice)).toBe(`XGID=${OPENING_POS}:0:0:1:31:0:0:0:0:10`);
		expect(toXGID(setTurn(startingPosition(), 'black'))).toBe(
			`XGID=${OPENING_POS}:0:0:-1:00:0:0:0:0:10`
		);
		expect(toXGID(setCube(startingPosition(), 2, 'white'))).toBe(
			`XGID=${OPENING_POS}:1:1:1:00:0:0:0:0:10`
		);
		expect(
			toXGID(
				setMatch(startingPosition(), {
					matchLength: 7,
					scoreWhite: 6,
					scoreBlack: 2,
					crawford: true
				})
			)
		).toBe(`XGID=${OPENING_POS}:0:0:1:00:6:2:1:7:10`);
	});
});

describe('invalid XGIDs from xgid_test.go TestXGIDMatchRejects', () => {
	const ids = [
		`XGID=${OPENING_POS}:0:0:1:00:0:0:2:7:10`,
		`XGID=${OPENING_POS}:0:0:1:00:4:2:1:7:10`,
		`XGID=${OPENING_POS}:0:0:1:00:0:0:4:0:10`,
		`XGID=${OPENING_POS}:0:0:1:00:-1:0:0:7:10`,
		`XGID=${OPENING_POS}:0:0:1:00:0:0:0:-3:10`,
		`XGID=${OPENING_POS}:0:0:1:00:0:0:0:26:10`,
		`XGID=${OPENING_POS}:0:0:1:00:x:0:0:7:10`
	];

	it.each(ids)('validate is non-empty for %s', (id) => {
		expect(validate(stateFromXgidString(id)).length).toBeGreaterThan(0);
	});
});

describe('confirmWithServer / parseXgid round-trip', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
		vi.restoreAllMocks();
	});

	const quizBank: EditorState[] = [
		startingPosition(),
		setDice(startingPosition(), [5, 2]),
		setCube(
			from({
				board: boardWith(
					{ 1: 2, 2: 2, 3: 3, 4: 3, 5: 3, 6: 2, 12: -5, 17: -5, 19: -3 },
					{ barBlack: 2 }
				)
			}),
			2,
			'white'
		),
		setMatch(startingPosition(), {
			matchLength: 7,
			scoreWhite: 6,
			scoreBlack: 0,
			crawford: true
		})
	];

	it.each(quizBank.map((state, i) => ({ i, state })))(
		'quiz-bank position $i: parseXgid → state → toXGID',
		async ({ state }) => {
			const xgid = toXGID(state);
			vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
				expect(url).toBe('/api/v1/position/parse');
				expect(JSON.parse(String(init?.body))).toEqual({ xgid });
				return new Response(JSON.stringify(parsePayload(state)), {
					status: 200,
					headers: { 'Content-Type': 'application/json' }
				});
			});
			const parsed = await confirmWithServer(xgid);
			expect(toXGID(stateFromParsed(parsed.position))).toBe(xgid);
		}
	);
});

describe('types used by the UI ticket', () => {
	it('exports slot and side unions the setters accept', () => {
		const slot: EditorSlot = 'bar';
		const side: Side = 'black';
		const owner: CubeOwner = 'centre';
		expect(addChecker(clear(startingPosition()), side, slot).board.barBlack).toBe(1);
		expect(setCube(startingPosition(), 64, owner).cubeValue).toBe(64);
	});
});
