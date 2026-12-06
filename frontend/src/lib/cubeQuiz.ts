import {
	ApiError,
	apiErrorFromStatus,
	networkApiError,
	parseXgid,
	type Position
} from './api';
import { quizRatingText } from './analyze';
import type { LocalBoard } from './boardLogic';
import { parseQuizGrade, type QuizGrade } from './quiz';

export const CUBE_QUIZ_ACTIONS = ['no-double', 'double', 'take', 'drop'] as const;
export type CubeQuizAction = (typeof CUBE_QUIZ_ACTIONS)[number];
export type CubeQuizRole = 'offer' | 'respond';

export type CubeQuizPosition = {
	id?: number;
	xgid: string;
	role: CubeQuizRole;
	pendingDouble?: 'white' | 'black';
};

export type CubeQuizNextResult = { kind: 'position'; position: CubeQuizPosition } | { kind: 'empty' };

export type CubeQuizBoard = {
	board: LocalBoard;
	turn: 'white' | 'black';
	cubeValue: number;
	cubeOwner: string;
	pendingDouble: string;
};

export const CUBE_QUIZ_LOADING = 'Loading a cube position…';

type FetchLike = (input: string, init?: RequestInit) => Promise<Response>;

const BASE = import.meta.env.VITE_API_URL ?? '';

/** PIP-115: GET /api/v1/quiz/next?kind=cube. The body must not include the market. */
export function cubeQuizNextPath(): string {
	return '/api/v1/quiz/next?kind=cube';
}

export function isCubeQuizAction(value: unknown): value is CubeQuizAction {
	return (
		value === 'no-double' || value === 'double' || value === 'take' || value === 'drop'
	);
}

export function cubeQuizActions(role: CubeQuizRole): CubeQuizAction[] {
	return role === 'offer' ? ['no-double', 'double'] : ['take', 'drop'];
}

export function cubeActionLabel(action: CubeQuizAction): string {
	switch (action) {
		case 'no-double':
			return 'No-double';
		case 'double':
			return 'Double';
		case 'take':
			return 'Take';
		case 'drop':
			return 'Drop';
	}
}

export function cubeQuizPrompt(role: CubeQuizRole): string {
	return role === 'offer' ? 'Double or no-double?' : 'Take or drop?';
}

export function cubeQuizBanner(grade: QuizGrade): string {
	const best = grade.best ? `Best: ${grade.best}` : 'Best action';
	const rating = quizRatingText(grade.rating, grade.ratingChange);
	if (grade.grade === 'top') return `Correct · top · rank ${grade.rank} · ${best}${rating}`;
	return `${grade.grade} · loss ${grade.loss.toFixed(3)} · rank ${grade.rank} · ${best}${rating}`;
}

export function cubeQuizAnswerBody(position: CubeQuizPosition, action: CubeQuizAction) {
	if (!isCubeQuizAction(action)) {
		throw new Error('beaver is not a cube quiz action');
	}
	const allowed = cubeQuizActions(position.role);
	if (!allowed.includes(action)) {
		throw new Error(`action ${JSON.stringify(action)} is not valid for ${position.role}`);
	}
	const body: { id?: number; xgid: string; action: CubeQuizAction } = {
		xgid: position.xgid,
		action
	};
	if (position.id != null) body.id = position.id;
	return body;
}

export function parseCubeQuizNext(status: number, body: unknown): CubeQuizNextResult {
	if (status === 204) return { kind: 'empty' };
	if (status !== 200) throw apiErrorFromStatus(status, body);
	return { kind: 'position', position: readCubePosition(body) };
}

export async function fetchCubeQuizNext(fetchFn: FetchLike = fetch): Promise<CubeQuizNextResult> {
	const path = cubeQuizNextPath();
	const res = await callFetch(fetchFn, path, { headers: { 'Content-Type': 'application/json' } });
	const data = await readBody(res, path);
	return parseCubeQuizNext(res.status, data);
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
	const data = await readBody(res, path);
	if (!res.ok) throw apiErrorFromStatus(res.status, data, '', path, res.statusText);
	return parseQuizGrade(data);
}

export async function fetchCubeQuizBoard(position: CubeQuizPosition): Promise<CubeQuizBoard> {
	const parsed = await parseXgid(position.xgid);
	return cubeBoardFromParse(position, parsed.position);
}

export function cubeBoardFromParse(position: CubeQuizPosition, parsed: Position): CubeQuizBoard {
	const turn = parsed.turn === 'black' ? 'black' : 'white';
	// Take rows keep a White-to-move XGID (White offered). pendingDouble is the
	// offerer — the side on roll — not the taker.
	const pending =
		position.pendingDouble ?? (position.role === 'respond' ? turn : '');
	return {
		board: {
			points: [...parsed.points],
			barWhite: parsed.barWhite,
			barBlack: parsed.barBlack,
			offWhite: parsed.offWhite,
			offBlack: parsed.offBlack
		},
		turn,
		cubeValue: parsed.cubeValue && parsed.cubeValue >= 1 ? parsed.cubeValue : 1,
		cubeOwner: parsed.cubeOwner ?? 'centre',
		pendingDouble: pending
	};
}

function readCubePosition(body: unknown): CubeQuizPosition {
	if (!body || typeof body !== 'object') throw new Error('invalid cube quiz position');
	const rec = body as Record<string, unknown>;
	if (typeof rec.xgid !== 'string' || !rec.xgid.trim()) throw new Error('invalid cube quiz position');
	const position: CubeQuizPosition = { xgid: rec.xgid, role: readRole(rec) };
	if (rec.id != null) {
		if (typeof rec.id !== 'number' || !Number.isInteger(rec.id) || rec.id < 1) {
			throw new Error('invalid cube quiz position');
		}
		position.id = rec.id;
	}
	if (rec.pendingDouble === 'white' || rec.pendingDouble === 'black') {
		position.pendingDouble = rec.pendingDouble;
	}
	return position;
}

function readRole(rec: Record<string, unknown>): CubeQuizRole {
	// PIP-115 next: {id, xgid, kind: "cube", prompt: "double"|"take"}. No role.
	if (rec.prompt === 'take') return 'respond';
	if (rec.prompt === 'double') return 'offer';
	if (rec.role === 'offer' || rec.role === 'respond') return rec.role;
	if (rec.decision === 'offer' || rec.decision === 'respond') return rec.decision;
	if (rec.pendingDouble === 'white' || rec.pendingDouble === 'black') return 'respond';
	return 'offer';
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
