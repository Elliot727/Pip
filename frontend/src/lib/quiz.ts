import { ApiError, apiErrorFromStatus, networkApiError, type Move, type Play } from './api';
import { encodeXGID, type LocalBoard } from './boardLogic';
import { applyReview, loadBank, saveBank, updateCard, type BlunderBank } from './blunderBank';
import { COACH_TAGS, prettyTag } from './coach';
import { ratingFromLoss, type Rating } from './fsrs';

/** Ranked quiz positions come from the curated server-side bank. */
export const QUIZ_SOURCES = ['mine', 'bot', 'mixed', 'ranked'] as const;
export type QuizSource = (typeof QUIZ_SOURCES)[number];
export const QUIZ_SOURCE: QuizSource = 'ranked';
export const QUIZ_TIERS = ['core', 'advanced'] as const;
export type QuizTier = (typeof QUIZ_TIERS)[number];
export type QuizNextOpts = { source?: string; tier?: string; tag?: string; family?: string };

export const QUIZ_FAMILIES = ['holding', 'backgame', 'prime', 'blitz', 'race', 'opening'] as const;
export type QuizFamily = (typeof QUIZ_FAMILIES)[number];

export const QUIZ_FAMILY_OPTIONS: { id: '' | QuizFamily; label: string }[] = [
	{ id: '', label: 'Any pack' },
	{ id: 'holding', label: 'Holding' },
	{ id: 'backgame', label: 'Backgame' },
	{ id: 'prime', label: 'Prime' },
	{ id: 'blitz', label: 'Blitz' },
	{ id: 'race', label: 'Race' },
	{ id: 'opening', label: 'Opening' }
];

export type QuizPosition = {
	id?: number;
	xgid: string;
	dice: [number, number];
};

export type QuizGrade = {
	rank: number;
	loss: number;
	grade: string;
	best: string;
	rating?: number;
	ratingChange?: number;
};

/** Ranked quiz prompt while a position is on the board. Not drill-miss copy. */
export const QUIZ_LOADING = 'Loading a ranked position…';

export function quizPlayPrompt(position: QuizPosition): string {
	return `Find the best play · ${position.dice[0]}–${position.dice[1]}`;
}

export function quizTagLabel(tag: string): string {
	return prettyTag(tag);
}

export function parseQuizSource(value: string | null | undefined): QuizSource {
	if (value && (QUIZ_SOURCES as readonly string[]).includes(value)) return value as QuizSource;
	return QUIZ_SOURCE;
}

export function parseQuizTag(value: string | null | undefined): string {
	if (value && (COACH_TAGS as readonly string[]).includes(value)) return value;
	return '';
}

export function quizEmptyCopy(source: string, tag = '', tier = '', family = ''): string {
	if (source === 'ranked') {
		return emptyQuizBankCopy(tier, family);
	}
	const tagged = tag.trim() ? ` tagged ${quizTagLabel(tag.trim())}` : '';
	if (source === 'bot') return `No saved bot decisions${tagged} yet. Play a bot, then come back.`;
	if (source === 'mixed') return `No saved decisions${tagged} yet. Play a bot, then come back.`;
	return `No saved decisions${tagged} yet. Play a bot and miss a move, then come back.`;
}

export function quizLoadingCopy(source: string): string {
	if (source === 'mine') return 'Loading one of your misses…';
	if (source === 'bot') return 'Loading a bot position…';
	if (source === 'mixed') return 'Loading a saved position…';
	return QUIZ_LOADING;
}

export function quizBoardEmptyStatus(source: string): string {
	if (source === 'ranked') return 'No ranked positions stored';
	if (source === 'bot') return 'No bot decisions stored';
	return 'No saved decisions stored';
}

export function formatQuizRating(rating: number): string {
	return rating.toFixed(1);
}

export function formatQuizRatingChange(change: number): string {
	const sign = change >= 0 ? '+' : '';
	return `${sign}${change.toFixed(1)}`;
}

/** HUD pill: keep the Quiz rating label; put the live number (and last change) in the span. */
export function quizHudCopy(
	rating: number | null,
	lastChange: number | null
): { primary: string; secondary: string } {
	const primary = 'Quiz rating';
	if (rating == null) return { primary, secondary: '—' };
	const ratingText = formatQuizRating(rating);
	if (lastChange == null) return { primary, secondary: ratingText };
	return { primary, secondary: `${ratingText} · ${formatQuizRatingChange(lastChange)}` };
}

export function lastQuizChange(
	attempts: { ratingBefore: number; ratingAfter: number }[] | null | undefined
): number | null {
	const last = attempts?.at(-1);
	if (!last) return null;
	return last.ratingAfter - last.ratingBefore;
}

export function applyGradeToQuizHud(
	hud: { rating: number | null; lastChange: number | null },
	grade: QuizGrade
): { rating: number | null; lastChange: number | null } {
	return {
		rating: typeof grade.rating === 'number' ? grade.rating : hud.rating,
		lastChange: typeof grade.ratingChange === 'number' ? grade.ratingChange : hud.lastChange
	};
}

export type QuizNextResult = { kind: 'position'; position: QuizPosition } | { kind: 'empty' };

export type ParsedPosition = {
	points: number[];
	barWhite: number;
	barBlack: number;
	offWhite: number;
	offBlack: number;
	turn: 'white' | 'black';
};

type FetchLike = (input: string, init?: RequestInit) => Promise<Response>;

const BASE = import.meta.env.VITE_API_URL ?? '';

export function quizNextPath(
	source: string = QUIZ_SOURCE,
	extra?: string | { tier?: string; tag?: string; family?: string }
): string {
	if (!(QUIZ_SOURCES as readonly string[]).includes(source)) {
		throw new Error(`invalid source ${JSON.stringify(source)}: want mine, bot, mixed, or ranked`);
	}
	const q = new URLSearchParams({ source });
	const filter = typeof extra === 'string' ? { tier: extra } : (extra ?? {});
	if (filter.tier) {
		if (!(QUIZ_TIERS as readonly string[]).includes(filter.tier)) {
			throw new Error(`invalid tier ${JSON.stringify(filter.tier)}: want core or advanced`);
		}
		q.set('tier', filter.tier);
	}
	const t = (filter.tag ?? '').trim();
	if (t && source !== 'ranked') q.set('tag', t);
	if (filter.family) {
		if (!(QUIZ_FAMILIES as readonly string[]).includes(filter.family)) {
			throw new Error(
				`invalid family ${JSON.stringify(filter.family)}: want holding, backgame, prime, blitz, race, or opening`
			);
		}
		if (source === 'ranked') q.set('family', filter.family);
	}
	return `/api/v1/quiz/next?${q.toString()}`;
}

export function emptyQuizBankCopy(tier = '', family = ''): string {
	const pack = family
		? (QUIZ_FAMILY_OPTIONS.find((item) => item.id === family)?.label.toLowerCase() ?? family)
		: '';
	if (tier && pack) return `No ${tier} ${pack} positions in the ranked quiz bank.`;
	if (pack) return `No ${pack} positions in the ranked quiz bank.`;
	if (tier) return `No ${tier} positions in the ranked quiz bank.`;
	return 'The ranked quiz bank is empty. Curated positions will appear here once the bank is populated.';
}

/** Cube trainer next: GET /quiz/next?kind=cube (mode=cube is accepted by the server). */
export const CUBE_QUIZ_KIND = 'cube';
export const CUBE_QUIZ_ACTIONS = ['no-double', 'double', 'take', 'drop'] as const;
export const CUBE_QUIZ_PROMPTS = ['double', 'take'] as const;

export type CubeQuizAction = (typeof CUBE_QUIZ_ACTIONS)[number];
export type CubeQuizPrompt = (typeof CUBE_QUIZ_PROMPTS)[number];

export type CubeQuizPosition = {
	id?: number;
	xgid: string;
	kind: typeof CUBE_QUIZ_KIND;
	prompt: CubeQuizPrompt;
};

export type CubeQuizNextResult = { kind: 'position'; position: CubeQuizPosition } | { kind: 'empty' };

export function cubeQuizNextPath(): string {
	return '/api/v1/quiz/next?kind=cube';
}

export function cubeQuizPlayPrompt(position: CubeQuizPosition): string {
	if (position.prompt === 'take') return 'Take or drop';
	return 'Double or no double';
}

export function parseCubeQuizNext(status: number, body: unknown): CubeQuizNextResult {
	if (status === 204) return { kind: 'empty' };
	if (status !== 200) throw apiErrorFromStatus(status, body);
	return { kind: 'position', position: readCubePosition(body) };
}

export function cubeQuizAnswerBody(position: CubeQuizPosition, action: CubeQuizAction) {
	if (!(CUBE_QUIZ_ACTIONS as readonly string[]).includes(action)) {
		throw new Error(`invalid cube action ${JSON.stringify(action)}: want no-double, double, take, or drop`);
	}
	const body: { id?: number; xgid: string; action: CubeQuizAction } = {
		xgid: position.xgid,
		action
	};
	if (position.id != null) body.id = position.id;
	return body;
}

export async function fetchCubeQuizNext(fetchFn: FetchLike = fetch): Promise<CubeQuizNextResult> {
	const path = cubeQuizNextPath();
	const res = await callFetch(fetchFn, path, { headers: { 'Content-Type': 'application/json' } });
	const body = await readBody(res, path);
	return parseCubeQuizNext(res.status, body);
}

export async function submitCubeQuizAnswer(
	position: CubeQuizPosition,
	action: CubeQuizAction,
	fetchFn: FetchLike = fetch
): Promise<QuizGrade> {
	const path = '/api/v1/quiz/answer';
	const res = await callFetch(fetchFn, path, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(cubeQuizAnswerBody(position, action))
	});
	const body = await readBody(res, path);
	if (!res.ok) throw apiErrorFromStatus(res.status, body, '', path, res.statusText);
	return parseQuizGrade(body);
}

export function parseQuizNext(status: number, body: unknown): QuizNextResult {
	if (status === 204) return { kind: 'empty' };
	if (status !== 200) throw apiErrorFromStatus(status, body);
	return { kind: 'position', position: readPosition(body) };
}

export function quizAnswerBody(position: QuizPosition, plays: Play[]) {
	const body: {
		id?: number;
		xgid: string;
		dice: [number, number];
		plays: { from: number; to: number }[];
	} = {
		xgid: position.xgid,
		dice: position.dice,
		plays: plays.map((play) => ({ from: play.from, to: play.to }))
	};
	if (position.id != null) body.id = position.id;
	return body;
}

export function parseQuizGrade(body: unknown): QuizGrade {
	if (!body || typeof body !== 'object') throw new Error('invalid quiz grade');
	const rec = body as Record<string, unknown>;
	if (typeof rec.rank !== 'number' || !Number.isInteger(rec.rank) || rec.rank < 1) {
		throw new Error('invalid quiz grade');
	}
	if (typeof rec.loss !== 'number' || !Number.isFinite(rec.loss) || rec.loss < 0) {
		throw new Error('invalid quiz grade');
	}
	if (typeof rec.grade !== 'string' || !rec.grade) throw new Error('invalid quiz grade');
	if (typeof rec.best !== 'string') throw new Error('invalid quiz grade');
	const grade: QuizGrade = { rank: rec.rank, loss: rec.loss, grade: rec.grade, best: rec.best };
	if (typeof rec.rating === 'number' && Number.isFinite(rec.rating)) grade.rating = rec.rating;
	if (typeof rec.ratingChange === 'number' && Number.isFinite(rec.ratingChange)) {
		grade.ratingChange = rec.ratingChange;
	}
	return grade;
}

/** Same rating formula used by ranked quiz answers. */
export function ratingForQuizGrade(grade: QuizGrade, reps: number, originalLossMilli: number): Rating {
	if (grade.rank === 1) return reps >= 2 ? 4 : 3;
	return ratingFromLoss(Math.round(grade.loss * 1000), originalLossMilli);
}

/**
 * Advance the local FSRS card for this miss, when the blunder bank already has it.
 * POST /quiz/answer only returns the grade, so the schedule stays in the bank.
 */
export function scheduleMineCard(
	bank: BlunderBank,
	position: QuizPosition,
	grade: QuizGrade,
	now = Date.now()
): BlunderBank {
	const card = bank.cards.find((item) => encodeXGID(item.board, 'white', item.dice) === position.xgid);
	if (!card) return bank;
	const rating = ratingForQuizGrade(grade, card.fsrs.reps, card.lossMilli);
	const lossMilli = Math.round(grade.loss * 1000);
	return updateCard(bank, applyReview(card, rating, lossMilli, now));
}

export function rememberMineAnswer(position: QuizPosition, grade: QuizGrade, now = Date.now()) {
	const bank = loadBank();
	const next = scheduleMineCard(bank, position, grade, now);
	if (next !== bank) saveBank(next);
}

export function quizMovesRequest(position: ParsedPosition, dice: [number, number]) {
	return {
		points: position.points,
		barWhite: position.barWhite,
		barBlack: position.barBlack,
		offWhite: position.offWhite,
		offBlack: position.offBlack,
		turn: position.turn,
		dice
	};
}

export async function fetchQuizNext(
	fetchFn: FetchLike = fetch,
	opts?: string | QuizNextOpts
): Promise<QuizNextResult> {
	const source = typeof opts === 'string' ? opts : (opts?.source ?? QUIZ_SOURCE);
	const ranked = source === QUIZ_SOURCE && typeof opts !== 'string';
	const path = quizNextPath(source, {
		tier: ranked ? opts?.tier : undefined,
		tag: ranked || typeof opts === 'string' ? undefined : opts?.tag,
		family: ranked ? opts?.family : undefined
	});
	const res = await callFetch(fetchFn, path, { headers: { 'Content-Type': 'application/json' } });
	const body = await readBody(res, path);
	return parseQuizNext(res.status, body);
}

/** Mine source keeps the local FSRS schedule; ranked/bot/mixed do not. */
export function afterQuizAnswer(
	source: string,
	position: QuizPosition,
	grade: QuizGrade,
	now = Date.now()
) {
	if (source === 'mine') rememberMineAnswer(position, grade, now);
}

export async function submitQuizAnswer(
	position: QuizPosition,
	plays: Play[],
	fetchFn: FetchLike = fetch
): Promise<QuizGrade> {
	const path = '/api/v1/quiz/answer';
	const res = await callFetch(fetchFn, path, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(quizAnswerBody(position, plays))
	});
	const body = await readBody(res, path);
	if (!res.ok) throw apiErrorFromStatus(res.status, body, '', path, res.statusText);
	return parseQuizGrade(body);
}

export async function fetchQuizBoard(
	position: QuizPosition,
	fetchFn: FetchLike = fetch
): Promise<{ board: LocalBoard; turn: 'white' | 'black'; legalMoves: Move[] }> {
	const parsed = await postJSON<{ position?: Partial<ParsedPosition> }>(
		'/api/v1/position/parse',
		{ xgid: position.xgid },
		fetchFn
	);
	const boardPosition = readParsed(parsed?.position);
	const moves = await postJSON<{ legalMoves?: Move[] }>(
		'/api/v1/moves',
		quizMovesRequest(boardPosition, position.dice),
		fetchFn
	);
	return {
		board: {
			points: [...boardPosition.points],
			barWhite: boardPosition.barWhite,
			barBlack: boardPosition.barBlack,
			offWhite: boardPosition.offWhite,
			offBlack: boardPosition.offBlack
		},
		turn: boardPosition.turn,
		legalMoves: moves?.legalMoves ?? []
	};
}

function readParsed(position: Partial<ParsedPosition> | undefined): ParsedPosition {
	const points = position?.points;
	const barWhite = position?.barWhite;
	const barBlack = position?.barBlack;
	const offWhite = position?.offWhite;
	const offBlack = position?.offBlack;
	const turn = position?.turn;
	if (!points || points.length !== 25 || points.some((n) => typeof n !== 'number')) {
		throw new Error('invalid position');
	}
	if (turn !== 'white' && turn !== 'black') throw new Error('invalid position');
	if (
		typeof barWhite !== 'number' ||
		typeof barBlack !== 'number' ||
		typeof offWhite !== 'number' ||
		typeof offBlack !== 'number'
	) {
		throw new Error('invalid position');
	}
	return { points, barWhite, barBlack, offWhite, offBlack, turn };
}

async function postJSON<T>(path: string, body: unknown, fetchFn: FetchLike): Promise<T> {
	const res = await callFetch(fetchFn, path, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(body)
	});
	const data = await readBody(res, path);
	if (!res.ok) throw apiErrorFromStatus(res.status, data, '', path, res.statusText);
	return data as T;
}

async function callFetch(fetchFn: FetchLike, path: string, init?: RequestInit): Promise<Response> {
	try {
		return await fetchFn(`${BASE}${path}`, init);
	} catch {
		throw networkApiError();
	}
}

async function readBody(res: Response, path: string): Promise<unknown> {
	const text = await res.text();
	if (!text) return null;
	try {
		return JSON.parse(text) as unknown;
	} catch {
		if (!res.ok) throw apiErrorFromStatus(res.status, null, text, path, res.statusText);
		throw new ApiError(`Invalid JSON from ${path}`, 'http');
	}
}

function readCubePosition(body: unknown): CubeQuizPosition {
	if (!body || typeof body !== 'object') throw new Error('invalid cube quiz position');
	const rec = body as Record<string, unknown>;
	for (const key of ['noDouble', 'doubleTake', 'doublePass', 'action', 'equityType'] as const) {
		if (key in rec) throw new Error('invalid cube quiz position');
	}
	if (typeof rec.xgid !== 'string' || !rec.xgid.trim()) throw new Error('invalid cube quiz position');
	if (rec.kind !== CUBE_QUIZ_KIND) throw new Error('invalid cube quiz position');
	if (rec.prompt !== 'double' && rec.prompt !== 'take') throw new Error('invalid cube quiz position');
	const position: CubeQuizPosition = { xgid: rec.xgid, kind: CUBE_QUIZ_KIND, prompt: rec.prompt };
	if (rec.id != null) {
		if (typeof rec.id !== 'number' || !Number.isInteger(rec.id) || rec.id < 1) {
			throw new Error('invalid cube quiz position');
		}
		position.id = rec.id;
	}
	return position;
}

function readPosition(body: unknown): QuizPosition {
	if (!body || typeof body !== 'object') throw new Error('invalid quiz position');
	const rec = body as Record<string, unknown>;
	if (typeof rec.xgid !== 'string' || !rec.xgid.trim()) throw new Error('invalid quiz position');
	if (!Array.isArray(rec.dice) || rec.dice.length !== 2 || !isDie(rec.dice[0]) || !isDie(rec.dice[1])) {
		throw new Error('invalid quiz position');
	}
	const position: QuizPosition = { xgid: rec.xgid, dice: [rec.dice[0], rec.dice[1]] };
	if (rec.id != null) {
		if (typeof rec.id !== 'number' || !Number.isInteger(rec.id) || rec.id < 1) {
			throw new Error('invalid quiz position');
		}
		position.id = rec.id;
	}
	return position;
}

function isDie(value: unknown): value is number {
	return typeof value === 'number' && Number.isInteger(value) && value >= 1 && value <= 6;
}
