/** Test-only builders. Import from `*.test.ts`, never from app code. */

import type { GameState, HistoryDetail, HistoryEvent, HistorySummary, Play } from '$lib/api';
import type { BlunderCard } from '$lib/blunderBank';
import { pipCount, startingBoard, type LocalBoard } from '$lib/boardLogic';
import { newFsrsCard } from '$lib/fsrs';

const KIND_TURN = 1;
const KIND_DOUBLE = 4;
const KIND_TAKE = 5;
const KIND_DROP = 6;
const KIND_NO_DOUBLE = 7;

const BEST_OPENING: Play[] = [
	{ from: 24, to: 23 },
	{ from: 13, to: 11 }
];

export type HistoryDetailOver = Partial<Omit<HistoryDetail, 'log' | 'match'>> & {
	log?: { header?: Partial<HistoryDetail['log']['header']> };
	match?: HistoryDetail['match'] | null;
};

export type LocalBoardOver = Partial<Omit<LocalBoard, 'points'>> & {
	points?: number[] | Record<number, number>;
};

function flipSide(n: number | undefined): number | undefined {
	if (n === 1) return 2;
	if (n === 2) return 1;
	return n;
}

function flipColor(s: string | undefined): string | undefined {
	if (s === 'white') return 'black';
	if (s === 'black') return 'white';
	return s;
}

function pointsFrom(over?: number[] | Record<number, number>): number[] {
	if (over == null) return [...startingBoard().points];
	if (Array.isArray(over)) return [...over];
	const pts = Array<number>(25).fill(0);
	for (const [point, count] of Object.entries(over)) pts[Number(point)] = count;
	return pts;
}

function cubeKind(over: Partial<HistoryEvent>): number {
	if (over.kind != null) return over.kind;
	if (over.cubeAction === 'take') return KIND_TAKE;
	if (over.cubeAction === 'drop') return KIND_DROP;
	if (over.cubeAction === 'no double') return KIND_NO_DOUBLE;
	return KIND_DOUBLE;
}

/** A log event; defaults to a White 3–1 checker play. */
export function historyEvent(over: Partial<HistoryEvent> = {}): HistoryEvent {
	return { kind: KIND_TURN, side: 1, ...over };
}

/** A White checker decision with dice, plays, loss, and a best candidate. */
export function checkerEvent(over: Partial<HistoryEvent> = {}): HistoryEvent {
	return {
		kind: KIND_TURN,
		side: 1,
		decision: true,
		d1: 3,
		d2: 1,
		lossMilli: 20,
		candidates: [{ plays: BEST_OPENING, equityMilli: 0, lossMilli: 0 }],
		...over
	};
}

/** A cube action (double by default); set kind / cubeAction for take, drop, or no-double. */
export function cubeEvent(over: Partial<HistoryEvent> = {}): HistoryEvent {
	const kind = cubeKind(over);
	return { kind, side: 1, ...over };
}

/** A finished money-game list row vs Ply-2. */
export function historySummary(over: Partial<HistorySummary> = {}): HistorySummary {
	return {
		id: 'g1',
		createdAt: 0,
		status: 'finished',
		botName: 'Ply-2',
		botLevel: 2,
		first: 'white',
		plyCount: 0,
		equity: 0,
		openW: 3,
		openB: 1,
		...over
	};
}

/** A v6 history log: `events` plus optional match / cube fields. */
export function historyDetail(
	events: HistoryEvent[] = [],
	over: HistoryDetailOver = {}
): HistoryDetail {
	const { log, match, ...rest } = over;
	const { match: _listMatch, ...summary } = historySummary({ plyCount: events.length });
	void _listMatch;
	const detail: HistoryDetail = {
		...summary,
		log: {
			header: {
				version: 6,
				first: 1,
				botLevel: 2,
				openW: 3,
				openB: 1,
				...log?.header
			},
			events
		},
		...rest
	};
	if (match) detail.match = match;
	if (match === null) delete detail.match;
	return detail;
}

/** The opening position, or a sparse empty board when `points` is a map. */
export function localBoard(over: LocalBoardOver = {}): LocalBoard {
	const { points, ...rest } = over;
	if (points == null) {
		const board = startingBoard();
		return { ...board, ...rest, points: [...board.points] };
	}
	if (Array.isArray(points)) {
		return { ...startingBoard(), ...rest, points: [...points] };
	}
	return { points: pointsFrom(points), barWhite: 0, barBlack: 0, offWhite: 0, offBlack: 0, ...rest };
}

/** A live money game at the opening, White to play, cube centred. */
export function gameState(over: Partial<GameState> = {}): GameState {
	const board = startingBoard();
	return {
		id: 'g1',
		points: [...board.points],
		barWhite: 0,
		barBlack: 0,
		offWhite: 0,
		offBlack: 0,
		turn: 'white',
		dice: [0, 0],
		remaining: [],
		legalMoves: [],
		botName: 'Ply-2',
		gameOver: false,
		pipWhite: pipCount(board, 'white'),
		pipBlack: pipCount(board, 'black'),
		humanColor: 'white',
		cubeValue: 1,
		cubeOwner: 'centre',
		...over
	};
}

/** A new FSRS bank card on the opening 3–1 split, tagged SPLIT. */
export function blunderCard(over: Partial<BlunderCard> = {}): BlunderCard {
	return {
		id: 'c1',
		board: startingBoard(),
		dice: [3, 1],
		best: [{ from: 24, to: 23 }],
		played: [{ from: 13, to: 10 }],
		lossMilli: 30,
		candidates: [{ plays: [{ from: 24, to: 23 }], lossMilli: 0 }],
		tags: ['SPLIT'],
		gameId: 'g1',
		eventIndex: 0,
		fsrs: newFsrsCard(1_000),
		reviews: [],
		...over
	};
}

/** Mirror White/Black sides on a detail so Black-human tests can reuse White fixtures. */
export function humanAsBlack(detail: HistoryDetail): HistoryDetail {
	const match = detail.match
		? {
				...detail.match,
				scoreWhite: detail.match.scoreBlack,
				scoreBlack: detail.match.scoreWhite
			}
		: detail.match;
	return {
		...detail,
		first: flipColor(detail.first) ?? detail.first,
		winner: flipColor(detail.winner),
		cubeOwner: flipColor(detail.cubeOwner),
		match,
		log: {
			header: {
				...detail.log.header,
				first: flipSide(detail.log.header.first) ?? detail.log.header.first
			},
			events: detail.log.events.map((ev) => ({
				...ev,
				side: flipSide(ev.side),
				winner: flipSide(ev.winner),
				owner: flipSide(ev.owner)
			}))
		}
	};
}
