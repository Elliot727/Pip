<script lang="ts">
	export type MatchLength = 0 | 7;

	const FORMATS: {
		id: MatchLength;
		label: string;
		hint: string;
		hintId: string;
	}[] = [
		{
			id: 0,
			label: 'Money',
			hint: 'One standalone game with no target score. The cube is on; gammons count double and backgammons triple.',
			hintId: 'pip-fmt-money-hint'
		},
		{
			id: 7,
			label: '7-pt',
			hint: 'A match played until one player reaches 7 points. The score affects cube play, and the Crawford rule applies.',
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

<div class="format">
	<div class="picker" role="group" aria-label="Game type">
		{#each FORMATS as opt (opt.id)}
			<button
				type="button"
				class="opt"
				class:on={value === opt.id}
				disabled={disabled}
				aria-pressed={value === opt.id}
				aria-describedby={opt.hintId}
				title="{opt.label}: {opt.hint}"
				onclick={() => onChange(opt.id)}
			>
				{opt.label}
			</button>
		{/each}
	</div>
	<p class="rules">
		{#each FORMATS as opt, i (opt.id)}
			<span id={opt.hintId} class="rule" class:on={value === opt.id}
				>{#if i > 0}<span class="sep" aria-hidden="true">·</span>{/if}<strong>{opt.label}</strong>
				{opt.hint}</span
			>
		{/each}
	</p>
</div>

<style>
	/* display: contents lets the rules line drop onto its own row of the setup flex. */
	.format {
		display: contents;
	}
	.picker {
		display: inline-flex;
		flex-wrap: nowrap;
		align-items: stretch;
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
		flex: 1 0 auto;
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
	.rules {
		order: 10;
		flex: 1 0 100%;
		margin: 0;
		padding: 0 0.1rem;
		font-size: 0.66rem;
		font-weight: 500;
		line-height: 1.35;
		color: var(--muted, #a89888);
		text-align: right;
	}
	.rule strong {
		font-weight: 700;
	}
	.rule.on strong {
		color: var(--ink, #f3ebe0);
	}
	.sep {
		margin: 0 0.3rem;
		opacity: 0.7;
	}
</style>
