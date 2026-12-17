<script lang="ts">
	import AnalyzeMode from '$lib/components/AnalyzeMode.svelte';
	import { parseDiceSeed } from '$lib/api';
	import { describeXgidFields, diceFromXgid, type AnalyzeKind } from '$lib/analyze';

	type Props = {
		variant: 'analyze' | 'live';
		xgid: string;
		kind?: AnalyzeKind;
		busy?: boolean;
		d1?: number;
		d2?: number;
		onKindChange?: (kind: AnalyzeKind) => void;
		onDieChange?: (index: 0 | 1, face: number) => void;
		onPaste?: (text: string) => void;
		onLoad: () => void;
		seed?: string;
		message?: string | null;
		loading?: boolean;
		animating?: boolean;
		hasGame?: boolean;
		onCopy?: () => void;
		onPlaySeed?: () => void;
		onClose?: () => void;
	};

	let {
		variant,
		xgid = $bindable(),
		kind = 'checkers',
		busy = false,
		d1 = 3,
		d2 = 1,
		onKindChange,
		onDieChange,
		onPaste,
		onLoad,
		seed = $bindable(''),
		message = null,
		loading = false,
		animating = false,
		hasGame = false,
		onCopy,
		onPlaySeed,
		onClose
	}: Props = $props();

	let pasteNote = $state(null as string | null);

	function dieFace(e: Event): number {
		return Number((e.currentTarget as HTMLSelectElement).value);
	}

	function handlePaste(text: string) {
		onPaste?.(text);
		if (variant !== 'live') return;
		const fields = describeXgidFields(text);
		if (fields.message) {
			pasteNote = fields.message;
			return;
		}
		const dice = diceFromXgid(text);
		pasteNote = dice ? `Dice ${dice[0]}–${dice[1]}` : null;
	}

	const liveNote = $derived(pasteNote ?? message);
</script>

{#if variant === 'analyze'}
	<div class="xgid-bar">
		<input
			class="xgid-in"
			type="text"
			placeholder="Paste XGID=… here"
			bind:value={xgid}
			spellcheck="false"
			onpaste={(e) => handlePaste(e.clipboardData?.getData('text') ?? '')}
		/>
		<AnalyzeMode value={kind} onChange={(id) => onKindChange?.(id)} disabled={busy} />
		{#if kind !== 'cube'}
			<span>Dice</span>
			<select
				class="speed"
				aria-label="First die"
				value={String(d1)}
				onchange={(e) => onDieChange?.(0, dieFace(e))}
			>
				{#each [1, 2, 3, 4, 5, 6] as face}
					<option value={String(face)}>{face}</option>
				{/each}
			</select>
			<select
				class="speed"
				aria-label="Second die"
				value={String(d2)}
				onchange={(e) => onDieChange?.(1, dieFace(e))}
			>
				{#each [1, 2, 3, 4, 5, 6] as face}
					<option value={String(face)}>{face}</option>
				{/each}
			</select>
		{/if}
		<button
			type="button"
			class="ghost"
			onclick={() => onLoad()}
			disabled={busy || !xgid.trim()}
		>Load</button>
	</div>
{:else}
	<div class="xgid-bar">
		<input
			class="xgid-in"
			type="text"
			placeholder="Paste XGID=… here"
			bind:value={xgid}
			spellcheck="false"
			onpaste={(e) => handlePaste(e.clipboardData?.getData('text') ?? '')}
		/>
		<button type="button" class="ghost" onclick={() => onLoad()} disabled={loading || !xgid.trim()}
			>Load</button
		>
		<button
			type="button"
			class="ghost"
			onclick={() => {
				pasteNote = null;
				onCopy?.();
			}}
			disabled={!hasGame}>Copy</button
		>
		<input
			class="xgid-in"
			type="text"
			inputmode="numeric"
			placeholder="Seed"
			aria-label="Dice seed"
			bind:value={seed}
			spellcheck="false"
		/>
		<button
			type="button"
			class="ghost"
			aria-label="Play seed"
			onclick={() => onPlaySeed?.()}
			disabled={loading || animating || parseDiceSeed(seed) == null}
			>Play seed</button
		>
		<button type="button" class="ghost" onclick={() => onClose?.()}>Close</button>
		{#if liveNote}
			<span class="xgid-msg">{liveNote}</span>
		{/if}
	</div>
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
	.xgid-bar {
		display: flex;
		align-items: center;
		gap: var(--ui-2);
		padding: var(--ui-2) var(--ui-4);
		background: var(--chrome-1, #100c0a);
		border-bottom: 1px solid var(--chrome-border, #3d2e22);
		flex-wrap: wrap;
	}
	.xgid-in {
		flex: 1;
		min-width: 12rem;
		background: #0006;
		border: 1px solid var(--chrome-border, #3d2e22);
		border-radius: var(--control-radius);
		color: var(--ink, #f3ebe0);
		padding: var(--ui-2) var(--ui-3);
		font-family: ui-monospace, monospace;
		font-size: 0.75rem;
	}
	.xgid-msg {
		font-size: 0.75rem;
		color: var(--ui-to, #7dcea0);
		font-weight: 600;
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
	@media (max-width: 720px) {
		.ghost,
		.speed {
			min-height: 44px;
			min-width: 44px;
		}
		.xgid-bar {
			padding: 0.35rem 0.55rem;
			flex-wrap: wrap;
		}
		.xgid-in {
			min-width: 0;
			flex: 1 1 100%;
			font-size: 0.7rem;
			min-height: 44px;
		}
	}
</style>
