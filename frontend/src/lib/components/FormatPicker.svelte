<script lang="ts">
	export type MatchLength = 0 | 7;

	const FORMATS: {
		id: MatchLength;
		label: string;
		hint: string;
	}[] = [
		{
			id: 0,
			label: 'Money',
			hint: 'One standalone game with no target score. The cube is on; gammons count double and backgammons triple.'
		},
		{
			id: 7,
			label: '7-pt',
			hint: 'A match played until one player reaches 7 points. The score affects cube play, and the Crawford rule applies.'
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
			title="{opt.label}: {opt.hint}"
			onclick={() => onChange(opt.id)}
		>
			{opt.label}
		</button>
	{/each}
</div>

<style>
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
</style>
