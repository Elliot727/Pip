// Dev: Vite proxies /api → :8080. Override with VITE_API_URL if needed.
const BASE = import.meta.env.VITE_API_URL ?? '';

export const NETWORK_ERROR_MESSAGE =
	'Could not reach the API. Start the Go backend on :8080, or set VITE_API_URL.';

export const BUSY_ERROR_MESSAGE = 'The server is busy. Try again in a few seconds.';

export class ApiError extends Error {
	readonly kind: 'network' | 'http';
	readonly status?: number;
	readonly requestId?: string;
	readonly retryAfterMs?: number;

	constructor(
		message: string,
		kind: 'network' | 'http',
		status?: number,
		requestId?: string,
		retryAfterMs?: number
	) {
		super(message);
		this.name = 'ApiError';
		this.kind = kind;
		this.status = status;
		this.requestId = requestId;
		this.retryAfterMs = retryAfterMs;
	}
}

export function networkApiError(): ApiError {
	return new ApiError(NETWORK_ERROR_MESSAGE, 'network');
}

export function describeApiError(err: unknown): string {
	if (err instanceof ApiError) {
		if (err.requestId) return `${err.message} (${err.requestId})`;
		return err.message;
	}
	if (err instanceof TypeError) return NETWORK_ERROR_MESSAGE;
	if (err instanceof Error) return err.message;
	return String(err);
}

function jsonErrorMessage(data: unknown): string | null {
	if (data && typeof data === 'object' && data !== null && 'error' in data) {
		return String((data as { error: unknown }).error);
	}
	return null;
}

function jsonRequestId(data: unknown): string | undefined {
	if (data && typeof data === 'object' && data !== null && 'requestId' in data) {
		const id = (data as { requestId: unknown }).requestId;
		if (typeof id === 'string' && id.trim()) return id.trim();
	}
	return undefined;
}

function jsonErrorCode(data: unknown): string | undefined {
	if (data && typeof data === 'object' && data !== null && 'code' in data) {
		const c = (data as { code: unknown }).code;
		if (typeof c === 'string' && c.trim()) return c.trim();
	}
	return undefined;
}

function parseRetryAfterMs(header: string | null): number | undefined {
	if (!header) return undefined;
	const sec = Number(header.trim());
	if (!Number.isFinite(sec) || sec < 0) return undefined;
	return Math.min(sec, 30) * 1000;
}

/** Vite's /api proxy returns an empty 502/503/504 when :8080 is down. */
export function apiErrorFromStatus(
	status: number,
	data: unknown,
	text = '',
	path = '',
	statusText = '',
	retryAfterMs?: number
): ApiError {
	const jsonErr = jsonErrorMessage(data);
	const requestId = jsonRequestId(data);
	const code = jsonErrorCode(data);
	if (status === 503 && jsonErr) {
		return new ApiError(BUSY_ERROR_MESSAGE, 'http', status, requestId, retryAfterMs);
	}
	if (code === 'route_not_found' || (status === 404 && !jsonErr)) {
		return new ApiError(
			`${status} ${statusText || 'error'} on ${path}` +
				(text.trim() ? `: ${text.trim().slice(0, 120)}` : '') +
				' — restart the Go backend (new routes like /ratings need a rebuild).',
			'http',
			status,
			requestId
		);
	}
	if (jsonErr) return new ApiError(jsonErr, 'http', status, requestId, retryAfterMs);
	if (status === 502 || status === 503 || status === 504) return networkApiError();
	if (text.trim()) {
		return new ApiError(
			`${status} ${statusText || 'error'} on ${path}` + `: ${text.trim().slice(0, 120)}`,
			'http',
			status
		);
	}
	return new ApiError(statusText || `HTTP ${status}`, 'http', status);
}

export type Play = { from: number; to: number };
export type Move = { plays: Play[] };

export type GameState = {
	id: string;
	points: number[]; // index 1–24
	barWhite: number;
	barBlack: number;
	offWhite: number;
	offBlack: number;
	turn: string;
	dice: [number, number];
	remaining: number[];
	legalMoves: Move[];
	botName: string;
	message?: string;
	gameOver: boolean;
	winner?: string;
	lastBotPlays?: Play[];
	/** Dice the bot rolled on its last turn (independent of your dice) */
	lastBotDice?: [number, number];
	/** Every bot half-turn resolved by one request (more than one after forced passes). */
	botTurns?: { dice: [number, number]; plays: Play[]; whitePassBefore?: [number, number] }[];
	pipWhite: number;
	pipBlack: number;
	humanColor: string;
	canMove?: boolean;
	/** 1, 2, 4, …, 64. Owner is centre, white, or black. */
	cubeValue?: number;
	cubeOwner?: string;
	/** white or black while a double waits for take/drop. */
	pendingDouble?: string;
	match?: {
		length: number;
		scoreWhite: number;
		scoreBlack: number;
		crawford: boolean;
		game: number;
		over: boolean;
	};
	result?: {
		winner: string;
		points: number;
	};
	/** Cubeless money equity from your (white) view, about −3…+3 */
	equity?: number;
	/** P(you win) including gammons, 0–100 */
	winPct?: number;
	win?: number;
	gammon?: number;
	bg?: number;
	loseGammon?: number;
	loseBg?: number;
	xgid?: string;
	/** Dice seed for this live session, as decimal digits. History does not store it. */
	seed?: string;
	botLevel?: string;
	botStyle?: BotStyle;
	/** Glicko-2 display rating (you) */
	yourElo?: number;
	yourRd?: number;
	/** Current opponent bot rating */
	botElo?: number;
	botRd?: number;
	deltaElo?: number;
	/** After-move grade for your last checker or cube decision */
	lastGrade?: {
		label: 'top' | 'good' | 'doubtful' | 'error' | 'blunder';
		loss: number;
		rank: number;
		best?: Play[];
		win?: number;
		gammon?: number;
		bg?: number;
		loseGammon?: number;
		loseBg?: number;
		bestWin?: number;
		bestGammon?: number;
		bestBg?: number;
		kind?: 'cube' | string;
		cubeAction?: string;
		bestAction?: string;
		/** "static" or the opponent ladder id used to rank a checker play. */
		engine?: string;
		staticRank?: number;
		staticLoss?: number;
		searchRank?: number;
		searchLoss?: number;
	};
};

export type PlayerRating = {
	id: string;
	kind: string;
	name: string;
	botLevel?: number;
	rating: number;
	rd: number;
	volatility: number;
	games: number;
	wins: number;
	losses: number;
	updatedAt: number;
	elo: number;
};

export type PairStat = {
	playerA: string;
	playerB: string;
	nameA: string;
	nameB: string;
	games: number;
	aWins: number;
	bWins: number;
	aWinRate: number;
	lastAt?: number;
};

export type RatingsResponse = {
	players: PlayerRating[];
	pairs: PairStat[];
};

export type QuizAttempt = {
	id: number;
	playerId: string;
	playedAt: number;
	xgid: string;
	dice: string;
	move: string;
	equityLoss: number;
	ratingBefore: number;
	ratingAfter: number;
};

export type QuizRatingResponse = {
	rating: number;
	total: number;
	attempts: QuizAttempt[];
};

/** Latest attempt only: enough for lastQuizChange on the quiz HUD. */
export const QUIZ_RATING_HUD_LIMIT = 1;
/** Ratings panel list/chart. Server default is 100; max is 1000. */
export const QUIZ_RATING_PANEL_LIMIT = 200;

export function quizRatingPath(limit?: number): string {
	if (limit == null) return '/api/v1/quiz/rating';
	return `/api/v1/quiz/rating?limit=${limit}`;
}

export function fetchQuizRating(limit?: number) {
	return req<QuizRatingResponse>(quizRatingPath(limit));
}

/** Canonical move-grade table from GET /api/v1/config/grades. */
export type GradeBandDTO = { label: string; maxLoss: number | null };

export function fetchGradeBands() {
	return req<GradeBandDTO[]>('/api/v1/config/grades');
}

/** Bot ladder ids (+ legacy aliases accepted by server). */
export type Difficulty =
	| 'random'
	| 'basic'
	| 'aggressive'
	| 'ply1-narrow'
	| 'ply1-full'
	| 'ply1-plus'
	| 'ply2-narrow'
	| 'ply2-full'
	| 'ply2-wide'
	| 'rollout'
	| 'ply3-narrow'
	| 'ply3-full'
	| 'ply4-narrow'
	| 'ply3-rollout'
	// legacy
	| 'easy'
	| 'medium'
	| 'hard'
	| 'expert';

/** Eval mix on a ladder bot. Omitted / standard is the default eval. */
export type BotStyle = 'standard' | 'prime' | 'race' | 'contact';

async function req<T>(path: string, init?: RequestInit): Promise<T> {
	return reqOnce(path, init, true);
}

async function reqOnce<T>(
	path: string,
	init: RequestInit | undefined,
	retryBusy: boolean
): Promise<T> {
	let res: Response;
	try {
		res = await fetch(`${BASE}${path}`, {
			...init,
			credentials: 'include',
			headers: {
				'Content-Type': 'application/json',
				...(init?.headers ?? {})
			}
		});
	} catch {
		throw networkApiError();
	}
	const text = await res.text();
	let data: unknown = null;
	let parsed = false;
	if (text) {
		try {
			data = JSON.parse(text);
			parsed = true;
		} catch {
			// Safari: non-JSON body (e.g. plain "404 page not found") throws
			// "The string did not match the expected pattern." — surface status instead.
			data = null;
		}
	}
	if (!res.ok) {
		const retryAfterMs = parseRetryAfterMs(res.headers.get('Retry-After'));
		if (retryBusy && res.status === 503 && retryAfterMs != null) {
			await new Promise((r) => setTimeout(r, retryAfterMs));
			return reqOnce(path, init, false);
		}
		throw apiErrorFromStatus(
			res.status,
			parsed ? data : null,
			text,
			path,
			res.statusText,
			retryAfterMs
		);
	}
	if (text && !parsed) {
		throw new ApiError(`Invalid JSON from ${path}`, 'http');
	}
	return attachExactSeed(data as T, text);
}

export type StartGameOpts = {
	seed?: number | string;
	matchLength?: number;
	humanColor?: 'white' | 'black';
	style?: BotStyle;
};

const SEED_DIGITS = /^-?\d+$/;

/** Keep int64 seeds as digit strings. JSON.parse would round them. */
export function readJsonSeed(text: string): string | undefined {
	const match = text.match(/"seed"\s*:\s*(-?\d+)/);
	return match?.[1];
}

function attachExactSeed<T>(data: T, text: string): T {
	if (!data || typeof data !== 'object' || !('seed' in data)) return data;
	const seed = readJsonSeed(text);
	if (seed == null) return data;
	(data as { seed: string }).seed = seed;
	return data;
}

function seedDigits(seed: number | string | undefined | null): string | undefined {
	if (seed == null || seed === '') return undefined;
	const text = String(seed).trim();
	if (!SEED_DIGITS.test(text)) return undefined;
	return text;
}

export function startGamePayload(difficulty: Difficulty, opts?: StartGameOpts): string {
	const seed = seedDigits(opts?.seed);
	const matchLength =
		opts?.matchLength != null && opts.matchLength > 0 ? opts.matchLength : undefined;
	const humanColor =
		opts?.humanColor === 'black' || opts?.humanColor === 'white' ? opts.humanColor : undefined;
	const style = opts?.style && opts.style !== 'standard' ? opts.style : undefined;
	if (seed == null && matchLength == null && humanColor == null && style == null) {
		return JSON.stringify({ difficulty });
	}
	const parts = [`"difficulty":${JSON.stringify(difficulty)}`];
	if (seed != null) parts.push(`"seed":${seed}`);
	if (matchLength != null) parts.push(`"matchLength":${matchLength}`);
	if (humanColor != null) parts.push(`"humanColor":${JSON.stringify(humanColor)}`);
	if (style != null) parts.push(`"style":${JSON.stringify(style)}`);
	return `{${parts.join(',')}}`;
}

export function startGameBody(difficulty: Difficulty, opts?: StartGameOpts) {
	const body: {
		difficulty: Difficulty;
		seed?: number | string;
		matchLength?: number;
		humanColor?: 'white' | 'black';
		style?: BotStyle;
	} = {
		difficulty
	};
	const seed = seedDigits(opts?.seed);
	if (seed != null) body.seed = seed;
	if (opts?.matchLength != null && opts.matchLength > 0) body.matchLength = opts.matchLength;
	if (opts?.humanColor === 'black' || opts?.humanColor === 'white') body.humanColor = opts.humanColor;
	if (opts?.style && opts.style !== 'standard') body.style = opts.style;
	return body;
}

/** Signed integer digits the start endpoint will accept. Empty or junk is omitted. */
export function parseDiceSeed(raw: string): string | undefined {
	return seedDigits(raw);
}

export function startGame(difficulty: Difficulty = 'ply2-full', opts?: StartGameOpts) {
	return req<GameState>('/api/v1/game/start', {
		method: 'POST',
		body: startGamePayload(difficulty, opts)
	});
}

export type ResignLevel = 1 | 2 | 3;

export function resignGame(id: string, level: ResignLevel = 1) {
	return req<GameState>(`/api/v1/game/${id}/resign`, {
		method: 'POST',
		body: JSON.stringify({ level })
	});
}

export function loadXGID(
	xgid: string,
	difficulty: Difficulty = 'ply2-full',
	humanColor?: 'white' | 'black',
	style?: BotStyle
) {
	const body: {
		xgid: string;
		difficulty: Difficulty;
		humanColor?: 'white' | 'black';
		style?: BotStyle;
	} = {
		xgid,
		difficulty
	};
	if (humanColor === 'black' || humanColor === 'white') body.humanColor = humanColor;
	if (style && style !== 'standard') body.style = style;
	return req<GameState>('/api/v1/game/xgid', {
		method: 'POST',
		body: JSON.stringify(body)
	});
}

/** PIP-181 resume-after-reload will call GET /api/v1/game/{id}. @public */
export function getGame(id: string) {
	return req<GameState>(`/api/v1/game/${id}`);
}

/** Server XGID for a live session: cube, score, and match, not the cubeless client string. */
function encodeGameXGID(id: string) {
	return req<{ xgid: string }>('/api/v1/xgid/encode', {
		method: 'POST',
		body: JSON.stringify({ id })
	});
}

/**
 * Copy a live position from POST /api/v1/xgid/encode when the game has an id.
 * Session-less boards keep the client encoder.
 */
export async function liveCopyXGID(game: { id?: string; xgid?: string } | null): Promise<string | null> {
	if (game?.id) {
		const { xgid } = await encodeGameXGID(game.id);
		return xgid;
	}
	return game?.xgid ?? null;
}

export function submitMove(id: string, plays: Play[]) {
	return req<GameState>(`/api/v1/game/${id}/move`, {
		method: 'POST',
		body: JSON.stringify({ plays })
	});
}

export function rollDice(id: string) {
	return req<GameState>(`/api/v1/game/${id}/roll`, { method: 'POST' });
}

/** The person offers the cube before rolling. The bot takes or drops immediately. */
export function doubleGame(id: string) {
	return req<GameState>(`/api/v1/game/${id}/double`, { method: 'POST' });
}

export function fetchRatings() {
	return req<RatingsResponse>('/api/v1/ratings');
}

/** Live Glicko for each ladder bot from GET /api/v1/bots. */
export type LadderBot = {
	id: string;
	label: string;
	rating: number;
	rd: number;
};

export function fetchBots() {
	return req<LadderBot[]>('/api/v1/bots');
}

/** One human Glicko point after a finished rated game. Oldest first from the API. */
export type HumanRatingPoint = {
	gameId: string;
	/** Match-game index; money games are 1. Unique with gameId. */
	gameNumber?: number;
	playedAt: number;
	bot: string;
	result: string;
	rating: number;
	rd: number;
};

/** Same page size as the game-history walk; the history endpoint caps at 10000. */
export const HUMAN_RATING_HISTORY_LIMIT = 200;

export function humanRatingHistoryPath(limit?: number): string {
	if (limit == null) return '/api/v1/ratings/human/history';
	return `/api/v1/ratings/human/history?limit=${limit}`;
}

export async function fetchHumanRatingHistory(limit = HUMAN_RATING_HISTORY_LIMIT) {
	const rows = await req<HumanRatingPoint[] | null>(humanRatingHistoryPath(limit));
	return rows ?? [];
}

export type HistoryResultFilter = 'win' | 'loss' | 'resigned';
export type HistoryGradeFilter = 'top' | 'good' | 'doubtful' | 'error' | 'blunder';

export type HistorySummary = {
	id: string;
	createdAt: number;
	endedAt?: number;
	status: string;
	botName: string;
	botLevel: number;
	first: string;
	winner?: string;
	plyCount: number;
	equity: number;
	openW: number;
	openB: number;
	result?: string;
	source?: string;
	/** Present on new logs: "white" | "black". Absent on legacy logs (treat as white). */
	humanSide?: 'white' | 'black';
	gradeCounts?: {
		top: number;
		good: number;
		doubtful: number;
		error: number;
		blunder: number;
	};
	/** Persisted match this game belongs to. Money games omit it. */
	match?: HistoryMatch;
};

export type HistoryMatch = {
	id: string;
	length: number;
	scoreWhite: number;
	scoreBlack: number;
};

export type HistoryListOpts = {
	limit?: number;
	cursor?: string;
	bot?: string;
	result?: HistoryResultFilter;
	from?: string;
	to?: string;
	minGrade?: HistoryGradeFilter;
	match?: string;
};

export type HistoryListResponse = {
	games: HistorySummary[];
	nextCursor?: string;
};

export type HistoryEvent = {
	kind: number;
	side?: number;
	d1?: number;
	d2?: number;
	plays?: Play[];
	equityMilli?: number;
	equityBeforeMilli?: number;
	deltaMilli?: number;
	decision?: boolean;
	bestEquityMilli?: number;
	playedEquityMilli?: number;
	lossMilli?: number;
	luckMilli?: number;
	candidates?: {
		plays: Play[];
		equityMilli: number;
		lossMilli: number;
		winMilli?: number;
		gammonMilli?: number;
		bgMilli?: number;
		loseGammonMilli?: number;
		loseBgMilli?: number;
	}[];
	winMilli?: number;
	gammonMilli?: number;
	bgMilli?: number;
	loseGammonMilli?: number;
	loseBgMilli?: number;
	winner?: number;
	cubeAction?: string;
	bestAction?: string;
	noDoubleMilli?: number;
	doubleTakeMilli?: number;
	doublePassMilli?: number;
	cube?: number;
	owner?: number;
	points?: number;
};

export type HistoryDetail = Omit<HistorySummary, 'match'> & {
	/** Cube/match on the saved row when present. Gamelog v6 records cube grades on v5 cube/match events. */
	cubeValue?: number;
	cubeOwner?: string;
	match?: GameState['match'];
	log: {
		header: {
			version: number;
			first: number;
			botLevel: number;
			openW: number;
			openB: number;
			analysis?: number;
			/** 0 unknown (=White), 1 White, 2 Black. */
			humanSide?: number;
		};
		events: HistoryEvent[];
	};
};

/** Page size used when walking `nextCursor` instead of `limit=10000`. */
const HISTORY_PAGE_SIZE = 200;

/** Page size for GET /api/v1/history/details (full logs). */
export const HISTORY_DETAILS_PAGE_SIZE = 100;

function historyQuery(opts: HistoryListOpts = {}): string {
	const q = new URLSearchParams();
	if (opts.limit != null) q.set('limit', String(opts.limit));
	if (opts.cursor) q.set('cursor', opts.cursor);
	if (opts.bot) q.set('bot', opts.bot);
	if (opts.result) q.set('result', opts.result);
	if (opts.from) q.set('from', opts.from);
	if (opts.to) q.set('to', opts.to);
	if (opts.minGrade) q.set('minGrade', opts.minGrade);
	if (opts.match) q.set('match', opts.match);
	return q.toString();
}

export function historyListPath(opts: HistoryListOpts = {}): string {
	const qs = historyQuery(opts);
	return `/api/v1/history${qs ? `?${qs}` : ''}`;
}

export function historyDetailsPath(opts: HistoryListOpts = {}): string {
	const qs = historyQuery(opts);
	return `/api/v1/history/details${qs ? `?${qs}` : ''}`;
}

export function listHistory(opts: HistoryListOpts = {}) {
	return req<HistoryListResponse>(historyListPath(opts));
}

export type HistoryDetailsResponse = {
	games: HistoryDetail[];
	nextCursor?: string;
};

export function listHistoryDetails(opts: HistoryListOpts = {}) {
	return req<HistoryDetailsResponse>(historyDetailsPath(opts));
}

/** Every matching game, following `nextCursor` rather than a single huge limit. */
export async function listAllHistory(opts: HistoryListOpts = {}): Promise<HistorySummary[]> {
	const { cursor: _ignoredCursor, limit: _ignoredLimit, ...filters } = opts;
	const games: HistorySummary[] = [];
	let cursor: string | undefined;
	do {
		const res = await listHistory({ ...filters, limit: HISTORY_PAGE_SIZE, cursor });
		games.push(...(res.games ?? []));
		cursor = res.nextCursor || undefined;
	} while (cursor);
	return games;
}

/** Every matching detail, following `nextCursor` (O(pages) instead of O(games)). */
export async function listAllHistoryDetails(opts: HistoryListOpts = {}): Promise<HistoryDetail[]> {
	const { cursor: _ignoredCursor, limit: _ignoredLimit, ...filters } = opts;
	const games: HistoryDetail[] = [];
	let cursor: string | undefined;
	do {
		const res = await listHistoryDetails({ ...filters, limit: HISTORY_DETAILS_PAGE_SIZE, cursor });
		games.push(...(res.games ?? []));
		cursor = res.nextCursor || undefined;
	} while (cursor);
	return games;
}

export function getHistory(id: string) {
	return req<HistoryDetail>(`/api/v1/history/${id}`);
}

/** Import an XGID sequence or XG text dump. Unrated. */
export function importXG(text: string) {
	return req<HistoryDetail>('/api/v1/import/xg', {
		method: 'POST',
		body: JSON.stringify({ text })
	});
}

export type ImportMatResponse = { games: HistorySummary[] };

/** GNU/Jellyfish .mat text. Player 1 is White. Unrated. */
export function importMat(text: string) {
	return req<ImportMatResponse>('/api/v1/import/mat', {
		method: 'POST',
		body: JSON.stringify({ text })
	});
}

export function looksLikeMat(text: string): boolean {
	return /^\s*\d+\s+points?\s+match/im.test(text) || /^\s*Game\s+\d+/m.test(text);
}

export type OpeningTrainer = {
	dice: [number, number];
	index: number;
	count: number;
	legalMoves: Move[];
	preferred: Play[];
	alternatives?: Play[][];
	note: string;
};

export function getOpeningByIndex(index: number) {
	return req<OpeningTrainer>(`/api/v1/trainer/opening?index=${index}`);
}

export function fetchLegalMoves(board: {
	points: number[];
	barWhite: number;
	barBlack: number;
	offWhite: number;
	offBlack: number;
	dice: [number, number];
	turn?: string;
}) {
	return req<{ legalMoves: Move[] }>('/api/v1/moves', {
		method: 'POST',
		body: JSON.stringify({
			points: board.points,
			barWhite: board.barWhite,
			barBlack: board.barBlack,
			offWhite: board.offWhite,
			offBlack: board.offBlack,
			turn: board.turn ?? 'white',
			dice: board.dice
		})
	});
}

type SpectatorFrame = {
	points: number[];
	barWhite: number;
	barBlack: number;
	offWhite: number;
	offBlack: number;
	side: 'white' | 'black';
	dice: [number, number];
	plays: Play[];
	pipWhite: number;
	pipBlack: number;
	cubeValue?: number;
	cubeOwner?: string;
	event?: string;
};
export type SpectatorMatch = {
	whiteName: string;
	blackName: string;
	winner: 'white' | 'black';
	seed?: string;
	matchLength?: number;
	scoreWhite?: number;
	scoreBlack?: number;
	crawford?: boolean;
	frames: SpectatorFrame[];
};
export type SpectateOpts = { seed?: number | string; matchLength?: number };

export function spectatePayload(
	whiteDifficulty: Difficulty,
	blackDifficulty: Difficulty,
	opts?: SpectateOpts
): string {
	const seed = seedDigits(opts?.seed);
	const matchLength =
		opts?.matchLength != null && opts.matchLength > 0 ? opts.matchLength : undefined;
	const parts = [
		`"whiteDifficulty":${JSON.stringify(whiteDifficulty)}`,
		`"blackDifficulty":${JSON.stringify(blackDifficulty)}`
	];
	if (seed != null) parts.push(`"seed":${seed}`);
	if (matchLength != null) parts.push(`"matchLength":${matchLength}`);
	return `{${parts.join(',')}}`;
}

export function startSpectatorMatch(
	whiteDifficulty: Difficulty,
	blackDifficulty: Difficulty,
	opts?: SpectateOpts
) {
	return req<SpectatorMatch>('/api/v1/spectate', {
		method: 'POST',
		body: spectatePayload(whiteDifficulty, blackDifficulty, opts)
	});
}

/** Shared position JSON for /api/v1/position/parse, /analyze, and /apply. */
export type Position = {
	points: number[];
	barWhite: number;
	barBlack: number;
	offWhite: number;
	offBlack: number;
	turn: string;
	dice: [number, number];
	cubeValue?: number;
	cubeOwner?: string;
};

type AnalyzeCandidate = {
	plays: Play[] | null;
	notation: string;
	equity: number;
	loss: number;
	win: number;
	gammon: number;
	backgammon: number;
	grade: string;
};

export type AnalyzeResult = {
	equityType: string;
	candidates: AnalyzeCandidate[] | null;
	bestIndex: number;
	playedIndex?: number;
	rating?: number;
	ratingChange?: number;
};

export type ApplyResult = {
	position: Position;
	xgid: string;
	pipWhite: number;
	pipBlack: number;
	gameOver: boolean;
	winner?: string | null;
};

export function parseXgid(xgid: string) {
	return req<{ position: Position; pipWhite: number; pipBlack: number }>('/api/v1/position/parse', {
		method: 'POST',
		body: JSON.stringify({ xgid })
	});
}

export type CubeAnalyzeResult = {
	equityType: string;
	noDouble: number;
	doubleTake: number;
	doublePass: number;
	action: string;
};

export function analyzePosition(body: {
	xgid: string;
	dice: [number, number];
	played?: { plays: Play[] };
	ranked?: boolean;
	depth?: string;
}) {
	return req<AnalyzeResult>('/api/v1/analyze', {
		method: 'POST',
		body: JSON.stringify(body)
	});
}

export function analyzeCube(body: { xgid: string; dice: [number, number]; mode: 'cube' }): Promise<CubeAnalyzeResult> {
	return req<CubeAnalyzeResult>('/api/v1/analyze', {
		method: 'POST',
		body: JSON.stringify(body)
	});
}

export function applyTurn(position: Position, plays: Play[]) {
	return req<ApplyResult>('/api/v1/apply', {
		method: 'POST',
		body: JSON.stringify({ position, plays })
	});
}

/** PIP-228 account JSON. Never includes email, password, or the session token. */
export type Account = {
	id: string;
	handle: string;
	createdAt: string;
};

export type AuthAccountResponse = { account: Account };

export type SignUpBody = {
	handle: string;
	password: string;
	email?: string;
};

export type SignInBody = {
	handle: string;
	password: string;
};

/** PIP-229 public profile. Online record is a placeholder until leagues land. */
export type OnlineRecord = {
	rating: number | null;
	leagueTier: string | null;
	gamesPlayed: number;
};

export type Profile = {
	handle: string;
	joinedAt: string;
	country?: string;
	avatarId: string;
	online: OnlineRecord;
};

export type ProfilePatch = {
	handle?: string;
	country?: string;
	avatarId?: string;
};

function unwrapAccount(data: AuthAccountResponse): Account {
	if (!data?.account || typeof data.account.handle !== 'string') {
		throw new ApiError('Missing account in response', 'http');
	}
	return data.account;
}

export function signUp(body: SignUpBody) {
	const payload: SignUpBody = { handle: body.handle, password: body.password };
	const email = body.email?.trim();
	if (email) payload.email = email;
	return req<AuthAccountResponse>('/api/auth/signup', {
		method: 'POST',
		body: JSON.stringify(payload)
	}).then(unwrapAccount);
}

export function signIn(body: SignInBody) {
	return req<AuthAccountResponse>('/api/auth/signin', {
		method: 'POST',
		body: JSON.stringify({ handle: body.handle, password: body.password })
	}).then(unwrapAccount);
}

export async function signOut(): Promise<void> {
	await req<unknown>('/api/auth/signout', { method: 'POST' });
}

/**
 * Current session. 401 (signed out) and 404 (auth routes not on this build)
 * are quiet so unsigned bot play stays unchanged.
 */
export async function fetchAuthMe(): Promise<Account | null> {
	try {
		return unwrapAccount(await req<AuthAccountResponse>('/api/auth/me'));
	} catch (err) {
		if (err instanceof ApiError && (err.status === 401 || err.status === 404)) return null;
		return null;
	}
}

export function fetchMyProfile() {
	return req<Profile>('/api/profiles/me');
}

export function updateMyProfile(patch: ProfilePatch) {
	return req<Profile>('/api/profiles/me', {
		method: 'PATCH',
		body: JSON.stringify(patch)
	});
}

export function fetchPublicProfile(handle: string) {
	return req<Profile>(`/api/profiles/${encodeURIComponent(handle)}`);
}
