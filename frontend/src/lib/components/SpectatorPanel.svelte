<script lang="ts">
	import type { SpectatorMatch } from '$lib/api';

	type Props = {
		spectator: SpectatorMatch | null;
		spectatorIndex: number;
		spectatorPlaying: boolean;
		spectatorSpeed: number;
		onStep: (delta: number) => void;
		onExit: () => void;
	};

	let {
		spectator,
		spectatorIndex,
		spectatorPlaying = $bindable(),
		spectatorSpeed = $bindable(),
		onStep,
		onExit
	}: Props = $props();

	const spectatorFrame = $derived(spectator?.frames[spectatorIndex] ?? null);
</script>

<div class="brand">
	<span class="logo">PIP</span>
	<span class="mode">Spectator</span>
</div>

<div class="hud">
	{#if spectator}
		<div class="hud-card quiet">
			<strong>{spectator.whiteName} vs {spectator.blackName}</strong>
			<span>Turn {spectatorIndex + 1}/{spectator.frames.length} · {spectatorFrame?.pipWhite}–{spectatorFrame?.pipBlack} · {spectator.matchLength && spectator.matchLength > 0 ? `${spectator.matchLength}-pt` : 'Money'}</span>
		</div>
	{/if}
</div>

<div class="actions">
	<button type="button" class="ghost" aria-label="Previous turn" onclick={() => onStep(-1)}>‹</button>
	<button type="button" class="ghost" aria-label={spectatorPlaying ? 'Pause replay' : 'Play replay'} onclick={() => spectatorPlaying = !spectatorPlaying}>{spectatorPlaying ? 'Pause' : 'Play'}</button>
	<button type="button" class="ghost" aria-label="Next turn" onclick={() => onStep(1)}>›</button>
	<select class="speed" bind:value={spectatorSpeed} aria-label="Playback speed"><option value={1200}>0.5×</option><option value={700}>1×</option><option value={320}>2×</option><option value={120}>4×</option></select>
	<button type="button" class="new" aria-label="Exit spectator" onclick={onExit}>Exit</button>
</div>

<style>
	.brand {
		grid-area: brand;
		display: flex;
		align-items: center;
		gap: 0.7rem;
		min-width: 0;
		justify-self: start;
	}
	.logo {
		font-weight: 900;
		font-size: 1.2rem;
		letter-spacing: 0.18em;
		color: var(--accent);
		line-height: 1;
	}
	.mode {
		font-size: 0.78rem;
		font-weight: 650;
		color: var(--muted);
		white-space: nowrap;
	}
	.hud {
		grid-area: hud;
		justify-self: center;
		min-width: 0;
	}
	.hud-card {
		display: flex;
		align-items: center;
		gap: 1.15rem;
		padding: 0.42rem 1rem;
		border-radius: 999px;
		border: 1px solid color-mix(in srgb, var(--chrome-border) 85%, transparent);
		background: color-mix(in srgb, var(--chrome-1) 55%, #000);
		box-shadow: inset 0 1px 0 #fff1;
		white-space: nowrap;
	}
	.hud-card.quiet {
		gap: 0.85rem;
		color: var(--muted);
		font-size: 0.82rem;
	}
	.hud-card.quiet strong {
		color: var(--ink);
		font-weight: 750;
	}
	.actions {
		grid-area: tools;
		display: flex;
		flex-wrap: nowrap;
		gap: var(--ui-2);
		align-items: center;
		justify-self: end;
		justify-content: flex-end;
		min-width: 0;
		max-width: 100%;
	}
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
	.speed {
		min-height: var(--control-h);
		min-width: 0;
		max-width: 100%;
		border: 1px solid var(--chrome-border);
		border-radius: var(--control-radius);
		background: var(--chrome-1);
		color: var(--ink);
		padding: 0 var(--ui-2);
		font-family: inherit;
		font-size: 0.8125rem;
		font-weight: 650;
	}
	@media (min-width: 1800px) {
		.logo {
			font-size: 1.28rem;
		}
	}
	@media (max-width: 1280px) {
		.hud-card {
			gap: 0.75rem;
			padding: 0.32rem 0.75rem;
		}
	}
	@media (max-width: 720px) {
		.brand {
			flex: 0 1 auto;
			min-width: 0;
			gap: 0.35rem;
		}
		.logo {
			font-size: 1.05rem;
		}
		.hud {
			justify-self: stretch;
			width: 100%;
		}
		.hud-card {
			width: 100%;
			max-width: 100%;
			justify-content: space-between;
			border-radius: 10px;
			padding: 0.18rem 0.55rem;
			gap: 0.45rem;
			overflow: hidden;
		}
		.hud-card.quiet {
			gap: 0.35rem;
			font-size: 0.72rem;
		}
		.hud-card.quiet span {
			overflow: hidden;
			text-overflow: ellipsis;
		}
		.actions {
			flex-wrap: nowrap;
			justify-content: flex-end;
			gap: 0.35rem;
			min-width: 0;
		}
		.new,
		.ghost,
		.speed {
			min-height: 44px;
			min-width: 44px;
		}
		.new {
			padding: 0.38rem 0.65rem;
			font-size: 0.78rem;
		}
	}
	@media (min-width: 721px) and (max-height: 820px) {
		.hud-card { padding: 0.28rem 0.8rem; }
	}
</style>
