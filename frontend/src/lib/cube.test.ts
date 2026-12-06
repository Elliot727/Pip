import { describe, expect, it } from 'vitest';
import {
	awaitingRoll,
	canOfferDouble,
	cubeFaceLabel,
	cubeFromXgid,
	cubeOwnerOf,
	diceRolled,
	matchHudLine,
	normalizedCubeValue,
	shouldAutoRoll,
	type CubeView
} from './cube';

function view(partial: CubeView = {}): CubeView {
	return {
		cubeValue: 1,
		cubeOwner: 'centre',
		turn: 'white',
		dice: [0, 0],
		gameOver: false,
		...partial
	};
}

describe('cube helpers', () => {
	it('treats missing or zero cube value as 1', () => {
		expect(normalizedCubeValue(undefined)).toBe(1);
		expect(normalizedCubeValue(0)).toBe(1);
		expect(normalizedCubeValue(8)).toBe(8);
	});

	it('maps owner strings, defaulting to centre', () => {
		expect(cubeOwnerOf('white')).toBe('white');
		expect(cubeOwnerOf('black')).toBe('black');
		expect(cubeOwnerOf('centre')).toBe('centre');
		expect(cubeOwnerOf(undefined)).toBe('centre');
		expect(cubeOwnerOf('other')).toBe('centre');
	});

	it('reads cube value and owner from an XGID', () => {
		const pos = '-'.repeat(26);
		expect(cubeFromXgid(`XGID=${pos}:0:0:1:31:0:0:0:0:10`)).toEqual({ value: 1, owner: 'centre' });
		expect(cubeFromXgid(`${pos}:1:-1:1:31:0:0:0:0:10`)).toEqual({ value: 2, owner: 'black' });
		expect(cubeFromXgid(`XGID=${pos}:3:1:1:00:0:0:0:0:10`)).toEqual({ value: 8, owner: 'white' });
		expect(cubeFromXgid(`XGID=${pos}:0:1:1:31:0:0:0:0:10`)).toEqual({ value: 1, owner: 'centre' });
		expect(cubeFromXgid('not an xgid')).toBeNull();
		expect(cubeFromXgid(`XGID=${pos}:7:0:1:31:0:0:0:0:10`)).toBeNull();
	});

	it('detects a live roll vs empty dice', () => {
		expect(diceRolled([3, 1])).toBe(true);
		expect(diceRolled([0, 0])).toBe(false);
		expect(diceRolled([6, 0])).toBe(false);
		expect(diceRolled(undefined)).toBe(false);
	});
});

describe('canOfferDouble', () => {
	it('allows a money-game double on White’s turn with no dice and a centred cube', () => {
		expect(canOfferDouble(view())).toBe(true);
		expect(canOfferDouble(view({ cubeOwner: 'white', cubeValue: 2 }))).toBe(true);
	});

	it('blocks once the dice are up, it is not White, or the game is over', () => {
		expect(canOfferDouble(view({ dice: [3, 1] }))).toBe(false);
		expect(canOfferDouble(view({ turn: 'black' }))).toBe(false);
		expect(canOfferDouble(view({ gameOver: true }))).toBe(false);
	});

	it('allows a Black seat to double on Black’s empty-dice turn', () => {
		expect(canOfferDouble(view({ turn: 'black', humanColor: 'black' }))).toBe(true);
		expect(canOfferDouble(view({ turn: 'white', humanColor: 'black' }))).toBe(false);
		expect(canOfferDouble(view({ turn: 'black', humanColor: 'black', cubeOwner: 'black', cubeValue: 2 }))).toBe(true);
		expect(canOfferDouble(view({ turn: 'black', humanColor: 'black', cubeOwner: 'white', cubeValue: 2 }))).toBe(false);
	});

	it('blocks Crawford, a maxed cube, Black’s cube, and a live offer', () => {
		expect(canOfferDouble(view({ match: { length: 7, scoreWhite: 6, scoreBlack: 2, crawford: true, game: 5, over: false } }))).toBe(
			false
		);
		expect(canOfferDouble(view({ cubeValue: 64 }))).toBe(false);
		expect(canOfferDouble(view({ cubeOwner: 'black', cubeValue: 2 }))).toBe(false);
		expect(canOfferDouble(view({ pendingDouble: 'black' }))).toBe(false);
	});
});

describe('shouldAutoRoll', () => {
	it('does not auto-roll when the cube is live (money, or match not Crawford)', () => {
		expect(shouldAutoRoll(view())).toBe(false);
		expect(
			shouldAutoRoll(
				view({
					match: { length: 7, scoreWhite: 3, scoreBlack: 2, crawford: false, game: 6, over: false }
				})
			)
		).toBe(false);
	});

	it('auto-rolls when White cannot double (Crawford, opponent cube, max cube)', () => {
		expect(
			shouldAutoRoll(
				view({
					match: { length: 7, scoreWhite: 6, scoreBlack: 2, crawford: true, game: 5, over: false }
				})
			)
		).toBe(true);
		expect(shouldAutoRoll(view({ cubeOwner: 'black', cubeValue: 4 }))).toBe(true);
		expect(shouldAutoRoll(view({ cubeValue: 64, cubeOwner: 'white' }))).toBe(true);
	});

	it('never auto-rolls with dice, a pending offer, Black to play, or a finished game', () => {
		expect(shouldAutoRoll(view({ dice: [5, 2] }))).toBe(false);
		expect(shouldAutoRoll(view({ pendingDouble: 'black', cubeOwner: 'black', cubeValue: 2 }))).toBe(
			false
		);
		expect(shouldAutoRoll(view({ turn: 'black' }))).toBe(false);
		expect(shouldAutoRoll(view({ gameOver: true }))).toBe(false);
	});
});

describe('awaitingRoll', () => {
	it('is true on White’s empty-dice turn and false otherwise', () => {
		expect(awaitingRoll(view())).toBe(true);
		expect(awaitingRoll(view({ dice: [2, 1] }))).toBe(false);
		expect(awaitingRoll(view({ turn: 'black' }))).toBe(false);
	});

	it('is true on Black’s empty-dice turn when sitting as Black', () => {
		expect(awaitingRoll(view({ turn: 'black', humanColor: 'black' }))).toBe(true);
		expect(awaitingRoll(view({ turn: 'white', humanColor: 'black' }))).toBe(false);
	});
});

describe('matchHudLine', () => {
	it('formats score, Crawford, and game number', () => {
		expect(
			matchHudLine({ length: 7, scoreWhite: 3, scoreBlack: 2, crawford: true, game: 6, over: false })
		).toBe('3–2 · Crawford · game 6');
		expect(
			matchHudLine({ length: 7, scoreWhite: 1, scoreBlack: 0, crawford: false, game: 2, over: false })
		).toBe('1–0 · game 2');
		expect(
			matchHudLine({ length: 7, scoreWhite: 7, scoreBlack: 4, crawford: false, game: 8, over: true })
		).toBe('7–4 · match over');
	});
});

describe('cubeFaceLabel', () => {
	it('names value, owner side, and a pending offer', () => {
		expect(cubeFaceLabel(1, 'centre')).toBe('Doubling cube 1, centred');
		expect(cubeFaceLabel(4, 'white')).toBe('Doubling cube 4, on White');
		expect(cubeFaceLabel(2, 'black', 'white')).toBe(
			'Doubling cube 2, on Black, White offers a double'
		);
	});
});
