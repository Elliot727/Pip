<script lang="ts">
	import { THEMES, type ThemeId } from '$lib/themes';

	type Props = {
		value: ThemeId;
		onChange: (id: ThemeId) => void;
	};

	let { value, onChange }: Props = $props();
	let open = $state(false);
	let triggerEl: HTMLButtonElement | undefined = $state();
	let menuStyle = $state('');

	const currentName = $derived(THEMES.find((t) => t.id === value)?.name ?? 'Theme');

	function pick(id: ThemeId) {
		onChange(id);
		open = false;
	}

	function placeMenu() {
		if (!triggerEl) return;
		const r = triggerEl.getBoundingClientRect();
		const vw = window.innerWidth;
		const vh = window.innerHeight;
		const pad = 8;
		// Always directly under the theme button
		const top = Math.round(r.bottom + 6);
		const spaceBelow = vh - top - pad;
		const maxH = Math.max(140, Math.floor(spaceBelow));
		const menuW = Math.min(vw - pad * 2, 240);
		let left = r.left;
		if (left + menuW > vw - pad) left = Math.max(pad, vw - pad - menuW);
		if (left < pad) left = pad;
		const scroll = maxH ? `max-height:${maxH}px;overflow-y:auto;` : '';
		menuStyle = `top:${top}px;left:${Math.round(left)}px;right:auto;width:${menuW}px;${scroll}`;
	}

	function toggle() {
		open = !open;
		if (open) requestAnimationFrame(placeMenu);
	}

	function onKey(e: KeyboardEvent) {
		if (e.key === 'Escape') open = false;
	}
</script>

<svelte:window onkeydown={onKey} />

<div class="picker">
	<button
		type="button"
		class="trigger"
		bind:this={triggerEl}
		aria-haspopup="listbox"
		aria-expanded={open}
		onclick={toggle}
		title={currentName}
	>
		<span class="swatch-row">
			{#each THEMES.find((t) => t.id === value)?.swatches ?? [] as c}
				<span class="dot" style:background={c}></span>
			{/each}
		</span>
		<span class="label">{currentName}</span>
		<span class="chev" class:up={open}>▾</span>
	</button>
</div>

{#if open}
	<button type="button" class="backdrop" aria-label="Close theme menu" onclick={() => (open = false)}
	></button>
	<div class="menu" style={menuStyle}>
		<p id="theme-picker-caption" class="caption">Board colours, not bot personality.</p>
		<ul class="list" role="listbox" aria-label="Themes" aria-describedby="theme-picker-caption">
			{#each THEMES as t}
				<li>
					<button
						type="button"
						class="opt"
						class:active={t.id === value}
						role="option"
						aria-selected={t.id === value}
						onclick={() => pick(t.id)}
					>
						<span class="swatch-row">
							{#each t.swatches as c}
								<span class="dot" style:background={c}></span>
							{/each}
						</span>
						<span class="name">{t.name}</span>
						{#if t.id === value}<span class="check">✓</span>{/if}
					</button>
				</li>
			{/each}
		</ul>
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
		gap: 0.5rem;
		min-height: var(--control-h, 2.125rem);
		padding: var(--ui-2, 0.5rem) var(--ui-3, 0.75rem);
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
	.trigger:hover {
		border-color: var(--accent, #e8c57a);
		background: color-mix(in srgb, var(--accent, #e8c57a) 8%, var(--chrome-1, #16110d));
	}
	.trigger:focus-visible { outline: 2px solid var(--accent, #e8c57a); outline-offset: 2px; }
	.swatch-row {
		display: flex;
		gap: 3px;
		flex-shrink: 0;
	}
	.dot {
		width: 11px;
		height: 11px;
		border-radius: 50%;
		border: 1px solid #0006;
		box-shadow: inset 0 1px 0 #fff3;
		flex-shrink: 0;
	}
	.label {
		overflow: visible;
		white-space: nowrap;
		flex-shrink: 0;
	}
	.chev {
		font-size: 0.65rem;
		opacity: 0.7;
		transition: transform 0.15s ease;
		flex-shrink: 0;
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
		padding: var(--ui-2, 0.5rem);
		min-width: 13.5rem;
		background: var(--chrome-0, #241810);
		border: 1px solid var(--chrome-border, #3d2e22);
		border-radius: 12px;
		box-shadow: 0 16px 40px #000c;
		-webkit-overflow-scrolling: touch;
		overscroll-behavior: contain;
		font-family: inherit;
	}
	.list {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.caption {
		flex-shrink: 0;
		margin: 0 0.15rem 0.3rem;
		padding: 0.15rem 0.45rem 0.4rem;
		border-bottom: 1px solid color-mix(in srgb, var(--chrome-border, #3d2e22) 80%, transparent);
		font-size: 0.7rem;
		font-weight: 500;
		color: var(--muted, #a89888);
		line-height: 1.35;
	}
	.opt {
		display: flex;
		align-items: center;
		gap: var(--ui-2, 0.5rem);
		width: 100%;
		padding: var(--ui-2, 0.5rem) var(--ui-3, 0.75rem);
		border: none;
		border-radius: var(--control-radius, 0.5625rem);
		background: transparent;
		color: var(--ink, #f3ebe0);
		cursor: pointer;
		font-size: 0.85rem;
		font-weight: 600;
		text-align: left;
		white-space: nowrap;
	}
	.opt:hover {
		background: color-mix(in srgb, var(--accent, #e8c57a) 16%, transparent);
	}
	.opt.active {
		background: color-mix(in srgb, var(--accent, #e8c57a) 22%, transparent);
	}
	.name {
		flex: 1;
		white-space: nowrap;
	}
	.check {
		color: var(--accent, #e8c57a);
		font-size: 0.85rem;
		flex-shrink: 0;
	}

	@media (max-width: 720px) {
		.trigger {
			min-height: 44px;
			padding: var(--ui-1, 0.25rem) var(--ui-2, 0.5rem);
			max-width: min(42vw, 9.5rem);
		}
		.trigger .label {
			overflow: hidden;
			text-overflow: ellipsis;
			min-width: 0;
			flex-shrink: 1;
		}
		.menu {
			min-width: 0;
		}
	}
</style>
