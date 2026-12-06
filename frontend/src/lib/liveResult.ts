/** Live finish stake from Public JSON, or the history string `resigned`. */
export type GameResultField = string | { winner?: string; points?: number } | null;

export function isResignedResult(result?: GameResultField, message?: string): boolean {
	if (result === 'resigned') return true;
	return typeof message === 'string' && message.startsWith('You resigned');
}

function humanWon(game: { winner?: string; humanColor?: string }): boolean {
	const you = game.humanColor === 'black' ? 'black' : 'white';
	return game.winner === you;
}

export function resultHeadline(game: {
	result?: GameResultField;
	message?: string;
	winner?: string;
	botName?: string;
	humanColor?: string;
}): string {
	if (isResignedResult(game.result, game.message)) return 'You resigned';
	if (humanWon(game)) return 'You won';
	if (game.botName) return `${game.botName} won`;
	return 'Bot won';
}

export function resultStoryLead(game: {
	result?: GameResultField;
	message?: string;
	winner?: string;
	botName?: string;
	humanColor?: string;
}): string {
	if (isResignedResult(game.result, game.message)) return 'You resigned.';
	if (humanWon(game)) return 'You converted the position for the win.';
	if (game.botName) return `${game.botName} took the game.`;
	return 'The bot took the game.';
}

export function resultShareTitle(game: {
	result?: GameResultField;
	message?: string;
	winner?: string;
	humanColor?: string;
}): string {
	if (isResignedResult(game.result, game.message)) return 'Resigned';
	if (humanWon(game)) return 'Victory';
	return 'Game complete';
}

/** Stats lines on the export PNG. Same facts as the result card, including seed. */
export function resultShareFacts(game: {
	match?: { scoreWhite: number; scoreBlack: number; crawford?: boolean };
	result?: GameResultField;
	offWhite?: number;
	offBlack?: number;
	pipWhite?: number;
	pipBlack?: number;
	winPct?: number;
	seed?: string;
}): string[] {
	const lines: string[] = [];
	const matchLine = game.match
		? `Match  ${game.match.scoreWhite}–${game.match.scoreBlack}${game.match.crawford ? '  Crawford' : ''}`
		: '';
	const stake =
		game.result && typeof game.result === 'object' && game.result.points != null
			? `${game.result.points} ${game.result.points === 1 ? 'point' : 'points'}`
			: '';
	if (matchLine || stake) lines.push([matchLine, stake].filter(Boolean).join('   ·   '));
	if (game.offWhite != null && game.offBlack != null) {
		lines.push(`Final bear-off  ${game.offWhite}–${game.offBlack}`);
	}
	let pips = '';
	if (game.pipWhite != null && game.pipBlack != null) {
		pips = `Pips  ${game.pipWhite}–${game.pipBlack}`;
	}
	if (game.seed != null && game.seed !== '') {
		pips = pips ? `${pips}   ·   Seed  ${game.seed}` : `Seed  ${game.seed}`;
	}
	if (pips) lines.push(pips);
	if (game.winPct != null) lines.push(`Win chance  ${game.winPct.toFixed(0)}%`);
	return lines;
}
