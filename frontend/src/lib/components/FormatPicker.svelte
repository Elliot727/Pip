<script lang="ts">
	export type MatchLength = 0 | 7;

	const FORMATS: {
		id: MatchLength;
		label: string;
		title: string;
		hintId: string;
	}[] = [
		{
			id: 0,
			label: 'Money',
			title: 'Standalone game. No target score. Cube active. Gammons 2×, backgammons 3×.',
			hintId: 'pip-fmt-money-hint'
		},
		{
			id: 7,
			label: '7-pt',
			title: 'Match to 7. Score affects cube. Crawford applies.',
			hintId: 'pip-fmt-match-hint'
		}
	];

	type Props = {
		value: number;
		onChange: (id: MatchLength) => void;
		disabled?: boolean;
	};

	let { value, onChange, disabled = false }: Props = $props();
</script>

<div class="picker" role="group" aria-label="Game type">
	{#each FORMATS as opt (opt.id)}
		<button
			type="button"
			class="opt"
			class:on={value === opt.id}
			disabled={disabled}
			aria-pressed={value === opt.id}
			aria-describedby={opt.hintId}
			title={opt.title}
			onclick={() => onChange(opt.id)}
		>
			{opt.label}
		</button>
		<span id={opt.hintId} class="sr-only">{opt.title}</span>
	{/each}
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
		position: relative;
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
	.sr-only {
		position: absolute;
		width: 1px;
		height: 1px;
		padding: 0;
		margin: -1px;
		overflow: hidden;
		clip: rect(0, 0, 0, 0);
		white-space: nowrap;
		border: 0;
	}

	@media (max-width: 720px) {
		.opt {
			min-width: 0;
			padding: 0.2rem 0.4rem;
			font-size: 0.62rem;
		}
	}
</style>
