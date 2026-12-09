<script lang="ts">
	import EquityGraph from '$lib/components/EquityGraph.svelte';
	import { formatEquity } from '$lib/boardLogic';
	import type { EquitySeries, ReplayFrame } from '$lib/replay';

	type Props = {
		scrub: number;
		maxStep: number;
		statusLine: string;
		frame: ReplayFrame;
		shownEq: number | undefined;
		series: EquitySeries;
		frameCount: number;
		animating: boolean;
		playing: boolean;
		onGoTo: (target: number, animate: boolean) => void;
		onScrubInput: (e: Event) => void;
		onTogglePlay: () => void;
	};

	let {
		scrub,
		maxStep,
		statusLine,
		frame,
		shownEq,
		series,
		frameCount,
		animating,
		playing,
		onGoTo,
		onScrubInput,
		onTogglePlay
	}: Props = $props();
</script>

<footer class="scrub-bar">
	<div class="scrub-meta">
		<span class="step">Step {scrub} / {maxStep}</span>
		<span class="frame-lab">{statusLine || frame.label}</span>
		{#if shownEq != null}
			<span
				class="eq"
				class:up={shownEq > 0.02}
				class:down={shownEq < -0.02}
				title="White cubeless money equity after this step"
			>
				eq {formatEquity(shownEq)}
			</span>
		{/if}
		{#if frame.delta != null}
			<span class="eq">Δ {frame.delta.toFixed(3)}</span>
		{/if}
	</div>
	{#if series.hasData && frameCount > 1}
		<EquityGraph
			{series}
			current={scrub}
			disabled={animating}
			onJump={(i) => onGoTo(i, false)}
		/>
	{/if}
	<input
		class="slider"
		type="range"
		min="0"
		max={maxStep}
		value={scrub}
		oninput={onScrubInput}
		disabled={animating}
		aria-label="Replay step"
	/>
	<div class="controls">
		<button type="button" class="ctl" aria-label="First step" onclick={() => onGoTo(0, false)} disabled={animating}
			>⏮</button
		>
		<button
			type="button"
			class="ctl"
			aria-label="Previous step"
			onclick={() => onGoTo(scrub - 1, true)}
			disabled={animating || scrub <= 0}>◀</button
		>
		<button type="button" class="ctl play" aria-label={playing ? 'Pause replay' : 'Play replay'} onclick={onTogglePlay}>
			{playing ? '⏸' : '▶'}
		</button>
		<button
			type="button"
			class="ctl"
			aria-label="Next step"
			onclick={() => onGoTo(scrub + 1, true)}
			disabled={animating || scrub >= maxStep}>▶</button
		>
		<button
			type="button"
			class="ctl"
			aria-label="Last step"
			onclick={() => onGoTo(maxStep, false)}
			disabled={animating}>⏭</button
		>
	</div>
</footer>

<style>
	.scrub-bar {
		display: flex;
		flex-direction: column;
		gap: var(--ui-2, 0.5rem);
		padding: var(--ui-2, 0.5rem) var(--ui-4, 1rem) var(--ui-3, 0.75rem);
		background: linear-gradient(0deg, var(--chrome-0), var(--chrome-1));
		border-top: 1px solid var(--chrome-border);
	}
	.scrub-meta {
		display: flex;
		align-items: baseline;
		gap: 0.75rem 1.25rem;
		flex-wrap: wrap;
		font-size: 0.8rem;
	}
	.step {
		font-weight: 700;
		color: var(--muted);
		font-variant-numeric: tabular-nums;
	}
	.frame-lab {
		font-weight: 600;
		flex: 1;
		min-width: 12rem;
	}
	.eq {
		color: var(--ui-from, var(--accent));
		font-weight: 700;
		font-variant-numeric: tabular-nums;
	}
	.eq.up {
		color: var(--ui-to, #7dcea0);
	}
	.eq.down {
		color: #e07070;
	}
	.slider {
		width: 100%;
		accent-color: var(--accent, #e8c57a);
		cursor: pointer;
	}
	.controls {
		display: flex;
		justify-content: center;
		gap: var(--ui-2, 0.5rem);
	}
	.ctl {
		min-width: 2.6rem;
		padding: var(--ui-2, 0.5rem) var(--ui-3, 0.75rem);
		border-radius: var(--control-radius, 0.5625rem);
		border: 1px solid var(--chrome-border, #3d2e22);
		background: var(--chrome-1, #100c0a);
		color: var(--ink, #eee);
		cursor: pointer;
		font-size: 0.95rem;
	}
	.ctl:hover:not(:disabled) {
		border-color: var(--accent, #e8c57a);
	}
	.ctl:disabled {
		opacity: 0.4;
		cursor: not-allowed;
	}
	.ctl.play {
		min-width: 3.2rem;
		background: color-mix(in srgb, var(--btn, #2a7a58) 85%, #000);
		font-weight: 700;
	}
	@media (max-width: 800px) {
		.ctl {
			min-height: 44px;
			min-width: 44px;
		}
		.ctl.play {
			min-width: 3.2rem;
		}
		.slider {
			min-height: 44px;
		}
		.scrub-bar {
			padding: var(--ui-2, 0.5rem) var(--ui-3, 0.75rem) max(var(--ui-3, 0.75rem), env(safe-area-inset-bottom));
		}
		.frame-lab {
			min-width: 0;
		}
	}
</style>
