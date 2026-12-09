<script lang="ts">
	import type { HistoryDetail, Play } from '$lib/api';
	import { cloneBoard, type FlySpec, type LocalBoard } from '$lib/boardLogic';
	import {
		buildReplayFrames,
		equitySeries,
		formatGameMoves,
		formatPositionExport,
		frameXGID,
		type ReplayFrame
	} from '$lib/replay';
	import Board from '$lib/components/Board.svelte';
	import HistoryReplayScrub from './HistoryReplayScrub.svelte';
	import { tagGame } from '$lib/coach';
	import { fmtTime } from '$lib/historyPanelFormat';
	import { humanSideName, humanSideOf, humanWon, isHumanEventSide } from '$lib/humanSide';
	import {
		animateBackward,
		animateForward,
		holdPass,
		sleep,
		type ReplayAnim
	} from '$lib/historyReplayNav';
	import { untrack } from 'svelte';
	import HistoryReplayLog from './HistoryReplayLog.svelte';

	type Props = {
		detail: HistoryDetail;
		onClose: () => void;
		onBack: () => void;
		onPlayPosition: (xgid: string) => void;
	};

	let { detail, onClose, onBack, onPlayPosition }: Props = $props();

	let frames = $state(untrack(() => buildReplayFrames(detail)));
	let scrub = $state(0);
	let playing = $state(false);
	let animating = $state(false);
	const first = untrack(() => frames[0]);
	let displayBoard = $state((first ? cloneBoard(first.board) : null) as LocalBoard | null);
	let displayDice = $state((first?.dice ?? [0, 0]) as [number, number]);
	let statusLine = $state(first?.label ?? '');
	let fly = $state(null as FlySpec | null);
	let flyWait = $state(null as (() => void) | null);
	let flyId = 0;
	let showLog = $state(typeof window === 'undefined' || !window.matchMedia('(max-width: 720px)').matches);
	let playGen = 0;
	let copyMsg = $state(null as string | null);
	let selectedEventIndex = $state(null as number | null);

	const frame = $derived(frames[scrub] ?? null);
	const maxStep = $derived(Math.max(0, frames.length - 1));
	const series = $derived(equitySeries(frames));
	const shownEq = $derived(series.hasData ? series.values[scrub] : frame?.equity);
	const currentTags = $derived(tagGame(detail));
	const human = $derived(humanSideOf(detail));
	const performance = $derived.by(() => {
		const analyzed = (detail.log?.events ?? []).filter(
			(ev) => ev.kind === 1 && isHumanEventSide(ev.side, human) && ev.decision && !!ev.candidates?.length
		);
		const legacy = (detail.log?.events ?? []).filter(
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
	});

	function cancelNav() {
		playing = false;
		playGen++;
		flyWait = null;
		fly = null;
		animating = false;
	}

	function onFlyEnd() {
		const done = flyWait;
		if (!done) return;
		flyWait = null;
		done();
	}

	function animateFly(play: Play, color: 'w' | 'b', reverse = false): Promise<void> {
		const safetyMs = reverse ? 700 : color === 'b' ? 850 : 600;
		return new Promise((resolve) => {
			flyId += 1;
			const id = flyId;
			flyWait = resolve;
			fly = { id, play, color, reverse };
			setTimeout(() => {
				if (fly?.id === id && flyWait) onFlyEnd();
			}, safetyMs);
		});
	}

	function animCtx(): ReplayAnim {
		return {
			frames,
			getPlayGen: () => playGen,
			snapTo,
			setDisplayBoard: (b) => {
				displayBoard = b;
			},
			setDisplayDice: (d) => {
				displayDice = d;
			},
			setStatusLine: (s) => {
				statusLine = s;
			},
			setScrub: (i) => {
				scrub = i;
			},
			setFly: (f) => {
				fly = f;
			},
			animateFly
		};
	}

	async function copyText(text: string, ok: string) {
		try {
			await navigator.clipboard.writeText(text);
			copyMsg = ok;
		} catch {
			try {
				const ta = document.createElement('textarea');
				ta.value = text;
				ta.style.position = 'fixed';
				ta.style.left = '-9999px';
				document.body.appendChild(ta);
				ta.select();
				document.execCommand('copy');
				document.body.removeChild(ta);
				copyMsg = ok;
			} catch {
				copyMsg = 'Copy failed';
			}
		}
		setTimeout(() => {
			if (copyMsg === ok || copyMsg === 'Copy failed') copyMsg = null;
		}, 1600);
	}

	async function copyMoves() {
		await copyText(formatGameMoves(detail), 'Moves copied');
	}

	async function copyPosition() {
		if (!frame) return;
		await copyText(formatPositionExport(frame, scrub, maxStep), 'Position copied');
	}

	function playFromHere() {
		if (!frame || animating) return;
		onPlayPosition(frameXGID(frame));
	}

	function snapTo(i: number) {
		const f = frames[i];
		if (!f) return;
		scrub = i;
		displayBoard = cloneBoard(f.board);
		displayDice = f.dice[0] ? f.dice : [0, 0];
		statusLine = f.label;
		fly = null;
	}

	async function goTo(target: number, animate = true, sharedGen?: number, keepSelection = false) {
		if (!frames.length) return;
		if (!keepSelection) selectedEventIndex = null;
		if (animating && sharedGen === undefined) return;

		const to = Math.max(0, Math.min(maxStep, target));
		if (to === scrub && !animating) {
			snapTo(to);
			return;
		}
		const from = scrub;
		const gen = sharedGen ?? ++playGen;
		if (sharedGen === undefined) {
			playing = false;
		}
		animating = true;
		try {
			if (animate && to === from + 1) {
				const next = frames[to];
				const prevBoard = frames[from]?.board ?? displayBoard;
				if (next && prevBoard && next.kind === 'turn' && next.plays?.length) {
					await animateForward(animCtx(), prevBoard, next, gen);
					return;
				}
				if (next?.kind === 'pass') {
					await holdPass(animCtx(), next, gen, humanSideName(human));
					return;
				}
				if (gen === playGen) snapTo(to);
				return;
			}
			if (animate && to === from - 1) {
				const leaving = frames[from];
				if (leaving?.kind === 'turn' && leaving.plays?.length) {
					await animateBackward(animCtx(), leaving, to, gen);
					return;
				}
				if (gen === playGen) snapTo(to);
				return;
			}
			if (gen === playGen) snapTo(to);
		} finally {
			if (gen === playGen) animating = false;
		}
	}

	async function togglePlay() {
		if (playing) {
			playing = false;
			playGen++;
			animating = false;
			fly = null;
			flyWait = null;
			return;
		}
		playing = true;
		const gen = ++playGen;
		if (scrub >= maxStep) {
			snapTo(0);
			await sleep(250);
		}
		while (playing && gen === playGen && scrub < maxStep) {
			const before = scrub;
			await goTo(scrub + 1, true, gen);
			if (!playing || gen !== playGen) break;
			if (scrub === before) {
				snapTo(Math.min(maxStep, before + 1));
			}
			if (scrub >= maxStep) break;
			await sleep(400);
		}
		if (gen === playGen) playing = false;
	}

	function onScrubInput(e: Event) {
		const v = Number((e.target as HTMLInputElement).value);
		void goTo(Number.isFinite(v) ? v : 0, false);
	}

	async function jumpToEvent(eventIndex: number) {
		const idx = frames.findIndex((f) => f.eventIndex === eventIndex);
		if (idx < 0) return;
		const target = frames[idx];
		if (target.kind === 'end' || idx === 0) {
			selectedEventIndex = eventIndex;
			await goTo(idx, false, undefined, true);
			return;
		}
		cancelNav();
		snapTo(idx - 1);
		selectedEventIndex = eventIndex;
		await sleep(80);
		await goTo(idx, true, undefined, true);
	}
</script>

{#if displayBoard && frame}
	<div class="replay-fs">
		<header class="replay-chrome">
			<div class="rc-left">
				<button type="button" class="ghost" onclick={onBack}>← History</button>
				<span class="title">{fmtTime(detail.createdAt)}</span>
				<span class="muted"
					>vs {detail.botName}
					{#if detail.winner}
						· {humanWon(detail.winner, human) ? 'you won' : 'bot won'}
					{/if}
				</span>
				{#if performance.decisions}
					<span class="performance" title={performance.proper ? 'Estimated Checker PR: average best-vs-played equity loss ×1000; lower is better. Full static heuristic analysis.' : 'Legacy estimate from position swings; newer games use best-vs-played analysis.'}>
						{performance.proper ? 'Checker PR' : 'Legacy est.'} {performance.score.toFixed(1)} · {performance.decisions} decisions
					</span>
				{/if}
			</div>
			<div class="rc-right">
				{#if copyMsg}
					<span class="copy-msg">{copyMsg}</span>
				{/if}
				<button
					type="button"
					class="ghost"
					onclick={copyPosition}
					disabled={animating}
					title="Copy this step as text for an AI, plus an XGID you can load back"
				>
					Copy position
				</button>
				<button
					type="button"
					class="ghost"
					onclick={playFromHere}
					disabled={animating}
					title="Close history and start a live game from this position"
				>
					Play from here
				</button>
				<button type="button" class="ghost" onclick={copyMoves} title="Copy full move list">
					Copy moves
				</button>
				<button type="button" class="ghost" onclick={() => (showLog = !showLog)}>
					{showLog ? 'Hide log' : 'Show log'}
				</button>
				<button type="button" class="x" aria-label="Close history" onclick={onClose}>✕</button>
			</div>
		</header>

		<div class="replay-body" class:with-log={showLog}>
			<div class="board-stage">
				<Board
					board={displayBoard}
					dice={displayDice[0] ? [...displayDice] : [1, 1]}
					movesLeft={0}
					selectableFrom={[]}
					selectableTo={[]}
					selectedFrom={null}
					turn={frame.side === 'black' ? 'black' : 'white'}
					gameOver={frame.kind === 'end'}
					disabled={true}
					{fly}
					{onFlyEnd}
					{statusLine}
					onPoint={() => {}}
					cubeValue={frame.cubeValue ?? 1}
					cubeOwner={frame.cubeOwner ?? 'centre'}
				/>
			</div>

			{#if showLog}
				<HistoryReplayLog {detail} {frame} {selectedEventIndex} {currentTags} {human} onJump={jumpToEvent} />
			{/if}
		</div>

		<HistoryReplayScrub
			{scrub}
			{maxStep}
			{statusLine}
			{frame}
			{shownEq}
			{series}
			frameCount={frames.length}
			{animating}
			{playing}
			onGoTo={(target, animate) => void goTo(target, animate)}
			{onScrubInput}
			onTogglePlay={() => void togglePlay()}
		/>
	</div>
{/if}

<style>
	.replay-fs {
		height: 100%;
		display: grid;
		grid-template-rows: auto 1fr auto;
		min-height: 0;
	}
	.replay-chrome {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--ui-3, 0.75rem);
		padding: var(--ui-2, 0.5rem) var(--ui-4, 1rem);
		background: linear-gradient(180deg, var(--chrome-0), var(--chrome-1));
		border-bottom: 1px solid var(--chrome-border);
		flex-wrap: wrap;
	}
	.rc-left,
	.rc-right {
		display: flex;
		align-items: center;
		gap: var(--ui-2, 0.5rem);
		flex-wrap: wrap;
	}
	.copy-msg {
		font-size: 0.75rem;
		font-weight: 700;
		color: var(--accent, #e8c57a);
	}
	.title {
		font-weight: 700;
		font-size: 0.9rem;
	}
	.performance {
		font-size: 0.75rem;
		font-weight: 700;
		color: var(--ui-from, var(--accent));
	}
	.replay-body {
		min-height: 0;
		display: grid;
		grid-template-columns: 1fr;
	}
	.replay-body.with-log {
		grid-template-columns: 1fr min(280px, 32vw);
	}
	.board-stage {
		min-height: 0;
		height: 100%;
		overflow: hidden;
	}
	.x,
	.ghost {
		background: transparent;
		border: 1px solid var(--chrome-border, #3d2e22);
		color: var(--ink, #eee);
		border-radius: var(--control-radius, 0.5625rem);
		padding: var(--ui-2, 0.5rem) var(--ui-3, 0.75rem);
		cursor: pointer;
		font-size: 0.8rem;
		font-weight: 600;
	}
	.ghost:hover,
	.x:hover {
		border-color: var(--accent, #e8c57a);
	}
	.ghost:disabled {
		opacity: 0.45;
		cursor: not-allowed;
	}
	.muted {
		color: var(--muted, #a89888);
		font-size: 0.85rem;
	}
	@media (max-width: 800px) {
		.replay-body.with-log {
			grid-template-columns: 1fr;
			grid-template-rows: minmax(0, 1fr) min(18vh, 132px);
		}
		.ghost,
		.x {
			min-height: 44px;
			min-width: 44px;
		}
		.replay-chrome {
			padding: var(--ui-2, 0.5rem) var(--ui-3, 0.75rem);
			gap: var(--ui-2, 0.5rem);
		}
		.rc-left .muted,
		.performance {
			display: none;
		}
	}
</style>
