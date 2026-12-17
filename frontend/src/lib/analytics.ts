import type { HistoryDetail, HistoryEvent } from '$lib/api';
import { gradeFromMilli, type GradeLabel } from '$lib/grades';
import { HUMAN_WHITE, botWon, humanSideOf, humanWon, isHumanEventSide, type HumanSide } from '$lib/humanSide';

export type GradeBand = GradeLabel;

export type GradeMix = Record<GradeBand, number>;

type BotRow = {
	name: string;
	games: number;
	wins: number;
	losses: number;
	decisions: number;
	avgLoss: number;
};

export type CareerStats = {
	games: number;
	wins: number;
	losses: number;
	decisions: number;
	avgLoss: number;
	pr: number;
	errorRate: number;
	blunderRate: number;
	luck: number;
	mix: GradeMix;
	byBot: BotRow[];
};

const EMPTY_MIX: GradeMix = { top: 0, good: 0, doubtful: 0, error: 0, blunder: 0 };

function gradeBand(lossMilli: number): GradeBand {
	return gradeFromMilli(lossMilli);
}

export function careerFromDetails(details: HistoryDetail[]): CareerStats {
	const mix: GradeMix = { ...EMPTY_MIX };
	const bots = new Map<string, { games: number; wins: number; losses: number; decisions: number; loss: number }>();
	let games = 0;
	let wins = 0;
	let losses = 0;
	let decisions = 0;
	let totalLoss = 0;
	let luckSum = 0;
	let luckN = 0;

	for (const game of details) {
		if (game.status && game.status !== 'finished') continue;
		games++;
		const human = humanSideOf(game);
		if (humanWon(game.winner, human)) wins++;
		else if (botWon(game.winner, human)) losses++;

		const bot = bots.get(game.botName) ?? { games: 0, wins: 0, losses: 0, decisions: 0, loss: 0 };
		bot.games++;
		if (humanWon(game.winner, human)) bot.wins++;
		else if (botWon(game.winner, human)) bot.losses++;

		for (const ev of game.log?.events ?? []) {
			if (ev.kind !== 1 || !isHumanEventSide(ev.side, human) || !ev.decision || !ev.candidates?.length) continue;
			const loss = ev.lossMilli ?? 0;
			decisions++;
			totalLoss += loss;
			mix[gradeBand(loss)]++;
			bot.decisions++;
			bot.loss += loss;
			if (ev.luckMilli != null) {
				luckSum += ev.luckMilli;
				luckN++;
			}
		}
		bots.set(game.botName, bot);
	}

	const avgLoss = decisions ? totalLoss / decisions / 1000 : 0;
	return {
		games,
		wins,
		losses,
		decisions,
		avgLoss,
		pr: avgLoss * 1000,
		errorRate: decisions ? (mix.error + mix.blunder) / decisions : 0,
		blunderRate: decisions ? mix.blunder / decisions : 0,
		luck: luckN ? luckSum / luckN / 1000 : 0,
		mix,
		byBot: [...bots.entries()]
			.map(([name, r]) => ({
				name,
				games: r.games,
				wins: r.wins,
				losses: r.losses,
				decisions: r.decisions,
				avgLoss: r.decisions ? r.loss / r.decisions / 1000 : 0
			}))
			.sort((a, b) => b.games - a.games || a.avgLoss - b.avgLoss)
	};
}

export function mixPct(mix: GradeMix, key: GradeBand): number {
	const n = mix.top + mix.good + mix.doubtful + mix.error + mix.blunder;
	if (!n) return 0;
	return (mix[key] / n) * 100;
}

/** History replay stats: average equity loss ×1000 on the human's checker decisions. */
export type CheckerPerformance = {
	decisions: number;
	loss: number;
	score: number;
	proper: boolean;
};

export function checkerPerformance(
	events: readonly HistoryEvent[] | null | undefined,
	human: HumanSide = HUMAN_WHITE
): CheckerPerformance {
	const list = events ?? [];
	const analyzed = list.filter(
		(ev) => ev.kind === 1 && isHumanEventSide(ev.side, human) && ev.decision && !!ev.candidates?.length
	);
	const legacy = list.filter(
		(ev) => ev.kind === 1 && isHumanEventSide(ev.side, human) && ev.decision && ev.deltaMilli != null
	);
	const decisions = analyzed.length ? analyzed : legacy;
	const lossMilli = analyzed.length
		? analyzed.reduce((sum, ev) => sum + (ev.lossMilli ?? 0), 0)
		: legacy.reduce((sum, ev) => sum + Math.max(0, -(ev.deltaMilli ?? 0)), 0);
	return {
		decisions: decisions.length,
		loss: lossMilli / 1000,
		score: decisions.length ? lossMilli / decisions.length : 0,
		proper: analyzed.length > 0
	};
}

/** Average equity loss ×1000 on checker decisions, or null when there are none. */
export function checkerPR(
	events: readonly HistoryEvent[] | null | undefined,
	human: HumanSide = HUMAN_WHITE
): number | null {
	const { decisions, score } = checkerPerformance(events, human);
	return decisions ? score : null;
}
