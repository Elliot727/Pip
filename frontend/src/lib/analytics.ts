import type { HistoryDetail } from '$lib/api';

export type GradeBand = 'top' | 'good' | 'doubtful' | 'error' | 'blunder';

export type GradeMix = Record<GradeBand, number>;

export type BotRow = {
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

export function gradeBand(lossMilli: number): GradeBand {
	if (lossMilli < 10) return 'top';
	if (lossMilli < 20) return 'good';
	if (lossMilli < 40) return 'doubtful';
	if (lossMilli < 80) return 'error';
	return 'blunder';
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
		if (game.winner === 'white') wins++;
		else if (game.winner === 'black') losses++;

		const bot = bots.get(game.botName) ?? { games: 0, wins: 0, losses: 0, decisions: 0, loss: 0 };
		bot.games++;
		if (game.winner === 'white') bot.wins++;
		else if (game.winner === 'black') bot.losses++;

		for (const ev of game.log?.events ?? []) {
			if (ev.kind !== 1 || ev.side !== 1 || !ev.decision || !ev.candidates?.length) continue;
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
