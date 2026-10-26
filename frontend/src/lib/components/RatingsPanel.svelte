<script lang="ts">
	import { fetchRatings, type PlayerRating, type PairStat } from '$lib/api';

	type Props = {
		open: boolean;
		onClose: () => void;
	};

	let { open, onClose }: Props = $props();
	let players = $state([] as PlayerRating[]);
	let pairs = $state([] as PairStat[]);
	let loading = $state(false);
	let err = $state(null as string | null);
	let tab = $state('ladder' as 'ladder' | 'pairs');

	$effect(() => {
		if (open) void load();
	});

	async function load() {
		loading = true;
		err = null;
		try {
			const r = await fetchRatings();
			players = r.players ?? [];
			pairs = r.pairs ?? [];
		} catch (e) {
			err = e instanceof Error ? e.message : String(e);
		} finally {
			loading = false;
		}
	}

	function onKey(e: KeyboardEvent) {
		if (e.key === 'Escape') onClose();
	}
</script>

<svelte:window onkeydown={onKey} />

{#if open}
	<button type="button" class="backdrop" aria-label="Close ratings" onclick={onClose}></button>
	<div class="panel" role="dialog" aria-label="Glicko-2 ratings">
		<header>
			<div>
				<h2>Ratings</h2>
				<p class="sub">Glicko-2 · you + bot ladder · updated after every game</p>
			</div>
			<button type="button" class="ghost" onclick={onClose}>Close</button>
		</header>

		<div class="tabs">
			<button type="button" class:on={tab === 'ladder'} onclick={() => (tab = 'ladder')}>Ladder</button>
			<button type="button" class:on={tab === 'pairs'} onclick={() => (tab = 'pairs')}>H2H</button>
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
		{:else}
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
</style>
