<script lang="ts">
	import { checkerPR } from '$lib/analytics';
	import { getHistory, type GameState } from '$lib/api';
	import { humanSideOf } from '$lib/humanSide';
	import { resultHeadline } from '$lib/liveResult';

	type Props = {
		game: GameState;
		story: string;
		seedCopied: boolean;
		resultBusy: boolean;
		dialog?: HTMLDialogElement;
		onClose: () => void;
		onReview: () => void;
		onDrill: () => void;
		onCopySeed: () => void;
		onShare: () => void;
		onNewGame: () => void;
		onRematch: () => void;
	};

	let {
		game,
		story,
		seedCopied,
		resultBusy,
		dialog = $bindable(),
		onClose,
		onReview,
		onDrill,
		onCopySeed,
		onShare,
		onNewGame,
		onRematch
	}: Props = $props();

	let pr = $state(null as number | null);

	$effect(() => {
		const id = game.id;
		let cancelled = false;
		pr = null;
		void getHistory(id)
			.then((detail) => {
				if (cancelled) return;
				pr = checkerPR(detail.log?.events ?? [], humanSideOf(detail));
			})
			.catch(() => {
				if (!cancelled) pr = null;
			});
		return () => {
			cancelled = true;
		};
	});
</script>

<dialog
	bind:this={dialog}
	class="result-card"
	aria-labelledby="result-title"
	onclose={onClose}
>
	<span class="result-kicker">Game story</span>
	<h2 id="result-title">{resultHeadline(game)}</h2>
	<p>{story}</p>
	<div class="result-stats">
		{#if game.match}
			<span><b>{game.match.scoreWhite}–{game.match.scoreBlack}</b> match{game.match.over ? '' : ` · game ${game.match.game}`}</span>
		{/if}
		{#if game.result}
			<span><b>{game.result.points}</b> {game.result.points === 1 ? 'point' : 'points'}</span>
		{/if}
		<span><b>{game.offWhite}–{game.offBlack}</b> borne off</span>
		<span><b>{game.pipWhite}–{game.pipBlack}</b> pips</span>
		{#if game.deltaElo !== undefined}<span><b>{game.deltaElo >= 0 ? '+' : ''}{game.deltaElo}</b> rating</span>{/if}
		{#if game.seed != null && game.seed !== ''}<span><b>{game.seed}</b> seed</span>{/if}
		<span><b>{pr == null ? '—' : pr.toFixed(1)}</b> PR</span>
	</div>
	<div class="result-actions">
		<button type="button" class="ghost" aria-label="Close result" onclick={() => dialog?.close()}>Close</button>
		<button type="button" class="ghost" aria-label="Review this game" onclick={onReview}>Review this game</button>
		<button type="button" class="ghost" aria-label="Drill its misses" onclick={onDrill} disabled={resultBusy}>Drill its misses</button>
		{#if game.seed != null && game.seed !== ''}
			<button type="button" class="ghost" aria-label="Copy seed" onclick={onCopySeed}>{seedCopied ? 'Copied' : 'Copy seed'}</button>
		{/if}
		<button type="button" class="new" aria-label="Export result card" onclick={onShare}>Export result card</button>
		<button type="button" class="new" aria-label="New game" onclick={onNewGame}>New game</button>
		<button type="button" class="new" aria-label="Rematch (same dice)" onclick={onRematch} disabled={game.seed == null || game.seed === ''}>Rematch (same dice)</button>
	</div>
</dialog>

<style>
	.new,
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
	}
	.new {
		background: linear-gradient(180deg, var(--btn-hi), var(--btn));
		color: #f4fff9;
		box-shadow: 0 1px 0 #ffffff22 inset, 0 2px 8px #0006;
	}
	.new:hover:not(:disabled) {
		filter: brightness(1.08);
	}
	.new:disabled {
		opacity: 0.5;
		cursor: wait;
	}
	.ghost {
		background: transparent;
		color: var(--accent);
		border: 1px solid color-mix(in srgb, var(--accent) 45%, transparent);
	}
	.ghost:hover:not(:disabled) {
		background: color-mix(in srgb, var(--accent) 10%, transparent);
		border-color: color-mix(in srgb, var(--accent) 70%, transparent);
	}
	.new:focus-visible,
	.ghost:focus-visible {
		outline: 2px solid var(--accent);
		outline-offset: 2px;
	}
	.result-card {
		position: fixed;
		z-index: 21001;
		left: 50%; top: 50%; transform: translate(-50%, -50%);
		margin: 0;
		width: min(34rem, calc(100vw - 2rem));
		padding: 1.5rem;
		border: 1px solid var(--chrome-border);
		border-radius: 16px;
		background: linear-gradient(145deg, var(--chrome-0), var(--chrome-1));
		color: var(--ink);
		box-shadow: 0 24px 70px #000d;
	}
	.result-card::backdrop {
		background: #000a;
		backdrop-filter: blur(4px);
	}
	.result-kicker { color: var(--accent); font-size: 0.7rem; font-weight: 800; letter-spacing: 0.1em; text-transform: uppercase; }
	.result-card h2 { margin: var(--ui-2) 0; font-size: 1.75rem; }
	.result-card p { margin: 0 0 var(--ui-4); color: var(--muted); line-height: 1.55; }
	.result-stats { display: grid; grid-template-columns: repeat(auto-fit, minmax(6.5rem, 1fr)); gap: var(--ui-2); margin-bottom: var(--ui-4); }
	.result-stats span { padding: var(--ui-3); border-radius: var(--control-radius); background: #0003; color: var(--muted); font-size: 0.75rem; }
	.result-stats b { display: block; color: var(--ink); font-size: 1rem; }
	.result-actions { display: flex; justify-content: flex-end; flex-wrap: wrap; gap: var(--ui-2); }
	@media (max-width: 720px) {
		.new,
		.ghost {
			min-height: 44px;
			min-width: 44px;
		}
		.new {
			padding: 0.38rem 0.65rem;
			font-size: 0.78rem;
		}
		.result-stats {
			grid-template-columns: 1fr;
		}
	}
</style>
