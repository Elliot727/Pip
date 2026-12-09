/** Gamelog / history human colour. 1 = White, 2 = Black. Unknown (0 / omitted) is White. */

export const HUMAN_WHITE = 1;
export const HUMAN_BLACK = 2;

export type HumanSide = typeof HUMAN_WHITE | typeof HUMAN_BLACK;

export type HumanSideSource = {
	humanSide?: 'white' | 'black' | 0 | 1 | 2 | string;
	winner?: string;
	log?: { header?: { humanSide?: 'white' | 'black' | number } };
};

export function humanSideOf(game: HumanSideSource | null | undefined): HumanSide {
	const raw = game?.humanSide ?? game?.log?.header?.humanSide;
	if (raw === 'black' || raw === HUMAN_BLACK || raw === '2') return HUMAN_BLACK;
	return HUMAN_WHITE;
}

export function isHumanEventSide(side: number | undefined, human: HumanSide): boolean {
	return (side ?? HUMAN_WHITE) === human;
}

export function humanSideName(human: HumanSide): 'white' | 'black' {
	return human === HUMAN_BLACK ? 'black' : 'white';
}

export function humanWon(winner: string | number | undefined, human: HumanSide): boolean {
	if (winner === 'white' || winner === HUMAN_WHITE) return human === HUMAN_WHITE;
	if (winner === 'black' || winner === HUMAN_BLACK) return human === HUMAN_BLACK;
	return false;
}

export function botWon(winner: string | number | undefined, human: HumanSide): boolean {
	if (winner === 'white' || winner === HUMAN_WHITE) return human === HUMAN_BLACK;
	if (winner === 'black' || winner === HUMAN_BLACK) return human === HUMAN_WHITE;
	return false;
}

export function youOrBot(eventSide: number | undefined, human: HumanSide): 'You' | 'Bot' {
	return isHumanEventSide(eventSide, human) ? 'You' : 'Bot';
}
