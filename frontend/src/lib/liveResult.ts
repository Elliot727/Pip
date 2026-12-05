/** Live finish stake from Public JSON, or the history string `resigned`. */
export type GameResultField = string | { winner?: string; points?: number } | null;

export function isResignedResult(result?: GameResultField, message?: string): boolean {
	if (result === 'resigned') return true;
	return typeof message === 'string' && message.startsWith('You resigned');
}

export function resultHeadline(game: {
	result?: GameResultField;
	message?: string;
	winner?: string;
	botName?: string;
}): string {
	if (isResignedResult(game.result, game.message)) return 'You resigned';
	if (game.winner === 'white') return 'You won';
	if (game.botName) return `${game.botName} won`;
	return 'Bot won';
}

export function resultStoryLead(game: {
	result?: GameResultField;
	message?: string;
	winner?: string;
	botName?: string;
}): string {
	if (isResignedResult(game.result, game.message)) return 'You resigned.';
	if (game.winner === 'white') return 'You converted the position for the win.';
	if (game.botName) return `${game.botName} took the game.`;
	return 'The bot took the game.';
}

export function resultShareTitle(game: {
	result?: GameResultField;
	message?: string;
	winner?: string;
}): string {
	if (isResignedResult(game.result, game.message)) return 'Resigned';
	if (game.winner === 'white') return 'Victory';
	return 'Game complete';
}
