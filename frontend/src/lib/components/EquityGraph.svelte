<script lang="ts">
	import { formatEquity } from '$lib/boardLogic';
	import type { EquitySeries } from '$lib/replay';

	type Props = {
		series: EquitySeries;
		current: number;
		disabled?: boolean;
		onJump: (index: number) => void;
	};

	let { series, current, disabled = false, onJump }: Props = $props();

	const W = 1000;
	const H = 120;
	const padY = 8;

	let hover = $state(null as number | null);

	const n = $derived(series.values.length);
	const idx = $derived(Math.max(0, Math.min(Math.max(0, n - 1), current)));
	const hoverIdx = $derived(hover != null ? Math.max(0, Math.min(n - 1, hover)) : null);
	const tipIdx = $derived(hoverIdx ?? idx);

	function yAt(eq: number) {
		const span = series.yMax - series.yMin || 1;
		const t = (eq - series.yMin) / span;
		return padY + (1 - t) * (H - 2 * padY);
	}

	function xAt(i: number) {
		if (n <= 1) return W / 2;
		return (i / (n - 1)) * W;
	}

	function lineTo(end: number) {
		if (!n) return '';
		const last = Math.max(0, Math.min(n - 1, end));
		let d = `M ${xAt(0).toFixed(1)} ${yAt(series.values[0]).toFixed(1)}`;
		for (let i = 1; i <= last; i++) {
			d += ` L ${xAt(i).toFixed(1)} ${yAt(series.values[i]).toFixed(1)}`;
		}
		return d;
	}

	const zeroY = $derived(yAt(0));
	const lineAll = $derived(lineTo(n - 1));
	const lineNow = $derived(lineTo(idx));
	const area = $derived.by(() => {
		if (!lineAll) return '';
		const x0 = xAt(0);
		const x1 = xAt(n - 1);
		return `${lineAll} L ${x1.toFixed(1)} ${zeroY.toFixed(1)} L ${x0.toFixed(1)} ${zeroY.toFixed(1)} Z`;
	});
	const cx = $derived(xAt(idx));
	const cy = $derived(yAt(series.values[idx] ?? 0));
	const hx = $derived(hoverIdx != null ? xAt(hoverIdx) : 0);
	const hy = $derived(hoverIdx != null ? yAt(series.values[hoverIdx] ?? 0) : 0);
	const tipLeft = $derived(n <= 1 ? 50 : (tipIdx / (n - 1)) * 100);
	const zeroTop = $derived((zeroY / H) * 100);
	const currentEq = $derived(series.values[idx] ?? 0);
	const tipEq = $derived(series.values[tipIdx] ?? 0);

	function indexFromClientX(clientX: number, svg: SVGSVGElement) {
		if (n <= 1) return 0;
		const r = svg.getBoundingClientRect();
		const t = r.width <= 0 ? 0 : (clientX - r.left) / r.width;
		return Math.round(Math.max(0, Math.min(1, t)) * (n - 1));
	}

	function onPointerDown(e: PointerEvent) {
		if (e.button !== 0) return;
		(e.currentTarget as SVGSVGElement).setPointerCapture(e.pointerId);
		const i = indexFromClientX(e.clientX, e.currentTarget as SVGSVGElement);
		hover = i;
		if (!disabled) onJump(i);
	}

	function onPointerMove(e: PointerEvent) {
		const svg = e.currentTarget as SVGSVGElement;
		const i = indexFromClientX(e.clientX, svg);
		hover = i;
		if (!disabled && e.buttons & 1) onJump(i);
	}

	function onPointerUp(e: PointerEvent) {
		const svg = e.currentTarget as SVGSVGElement;
		if (svg.hasPointerCapture(e.pointerId)) svg.releasePointerCapture(e.pointerId);
	}

	function onPointerLeave() {
		hover = null;
	}

	function onKeyDown(e: KeyboardEvent) {
		if (disabled) return;
		if (e.key === 'ArrowLeft' || e.key === 'ArrowDown') {
			e.preventDefault();
			onJump(idx - 1);
		} else if (e.key === 'ArrowRight' || e.key === 'ArrowUp') {
			e.preventDefault();
			onJump(idx + 1);
		} else if (e.key === 'Home') {
			e.preventDefault();
			onJump(0);
		} else if (e.key === 'End') {
			e.preventDefault();
			onJump(n - 1);
		}
	}
</script>

<div class="eq-wrap" class:disabled>
	<span class="eq-lab top">you</span>
	<span class="eq-lab zero" style:top="{zeroTop}%">0</span>
	<span class="eq-lab bottom">bot</span>
	<svg
		class="eq-svg"
		viewBox="0 0 {W} {H}"
		preserveAspectRatio="none"
		role="slider"
		tabindex="0"
		aria-label="White cubeless equity"
		aria-valuemin="0"
		aria-valuemax={Math.max(0, n - 1)}
		aria-valuenow={idx}
		aria-valuetext={formatEquity(currentEq)}
		aria-disabled={disabled}
		onpointerdown={onPointerDown}
		onpointermove={onPointerMove}
		onpointerup={onPointerUp}
		onpointerleave={onPointerLeave}
		onpointercancel={onPointerLeave}
		onkeydown={onKeyDown}
	>
		<defs>
			<clipPath id="eq-clip-pos">
				<rect x="0" y="0" width={W} height={Math.max(0, zeroY)} />
			</clipPath>
			<clipPath id="eq-clip-neg">
				<rect x="0" y={zeroY} width={W} height={Math.max(0, H - zeroY)} />
			</clipPath>
		</defs>
		{#if area}
			<path d={area} class="fill-pos" clip-path="url(#eq-clip-pos)" />
			<path d={area} class="fill-neg" clip-path="url(#eq-clip-neg)" />
		{/if}
		<line class="zero" x1="0" x2={W} y1={zeroY} y2={zeroY} />
		{#if lineAll}
			<path d={lineAll} class="line-rest" />
		{/if}
		{#if lineNow}
			<path d={lineNow} class="line-now" />
		{/if}
		<line class="cursor" x1={cx} x2={cx} y1={padY} y2={H - padY} />
		{#if hoverIdx != null && hoverIdx !== idx}
			<line class="hover-cursor" x1={hx} x2={hx} y1={padY} y2={H - padY} />
		{/if}
	</svg>
	<!-- Markers live in HTML so preserveAspectRatio="none" cannot squash them into ovals. -->
	<div
		class="eq-dot"
		data-testid="eq-dot"
		style:left="{(cx / W) * 100}%"
		style:top="{(cy / H) * 100}%"
		style:width="0.7rem"
		style:height="0.7rem"
		style:border-radius="50%"
		style:background="var(--accent, #e8c57a)"
		style:border="1.5px solid var(--chrome-1, #100c0a)"
		aria-hidden="true"
	></div>
	{#if hoverIdx != null && hoverIdx !== idx}
		<div
			class="eq-dot"
			data-testid="eq-hover-dot"
			style:left="{(hx / W) * 100}%"
			style:top="{(hy / H) * 100}%"
			style:width="0.55rem"
			style:height="0.55rem"
			style:border-radius="50%"
			style:background="var(--ink, #eee)"
			style:border="1.2px solid var(--chrome-1, #100c0a)"
			aria-hidden="true"
		></div>
	{/if}
	<div
		class="eq-tip"
		class:up={tipEq > 0.02}
		class:down={tipEq < -0.02}
		style:left="clamp(1.7rem, {tipLeft}%, calc(100% - 1.7rem))"
	>
		{formatEquity(tipEq)}
	</div>
</div>

<style>
	.eq-wrap {
		position: relative;
		height: 4.4rem;
		user-select: none;
		touch-action: none;
	}
	.eq-wrap.disabled {
		opacity: 0.7;
	}
	.eq-lab {
		position: absolute;
		left: 0.2rem;
		z-index: 1;
		font-size: 0.62rem;
		font-weight: 700;
		letter-spacing: 0.04em;
		text-transform: uppercase;
		color: var(--muted, #a89888);
		pointer-events: none;
		text-shadow:
			0 0 4px var(--chrome-1, #100c0a),
			0 1px 0 #000;
	}
	.eq-lab.top {
		top: 0.05rem;
	}
	.eq-lab.zero {
		transform: translateY(-50%);
	}
	.eq-lab.bottom {
		bottom: 0.05rem;
	}
	.eq-svg {
		display: block;
		width: 100%;
		height: 100%;
		cursor: pointer;
		overflow: visible;
		border-radius: 4px;
	}
	.eq-svg:focus {
		outline: none;
	}
	.eq-svg:focus-visible {
		outline: 1px solid var(--accent, #e8c57a);
		outline-offset: 2px;
	}
	.eq-wrap.disabled .eq-svg {
		cursor: default;
	}
	.fill-pos {
		fill: color-mix(in srgb, var(--ui-to, #7dcea0) 34%, transparent);
	}
	.fill-neg {
		fill: color-mix(in srgb, #e07070 32%, transparent);
	}
	.zero {
		stroke: color-mix(in srgb, var(--muted, #a89888) 70%, transparent);
		stroke-width: 1.2;
		stroke-dasharray: 6 5;
		vector-effect: non-scaling-stroke;
	}
	.line-rest {
		fill: none;
		stroke: color-mix(in srgb, var(--accent, #e8c57a) 42%, var(--muted, #a89888));
		stroke-width: 1.6;
		stroke-linejoin: round;
		stroke-linecap: round;
		vector-effect: non-scaling-stroke;
	}
	.line-now {
		fill: none;
		stroke: var(--accent, #e8c57a);
		stroke-width: 2.2;
		stroke-linejoin: round;
		stroke-linecap: round;
		vector-effect: non-scaling-stroke;
	}
	.cursor {
		stroke: color-mix(in srgb, var(--ink, #eee) 55%, transparent);
		stroke-width: 1.2;
		vector-effect: non-scaling-stroke;
	}
	.eq-dot {
		position: absolute;
		transform: translate(-50%, -50%);
		pointer-events: none;
		box-sizing: border-box;
	}
	.hover-cursor {
		stroke: color-mix(in srgb, var(--ink, #eee) 35%, transparent);
		stroke-width: 1;
		stroke-dasharray: 3 3;
		vector-effect: non-scaling-stroke;
	}
	.eq-tip {
		position: absolute;
		top: 0.15rem;
		transform: translateX(-50%);
		padding: 0.08rem 0.38rem;
		border-radius: 4px;
		background: color-mix(in srgb, var(--chrome-0, #1a1410) 88%, #000);
		border: 1px solid var(--chrome-border, #3d2e22);
		color: var(--ink, #eee);
		font-size: 0.68rem;
		font-weight: 800;
		font-variant-numeric: tabular-nums;
		pointer-events: none;
		z-index: 2;
		white-space: nowrap;
	}
	.eq-tip.up {
		color: var(--ui-to, #7dcea0);
	}
	.eq-tip.down {
		color: #e07070;
	}

	@media (max-width: 800px) {
		.eq-wrap {
			height: 3.6rem;
		}
	}
</style>
