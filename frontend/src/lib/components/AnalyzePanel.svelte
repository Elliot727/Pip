<script lang="ts">
	import XgidBar from '$lib/components/XgidBar.svelte';
	import {
		cubeActionLabel,
		cubeHighlight,
		cubeKindLabel,
		formatCubeValue,
		moveGrade,
		type AnalysisView,
		type AnalyzeKind,
		type CubeView
	} from '$lib/analyze';
	import { formatEquity, formatWGB } from '$lib/boardLogic';

	type Props = {
		section: 'bar' | 'pane';
		xgid?: string;
		kind: AnalyzeKind;
		busy?: boolean;
		d1?: number;
		d2?: number;
		onKindChange?: (kind: AnalyzeKind) => void;
		onDieChange?: (index: 0 | 1, face: number) => void;
		onPaste?: (text: string) => void;
		onLoad?: () => void;
		listCollapsed?: boolean;
		cubeView?: CubeView | null;
		result?: AnalysisView | null;
		chosen?: number;
		playedRank?: number | null;
	};

	let {
		section,
		xgid = $bindable(''),
		kind,
		busy = false,
		d1 = 3,
		d2 = 1,
		onKindChange,
		onDieChange,
		onPaste,
		onLoad,
		listCollapsed = $bindable(false),
		cubeView = null,
		result = null,
		chosen = $bindable(0),
		playedRank = null
	}: Props = $props();

	function gradeWord(label: string) {
		switch (label) {
			case 'top':
				return 'Top';
			case 'good':
				return 'Good';
			case 'doubtful':
				return 'Doubtful';
			case 'error':
				return 'Error';
			default:
				return 'Blunder';
		}
	}
</script>

{#if section === 'bar'}
	<XgidBar
		variant="analyze"
		bind:xgid
		{kind}
		{busy}
		{d1}
		{d2}
		onKindChange={(id) => onKindChange?.(id)}
		onDieChange={(index, face) => onDieChange?.(index, face)}
		onPaste={(text) => onPaste?.(text)}
		onLoad={() => onLoad?.()}
	/>
{:else}
	<aside class="cand-pane" class:collapsed={listCollapsed} aria-label={kind === 'cube' ? 'Cube market' : 'Ranked moves'}>
		<button
			type="button"
			class="ghost cand-toggle"
			onclick={() => (listCollapsed = !listCollapsed)}
		>
			{listCollapsed
				? kind === 'cube'
					? 'Show cube'
					: 'Show moves'
				: kind === 'cube'
					? 'Hide cube'
					: 'Hide moves'}
		</button>
		{#if kind === 'cube'}
			{#if cubeView}
				{@const mark = cubeHighlight(cubeView.action)}
				<div class="cube-market">
					<p class="cube-kicker">{cubeKindLabel(cubeView.equityType)}</p>
					<p class="cube-action">{cubeActionLabel(cubeView.action)}</p>
					<ol class="cand-list">
						<li>
							<div class="cube-row" class:chosen={mark === 'noDouble'}>
								<span>No double</span>
								<span>{formatCubeValue(cubeView.noDouble, cubeView.equityType)}</span>
							</div>
						</li>
						<li>
							<div class="cube-row" class:chosen={mark === 'take'}>
								<span>Take</span>
								<span>{formatCubeValue(cubeView.doubleTake, cubeView.equityType)}</span>
							</div>
						</li>
						<li>
							<div class="cube-row" class:chosen={mark === 'pass'}>
								<span>Pass</span>
								<span>{formatCubeValue(cubeView.doublePass, cubeView.equityType)}</span>
							</div>
						</li>
					</ol>
				</div>
			{:else}
				<p class="cand-empty">Analyze the cube before the roll.</p>
			{/if}
		{:else}
			{#if result}
				<div class="analysis-legend" aria-label="Board comparison legend">
					<span><i class="legend-swatch best"></i>Best move</span>
					{#if result.playedIndex != null}<span><i class="legend-swatch played"></i>Played move</span>{/if}
				</div>
			{/if}
			{#if result && result.candidates.length === 0}
				<p class="cand-empty">No legal move</p>
			{:else if result}
				<ol class="cand-list">
					{#each result.candidates as candidate, i}
						{@const label = moveGrade(candidate.loss)}
						<li>
							<button
								type="button"
								class:played={i === playedRank}
								class:chosen={i === chosen}
								aria-pressed={i === chosen}
								onclick={() => (chosen = i)}
							>
								<span
									class="grade-inline"
									class:top={label === 'top'}
									class:good={label === 'good'}
									class:doubtful={label === 'doubtful'}
									class:error={label === 'error'}
									class:blunder={label === 'blunder'}
								>
									<strong>{gradeWord(label)}</strong>
									<span class="g-loss">{candidate.loss.toFixed(3)}</span>
								</span>
								<span>{i + 1}. {candidate.notation || 'pass'} · {formatEquity(candidate.equity)}</span>
								<span class="g-wgb">{formatWGB(candidate.win, candidate.gammon, candidate.backgammon)}</span>
								{#if i === playedRank}<span>Played</span>{/if}
							</button>
						</li>
					{/each}
				</ol>
			{:else}
				<p class="cand-empty">Play a move on the board, or analyze the position.</p>
			{/if}
		{/if}
	</aside>
{/if}

<style>
	.ghost {
		border: none;
		border-radius: var(--control-radius);
		min-height: var(--control-h);
		padding: 0.4rem 0.8rem;
		font-weight: 650;
		cursor: pointer;
		font-family: inherit;
		font-size: 0.8125rem;
		font-weight: 650;
		line-height: 1.15;
		letter-spacing: 0.005em;
		background: transparent;
		color: var(--accent);
		border: 1px solid color-mix(in srgb, var(--accent) 45%, transparent);
	}
	.ghost:hover:not(:disabled) {
		background: color-mix(in srgb, var(--accent) 10%, transparent);
		border-color: color-mix(in srgb, var(--accent) 70%, transparent);
	}
	.ghost:focus-visible {
		outline: 2px solid var(--accent);
		outline-offset: 2px;
	}
	.cand-pane {
		min-height: 0;
		overflow: auto;
		border-left: 1px solid var(--chrome-border);
		background: var(--chrome-0);
		padding: var(--ui-2);
	}
	.analysis-legend {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem 0.8rem;
		padding: 0.35rem 0.2rem 0.55rem;
		color: var(--muted);
		font-size: 0.7rem;
	}
	.analysis-legend span { display: inline-flex; align-items: center; gap: 0.3rem; }
	.legend-swatch { width: 0.65rem; height: 0.65rem; border: 2px solid; border-radius: 3px; }
	.legend-swatch.best { border-color: #69e39a; }
	.legend-swatch.played { border-color: #ff9b66; }
	.cand-list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--ui-2);
	}
	.cand-list button {
		width: 100%;
		text-align: left;
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 0.35rem 0.55rem;
		padding: var(--ui-3);
		border-radius: 10px;
		border: 1px solid var(--chrome-border);
		background: color-mix(in srgb, var(--chrome-1) 80%, #000);
		color: inherit;
		cursor: pointer;
		font: inherit;
		font-size: 0.8rem;
		font-variant-numeric: tabular-nums;
	}
	.cand-list button:hover,
	.cand-list button.chosen {
		border-color: var(--accent);
	}
	.cand-list button.played {
		outline: 1px solid var(--accent);
		background: color-mix(in srgb, var(--accent) 14%, #000);
	}
	.cand-empty {
		margin: 0;
		color: var(--muted);
		font-size: 0.85rem;
		padding: var(--ui-3);
	}
	.cube-market {
		padding: 0.2rem 0.1rem;
	}
	.cube-kicker {
		margin: 0 0 0.2rem;
		color: var(--muted);
		font-size: 0.7rem;
		font-weight: 800;
		letter-spacing: 0.08em;
		text-transform: uppercase;
	}
	.cube-action {
		margin: 0 0 var(--ui-2);
		color: var(--ink);
		font-size: 1rem;
		font-weight: 700;
	}
	.cube-row {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		gap: 0.55rem;
		padding: var(--ui-3);
		border-radius: 10px;
		border: 1px solid var(--chrome-border);
		background: color-mix(in srgb, var(--chrome-1) 80%, #000);
		font-size: 0.8rem;
		font-variant-numeric: tabular-nums;
	}
	.cube-row.chosen {
		border-color: var(--accent);
		outline: 1px solid var(--accent);
		background: color-mix(in srgb, var(--accent) 14%, #000);
	}
	.cand-toggle {
		display: none;
	}
	.grade-inline {
		display: inline-flex;
		align-items: baseline;
		gap: 0.35rem;
		flex-shrink: 0;
		opacity: 1;
		transition: opacity 0.4s ease;
		margin: 0;
		padding: 0;
		border: none;
		background: none;
		color: inherit;
		font: inherit;
		cursor: pointer;
	}
	.grade-inline strong {
		font-size: 0.68rem;
		font-weight: 800;
		letter-spacing: 0.07em;
		text-transform: uppercase;
	}
	.grade-inline.top strong { color: var(--ui-to, #7dcea0); }
	.grade-inline.good strong { color: #b8d47a; }
	.grade-inline.doubtful strong { color: var(--accent, #e8c57a); }
	.grade-inline.error strong { color: #e09050; }
	.grade-inline.blunder strong { color: #e07070; }
	.g-loss {
		font-variant-numeric: tabular-nums;
		font-weight: 800;
		color: var(--ink);
	}
	.g-wgb {
		font-variant-numeric: tabular-nums;
		font-weight: 650;
		font-size: 0.78em;
		color: var(--muted, #a89888);
	}
	@media (max-width: 720px) {
		.ghost {
			min-height: 44px;
			min-width: 44px;
		}
		.cand-pane {
			position: relative;
			left: auto;
			right: auto;
			bottom: auto;
			z-index: 8;
			height: auto;
			max-height: min(28vh, 12.5rem);
			border-left: none;
			border-top: 1px solid var(--chrome-border);
			background: color-mix(in srgb, var(--chrome-0) 94%, transparent);
			padding-bottom: max(var(--ui-2), env(safe-area-inset-bottom));
		}
		.cand-pane.collapsed {
			max-height: none;
			overflow: hidden;
			padding-bottom: max(var(--ui-1), env(safe-area-inset-bottom));
		}
		.cand-pane.collapsed .analysis-legend,
		.cand-pane.collapsed .cand-list,
		.cand-pane.collapsed .cand-empty,
		.cand-pane.collapsed .cube-market {
			display: none;
		}
		.cand-toggle {
			display: flex;
			align-items: center;
			justify-content: center;
			width: 100%;
			min-height: 44px;
			margin-bottom: 0;
		}
		.cand-pane:not(.collapsed) .cand-toggle {
			margin-bottom: var(--ui-2);
		}
		.cand-list button,
		.cube-row {
			min-height: 44px;
		}
	}
</style>
