/** Cube and match helpers used by the live HUD and Double/Roll chrome. */

export const CUBE_MAX = 64;

export type CubeOwner = 'centre' | 'white' | 'black';

export type MatchState = {
	length: number;
	scoreWhite: number;
	scoreBlack: number;
	crawford: boolean;
	game: number;
	over: boolean;
};

export type CubeView = {
	cubeValue?: number;
	cubeOwner?: string;
	pendingDouble?: string;
	turn?: string;
	dice?: number[];
	gameOver?: boolean;
	match?: MatchState | null;
	/** Side the person plays. Omitted is White. */
	humanColor?: string;
};

export function humanSide(color?: string): 'white' | 'black' {
	return color === 'black' ? 'black' : 'white';
}

export function normalizedCubeValue(value?: number): number {
	if (!value || value < 1) return 1;
	return value;
}

export function cubeOwnerOf(owner?: string): CubeOwner {
	if (owner === 'white' || owner === 'black') return owner;
	return 'centre';
}

/**
 * Cube value and owner from an XGID (`:exp:owner:` after the 26-char position).
 * Exponent 0–6 is 1…64. Owner 0 centre, 1 White, −1 Black. A 1-cube is centred.
 */
export function cubeFromXgid(xgid: string): { value: number; owner: CubeOwner } | null {
	const raw = xgid.trim().replace(/^XGID=/i, '');
	const fields = raw.split(':');
	if (fields.length < 3 || fields[0].length !== 26) return null;
	const exp = Number(fields[1]);
	const ownerField = Number(fields[2]);
	if (!Number.isInteger(exp) || exp < 0 || exp > 6) return null;
	if (ownerField !== 0 && ownerField !== 1 && ownerField !== -1) return null;
	if (exp === 0) return { value: 1, owner: 'centre' };
	return {
		value: 1 << exp,
		owner: ownerField === 1 ? 'white' : ownerField === -1 ? 'black' : 'centre'
	};
}

export function diceRolled(dice?: number[]): boolean {
	return !!dice && dice[0] >= 1 && dice[1] >= 1;
}

/** The person may offer before rolling: own the cube (or centre), not Crawford, not 64. */
export function canOfferDouble(g: CubeView): boolean {
	const you = humanSide(g.humanColor);
	if (g.gameOver) return false;
	if (g.turn !== you) return false;
	if (diceRolled(g.dice)) return false;
	if (g.pendingDouble) return false;
	if (g.match?.crawford) return false;
	if (normalizedCubeValue(g.cubeValue) >= CUBE_MAX) return false;
	const owner = cubeOwnerOf(g.cubeOwner);
	return owner === 'centre' || owner === you;
}

/** Human to play, no dice, and a Roll (or Double) click is required. */
export function awaitingRoll(g: CubeView): boolean {
	const you = humanSide(g.humanColor);
	if (g.gameOver || g.turn !== you) return false;
	if (diceRolled(g.dice)) return false;
	if (g.pendingDouble) return false;
	return true;
}

/**
 * Auto-roll when White cannot double: Crawford, opponent holds the cube, or 64.
 * Skip when the cube is live (money, or match not Crawford) so Double can happen.
 */
export function shouldAutoRoll(g: CubeView): boolean {
	if (!awaitingRoll(g)) return false;
	return !canOfferDouble(g);
}

/** HUD line: `3–2 · Crawford · game 6`. */
export function matchHudLine(match: MatchState): string {
	const parts = [`${match.scoreWhite}–${match.scoreBlack}`];
	if (match.crawford) parts.push('Crawford');
	if (match.over) parts.push('match over');
	else parts.push(`game ${match.game}`);
	return parts.join(' · ');
}

export function cubeFaceLabel(value: number, owner: string, pending?: string): string {
	const v = normalizedCubeValue(value);
	const where =
		owner === 'white' ? 'on White' : owner === 'black' ? 'on Black' : 'centred';
	let offer = '';
	if (pending === 'white') offer = ', White offers a double';
	else if (pending === 'black') offer = ', Black offers a double';
	return `Doubling cube ${v}, ${where}${offer}`;
}
