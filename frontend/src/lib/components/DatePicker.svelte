<script lang="ts">
	import { placeFixedMenu } from '$lib/placeMenu';
	import {
		WEEKDAYS,
		addDaysIso,
		daysInMonth,
		formatDisplayDate,
		formatIsoDate,
		formatMonthHeading,
		isIsoDate,
		lastNDaysRange,
		monthGrid,
		parseIsoDate,
		shiftMonth,
		todayIso
	} from '$lib/datePicker';

	type Props = {
		value: string;
		onChange: (iso: string) => void;
		/** Range presets such as Last 7 / Last 30 days. */
		onRange?: (from: string, to: string) => void;
		label: string;
		placeholder?: string;
	};

	let { value, onChange, onRange, label, placeholder = 'Any' }: Props = $props();

	let open = $state(false);
	let triggerEl: HTMLButtonElement | undefined = $state();
	let menuEl: HTMLDivElement | undefined = $state();
	let menuStyle = $state('');
	let viewYear = $state(0);
	let viewMonth = $state(0);
	let cursor = $state('');
	let typed = $state('');

	const display = $derived(value ? formatDisplayDate(value) : placeholder);
	const triggerName = $derived(value ? `${label}, ${display}` : `${label}, any date`);
	const heading = $derived(viewYear ? formatMonthHeading(viewYear, viewMonth) : '');
	const cells = $derived(viewYear ? monthGrid(viewYear, viewMonth) : []);

	function syncView(iso: string) {
		const parts = parseIsoDate(iso) ?? parseIsoDate(todayIso());
		if (!parts) return;
		viewYear = parts.y;
		viewMonth = parts.m;
		cursor = iso && isIsoDate(iso) ? iso : clampDay(parts.y, parts.m, parts.d);
	}

	function clampDay(y: number, m: number, d: number) {
		return formatIsoDate(y, m, Math.min(d, daysInMonth(y, m)));
	}

	function placeMenu() {
		if (!triggerEl) return;
		menuStyle = placeFixedMenu(triggerEl, { width: 272, minHeight: 220 });
	}

	function openMenu() {
		typed = value;
		syncView(value || todayIso());
		open = true;
		requestAnimationFrame(() => {
			placeMenu();
			focusCursor();
		});
	}

	function closeMenu() {
		open = false;
	}

	function toggle() {
		if (open) closeMenu();
		else openMenu();
	}

	function focusCursor() {
		const btn = menuEl?.querySelector<HTMLButtonElement>(`button[data-iso="${cursor}"]`);
		btn?.focus();
	}

	function pick(iso: string) {
		onChange(iso);
		typed = iso;
		closeMenu();
		triggerEl?.focus();
	}

	function clear() {
		onChange('');
		typed = '';
		closeMenu();
		triggerEl?.focus();
	}

	function applyRange(n: number) {
		if (!onRange) return;
		const range = lastNDaysRange(n);
		onRange(range.from, range.to);
		typed = label.toLowerCase() === 'to' ? range.to : range.from;
		closeMenu();
		triggerEl?.focus();
	}

	function moveMonth(delta: number) {
		const next = shiftMonth(viewYear, viewMonth, delta);
		viewYear = next.year;
		viewMonth = next.month;
		const parts = parseIsoDate(cursor);
		cursor = clampDay(viewYear, viewMonth, parts?.d ?? 1);
		requestAnimationFrame(focusCursor);
	}

	function moveYear(delta: number) {
		moveMonth(delta * 12);
	}

	function moveCursor(days: number) {
		const next = addDaysIso(cursor || todayIso(), days);
		cursor = next;
		const parts = parseIsoDate(next);
		if (parts) {
			viewYear = parts.y;
			viewMonth = parts.m;
		}
		requestAnimationFrame(focusCursor);
	}

	function onTyped(v: string) {
		typed = v;
		if (v.trim() === '') {
			onChange('');
			return;
		}
		if (isIsoDate(v)) {
			onChange(v);
			syncView(v);
		}
	}

	function onMenuKey(e: KeyboardEvent) {
		if (e.key === 'Escape') {
			e.preventDefault();
			e.stopPropagation();
			closeMenu();
			triggerEl?.focus();
			return;
		}
		const target = e.target as HTMLElement | null;
		if (target?.tagName === 'INPUT') return;
		if (e.key === 'ArrowLeft') {
			e.preventDefault();
			moveCursor(-1);
		} else if (e.key === 'ArrowRight') {
			e.preventDefault();
			moveCursor(1);
		} else if (e.key === 'ArrowUp') {
			e.preventDefault();
			moveCursor(-7);
		} else if (e.key === 'ArrowDown') {
			e.preventDefault();
			moveCursor(7);
		} else if (e.key === 'PageUp') {
			e.preventDefault();
			if (e.shiftKey) moveYear(-1);
			else moveMonth(-1);
		} else if (e.key === 'PageDown') {
			e.preventDefault();
			if (e.shiftKey) moveYear(1);
			else moveMonth(1);
		} else if (e.key === 'Home') {
			e.preventDefault();
			cursor = clampDay(viewYear, viewMonth, 1);
			requestAnimationFrame(focusCursor);
		} else if (e.key === 'End') {
			e.preventDefault();
			cursor = clampDay(viewYear, viewMonth, daysInMonth(viewYear, viewMonth));
			requestAnimationFrame(focusCursor);
		} else if (e.key === 'Enter' && target?.dataset?.iso) {
			e.preventDefault();
			pick(target.dataset.iso);
		}
	}

	$effect(() => {
		if (!open) return;
		function onKey(e: KeyboardEvent) {
			if (e.key !== 'Escape') return;
			e.preventDefault();
			e.stopPropagation();
			closeMenu();
			triggerEl?.focus();
		}
		window.addEventListener('keydown', onKey, true);
		return () => window.removeEventListener('keydown', onKey, true);
	});
</script>

<svelte:window onresize={() => open && placeMenu()} />

<div class="dp">
	<span class="lab">{label}</span>
	<button
		type="button"
		class="ctrl trigger"
		bind:this={triggerEl}
		aria-haspopup="dialog"
		aria-expanded={open}
		aria-label={triggerName}
		onclick={toggle}
	>
		<span class="value" class:empty={!value}>{display}</span>
		<span class="chev">▾</span>
	</button>
</div>

{#if open}
	<button type="button" class="backdrop" aria-label="Close {label} date picker" onclick={closeMenu}
	></button>
	<div
		class="menu"
		style={menuStyle}
		bind:this={menuEl}
		role="dialog"
		aria-label="{label} date"
		tabindex="-1"
		onkeydown={onMenuKey}
	>
		<div class="nav">
			<button type="button" class="ctrl nav-btn" aria-label="Previous month" onclick={() => moveMonth(-1)}
				>‹</button
			>
			<p class="month">{heading}</p>
			<button type="button" class="ctrl nav-btn" aria-label="Next month" onclick={() => moveMonth(1)}
				>›</button
			>
		</div>
		<div class="grid" role="grid" aria-label="{heading} calendar">
			<div class="dow" role="row">
				{#each WEEKDAYS as d (d)}
					<span role="columnheader">{d}</span>
				{/each}
			</div>
			{#each [0, 1, 2, 3, 4, 5] as row (row)}
				<div class="week" role="row">
					{#each cells.slice(row * 7, row * 7 + 7) as cell (cell.iso)}
						<button
							type="button"
							class="day"
							class:out={!cell.inMonth}
							class:sel={cell.iso === value}
							role="gridcell"
							data-iso={cell.iso}
							tabindex={cell.iso === cursor ? 0 : -1}
							aria-selected={cell.iso === value}
							aria-label={formatDisplayDate(cell.iso)}
							onclick={() => pick(cell.iso)}
						>
							{cell.day}
						</button>
					{/each}
				</div>
			{/each}
		</div>
		<label class="typed">
			<span>Date</span>
			<input
				class="ctrl"
				type="text"
				inputmode="numeric"
				autocomplete="off"
				spellcheck="false"
				placeholder="YYYY-MM-DD"
				value={typed}
				oninput={(e) => onTyped((e.currentTarget as HTMLInputElement).value)}
			/>
		</label>
		<div class="presets">
			{#if onRange}
				<button type="button" class="ctrl preset" onclick={() => applyRange(7)}>Last 7 days</button>
				<button type="button" class="ctrl preset" onclick={() => applyRange(30)}>Last 30 days</button>
			{/if}
			<button type="button" class="ctrl preset" onclick={clear}>Clear</button>
		</div>
	</div>
{/if}

<style>
	.dp,
	.typed {
		display: grid;
		gap: 0.2rem;
	}
	.lab,
	.typed span,
	.dow span {
		font-size: 0.62rem;
		font-weight: 700;
		letter-spacing: 0.05em;
		text-transform: uppercase;
		color: var(--muted, #a89888);
	}
	.ctrl {
		border: 1px solid var(--chrome-border, #3d2e22);
		border-radius: var(--control-radius, 0.5625rem);
		background: var(--chrome-1, #100c0a);
		color: var(--ink, #f3ebe0);
		cursor: pointer;
		font: inherit;
		font-weight: 650;
	}
	.ctrl:hover {
		border-color: var(--accent, #e8c57a);
	}
	.trigger {
		display: inline-flex;
		align-items: center;
		justify-content: space-between;
		min-height: var(--control-h, 2rem);
		width: 100%;
		padding: 0 0.5rem;
		font-size: 0.78rem;
		text-align: left;
	}
	.value {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.value.empty,
	.day.out {
		color: var(--muted, #a89888);
	}
	.backdrop,
	.menu {
		position: fixed;
	}
	.backdrop {
		inset: 0;
		z-index: 30010;
		border: 0;
		background: transparent;
	}
	.menu {
		z-index: 30011;
		display: flex;
		flex-direction: column;
		gap: 0.45rem;
		padding: var(--ui-2, 0.5rem);
		background: var(--chrome-0, #241810);
		border: 1px solid var(--chrome-border, #3d2e22);
		border-radius: 12px;
		color: var(--ink, #f3ebe0);
	}
	.nav,
	.presets {
		display: flex;
		flex-wrap: wrap;
		gap: 0.3rem;
	}
	.month {
		flex: 1;
		margin: 0;
		text-align: center;
		font-weight: 700;
	}
	.nav-btn {
		width: 2rem;
		height: 2rem;
	}
	.dow,
	.week {
		display: grid;
		grid-template-columns: repeat(7, 1fr);
	}
	.dow span,
	.day {
		text-align: center;
	}
	.day {
		min-height: 1.85rem;
		border: 0;
		border-radius: 7px;
		background: transparent;
		color: var(--ink, #f3ebe0);
		cursor: pointer;
		font: inherit;
		font-size: 0.75rem;
		font-weight: 650;
	}
	.day:hover,
	.day.sel,
	.preset:hover {
		background: color-mix(in srgb, var(--accent) 18%, transparent);
	}
	.typed input {
		min-height: var(--control-h, 2rem);
		width: 100%;
		padding: 0 0.5rem;
		font-size: 0.78rem;
	}
	.preset {
		background: transparent;
		padding: 0.28rem 0.5rem;
		font-size: 0.72rem;
	}
</style>
