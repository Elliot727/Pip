<script lang="ts">
	import { onMount } from 'svelte';
	import { fetchBots, type Difficulty } from '$lib/api';
	import { BOTS, formatBotRating, mergeBotRatings, type BotOption } from '$lib/bots';

	type Props = {
		value: Difficulty;
		onChange: (id: Difficulty) => void;
		disabled?: boolean;
	};

	let { value, onChange, disabled = false }: Props = $props();
	let open = $state(false);
	let triggerEl: HTMLButtonElement | undefined = $state();
	let menuStyle = $state('');
	let tab = $state(3);
	let previewId = $state<Difficulty | null>(null);
	let live = $state(null as Awaited<ReturnType<typeof fetchBots>> | null);

	const ladder = $derived(mergeBotRatings(BOTS, live));

	const TIER_TAB: Record<number, string> = {
		1: 'Base',
		2: 'Mid',
		3: 'Strong',
		4: 'Adv',
		5: 'Expert',
		6: 'Elite'
	};

	const current = $derived(ladder.find((b) => b.id === value) ?? ladder[7]);
	const preview = $derived(ladder.find((b) => b.id === previewId) ?? current);

	const tierTabs = $derived.by(() => {
		const seen = new Set<number>();
		const out: { tier: number; label: string; title: string }[] = [];
		for (const b of ladder) {
			if (seen.has(b.tier)) continue;
			seen.add(b.tier);
			out.push({ tier: b.tier, label: TIER_TAB[b.tier] ?? `T${b.tier}`, title: b.tierLabel });
		}
		return out;
	});

	const visible = $derived(ladder.filter((b) => b.tier === tab));

	async function loadRatings() {
		try {
			const rows = await fetchBots();
			if (Array.isArray(rows)) live = rows;
		} catch {
			/* keep last live data, or static labels */
		}
	}

	onMount(() => {
		void loadRatings();
	});

	$effect(() => {
		if (!open) {
			tab = current.tier;
			return;
		}
		void loadRatings();
	});

	function pick(id: Difficulty) {
		onChange(id);
		open = false;
		previewId = null;
	}

	function placeMenu() {
		if (!triggerEl) return;
		const r = triggerEl.getBoundingClientRect();
		const vw = window.innerWidth;
		const vh = window.innerHeight;
		const pad = 8;
		const mobile = vw <= 720;
		const top = Math.round(r.bottom + 6);
		const spaceBelow = vh - top - pad;
		const maxH = Math.max(200, Math.floor(spaceBelow));
		const menuW = mobile ? Math.min(vw - pad * 2, 340) : 328;
		let left = r.left;
		if (left + menuW > vw - pad) left = Math.max(pad, vw - pad - menuW);
		if (left < pad) left = pad;
		menuStyle = `top:${top}px;left:${Math.round(left)}px;right:auto;width:${menuW}px;max-height:${maxH}px;`;
	}

	function toggle() {
		if (disabled) return;
		open = !open;
		if (open) {
			tab = current.tier;
			previewId = current.id;
			requestAnimationFrame(placeMenu);
		} else {
			previewId = null;
		}
	}

	function onKey(e: KeyboardEvent) {
		if (!open) return;
		if (e.key === 'Escape') {
			open = false;
			previewId = null;
			return;
		}
		if (e.key === 'ArrowLeft' || e.key === 'ArrowRight') {
			e.preventDefault();
			const i = tierTabs.findIndex((t) => t.tier === tab);
			const next = e.key === 'ArrowRight' ? i + 1 : i - 1;
			if (next >= 0 && next < tierTabs.length) setTab(tierTabs[next].tier);
			return;
		}
		if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
			e.preventDefault();
			if (!visible.length) return;
			const i = Math.max(0, visible.findIndex((b) => b.id === previewId));
			const next = e.key === 'ArrowDown' ? Math.min(visible.length - 1, i + 1) : Math.max(0, i - 1);
			previewId = visible[next].id;
			return;
		}
		if (e.key === 'Enter' && previewId) {
			e.preventDefault();
			pick(previewId);
		}
	}

	function setTab(tier: number) {
		tab = tier;
		if (current.tier === tier) previewId = current.id;
		else previewId = ladder.find((b) => b.tier === tier)?.id ?? previewId;
	}

	function rankOf(b: BotOption) {
		return b.pips;
	}
</script>

<svelte:window onkeydown={onKey} onresize={() => open && placeMenu()} />

<div class="picker">
	<button
		type="button"
		class="trigger"
		class:disabled
		bind:this={triggerEl}
		aria-haspopup="listbox"
		aria-expanded={open}
		onclick={toggle}
		title="{current.name} — {current.elo != null && current.rd != null ? formatBotRating(current.elo, current.rd) : current.ply}"
		disabled={disabled}
	>
		<span class="rank" style:--c={current.color}>{rankOf(current)}</span>
		<span class="label">
			<span class="name">{current.name}</span>
			<span class="ply" class:has-elo={current.elo != null}>
				{#if current.elo != null && current.rd != null}
					{current.elo}<span class="rd">±{current.rd}</span>
				{:else}
					{current.ply}
				{/if}
			</span>
		</span>
		<span class="chev" class:up={open}>▾</span>
	</button>
</div>

{#if open}
	<button
		type="button"
		class="backdrop"
		aria-label="Close bot menu"
		onclick={() => {
			open = false;
			previewId = null;
		}}
	></button>
	<div class="menu" style={menuStyle}>
		<div class="tabs" role="tablist" aria-label="Strength tier">
			{#each tierTabs as t}
				<button
					type="button"
					class="tab"
					class:on={t.tier === tab}
					role="tab"
					aria-selected={t.tier === tab}
					title={t.title}
					onclick={() => setTab(t.tier)}
				>
					{t.label}
				</button>
			{/each}
		</div>

		<ul class="list" role="listbox" aria-label={tierTabs.find((t) => t.tier === tab)?.title ?? 'Bots'}>
			{#each visible as b}
				<li>
					<button
						type="button"
						class="opt"
						class:active={b.id === value}
						class:focus={b.id === previewId}
						role="option"
						aria-selected={b.id === value}
						title={b.elo != null && b.rd != null ? formatBotRating(b.elo, b.rd) : b.ply}
						onmouseenter={() => (previewId = b.id)}
						onclick={() => pick(b.id)}
					>
						<span class="rank sm" style:--c={b.color}>{rankOf(b)}</span>
						<span class="opt-name">{b.name}</span>
						{#if b.elo != null && b.rd != null}
							<span class="elo">{b.elo}<span class="rd">±{b.rd}</span></span>
						{:else}
							<span class="ply-tag">{b.ply}</span>
						{/if}
						{#if b.id === value}<span class="check">✓</span>{/if}
					</button>
				</li>
			{/each}
		</ul>

		<p class="blurb">{preview.blurb}</p>
	</div>
{/if}

<style>
	.picker {
		position: relative;
		flex-shrink: 0;
	}
	.trigger {
		display: inline-flex;
		align-items: center;
		gap: 0.45rem;
		min-height: var(--control-h, 2.125rem);
		padding: 0.28rem 0.55rem 0.28rem 0.32rem;
		border-radius: var(--control-radius, 0.5625rem);
		border: 1px solid color-mix(in srgb, var(--chrome-border, #3d2e22) 100%, transparent);
		background: color-mix(in srgb, var(--chrome-1, #16110d) 90%, #000);
		color: var(--ink, #f3ebe0);
		cursor: pointer;
		font-family: inherit;
		font-size: 0.8125rem;
		font-weight: 600;
		line-height: 1.15;
		white-space: nowrap;
	}
	.trigger:hover:not(:disabled) {
		border-color: var(--accent, #e8c57a);
		background: color-mix(in srgb, var(--accent, #e8c57a) 8%, var(--chrome-1, #16110d));
	}
	.trigger:focus-visible {
		outline: 2px solid var(--accent, #e8c57a);
		outline-offset: 2px;
	}
	.trigger:disabled,
	.trigger.disabled {
		opacity: 0.55;
		cursor: not-allowed;
	}
	.rank {
		width: 1.4rem;
		height: 1.4rem;
		border-radius: 5px;
		display: grid;
		place-items: center;
		flex-shrink: 0;
		background: var(--c, var(--accent));
		color: #fff;
		font-size: 0.68rem;
		font-weight: 800;
		letter-spacing: -0.02em;
		text-shadow: 0 1px 1px #0008;
		box-shadow: inset 0 1px 0 #fff3, 0 0 0 1px #0004;
	}
	.rank.sm {
		width: 1.25rem;
		height: 1.25rem;
		font-size: 0.62rem;
		border-radius: 4px;
	}
	.label {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 0.02rem;
		line-height: 1.15;
		min-width: 0;
	}
	.name {
		font-weight: 700;
	}
	.ply {
		font-size: 0.62rem;
		font-weight: 600;
		color: var(--muted, #a89888);
		letter-spacing: 0.02em;
	}
	.chev {
		font-size: 0.65rem;
		opacity: 0.7;
		transition: transform 0.15s ease;
		flex-shrink: 0;
		align-self: center;
		margin-left: 0.1rem;
	}
	.chev.up {
		transform: rotate(180deg);
	}
	.backdrop {
		position: fixed;
		inset: 0;
		z-index: 20000;
		border: none;
		padding: 0;
		margin: 0;
		background: transparent;
		cursor: default;
	}
	.menu {
		position: fixed;
		z-index: 20001;
		display: flex;
		flex-direction: column;
		margin: 0;
		padding: 0.4rem;
		background: var(--chrome-0, #241810);
		border: 1px solid var(--chrome-border, #3d2e22);
		border-radius: 12px;
		box-shadow: 0 16px 40px #000c;
		font-family: inherit;
		overflow: hidden;
	}
	.tabs {
		display: flex;
		gap: 2px;
		padding: 2px;
		margin-bottom: 0.3rem;
		border-radius: 8px;
		background: #0005;
		overflow-x: auto;
		scrollbar-width: none;
	}
	.tabs::-webkit-scrollbar {
		display: none;
	}
	.tab {
		flex: 1 1 auto;
		min-width: 0;
		padding: 0.32rem 0.2rem;
		border: none;
		border-radius: 6px;
		background: transparent;
		color: var(--muted, #a89888);
		cursor: pointer;
		font-family: inherit;
		font-size: 0.6rem;
		font-weight: 800;
		letter-spacing: 0.03em;
		text-transform: uppercase;
		line-height: 1.1;
		white-space: nowrap;
	}
	.tab:hover {
		color: var(--ink, #f3ebe0);
		background: color-mix(in srgb, var(--accent, #e8c57a) 10%, transparent);
	}
	.tab.on {
		color: var(--ink, #f3ebe0);
		background: color-mix(in srgb, var(--accent, #e8c57a) 22%, transparent);
	}
	.list {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.opt {
		display: flex;
		align-items: center;
		gap: 0.45rem;
		width: 100%;
		padding: 0.38rem 0.4rem;
		border: none;
		border-radius: 8px;
		background: transparent;
		color: var(--ink, #f3ebe0);
		cursor: pointer;
		font-family: inherit;
		font-size: 0.8rem;
		text-align: left;
	}
	.opt:hover,
	.opt.focus {
		background: color-mix(in srgb, var(--accent, #e8c57a) 14%, transparent);
	}
	.opt.active {
		background: color-mix(in srgb, var(--accent, #e8c57a) 22%, transparent);
	}
	.opt-name {
		flex: 1;
		font-weight: 700;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.ply-tag,
	.elo {
		flex-shrink: 0;
		font-size: 0.62rem;
		font-weight: 700;
		color: var(--ui-from, var(--accent));
		letter-spacing: 0.01em;
		max-width: 8.5rem;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.elo {
		font-weight: 800;
		font-variant-numeric: tabular-nums;
	}
	.rd {
		font-weight: 600;
		opacity: 0.65;
		margin-left: 0.12rem;
	}
	.check {
		color: var(--accent, #e8c57a);
		font-size: 0.8rem;
		flex-shrink: 0;
	}
	.blurb {
		margin: 0.3rem 0.15rem 0;
		padding: 0.4rem 0.45rem 0.15rem;
		border-top: 1px solid color-mix(in srgb, var(--chrome-border, #3d2e22) 80%, transparent);
		font-size: 0.7rem;
		font-weight: 500;
		color: var(--muted, #a89888);
		line-height: 1.35;
		min-height: 2.5rem;
	}

	@media (max-width: 720px) {
		.trigger {
			min-height: 44px;
			padding: 0.2rem 0.4rem 0.2rem 0.25rem;
			gap: 0.35rem;
			max-width: min(42vw, 8.5rem);
		}
		.trigger .ply {
			display: none;
		}
		.trigger .ply.has-elo {
			display: block;
		}
		.trigger .name {
			overflow: hidden;
			text-overflow: ellipsis;
			max-width: 7.2rem;
		}
		.trigger .label {
			min-width: 0;
			overflow: hidden;
		}
		.ply-tag {
			display: none;
		}
	}
</style>
