import type { HistoryDetail, Play } from '$lib/api';
import { applyPlay, cloneBoard, startingBoard, type LocalBoard } from '$lib/boardLogic';
import { classifyMove, type CoachTag } from '$lib/coach';
import { newFsrsCard, ratingFromLoss, retrievability, review, type FsrsCard, type Rating } from '$lib/fsrs';
import { bandMinMilli, gradeFromMilli } from '$lib/grades';

const STORAGE = 'pip-blunder-bank-v1';
const MIN_LOSS = bandMinMilli('doubtful');

export type BankCandidate = { plays: Play[]; lossMilli: number };

export type BlunderCard = {
	id: string;
	board: LocalBoard;
	dice: [number, number];
	best: Play[];
	played: Play[];
	lossMilli: number;
	candidates: BankCandidate[];
	tags: CoachTag[];
	gameId: string;
	eventIndex: number;
	fsrs: FsrsCard;
	reviews: { at: number; rating: Rating; lossMilli: number }[];
};

export type BlunderBank = {
	version: 1;
	cards: BlunderCard[];
	harvested: string[];
};

function emptyBank(): BlunderBank {
	return { version: 1, cards: [], harvested: [] };
}

export function positionKey(board: LocalBoard, dice: [number, number]) {
	return `${board.points.slice(1, 25).join(',')}|${board.barWhite},${board.barBlack},${board.offWhite},${board.offBlack}|${dice[0]}-${dice[1]}`;
}

export function loadBank(): BlunderBank {
	if (typeof localStorage === 'undefined') return emptyBank();
	try {
		const raw = localStorage.getItem(STORAGE);
		if (!raw) return emptyBank();
		const parsed = JSON.parse(raw) as BlunderBank;
		if (parsed?.version !== 1 || !Array.isArray(parsed.cards)) return emptyBank();
		return parsed;
	} catch {
		return emptyBank();
	}
}

export function saveBank(bank: BlunderBank) {
	try {
		localStorage.setItem(STORAGE, JSON.stringify(bank));
	} catch {
		/* quota */
	}
}

function samePlays(a: Play[] | undefined, b: Play[] | undefined) {
	if (!a || !b || a.length !== b.length) return false;
	return a.every((p, i) => p.from === b[i].from && p.to === b[i].to);
}

function sameBoard(a: LocalBoard, b: LocalBoard) {
	return (
		a.barWhite === b.barWhite &&
		a.barBlack === b.barBlack &&
		a.offWhite === b.offWhite &&
		a.offBlack === b.offBlack &&
		a.points.every((v, i) => v === b.points[i])
	);
}

export function extractBlunders(detail: HistoryDetail): BlunderCard[] {
	const out: BlunderCard[] = [];
	let board = startingBoard();
	const events = detail.log?.events ?? [];
	for (let i = 0; i < events.length; i++) {
		const ev = events[i];
		if (ev.kind === 1 && ev.side === 1 && ev.decision && ev.candidates?.length && ev.plays?.length) {
			const lossMilli = ev.lossMilli ?? 0;
			if (lossMilli >= MIN_LOSS) {
				const dice: [number, number] = [ev.d1 ?? 0, ev.d2 ?? 0];
				const best = ev.candidates[0].plays ?? [];
				const snapshot = cloneBoard(board);
				out.push({
					id: positionKey(snapshot, dice),
					board: snapshot,
					dice,
					best,
					played: ev.plays,
					lossMilli,
					candidates: ev.candidates.map((c) => ({ plays: c.plays ?? [], lossMilli: c.lossMilli ?? 0 })),
					tags: classifyMove(snapshot, best, 'white', dice),
					gameId: detail.id,
					eventIndex: i,
					fsrs: newFsrsCard(),
					reviews: []
				});
			}
		}
		if (ev.kind === 1 && ev.plays?.length) {
			const side = ev.side === 2 ? 'black' : 'white';
			for (const p of ev.plays) board = applyPlay(board, p, side);
		}
	}
	return out;
}

export function mergeCards(bank: BlunderBank, incoming: BlunderCard[], gameId: string, now = Date.now()): BlunderBank {
	const already = bank.harvested.includes(gameId);
	const cards = [...bank.cards];
	const byId = new Map(cards.map((c) => [c.id, c]));
	for (const next of incoming) {
		const prev = byId.get(next.id);
		if (!prev) {
			cards.push(next);
			byId.set(next.id, next);
			continue;
		}
		if (next.lossMilli > prev.lossMilli) {
			prev.lossMilli = next.lossMilli;
			prev.played = next.played;
			prev.best = next.best;
			prev.candidates = next.candidates;
			prev.tags = next.tags;
			prev.gameId = next.gameId;
			prev.eventIndex = next.eventIndex;
		}
		if (!already && prev.fsrs.reps > 0) {
			prev.fsrs = review(prev.fsrs, 1, now);
			prev.reviews = [...prev.reviews, { at: now, rating: 1 as Rating, lossMilli: next.lossMilli }].slice(-20);
		}
	}
	const harvested = already ? bank.harvested : [...bank.harvested, gameId];
	return { version: 1, cards, harvested };
}

export type HarvestResult = { bank: BlunderBank; failedIds: string[] };

export function harvestFailureNote(failedCount: number): string {
	if (failedCount <= 0) return '';
	const noun = failedCount === 1 ? 'game' : 'games';
	return `Could not load ${failedCount} ${noun} into the blunder bank.`;
}

export async function harvestGames(
	bank: BlunderBank,
	games: { id: string }[],
	loadGame: (id: string) => Promise<HistoryDetail>,
	concurrency = 6
): Promise<HarvestResult> {
	let next = bank;
	const missing = games.filter((g) => !next.harvested.includes(g.id));
	const failedIds: string[] = [];
	for (let i = 0; i < missing.length; i += concurrency) {
		const batch = missing.slice(i, i + concurrency);
		const settled = await Promise.allSettled(batch.map((g) => loadGame(g.id)));
		for (let j = 0; j < settled.length; j++) {
			const item = settled[j];
			if (item.status !== 'fulfilled') {
				failedIds.push(batch[j].id);
				continue;
			}
			next = mergeCards(next, extractBlunders(item.value), item.value.id);
		}
	}
	return { bank: next, failedIds };
}

export function cardErrorRate(card: BlunderCard) {
	const recent = card.reviews.slice(-8);
	if (!recent.length) return 1;
	return recent.filter((r) => r.rating === 1).length / recent.length;
}

export function bankErrorRate(bank: BlunderBank) {
	const recent = bank.cards.flatMap((c) => c.reviews.slice(-8));
	if (!recent.length) return 0;
	return recent.filter((r) => r.rating === 1).length / recent.length;
}

export function bankForGame(bank: BlunderBank, gameId: string): BlunderBank {
	return {
		version: 1,
		cards: bank.cards.filter((c) => c.gameId === gameId),
		harvested: bank.harvested
	};
}

export function dueCards(bank: BlunderBank, now = Date.now()) {
	return bank.cards
		.filter((c) => c.fsrs.due <= now)
		.sort((a, b) => cardErrorRate(b) - cardErrorRate(a) || a.fsrs.due - b.fsrs.due);
}

export function pickCard(bank: BlunderBank, excludeId?: string, now = Date.now()): BlunderCard | null {
	const due = dueCards(bank, now);
	const rest = due.filter((c) => c.id !== excludeId);
	if (rest.length) return rest[0];
	if (due.length) return due[0];
	const unseen = bank.cards.filter((c) => c.fsrs.reps === 0 && c.id !== excludeId);
	if (unseen.length) {
		unseen.sort((a, b) => b.lossMilli - a.lossMilli);
		return unseen[0];
	}
	const leftover = bank.cards.filter((c) => c.fsrs.reps === 0);
	return leftover[0] ?? null;
}

export function nextDueAt(bank: BlunderBank, now = Date.now()) {
	const future = bank.cards.map((c) => c.fsrs.due).filter((t) => t > now);
	if (!future.length) return 0;
	return Math.min(...future);
}

export function gradeAttempt(card: BlunderCard, plays: Play[]): { rating: Rating; lossMilli: number; label: string } {
	if (sameBoard(applyPlaysWhite(card.board, plays), applyPlaysWhite(card.board, card.best))) {
		return { rating: card.fsrs.reps >= 2 ? 4 : 3, lossMilli: 0, label: gradeFromMilli(0) };
	}
	for (const c of card.candidates) {
		if (!samePlays(c.plays, plays) && !sameBoard(applyPlaysWhite(card.board, plays), applyPlaysWhite(card.board, c.plays))) {
			continue;
		}
		const rating = ratingFromLoss(c.lossMilli, card.lossMilli);
		return { rating, lossMilli: c.lossMilli, label: gradeFromMilli(c.lossMilli) };
	}
	if (samePlays(plays, card.played)) {
		const label = gradeFromMilli(card.lossMilli) === 'blunder' ? 'blunder' : 'error';
		return { rating: 1, lossMilli: card.lossMilli, label };
	}
	return { rating: 1, lossMilli: card.lossMilli, label: 'error' };
}

function applyPlaysWhite(board: LocalBoard, plays: Play[]) {
	let b = cloneBoard(board);
	for (const p of plays) b = applyPlay(b, p, 'white');
	return b;
}

export function applyReview(card: BlunderCard, rating: Rating, lossMilli: number, now = Date.now()): BlunderCard {
	return {
		...card,
		fsrs: review(card.fsrs, rating, now),
		reviews: [...card.reviews, { at: now, rating, lossMilli }].slice(-20)
	};
}

export function updateCard(bank: BlunderBank, card: BlunderCard): BlunderBank {
	return { ...bank, cards: bank.cards.map((c) => (c.id === card.id ? card : c)) };
}

export function deleteCard(bank: BlunderBank, id: string): BlunderBank {
	return { ...bank, cards: bank.cards.filter((c) => c.id !== id) };
}

export function cardsMatchingTag(cards: BlunderCard[], tag: string): BlunderCard[] {
	if (!tag) return cards;
	return cards.filter((c) => c.tags.includes(tag as BlunderCard['tags'][number]));
}

export function bankTags(bank: BlunderBank): string[] {
	return [...new Set(bank.cards.flatMap((c) => c.tags))].sort();
}

export function exportBankJson(bank: BlunderBank): string {
	return JSON.stringify(bank);
}

export function parseBankJson(raw: string): BlunderBank | null {
	try {
		const parsed = JSON.parse(raw) as BlunderBank;
		if (parsed?.version !== 1 || !Array.isArray(parsed.cards)) return null;
		const harvested = Array.isArray(parsed.harvested)
			? parsed.harvested.filter((id): id is string => typeof id === 'string')
			: [];
		return { version: 1, cards: parsed.cards, harvested };
	} catch {
		return null;
	}
}

export function cardRetrievability(card: BlunderCard, now = Date.now()) {
	if (card.fsrs.stability <= 0) return 0;
	const elapsed = card.fsrs.lastReview ? (now - card.fsrs.lastReview) / 86400000 : 0;
	return retrievability(elapsed, card.fsrs.stability);
}
