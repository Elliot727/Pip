<script lang="ts">
	import { BOTS } from '$lib/bots';
	import {
		gradeMixDots,
		gradeMixTitle,
		groupHistoryRows,
		historyMatchLabel,
		historyMatchMeta,
		historyResultLabel,
		historyRowMeta
	} from '$lib/historyRows';
	import { GRADE_FILTERS, fmtTime } from '$lib/historyPanelFormat';
	import type { HistoryGradeFilter, HistoryResultFilter, HistorySummary } from '$lib/api';

	type Props = {
		games: HistorySummary[];
		filterBot: string;
		filterResult: '' | HistoryResultFilter;
		filterFrom: string;
		filterTo: string;
		filterMinGrade: '' | HistoryGradeFilter;
		hasFilters: boolean;
		nextCursor: string;
		loadingMore: boolean;
		onFilterBot: (v: string) => void;
		onFilterResult: (v: '' | HistoryResultFilter) => void;
		onFilterFrom: (v: string) => void;
		onFilterTo: (v: string) => void;
		onFilterMinGrade: (v: '' | HistoryGradeFilter) => void;
		onClearFilters: () => void;
		onOpenGame: (id: string) => void;
		onLoadMore: () => void;
		showRows: boolean;
		showTabs: boolean;
		insightsOpen: boolean;
		onGamesTab: () => void;
		onInsightsTab: () => void;
		err: string | null;
	};

	let {
		games,
		filterBot,
		filterResult,
		filterFrom,
		filterTo,
		filterMinGrade,
		hasFilters,
		nextCursor,
		loadingMore,
		onFilterBot,
		onFilterResult,
		onFilterFrom,
		onFilterTo,
		onFilterMinGrade,
		onClearFilters,
		onOpenGame,
		onLoadMore,
		showRows,
		showTabs,
		insightsOpen,
		onGamesTab,
		onInsightsTab,
		err
	}: Props = $props();
</script>

<form class="filters" onsubmit={(e) => e.preventDefault()} aria-label="Filter games">
	<label>
		<span>Bot</span>
		<select value={filterBot} onchange={(e) => onFilterBot((e.currentTarget as HTMLSelectElement).value)}>
			<option value="">Any bot</option>
			{#each BOTS as bot}
				<option value={bot.id}>{bot.name}</option>
			{/each}
		</select>
	</label>
	<label>
		<span>Result</span>
		<select
			value={filterResult}
			onchange={(e) => onFilterResult((e.currentTarget as HTMLSelectElement).value as '' | HistoryResultFilter)}
		>
			<option value="">Any result</option>
			<option value="win">Win</option>
			<option value="loss">Loss</option>
			<option value="resigned">Resigned</option>
		</select>
	</label>
	<label>
		<span>From</span>
		<input type="date" value={filterFrom} oninput={(e) => onFilterFrom((e.currentTarget as HTMLInputElement).value)} />
	</label>
	<label>
		<span>To</span>
		<input type="date" value={filterTo} oninput={(e) => onFilterTo((e.currentTarget as HTMLInputElement).value)} />
	</label>
	<label>
		<span>Min grade</span>
		<select
			value={filterMinGrade}
			title="Games with this grade or worse"
			onchange={(e) =>
				onFilterMinGrade((e.currentTarget as HTMLSelectElement).value as '' | HistoryGradeFilter)}
		>
			<option value="">Any grade</option>
			{#each GRADE_FILTERS as band}
				<option value={band.value}>{band.label}</option>
			{/each}
		</select>
	</label>
	{#if hasFilters}
		<button type="button" class="ghost clear" onclick={onClearFilters}>Clear filters</button>
	{/if}
</form>

{#if showTabs}
	<nav class="history-tabs" aria-label="History sections">
		<button class:active={!insightsOpen} onclick={onGamesTab}>Games</button>
		<button class:active={insightsOpen} onclick={onInsightsTab}>Analytics</button>
	</nav>
{/if}

{#if err}
	<p class="err">{err}</p>
{/if}

{#if showRows && !games.length}
	<p class="muted">{hasFilters ? 'No games match these filters.' : 'No finished games yet. Complete a game, or import an XGID dump, to see it here.'}</p>
{:else if showRows}
	<ul class="list">
		{#each groupHistoryRows(games) as item (item.kind === 'match' ? 'm:' + item.match.id : item.game.id)}
			{#if item.kind === 'match'}
				<li>
					<div class="row">
						<span class="when">{historyMatchLabel(item.match)}</span>
						<span class="res">{historyMatchMeta(item.match)}</span>
					</div>
				</li>
			{:else}
				{@const g = item.game}
				{@const mix = gradeMixDots(g.gradeCounts)}
				<li>
					<button type="button" class="row" onclick={() => onOpenGame(g.id)}>
						<span class="when">{fmtTime(g.createdAt)}</span>
						<span class="res">{historyResultLabel(g)}</span>
						<span class="meta">{historyRowMeta(g)}</span>
						{#if mix.length}
							<span class="row-mix" title={gradeMixTitle(mix)}>
								{#each mix as band (band.key)}
									<i class={band.key} title="{band.label}: {band.count}"></i>
								{/each}
							</span>
						{/if}
					</button>
				</li>
			{/if}
		{/each}
	</ul>
	{#if nextCursor}
		<button type="button" class="ghost more" onclick={onLoadMore} disabled={loadingMore}>
			{loadingMore ? 'Loading…' : 'Load more'}
		</button>
	{/if}
{/if}

<style>
	.filters {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 0.45rem 0.5rem;
		margin: 0 0 var(--ui-3, 0.75rem);
	}
	.filters label {
		display: grid;
		gap: 0.2rem;
	}
	.filters label span {
		font-size: 0.62rem;
		font-weight: 700;
		letter-spacing: 0.05em;
		text-transform: uppercase;
		color: var(--muted, #a89888);
	}
	.filters select,
	.filters input {
		min-height: var(--control-h, 2rem);
		width: 100%;
		border: 1px solid var(--chrome-border, #3d2e22);
		border-radius: var(--control-radius, 0.5625rem);
		background: var(--chrome-1, #100c0a);
		color: var(--ink, #f3ebe0);
		padding: 0 0.5rem;
		font: inherit;
		font-size: 0.78rem;
		font-weight: 650;
		color-scheme: dark;
	}
	.filters .clear {
		grid-column: 1 / -1;
		justify-self: start;
	}
	.more {
		width: 100%;
		margin-top: var(--ui-2, 0.5rem);
	}
	.history-tabs { display: grid; grid-template-columns: 1fr 1fr; gap: var(--ui-1, 0.25rem); margin: 0 0 var(--ui-3, 0.75rem); padding: var(--ui-1, 0.25rem); border-radius: 12px; background: #0003; }
	.history-tabs button { border: 0; border-radius: 7px; padding: 0.5rem; background: transparent; color: var(--muted); font-weight: 700; cursor: pointer; }
	.history-tabs button.active { background: color-mix(in srgb, var(--accent) 18%, transparent); color: var(--ink); }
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
	.ghost:hover {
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
	.err {
		color: #f0a0a0;
		padding: 0 1rem;
	}
	.list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--ui-2, 0.5rem);
	}
	.row {
		width: 100%;
		text-align: left;
		display: flex;
		flex-direction: column;
		gap: 0.15rem;
		padding: var(--ui-3, 0.75rem);
		border-radius: 10px;
		border: 1px solid var(--chrome-border, #3d2e22);
		background: color-mix(in srgb, var(--chrome-1, #100c0a) 80%, #000);
		color: inherit;
		cursor: pointer;
	}
	.row:hover {
		border-color: var(--accent, #e8c57a);
	}
	.when {
		font-weight: 700;
		font-size: 0.85rem;
	}
	.res {
		color: var(--ui-from, var(--accent));
		font-size: 0.8rem;
		font-weight: 600;
	}
	.meta {
		font-size: 0.75rem;
		color: var(--muted, #a89888);
	}
	.row-mix {
		display: flex;
		align-items: center;
		gap: 0.22rem;
		margin-top: 0.12rem;
	}
	.row-mix i {
		width: 0.5rem;
		height: 0.5rem;
		border-radius: 2px;
		flex-shrink: 0;
	}
	i.top { background: #7dcea0; }
	i.good { background: #b8d47a; }
	i.doubtful { background: var(--accent, #e8c57a); }
	i.error { background: #e09050; }
	i.blunder { background: #e07070; }
	@media (max-width: 800px) {
		.filters select,
		.filters input,
		.filters .clear {
			min-height: 44px;
		}
		.history-tabs button {
			min-height: 44px;
		}
	}
</style>
