import type { HistoryMatch, HistorySummary } from './api';
import { GRADE_BANDS, type GradeLabel } from './grades';
import { botWon, humanSideOf, humanWon } from './humanSide';

const GRADE_LABELS: Record<GradeLabel, string> = {
	top: 'Top',
	good: 'Good',
	doubtful: 'Doubtful',
	error: 'Error',
	blunder: 'Blunder'
};

export type GradeMixDot = { key: GradeLabel; label: string; count: number };

/** List-row result: resigned is distinct from a played-out Bot won. */
export function historyResultLabel(
	game: Pick<HistorySummary, 'status' | 'winner' | 'result' | 'humanSide'>
): string {
	if (game.status === 'playing') return 'Current game';
	if (game.status !== 'finished') return game.status;
	if (game.result === 'resigned') return 'Resigned';
	const human = humanSideOf(game);
	if (humanWon(game.winner, human)) return 'You won';
	if (botWon(game.winner, human)) return 'Bot won';
	return 'Done';
}

/** Existing meta line plus opponent, so you can scan ply3 vs random. */
export function historyRowMeta(
	game: Pick<HistorySummary, 'botName' | 'plyCount' | 'equity' | 'source'>
): string {
	const plies = `${game.plyCount} plies · eq ${Number(game.equity).toFixed(2)}`;
	const bot = game.botName?.trim();
	const vs = bot ? `vs ${bot} · ${plies}` : plies;
	return game.source === 'import' ? `Imported · ${vs}` : vs;
}

/** Bands that fired in this game, in the insights mix order. Empty when none. */
export function gradeMixDots(counts?: HistorySummary['gradeCounts']): GradeMixDot[] {
	if (!counts) return [];
	const dots: GradeMixDot[] = [];
	for (const band of GRADE_BANDS) {
		const count = counts[band.label] ?? 0;
		if (count > 0) dots.push({ key: band.label, label: GRADE_LABELS[band.label], count });
	}
	return dots;
}

export function gradeMixTitle(dots: GradeMixDot[]): string {
	return dots.map((d) => `${d.label} ${d.count}`).join(' · ');
}

export type HistoryListItem =
	| { kind: 'match'; match: HistoryMatch }
	| { kind: 'game'; game: HistorySummary };

/** A match header above its games, in list order. Money games stay ungrouped. */
export function groupHistoryRows(games: HistorySummary[]): HistoryListItem[] {
	const out: HistoryListItem[] = [];
	let last = '';
	for (const game of games) {
		const id = game.match?.id ?? '';
		if (id && id !== last) {
			out.push({ kind: 'match', match: game.match! });
		}
		last = id;
		out.push({ kind: 'game', game });
	}
	return out;
}

export function historyMatchLabel(match: HistoryMatch): string {
	return `Match to ${match.length}`;
}

export function historyMatchMeta(match: HistoryMatch): string {
	return `${match.scoreWhite}–${match.scoreBlack}`;
}
