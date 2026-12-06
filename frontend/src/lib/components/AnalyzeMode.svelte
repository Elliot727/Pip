<script lang="ts">
	import type { AnalyzeKind } from '$lib/analyze';

	type Props = {
		value: AnalyzeKind;
		onChange: (id: AnalyzeKind) => void;
		disabled?: boolean;
	};

	let { value, onChange, disabled = false }: Props = $props();
</script>

<div class="picker" role="group" aria-label="Analyze mode">
	<button
		type="button"
		class="opt"
		class:on={value === 'checkers'}
		disabled={disabled}
		aria-pressed={value === 'checkers'}
		title="Rank checker plays"
		onclick={() => onChange('checkers')}
	>
		Checkers
	</button>
	<button
		type="button"
		class="opt"
		class:on={value === 'cube'}
		disabled={disabled}
		aria-pressed={value === 'cube'}
		title="Price the cube before the roll"
		onclick={() => onChange('cube')}
	>
		Cube
	</button>
</div>

<style>
	.picker {
		display: inline-flex;
		align-items: stretch;
		flex-shrink: 1;
		gap: 2px;
		min-height: var(--control-h, 2.125rem);
		max-width: 100%;
		padding: 2px;
		border-radius: var(--control-radius, 0.5625rem);
		border: 1px solid color-mix(in srgb, var(--chrome-border, #3d2e22) 100%, transparent);
		background: color-mix(in srgb, var(--chrome-1, #16110d) 90%, #000);
	}
	.opt {
		min-width: 3.4rem;
		padding: 0.28rem 0.55rem;
		border: none;
		border-radius: 6px;
		background: transparent;
		color: var(--muted, #a89888);
		cursor: pointer;
		font-family: inherit;
		font-size: 0.72rem;
		font-weight: 800;
		letter-spacing: 0.03em;
		text-transform: uppercase;
		line-height: 1.15;
	}
	.opt:hover:not(:disabled) {
		color: var(--ink, #f3ebe0);
		background: color-mix(in srgb, var(--accent, #e8c57a) 10%, transparent);
	}
	.opt.on {
		color: var(--ink, #f3ebe0);
		background: color-mix(in srgb, var(--accent, #e8c57a) 22%, transparent);
	}
	.opt:focus-visible {
		outline: 2px solid var(--accent, #e8c57a);
		outline-offset: 1px;
	}
	.opt:disabled {
		opacity: 0.55;
		cursor: not-allowed;
	}

	@media (max-width: 720px) {
		.opt {
			min-width: 0;
			padding: 0.2rem 0.4rem;
			font-size: 0.62rem;
		}
	}
</style>
