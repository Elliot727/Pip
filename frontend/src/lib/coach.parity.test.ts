import { describe, expect, it } from 'vitest';
import tagCasesJson from '../../../backend/internal/quizindex/testdata/tag_cases.json';
import knownDiffsJson from '../../../backend/internal/quizindex/testdata/tag_known_diffs.json';
import { classifyMove, COACH_TAGS, type CoachTag } from './coach';
import type { LocalBoard, Side } from './boardLogic';

type TagPlay = { from: number; to: number };
type TagCase = {
	name: string;
	xgid: string;
	dice: [number, number];
	plays: TagPlay[];
	tags: string[];
};
type KnownDiff = {
	xgid: string;
	dice: [number, number];
	plays: TagPlay[];
	reason: string;
};

const cases = tagCasesJson as TagCase[];
const knownDiffs = knownDiffsJson as KnownDiff[];

function parseXGID(raw: string): { board: LocalBoard; side: Side } {
	const s = raw.trim().replace(/^XGID=/i, '');
	const parts = s.split(':');
	const pos = parts[0] ?? '';
	if (pos.length !== 26) {
		throw new Error(`invalid XGID position length ${pos.length}`);
	}
	const points = Array<number>(25).fill(0);
	let barBlack = 0;
	let barWhite = 0;
	for (let i = 0; i < 26; i++) {
		const ch = pos.charCodeAt(i);
		if (pos[i] === '-') continue;
		let n = 0;
		let white = false;
		if (ch >= 65 && ch <= 80) {
			n = ch - 64;
			white = true;
		} else if (ch >= 97 && ch <= 112) {
			n = ch - 96;
		} else {
			throw new Error(`bad XGID cell ${pos[i]}`);
		}
		if (i === 0) barBlack = n;
		else if (i === 25) barWhite = n;
		else points[i] = white ? n : -n;
	}
	let onW = barWhite;
	let onB = barBlack;
	for (let p = 1; p <= 24; p++) {
		if (points[p] > 0) onW += points[p];
		else if (points[p] < 0) onB += -points[p];
	}
	const turn = Number(parts[3] ?? '1');
	return {
		board: {
			points,
			barWhite,
			barBlack,
			offWhite: 15 - onW,
			offBlack: 15 - onB
		},
		side: turn === -1 ? 'black' : 'white'
	};
}

function sorted(tags: readonly string[]): string[] {
	return [...tags].sort();
}

function playsKey(plays: TagPlay[]): string {
	return JSON.stringify(plays);
}

function sameCase(
	a: { xgid: string; dice: [number, number] | number[]; plays: TagPlay[] },
	b: KnownDiff
): boolean {
	return (
		a.xgid === b.xgid &&
		a.dice[0] === b.dice[0] &&
		a.dice[1] === b.dice[1] &&
		playsKey(a.plays) === playsKey(b.plays)
	);
}

describe('coach tag parity with quizindex', () => {
	it('loads at least 20 shared cases covering every COACH_TAGS tag', () => {
		expect(cases.length).toBeGreaterThanOrEqual(20);
		const seen = new Set<string>();
		for (const tc of cases) for (const tag of tc.tags) seen.add(tag);
		expect(COACH_TAGS.filter((t) => !seen.has(t))).toEqual([]);
	});

	it('records a reason for every known Go/TS disagreement', () => {
		for (const diff of knownDiffs) {
			expect(diff.reason.trim().length).toBeGreaterThan(0);
			expect(cases.some((tc) => sameCase(tc, diff))).toBe(true);
		}
	});

	it.each(cases)('$name tags match classifyMove (or a recorded diff)', (tc) => {
		const { board, side } = parseXGID(tc.xgid);
		const dice: [number, number] = [tc.dice[0], tc.dice[1]];
		const got = sorted(classifyMove(board, tc.plays, side, dice));
		const want = sorted(tc.tags);
		const diff = knownDiffs.find((d) => sameCase(tc, d));
		if (diff) {
			expect(got, diff.reason).not.toEqual(want);
			return;
		}
		expect(got).toEqual(want);
		for (const tag of got) {
			expect(COACH_TAGS).toContain(tag as CoachTag);
		}
	});
});
