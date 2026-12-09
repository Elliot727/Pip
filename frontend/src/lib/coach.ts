import type { HistoryDetail, Play } from './api';
import { bandMinMilli } from './grades';
import { applyPlay, cloneBoard, startingBoard, type LocalBoard, type Side } from './boardLogic';
import { humanSideOf, isHumanEventSide } from './humanSide';

export type CoachTag = 'ESCAPE' | 'MAKE A POINT' | 'HIT' | 'SPLIT' | 'BUILD' | 'RACE' | 'BEAR OFF' | 'DOUBLES' | 'ENTER FROM BAR' | 'ANCHOR' | 'PRIME' | 'SAFETY' | 'BREAK A POINT' | 'LEAVE A SHOT';
export const COACH_TAGS: CoachTag[] = [
	'ESCAPE',
	'MAKE A POINT',
	'HIT',
	'SPLIT',
	'BUILD',
	'RACE',
	'BEAR OFF',
	'DOUBLES',
	'ENTER FROM BAR',
	'ANCHOR',
	'PRIME',
	'SAFETY',
	'BREAK A POINT',
	'LEAVE A SHOT'
];

export function prettyTag(tag: string) {
	return tag.toLowerCase().replace(/(^|\s)\S/g, (c) => c.toUpperCase());
}
export type TaggedDecision = { gameId: string; eventIndex: number; lossMilli: number; accurate: boolean; bestTags: CoachTag[]; playedTags: CoachTag[]; dice: [number, number] };
export type SkillSummary = { tag: CoachTag; decisions: number; accurate: number; accuracy: number; averageLoss: number; missedFor: CoachTag[]; severity: 'possible' | 'developing' | 'consistent' };

function count(b: LocalBoard, p: number, side: Side) { const v = b.points[p] ?? 0; return side === 'white' ? Math.max(0, v) : Math.max(0, -v); }
function bar(b: LocalBoard, side: Side) { return side === 'white' ? b.barWhite : b.barBlack; }
function off(b: LocalBoard, side: Side) { return side === 'white' ? b.offWhite : b.offBlack; }
function homePoint(p: number, side: Side) { return side === 'white' ? p <= 6 : p >= 19; }
function oppHomePoint(p: number, side: Side) { return side === 'white' ? p >= 19 : p <= 6; }
function made(b: LocalBoard, p: number, side: Side) { return count(b, p, side) >= 2; }
function blots(b: LocalBoard, side: Side) { let n = 0; for (let p = 1; p <= 24; p++) if (count(b, p, side) === 1) n++; return n; }
function readyToBearOff(b: LocalBoard, side: Side) { if (bar(b, side)) return false; for (let p = 1; p <= 24; p++) if (count(b, p, side) && !homePoint(p, side)) return false; return off(b, side) < 15; }
function longestPrime(b: LocalBoard, side: Side) { let best = 0, run = 0; for (let p = 1; p <= 24; p++) { if (made(b, p, side)) { run++; best = Math.max(best, run); } else run = 0; } return best; }

export function isRace(b: LocalBoard) {
	let highestWhite = 0, lowestBlack = 25;
	for (let p = 1; p <= 24; p++) { if (count(b, p, 'white')) highestWhite = Math.max(highestWhite, p); if (count(b, p, 'black')) lowestBlack = Math.min(lowestBlack, p); }
	return b.barWhite === 0 && b.barBlack === 0 && highestWhite < lowestBlack;
}

function leavesDirectShot(b: LocalBoard, side: Side) {
	const opponent: Side = side === 'white' ? 'black' : 'white';
	for (let blot = 1; blot <= 24; blot++) {
		if (count(b, blot, side) !== 1) continue;
		if (bar(b, opponent) > 0) {
			const entry = opponent === 'white' ? 25 - blot : blot;
			if (entry >= 1 && entry <= 6) return true;
		}
		for (let from = 1; from <= 24; from++) {
			if (!count(b, from, opponent)) continue;
			const distance = opponent === 'white' ? from - blot : blot - from;
			if (distance >= 1 && distance <= 6) return true;
		}
	}
	return false;
}

export function classifyMove(before: LocalBoard, plays: Play[], side: Side, dice: [number, number]): CoachTag[] {
	const tags = new Set<CoachTag>();
	if (dice[0] === dice[1]) tags.add('DOUBLES');
	if (isRace(before)) tags.add('RACE');
	if (readyToBearOff(before, side)) tags.add('BEAR OFF');
	const primeBefore = longestPrime(before, side);
	const deepest = (() => { const points = Array.from({ length: 24 }, (_, i) => i + 1).filter((p) => count(before, p, side)); return side === 'white' ? Math.max(0, ...points) : Math.min(25, ...points); })();
	let after = cloneBoard(before);
	for (const play of plays) {
		if (play.from === 0) tags.add('ENTER FROM BAR');
		if (play.to === 0) tags.add('BEAR OFF');
		if (play.to && count(after, play.to, side === 'white' ? 'black' : 'white') === 1) tags.add('HIT');
		if (play.from === deepest && count(before, deepest, side) >= 2 && play.to !== 0) tags.add('SPLIT');
		if ((side === 'white' && play.from >= 19 && play.to <= 18) || (side === 'black' && play.from <= 6 && play.to >= 7)) tags.add('ESCAPE');
		after = applyPlay(after, play, side);
	}
	for (let p = 1; p <= 24; p++) {
		if (!made(before, p, side) && made(after, p, side)) {
			tags.add('MAKE A POINT');
			if (oppHomePoint(p, side)) tags.add('ANCHOR');
		}
		if (made(before, p, side) && !made(after, p, side)) tags.add('BREAK A POINT');
	}
	const beforeBlots = blots(before, side), afterBlots = blots(after, side);
	if (afterBlots < beforeBlots && !tags.has('HIT')) tags.add('SAFETY');
	if (plays.some((p) => p.to !== 0 && count(after, p.to, side) === 1 && !homePoint(p.to, side))) tags.add('BUILD');
	if (longestPrime(after, side) >= 3 && longestPrime(after, side) > primeBefore) tags.add('PRIME');
	if (leavesDirectShot(after, side) && (!leavesDirectShot(before, side) || afterBlots > beforeBlots)) tags.add('LEAVE A SHOT');
	return [...tags];
}

export function tagGame(detail: HistoryDetail): TaggedDecision[] {
	let board = startingBoard(); const out: TaggedDecision[] = [];
	const human = humanSideOf(detail);
	for (let i = 0; i < (detail.log?.events ?? []).length; i++) {
		const ev = detail.log.events[i];
		if (ev.kind !== 1 || !ev.plays?.length) continue;
		const side: Side = ev.side === 2 ? 'black' : 'white';
		if (isHumanEventSide(ev.side, human) && ev.decision && ev.candidates?.length) {
			const dice: [number, number] = [ev.d1 ?? 0, ev.d2 ?? 0];
			const bestTags = classifyMove(board, ev.candidates[0].plays, side, dice);
			const playedTags = classifyMove(board, ev.plays, side, dice);
			const lossMilli = ev.lossMilli ?? 0;
			out.push({ gameId: detail.id, eventIndex: i, lossMilli, accurate: lossMilli < bandMinMilli('doubtful'), bestTags, playedTags, dice });
		}
		for (const play of ev.plays) board = applyPlay(board, play, side);
	}
	return out;
}

export function summarizeSkills(decisions: TaggedDecision[]): SkillSummary[] {
	const tags = new Map<CoachTag, { n: number; ok: number; loss: number; missed: Map<CoachTag, number> }>();
	for (const d of decisions) for (const tag of d.bestTags) {
		const row = tags.get(tag) ?? { n: 0, ok: 0, loss: 0, missed: new Map<CoachTag, number>() };
		row.n++; row.ok += d.accurate ? 1 : 0; row.loss += d.lossMilli;
		if (!d.accurate && !d.playedTags.includes(tag)) for (const played of d.playedTags) row.missed.set(played, (row.missed.get(played) ?? 0) + 1);
		tags.set(tag, row);
	}
	return [...tags].map(([tag, r]): SkillSummary => ({ tag, decisions: r.n, accurate: r.ok, accuracy: r.ok / r.n, averageLoss: r.loss / r.n / 1000, missedFor: [...r.missed.entries()].sort((a, b) => b[1] - a[1]).slice(0, 3).map(([t]) => t), severity: r.n >= 50 ? 'consistent' : r.n >= 20 ? 'developing' : 'possible' })).sort((a, b) => a.accuracy - b.accuracy || b.averageLoss - a.averageLoss);
}
