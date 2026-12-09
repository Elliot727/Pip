import { applyPlay, cloneBoard, type FlySpec, type LocalBoard, type Side } from '$lib/boardLogic';
import type { Play } from '$lib/api';
import type { ReplayFrame } from '$lib/replay';

export function sleep(ms: number) {
	return new Promise((r) => setTimeout(r, ms));
}

export type ReplayAnim = {
	frames: ReplayFrame[];
	getPlayGen: () => number;
	snapTo: (i: number) => void;
	setDisplayBoard: (b: LocalBoard) => void;
	setDisplayDice: (d: [number, number]) => void;
	setStatusLine: (s: string) => void;
	setScrub: (i: number) => void;
	setFly: (f: FlySpec | null) => void;
	animateFly: (play: Play, color: 'w' | 'b', reverse?: boolean) => Promise<void>;
};

export async function animateForward(
	ctx: ReplayAnim,
	fromBoard: LocalBoard,
	target: ReplayFrame,
	gen: number
) {
	if (!target.plays?.length || !target.side) {
		if (gen === ctx.getPlayGen()) {
			const idx = ctx.frames.indexOf(target);
			if (idx >= 0) ctx.snapTo(idx);
		}
		return;
	}
	const c: 'w' | 'b' = target.side === 'white' ? 'w' : 'b';
	let b = cloneBoard(fromBoard);
	ctx.setDisplayBoard(b);
	ctx.setDisplayDice(target.dice[0] ? target.dice : [0, 0]);
	ctx.setStatusLine(target.label);
	for (const play of target.plays) {
		if (gen !== ctx.getPlayGen()) return;
		await ctx.animateFly(play, c, false);
		if (gen !== ctx.getPlayGen()) return;
		b = applyPlay(b, play, target.side);
		ctx.setDisplayBoard(b);
		ctx.setFly(null);
		await sleep(70);
	}
	if (gen === ctx.getPlayGen()) {
		const idx = ctx.frames.findIndex((f) => f.step === target.step && f.eventIndex === target.eventIndex);
		if (idx >= 0) ctx.setScrub(idx);
		ctx.setDisplayBoard(cloneBoard(target.board));
		ctx.setStatusLine(target.label);
	}
}

export async function animateBackward(
	ctx: ReplayAnim,
	leaving: ReplayFrame,
	toIdx: number,
	gen: number
) {
	const prev = ctx.frames[toIdx];
	if (!prev || !leaving.plays?.length || !leaving.side) {
		if (gen === ctx.getPlayGen()) ctx.snapTo(toIdx);
		return;
	}
	const c: 'w' | 'b' = leaving.side === 'white' ? 'w' : 'b';
	const side = leaving.side as Side;
	ctx.setDisplayDice(leaving.dice[0] ? leaving.dice : [0, 0]);
	ctx.setStatusLine(prev.label);

	for (let i = leaving.plays.length - 1; i >= 0; i--) {
		if (gen !== ctx.getPlayGen()) return;
		const p = leaving.plays[i];
		const rev: Play = { from: p.to, to: p.from };
		let before = cloneBoard(prev.board);
		for (const pl of leaving.plays.slice(0, i + 1)) {
			before = applyPlay(before, pl, side);
		}
		ctx.setDisplayBoard(before);
		await ctx.animateFly(rev, c, true);
		if (gen !== ctx.getPlayGen()) return;
		let mid = cloneBoard(prev.board);
		for (const pl of leaving.plays.slice(0, i)) {
			mid = applyPlay(mid, pl, side);
		}
		ctx.setDisplayBoard(mid);
		ctx.setFly(null);
		await sleep(50);
	}
	if (gen === ctx.getPlayGen()) {
		ctx.setScrub(toIdx);
		ctx.setDisplayBoard(cloneBoard(prev.board));
		ctx.setDisplayDice(prev.dice[0] ? prev.dice : [0, 0]);
		ctx.setStatusLine(prev.label);
	}
}

export async function holdPass(
	ctx: ReplayAnim,
	target: ReplayFrame,
	gen: number,
	humanName: 'white' | 'black'
) {
	ctx.setDisplayDice(target.dice[0] ? target.dice : [0, 0]);
	ctx.setStatusLine(`${target.side === humanName ? 'You cannot move' : 'Bot cannot move'} — pass`);
	await sleep(1100);
	if (gen === ctx.getPlayGen()) ctx.snapTo(ctx.frames.indexOf(target));
}
