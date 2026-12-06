import type { GameState } from './api';

/** Last-move grade pinned in the live banner toast. */
export type LiveGrade = NonNullable<GameState['lastGrade']>;

export type LiveGradePin = {
	grade: LiveGrade | null;
	matchGame: number | null;
};

export const emptyLiveGrade: LiveGradePin = { grade: null, matchGame: null };

/**
 * Keep the last checker grade until a new one arrives, the match game
 * changes, or the caller clears (new game, analyze, dismiss).
 * A cube/roll response without lastGrade does not hide the toast.
 */
export function pinLiveGrade(
	current: LiveGradePin,
	incoming: LiveGrade | undefined,
	matchGame?: number
): LiveGradePin {
	if (incoming) return { grade: incoming, matchGame: matchGame ?? null };
	if (
		current.grade &&
		matchGame != null &&
		current.matchGame != null &&
		matchGame !== current.matchGame
	) {
		return emptyLiveGrade;
	}
	return current;
}

export function clearLiveGrade(): LiveGradePin {
	return emptyLiveGrade;
}
