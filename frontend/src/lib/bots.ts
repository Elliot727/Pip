import type { Difficulty, LadderBot } from '$lib/api';

export type BotOption = {
	id: Difficulty;
	name: string;
	/** Short ply / method label */
	ply: string;
	blurb: string;
	tier: 1 | 2 | 3 | 4 | 5 | 6;
	tierLabel: string;
	color: string;
	/** Strength pips, 1 = weakest … BOTS.length = strongest */
	pips: number;
	/** Rounded live Glicko R, when /api/v1/bots answered. */
	elo?: number;
	/** Rounded live Glicko RD. */
	rd?: number;
};

/** HUD-style `1670 ±80` from rounded Glicko R and RD. */
export function formatBotRating(elo: number, rd: number): string {
	return `${elo} ±${rd}`;
}

/** Overlay live Glicko onto the static ladder. Unknown or bad rows leave the static labels. */
export function mergeBotRatings(bots: BotOption[], live: LadderBot[] | null | undefined): BotOption[] {
	if (!live?.length) return bots;
	const byId = new Map<string, LadderBot>();
	for (const row of live) {
		if (!row?.id || !Number.isFinite(row.rating) || !Number.isFinite(row.rd)) continue;
		byId.set(row.id, row);
	}
	if (!byId.size) return bots;
	let any = false;
	const next = bots.map((bot) => {
		const hit = byId.get(bot.id);
		if (!hit) return bot;
		any = true;
		return { ...bot, elo: Math.round(hit.rating), rd: Math.round(hit.rd) };
	});
	return any ? next : bots;
}

export const BOTS: BotOption[] = [
	{
		id: 'random',
		name: 'Random',
		ply: '0-ply · pure random',
		blurb: 'Absolute floor — random legal moves only',
		tier: 1,
		tierLabel: 'Tier 1 · Baseline',
		color: '#7dcea0',
		pips: 1
	},
	{
		id: 'basic',
		name: '0-Ply Basic',
		ply: '0-ply · pip + blots',
		blurb: 'True baseline: race pips and mild blot avoidance',
		tier: 1,
		tierLabel: 'Tier 1 · Baseline',
		color: '#8fd4a8',
		pips: 2
	},
	{
		id: 'aggressive',
		name: '0-Ply Aggressive',
		ply: '0-ply · hit-happy',
		blurb: 'Same depth, prefers hitting and leaves blots more often',
		tier: 1,
		tierLabel: 'Tier 1 · Baseline',
		color: '#c4e070',
		pips: 3
	},
	{
		id: 'ply1-narrow',
		name: '1-Ply Narrow',
		ply: '1-ply · top 6',
		blurb: 'Looks one reply ahead on a short candidate list',
		tier: 2,
		tierLabel: 'Tier 2 · Intermediate',
		color: '#e0c060',
		pips: 4
	},
	{
		id: 'ply1-full',
		name: '1-Ply Full',
		ply: '1-ply · all moves',
		blurb: 'Full 1-ply over every legal move (basic eval)',
		tier: 2,
		tierLabel: 'Tier 2 · Intermediate',
		color: '#e0a040',
		pips: 5
	},
	{
		id: 'ply1-plus',
		name: '1-Ply + Eval',
		ply: '1-ply · full eval',
		blurb: 'Same depth as 1-Ply Full but better leaf (primes, anchors, race)',
		tier: 2,
		tierLabel: 'Tier 2 · Intermediate',
		color: '#e08040',
		pips: 6
	},
	{
		id: 'ply2-narrow',
		name: '2-Ply Narrow',
		ply: '2-ply · narrow beam',
		blurb: 'Opponent reply plus our next-roll response; short candidate list',
		tier: 3,
		tierLabel: 'Tier 3 · Strong',
		color: '#e07050',
		pips: 7
	},
	{
		id: 'ply2-full',
		name: '2-Ply Standard',
		ply: '2-ply · standard beam',
		blurb: 'Opponent reply plus our next-roll response; balanced beam',
		tier: 3,
		tierLabel: 'Tier 3 · Strong',
		color: '#d05050',
		pips: 8
	},
	{
		id: 'ply2-wide',
		name: '2-Ply Wide',
		ply: '2-ply · wide beam',
		blurb: 'Same genuine 2-ply depth with the broadest non-rollout beam',
		tier: 3,
		tierLabel: 'Tier 3 · Strong',
		color: '#c04070',
		pips: 9
	},
	{
		id: 'rollout',
		name: '2-Ply + Rollout',
		ply: '2-ply · 240 MC',
		blurb: 'Strong shortlist plus 240 Monte Carlo continuations',
		tier: 4,
		tierLabel: 'Tier 4 · Advanced',
		color: '#a040c0',
		pips: 10
	},
	{
		id: 'ply3-narrow',
		name: '3-Ply Narrow',
		ply: '3-ply · narrow beam',
		blurb: 'Opponent reply, our reply, then their next roll — tight beam',
		tier: 5,
		tierLabel: 'Tier 5 · Expert',
		color: '#9040d8',
		pips: 11
	},
	{
		id: 'ply3-full',
		name: '3-Ply Standard',
		ply: '3-ply · standard beam',
		blurb: 'Same 3-ply tree with a wider candidate list (thinks longer)',
		tier: 5,
		tierLabel: 'Tier 5 · Expert',
		color: '#8030e8',
		pips: 12
	},
	{
		id: 'ply4-narrow',
		name: '4-Ply Narrow',
		ply: '4-ply · static leaf',
		blurb: 'One more reply than 3-ply; last leaf is static so it stays playable',
		tier: 6,
		tierLabel: 'Tier 6 · Elite',
		color: '#c02890',
		pips: 13
	},
	{
		id: 'ply3-rollout',
		name: '3-Ply + Rollout',
		ply: '3-ply · 320 MC',
		blurb: '3-ply shortlist plus 320 Monte Carlo games (slowest, strongest)',
		tier: 6,
		tierLabel: 'Tier 6 · Elite',
		color: '#e01858',
		pips: 14
	}
];
