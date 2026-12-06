<script lang="ts">
	import { fetchQuizRating, fetchRatings, type PlayerRating, type PairStat, type QuizAttempt } from '$lib/api';
	import { trapFocus } from '$lib/a11y';

	type Props = {
		open: boolean;
		onClose: () => void;
	};

	let { open, onClose }: Props = $props();
	let players = $state([] as PlayerRating[]);
	let pairs = $state([] as PairStat[]);
	let loading = $state(false);
	let err = $state(null as string | null);
	let tab = $state('ladder' as 'ladder' | 'pairs' | 'quiz');
	let quizRating = $state(1500);
	let quizAttempts = $state([] as QuizAttempt[]);
	let panelEl: HTMLDivElement | undefined = $state();

	$effect(() => {
		if (open) void load();
	});

	$effect(() => {
		if (!open || !panelEl) return;
		return trapFocus(panelEl, onClose);
	});

	async function load() {
		loading = true;
		err = null;
		try {
			const [ratingsResult, quizResult] = await Promise.allSettled([fetchRatings(), fetchQuizRating()]);
			if (ratingsResult.status === 'fulfilled') {
				players = ratingsResult.value.players ?? [];
				pairs = ratingsResult.value.pairs ?? [];
			} else {
				const reason = ratingsResult.reason;
				err = reason instanceof Error ? reason.message : String(reason);
			}
			if (quizResult.status === 'fulfilled') {
				quizRating = quizResult.value.rating;
				quizAttempts = quizResult.value.attempts ?? [];
			}
		} finally {
			loading = false;
		}
	}

	function onKey(e: KeyboardEvent) {
		if (open && e.key === 'Escape') onClose();
	}

	function quizChange(attempt: QuizAttempt) {
		const delta = attempt.ratingAfter - attempt.ratingBefore;
		return `${delta >= 0 ? '+' : ''}${delta.toFixed(1)}`;
	}
	function quizDate(at: number) {
		return new Date(at * 1000).toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: 'numeric' });
	}
	function quizChartPoints() {
		const values = quizAttempts.map((a) => a.ratingAfter);
		const min = Math.min(...values, 1400);
		const max = Math.max(...values, 1600);
		return values.map((value, i) => `${quizAttempts.length === 1 ? 50 : (i / (quizAttempts.length - 1)) * 100},${100 - ((value - min) / Math.max(1, max - min)) * 100}`).join(' ');
	}
</script>

<svelte:window onkeydown={onKey} />

{#if open}
	<button type="button" class="backdrop" aria-label="Close ratings" onclick={onClose}></button>
	<div
		class="panel"
		bind:this={panelEl}
		role="dialog"
		aria-modal="true"
		aria-labelledby="ratings-title"
		tabindex="-1"
	>
		<header>
			<div>
				<h2 id="ratings-title">Ratings</h2>
				<p class="sub">Glicko-2 · you + bot ladder · updated after every money game or finished match</p>
			</div>
			<button type="button" class="ghost" onclick={onClose}>Close</button>
		</header>

		<div class="tabs" role="tablist" aria-label="Ratings views">
			<button type="button" role="tab" aria-selected={tab === 'ladder'} class:on={tab === 'ladder'} onclick={() => (tab = 'ladder')}>Ladder</button>
			<button type="button" role="tab" aria-selected={tab === 'pairs'} class:on={tab === 'pairs'} onclick={() => (tab = 'pairs')}>H2H</button>
			<button type="button" role="tab" aria-selected={tab === 'quiz'} class:on={tab === 'quiz'} onclick={() => (tab = 'quiz')}>Quiz</button>
			<button type="button" class="ghost refresh" onclick={() => load()} disabled={loading}>
				{loading ? '…' : 'Refresh'}
			</button>
		</div>

		{#if err}
			<p class="err">{err}</p>
		{:else if loading && !players.length}
			<p class="muted">Loading…</p>
		{:else if tab === 'ladder'}
			<table>
				<thead>
					<tr>
						<th>#</th>
						<th>Player</th>
						<th>Elo</th>
						<th>RD</th>
						<th>W–L</th>
					</tr>
				</thead>
				<tbody>
					{#each players as p, i}
						<tr class:you={p.kind === 'human'} class:bot={p.kind === 'bot'}>
							<td class="rank">{i + 1}</td>
							<td class="name">{p.name}</td>
							<td class="elo">{p.elo}</td>
							<td class="rd">±{Math.round(p.rd)}</td>
							<td class="wl">{p.wins}–{p.losses}</td>
						</tr>
					{/each}
				</tbody>
			</table>
			<p class="hint">
				RD is uncertainty (Glicko). Lower RD = more games. Calibrate bots:
				<code>make calibrate</code>
			</p>
		{:else if tab === 'pairs'}
			{#if !pairs.length}
				<p class="muted">No head-to-head games yet. Run <code>make calibrate</code>.</p>
			{:else}
				<ul class="pairs">
					{#each pairs.slice(0, 40) as p}
						<li>
							<span class="vs">{p.nameA} <em>vs</em> {p.nameB}</span>
							<span class="stat"
								>{p.games}g · {p.aWins}–{p.bWins}
								<span class="pct">({(p.aWinRate * 100).toFixed(0)}% A)</span></span
							>
						</li>
					{/each}
				</ul>
			{/if}
		{:else}
			<div class="quiz-summary">
				<div><span>Current rating</span><strong>{quizRating.toFixed(1)}</strong></div>
				<div><span>Attempts</span><strong>{quizAttempts.length}</strong></div>
				{#if quizAttempts.length}<div><span>Last change</span><strong>{quizChange(quizAttempts.at(-1)!)}</strong></div>{/if}
			</div>
			{#if quizAttempts.length}
				<div class="quiz-chart"><svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-label="Quiz rating over time"><polyline points={quizChartPoints()} fill="none" vector-effect="non-scaling-stroke" /></svg></div>
				<table><thead><tr><th>Date</th><th>Rating</th><th>Change</th><th>Loss</th></tr></thead><tbody>
					{#each [...quizAttempts].reverse().slice(0, 50) as attempt}
						<tr><td>{quizDate(attempt.playedAt)}</td><td>{attempt.ratingAfter.toFixed(1)}</td><td>{quizChange(attempt)}</td><td>{attempt.equityLoss.toFixed(3)}</td></tr>
					{/each}
				</tbody></table>
			{:else}<p class="muted">No ranked quiz attempts yet.</p>{/if}
		{/if}
	</div>
{/if}

<style>
	.backdrop {
		position: fixed;
		inset: 0;
		z-index: 30000;
		border: none;
		background: #000a;
		cursor: default;
	}
	.panel {
		position: fixed;
		z-index: 30001;
		top: 50%;
		left: 50%;
		transform: translate(-50%, -50%);
		width: min(32rem, calc(100vw - 1.5rem));
		max-height: min(80vh, 640px);
		overflow: auto;
		background: var(--chrome-0, #1c1410);
		border: 1px solid var(--chrome-border, #3d2e22);
		border-radius: 12px;
		box-shadow: 0 24px 60px #000c;
		padding: var(--ui-4, 1rem);
		color: var(--ink, #f3ebe0);
	}
	header {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
		gap: var(--ui-4, 1rem);
		margin-bottom: var(--ui-3, 0.75rem);
	}
	h2 {
		margin: 0;
		font-size: 1.15rem;
	}
	.sub {
		margin: var(--ui-1, 0.25rem) 0 0;
		font-size: 0.72rem;
		color: var(--muted, #a89888);
	}
	.tabs {
		display: flex;
		gap: var(--ui-1, 0.25rem);
		margin-bottom: var(--ui-3, 0.75rem);
		align-items: center;
	}
	.tabs button {
		border: 1px solid var(--chrome-border, #3d2e22);
		background: transparent;
		color: var(--ink, #f3ebe0);
		padding: var(--ui-2, 0.5rem) var(--ui-3, 0.75rem);
		border-radius: var(--control-radius, 0.5625rem);
		cursor: pointer;
		font-size: 0.78rem;
		font-weight: 700;
	}
	.tabs button.on {
		background: color-mix(in srgb, var(--accent, #e8c57a) 22%, transparent);
		border-color: var(--accent, #e8c57a);
	}
	.refresh {
		margin-left: auto;
	}
	.ghost {
		border: 1px solid var(--chrome-border, #3d2e22);
		background: transparent;
		color: var(--ink, #f3ebe0);
		padding: var(--ui-2, 0.5rem) var(--ui-3, 0.75rem);
		border-radius: var(--control-radius, 0.5625rem);
		cursor: pointer;
		font-size: 0.78rem;
	}
	table {
		width: 100%;
		border-collapse: collapse;
		font-size: 0.82rem;
	}
	th {
		text-align: left;
		font-size: 0.65rem;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--muted, #a89888);
		padding: var(--ui-2, 0.5rem);
		border-bottom: 1px solid var(--chrome-border, #3d2e22);
	}
	td {
		padding: var(--ui-2, 0.5rem);
		border-bottom: 1px solid #ffffff08;
	}
	tr.you {
		background: color-mix(in srgb, var(--accent, #e8c57a) 14%, transparent);
	}
	tr.you .name {
		font-weight: 800;
	}
	.rank {
		color: var(--muted, #a89888);
		width: 1.5rem;
	}
	.elo {
		font-weight: 800;
		font-variant-numeric: tabular-nums;
		color: var(--accent, #e8c57a);
	}
	.rd,
	.wl {
		font-variant-numeric: tabular-nums;
		color: var(--muted, #a89888);
		font-size: 0.78rem;
	}
	.hint,
	.muted {
		font-size: 0.72rem;
		color: var(--muted, #a89888);
		margin: 0.75rem 0 0;
		line-height: 1.4;
	}
	code {
		font-size: 0.7rem;
		background: #0005;
		padding: 0.1rem 0.3rem;
		border-radius: 4px;
	}
	.err {
		color: #f08080;
	}
	.pairs {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.pairs li {
		display: flex;
		flex-direction: column;
		gap: 0.15rem;
		padding: var(--ui-2, 0.5rem) var(--ui-1, 0.25rem);
		border-bottom: 1px solid #ffffff08;
		font-size: 0.8rem;
	}
	.vs em {
		font-style: normal;
		opacity: 0.5;
		font-size: 0.7rem;
	}
	.stat {
		font-size: 0.72rem;
		color: var(--muted, #a89888);
		font-variant-numeric: tabular-nums;
	}
	.pct {
		opacity: 0.85;
	}
	.quiz-summary { display: flex; gap: .5rem; margin-bottom: 1rem; }
	.quiz-summary div { flex: 1; padding: .65rem; border: 1px solid var(--chrome-border, #3d2e22); border-radius: .6rem; }
	.quiz-summary span { display: block; color: var(--muted, #a89888); font-size: .68rem; }
	.quiz-summary strong { display: block; margin-top: .2rem; color: var(--accent, #e8c57a); font-variant-numeric: tabular-nums; }
	.quiz-chart { height: 8rem; margin: .5rem 0 1rem; }
	.quiz-chart svg { width: 100%; height: 100%; overflow: visible; }
	.quiz-chart polyline { stroke: var(--accent, #e8c57a); stroke-width: 2.5; }
</style>
