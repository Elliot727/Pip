<script lang="ts">
	import {
		dropTargetFromSlot,
		offTrayPoint,
		pointFromSlot,
		trayLabel,
		type FlySpec,
		type LocalBoard
	} from '$lib/boardLogic';
	import type { Play } from '$lib/api';
	import { cubeFaceLabel, cubeOwnerOf, normalizedCubeValue } from '$lib/cube';
	import {
		barAriaLabel,
		diceLiveText,
		pointAriaLabel,
		prefersReducedMotion,
		trayAriaLabel
	} from '$lib/a11y';

	type Props = {
		board: LocalBoard;
		dice: number[];
		/** Bumps on every new roll so both dice remount + re-toss (even if a face matches the previous roll). */
		diceKey?: number | string;
		diceUsed?: boolean[];
		movesLeft: number;
		selectableFrom: number[];
		selectableTo: number[];
		selectedFrom: number | null;
		analysisBestPoints?: number[];
		analysisPlayedPoints?: number[];
		turn: string;
		/** Side the person sits. Black rotates the board so YOU stays at the bottom. */
		humanColor?: 'white' | 'black';
		gameOver: boolean;
		disabled?: boolean;
		/** Flying checker animation */
		fly?: FlySpec | null;
		onFlyEnd?: () => void;
		onPoint: (id: number) => void;
		statusLine?: string;
		/** Analyze/quiz: YOU is the side on roll. Live play keeps YOU as White. */
		youOnRoll?: boolean;
		/** 1–64 face. Centre sits in the mid-bar; white/black dock on that side's tray. */
		cubeValue?: number;
		cubeOwner?: string;
		pendingDouble?: string;
	};

	let {
		board,
		dice,
		diceKey = 0,
		diceUsed = [],
		movesLeft,
		selectableFrom,
		selectableTo,
		selectedFrom,
		analysisBestPoints = [],
		analysisPlayedPoints = [],
		turn,
		humanColor = 'white',
		gameOver,
		disabled = false,
		fly = null,
		onFlyEnd,
		onPoint,
		statusLine = '',
		youOnRoll = false,
		cubeValue,
		cubeOwner = 'centre',
		pendingDouble = ''
	}: Props = $props();

	const showCube = $derived(cubeValue != null);
	const cubeFace = $derived(normalizedCubeValue(cubeValue));
	const cubeSide = $derived(cubeOwnerOf(cubeOwner));
	const cubeLabel = $derived(cubeFaceLabel(cubeFace, cubeSide, pendingDouble));
	const showDice = $derived(dice[0] >= 1 && dice[1] >= 1);
	const youIsBlack = $derived(humanColor === 'black');
	const yourTurn = $derived(turn === (youIsBlack ? 'black' : 'white'));
	const diceStatus = $derived(diceLiveText(dice, diceUsed, turn, humanColor));
	const barLabel = $derived(barAriaLabel(displayBar('w'), displayBar('b')));

	function pointLabel(p: number): string {
		const s = stack(p);
		return pointAriaLabel(p, s.n, s.color);
	}

	const whiteOff = $derived(offTrayPoint(turn, selectableTo, 'white'));
	const blackOff = $derived(offTrayPoint(turn, selectableTo, 'black'));
	const whiteLab = $derived(trayLabel('white', turn, youOnRoll));
	const blackLab = $derived(trayLabel('black', turn, youOnRoll));

	const topLeft = $derived(youIsBlack ? [12, 11, 10, 9, 8, 7] : [13, 14, 15, 16, 17, 18]);
	const topRight = $derived(youIsBlack ? [6, 5, 4, 3, 2, 1] : [19, 20, 21, 22, 23, 24]);
	const botLeft = $derived(youIsBlack ? [13, 14, 15, 16, 17, 18] : [12, 11, 10, 9, 8, 7]);
	const botRight = $derived(youIsBlack ? [19, 20, 21, 22, 23, 24] : [6, 5, 4, 3, 2, 1]);
	const youOffPoint = $derived(youIsBlack ? blackOff : whiteOff);
	const botOffPoint = $derived(youIsBlack ? whiteOff : blackOff);
	const youChk = $derived(youIsBlack ? 'b' : 'w');
	const botChk = $derived(youIsBlack ? 'w' : 'b');
	const youCubeSide = $derived(youIsBlack ? 'black' : 'white');
	const botCubeSide = $derived(youIsBlack ? 'white' : 'black');
	const youOffSlot = $derived(youIsBlack ? 'off-b' : 'off-w');
	const botOffSlot = $derived(youIsBlack ? 'off-w' : 'off-b');
	const youHome = $derived(youIsBlack ? 'points 19–24' : 'points 1–6');
	const botHome = $derived(youIsBlack ? 'points 1–6' : 'points 19–24');

	let rootEl: HTMLDivElement | undefined = $state();
	let flyNode: HTMLDivElement | undefined = $state();
	let reducedMotion = $state(typeof window !== 'undefined' && prefersReducedMotion());

	const DRAG_THRESHOLD = 10;

	type Drag = {
		pointerId: number;
		from: number;
		startX: number;
		startY: number;
		x: number;
		y: number;
		size: number;
		color: 'w' | 'b';
		active: boolean;
		hadSelection: boolean;
	};

	let drag = $state<Drag | null>(null);
	let ignoreNextClick = false;

	function stack(p: number): { color: 'w' | 'b'; n: number } {
		const v = board.points[p] ?? 0;
		if (v > 0) return { color: 'w', n: v };
		if (v < 0) return { color: 'b', n: -v };
		return { color: 'w', n: 0 };
	}

	/** Hide the piece that's currently flying or being dragged so it doesn't double-render. */
	function displayStack(p: number): { color: 'w' | 'b'; n: number } {
		const s = stack(p);
		if (drag?.active && drag.from === p && drag.from !== 0 && s.color === drag.color && s.n > 0) {
			return { color: s.color, n: s.n - 1 };
		}
		if (!fly) return s;
		// Normal: leave from point. Reverse: leave from dest point (play.from).
		if (fly.play.from === p && fly.play.from !== 0 && s.color === fly.color && s.n > 0) {
			return { color: s.color, n: s.n - 1 };
		}
		return s;
	}

	function displayBar(color: 'w' | 'b'): number {
		const n = color === 'w' ? board.barWhite : board.barBlack;
		return n;
	}

	function hiddenBarChecker(color: 'w' | 'b', index: number): boolean {
		const n = color === 'w' ? board.barWhite : board.barBlack;
		if (drag?.active && drag.from === 0 && drag.color === color) {
			return index === n - 1;
		}
		if (!fly || fly.color !== color || fly.reverse) return false;
		const leaving = fly.play.from === 0 && !fly.toBar;
		const arriving = fly.play.to === 0 && !!fly.toBar;
		return (leaving || arriving) && index === n - 1;
	}

	function displayOff(color: 'w' | 'b'): number {
		const n = color === 'w' ? board.offWhite : board.offBlack;
		if (!fly || fly.color !== color) return n;
		// Reverse undo of bear-off: piece leaves the off tray
		if (fly.reverse && fly.play.from === 0) return Math.max(0, n - 1);
		return n;
	}

	const offB = $derived(displayOff('b'));
	const offW = $derived(displayOff('w'));
	const youOff = $derived(youIsBlack ? offB : offW);
	const botOffN = $derived(youIsBlack ? offW : offB);

	function diePips(n: number): string[] {
		const map: Record<number, string[]> = {
			1: ['c'],
			2: ['tl', 'br'],
			3: ['tl', 'c', 'br'],
			4: ['tl', 'tr', 'bl', 'br'],
			5: ['tl', 'tr', 'c', 'bl', 'br'],
			6: ['tl', 'tr', 'ml', 'mr', 'bl', 'br']
		};
		return map[n] ?? ['c'];
	}

	function slotFor(n: number, color: 'w' | 'b', end: 'from' | 'to', reverse = false, toBar = false): string {
		if (n === 0) {
			if (!reverse && end === 'to' && toBar) return color === 'w' ? 'bar-w' : 'bar-b';
			// Normal: 0 from = bar, 0 to = off. Reverse undo swaps those.
			if (reverse) {
				if (end === 'from') return color === 'w' ? 'off-w' : 'off-b';
				return color === 'w' ? 'bar-w' : 'bar-b';
			}
			if (end === 'from') return color === 'w' ? 'bar-w' : 'bar-b';
			return color === 'w' ? 'off-w' : 'off-b';
		}
		return `p-${n}`;
	}

	function isTopPoint(p: number): boolean {
		return topLeft.includes(p) || topRight.includes(p);
	}

	function stackStep(): number {
		return Math.min(38, Math.max(22, window.innerHeight * 0.042));
	}

	function countOnPoint(p: number, color: 'w' | 'b'): number {
		const v = board.points[p] ?? 0;
		if (color === 'w') return v > 0 ? v : 0;
		return v < 0 ? -v : 0;
	}

	/** Exact checker center in viewport — matches stacked CSS layout. */
	function checkerAnchor(
		point: number,
		color: 'w' | 'b',
		stackJ: number,
		end: 'from' | 'to',
		reverse = false
	): { x: number; y: number; size: number } | null {
		if (!rootEl) return null;
		const slot = slotFor(point, color, end, reverse, !!fly?.toBar);
		const el = rootEl.querySelector(`[data-slot="${slot}"]`) as HTMLElement | null;
		if (!el) return null;
		const r = el.getBoundingClientRect();
		if (slot.startsWith('bar-') && !reverse && (end === 'from' || !!fly?.toBar)) {
			const barCount = color === 'w' ? board.barWhite : board.barBlack;
			const checkerIndex = fly?.toBar ? Math.max(0, barCount - 1) : stackJ;
			const checker = rootEl.querySelector(
				`[data-bar-checker="${color}-${checkerIndex}"]`
			) as HTMLElement | null;
			if (checker) {
				const cr = checker.getBoundingClientRect();
				return { x: cr.left + cr.width / 2, y: cr.top + cr.height / 2, size: cr.width };
			}
		}
		const size = Math.min(46, Math.max(28, r.width * 0.72));
		const x = r.left + r.width / 2;
		const j = Math.min(Math.max(0, stackJ), 4);

		// Bar / off trays: stack vertically in the tray center
		if (point === 0 || slot.startsWith('off-') || slot.startsWith('bar-')) {
			const step = Math.min(size * 0.55, 18);
			const base = r.top + r.height * 0.35;
			return { x, y: base + j * step, size };
		}

		const step = stackStep();
		const edge = r.height * 0.12;
		if (isTopPoint(point)) {
			const y = r.top + edge + j * step + size / 2;
			return { x, y, size };
		}
		const y = r.bottom - edge - j * step - size / 2;
		return { x, y, size };
	}

	function fromStackIndex(play: Play, color: 'w' | 'b', reverse = false): number {
		if (play.from === 0) {
			if (reverse) {
				// leaving off tray
				const n = color === 'w' ? board.offWhite : board.offBlack;
				return Math.max(0, n - 1);
			}
			const n = color === 'w' ? board.barWhite : board.barBlack;
			return Math.max(0, n - 1);
		}
		return Math.max(0, countOnPoint(play.from, color) - 1);
	}

	function toStackIndex(play: Play, color: 'w' | 'b', reverse = false): number {
		if (play.to === 0) {
			if (reverse) {
				// landing on bar
				const n = color === 'w' ? board.barWhite : board.barBlack;
				return Math.min(n, 4);
			}
			const n = color === 'w' ? board.offWhite : board.offBlack;
			return Math.min(n, 4);
		}
		if (reverse) {
			// landing back on origin point (piece was already removed in display; count is pre-return)
			return Math.min(countOnPoint(play.to, color), 4);
		}
		const v = board.points[play.to] ?? 0;
		if (color === 'w' && v < 0) return 0;
		if (color === 'b' && v > 0) return 0;
		return Math.min(countOnPoint(play.to, color), 4);
	}

	function selectedPoint(p: number): boolean {
		return selectedFrom === p || (!!drag?.active && drag.from === p);
	}

	function checkerColor(from: number): 'w' | 'b' {
		if (from === 0) return turn === 'black' ? 'b' : 'w';
		return stack(from).color;
	}

	function ghostSizeFor(from: number, color: 'w' | 'b'): number {
		if (!rootEl) return 40;
		if (from === 0) {
			const n = color === 'w' ? board.barWhite : board.barBlack;
			const checker = rootEl.querySelector(
				`[data-bar-checker="${color}-${Math.max(0, n - 1)}"]`
			) as HTMLElement | null;
			if (checker) return checker.getBoundingClientRect().width;
		}
		return checkerAnchor(from, color, 0, 'from')?.size ?? 40;
	}

	function slotAt(x: number, y: number): string | null {
		const el = document.elementFromPoint(x, y);
		if (!(el instanceof Element)) return null;
		return el.closest('[data-slot]')?.getAttribute('data-slot') ?? null;
	}

	function canDragFrom(from: number): boolean {
		if (disabled) return false;
		return selectableFrom.includes(from) || selectedFrom === from;
	}

	function bindDragListeners() {
		window.addEventListener('pointermove', onDragPointerMove, { passive: false });
		window.addEventListener('pointerup', onDragPointerUp);
		window.addEventListener('pointercancel', onDragPointerUp);
	}

	function unbindDragListeners() {
		window.removeEventListener('pointermove', onDragPointerMove);
		window.removeEventListener('pointerup', onDragPointerUp);
		window.removeEventListener('pointercancel', onDragPointerUp);
	}

	function onPointPointerDown(e: PointerEvent, from: number) {
		if (disabled || e.button !== 0 || drag) return;
		if (!canDragFrom(from)) return;
		const color = checkerColor(from);
		drag = {
			pointerId: e.pointerId,
			from,
			startX: e.clientX,
			startY: e.clientY,
			x: e.clientX,
			y: e.clientY,
			size: ghostSizeFor(from, color),
			color,
			active: false,
			hadSelection: selectedFrom === from
		};
		bindDragListeners();
	}

	function onDragPointerMove(e: PointerEvent) {
		if (!drag || e.pointerId !== drag.pointerId) return;
		const next = { ...drag, x: e.clientX, y: e.clientY };
		if (next.active) {
			e.preventDefault();
			drag = next;
			return;
		}
		if (Math.hypot(e.clientX - next.startX, e.clientY - next.startY) < DRAG_THRESHOLD) {
			drag = next;
			return;
		}
		e.preventDefault();
		if (rootEl && !rootEl.hasPointerCapture(e.pointerId)) {
			try {
				rootEl.setPointerCapture(e.pointerId);
			} catch {
				/* window listeners still track the pointer */
			}
		}
		if (!next.hadSelection) onPoint(next.from);
		drag = { ...next, active: true };
	}

	function onDragPointerUp(e: PointerEvent) {
		if (!drag || e.pointerId !== drag.pointerId) return;
		const current = drag;
		if (rootEl?.hasPointerCapture(e.pointerId)) {
			rootEl.releasePointerCapture(e.pointerId);
		}
		unbindDragListeners();
		drag = null;
		if (!current.active) return;
		ignoreNextClick = true;
		window.setTimeout(() => {
			ignoreNextClick = false;
		}, 0);
		const slot = slotAt(e.clientX, e.clientY);
		let dest = dropTargetFromSlot(slot, selectableTo);
		// Parent legal-tos update one tick after select-on-drag; still forward a
		// real destination and let onPoint reject anything illegal.
		if (dest === null && !current.hadSelection) {
			if (slot !== 'bar-w' && slot !== 'bar-b') dest = pointFromSlot(slot);
		}
		if (dest === null) return;
		const destPoint = dest === 25 ? 0 : dest;
		if (destPoint === current.from) return;
		onPoint(dest);
	}

	function onPointClick(e: MouseEvent, id: number) {
		if (ignoreNextClick) {
			ignoreNextClick = false;
			e.preventDefault();
			e.stopPropagation();
			return;
		}
		onPoint(id);
	}

	$effect(() => {
		return () => unbindDragListeners();
	});

	$effect(() => {
		reducedMotion = prefersReducedMotion();
		if (typeof window.matchMedia !== 'function') return;
		const mq = window.matchMedia('(prefers-reduced-motion: reduce)');
		const sync = () => {
			reducedMotion = mq.matches;
		};
		if (typeof mq.addEventListener === 'function') {
			mq.addEventListener('change', sync);
			return () => mq.removeEventListener('change', sync);
		}
		mq.addListener(sync);
		return () => mq.removeListener(sync);
	});

	// Smooth arc flight aimed at real stack slots (no center snap on land)
	$effect(() => {
		const f = fly;
		if (!f || !rootEl) return;
		if (reducedMotion) {
			onFlyEnd?.();
			return;
		}
		const node = flyNode;
		if (!node) return;

		const color = f.color;
		const rev = !!f.reverse;
		const isBot = color === 'b';
		// Undo flights a bit snappier
		const durationMs = rev ? 420 : isBot ? 820 : 560;
		const a = checkerAnchor(
			f.play.from,
			color,
			fromStackIndex(f.play, color, rev),
			'from',
			rev
		);
		const b = checkerAnchor(f.play.to, color, toStackIndex(f.play, color, rev), 'to', rev);
		if (!a || !b) {
			onFlyEnd?.();
			return;
		}

		const size = (a.size + b.size) / 2;
		const x0 = a.x - size / 2;
		const y0 = a.y - size / 2;
		const x1 = b.x - size / 2;
		const y1 = b.y - size / 2;
		const lift = Math.min(48, Math.hypot(x1 - x0, y1 - y0) * 0.18);
		const xm = (x0 + x1) / 2;
		const ym = (y0 + y1) / 2 - lift;

		node.style.width = `${size}px`;
		node.style.height = `${size}px`;
		node.style.opacity = '1';
		node.style.left = `${x0}px`;
		node.style.top = `${y0}px`;
		node.style.transform = 'scale(1)';

		const anim = node.animate(
			[
				{
					left: `${x0}px`,
					top: `${y0}px`,
					transform: 'scale(1)',
					offset: 0
				},
				{
					left: `${xm}px`,
					top: `${ym}px`,
					transform: 'scale(1.06)',
					offset: 0.48
				},
				{
					left: `${x1}px`,
					top: `${y1}px`,
					transform: 'scale(1)',
					offset: 1
				}
			],
			{
				duration: durationMs,
				easing: 'cubic-bezier(0.22, 0.61, 0.36, 1)',
				fill: 'forwards'
			}
		);

		let cancelled = false;
		anim.onfinish = () => {
			if (cancelled) return;
			// tiny settle so board paint can match before fly is removed
			requestAnimationFrame(() => {
				if (!cancelled) onFlyEnd?.();
			});
		};

		const safety = window.setTimeout(() => {
			if (!cancelled) onFlyEnd?.();
		}, durationMs + 200);

		return () => {
			cancelled = true;
			anim.cancel();
			clearTimeout(safety);
		};
	});

</script>

<!-- Fixed overlay: never participates in board grid layout -->
{#if fly && !reducedMotion}
	<div class="fly-layer" aria-hidden="true">
		<div class="fly chk {fly.color}" bind:this={flyNode}></div>
	</div>
{/if}
{#if drag?.active}
	<div class="fly-layer" aria-hidden="true">
		<div
			class="fly chk {drag.color}"
			style:left="{drag.x - drag.size / 2}px"
			style:top="{drag.y - drag.size / 2}px"
			style:width="{drag.size}px"
			style:height="{drag.size}px"
			style:transform="scale(1.06)"
		></div>
	</div>
{/if}

<div class="table" class:disabled class:over={gameOver} class:dragging={!!drag?.active} bind:this={rootEl}>
	<div class="board">
		<div class="row top-row">
			<div class="quad">
				{#each topLeft as p, i}
					{@const s = displayStack(p)}
					<button
						type="button"
						class="pt top"
						class:dark={i % 2 === 0}
						class:light={i % 2 === 1}
						class:from={selectableFrom.includes(p)}
						class:to={selectableTo.includes(p)}
						class:analysis-best={analysisBestPoints.includes(p)}
						class:analysis-played={analysisPlayedPoints.includes(p)}
						class:sel={selectedPoint(p)}
						data-slot="p-{p}"
						aria-label={pointLabel(p)}
						onpointerdown={(e) => onPointPointerDown(e, p)}
						onclick={(e) => onPointClick(e, p)}
					>
						<span class="num" aria-hidden="true">{p}</span>
						{#each Array(Math.min(s.n, 5)) as _, j}
							<span class="chk {s.color}" style:--j={j}></span>
						{/each}
						{#if selectableFrom.includes(p)}<span class="point-indicator from-indicator" aria-hidden="true"></span>{/if}
						{#if selectableTo.includes(p)}<span class="point-indicator to-indicator" aria-hidden="true"></span>{/if}
						{#if s.n > 5}<span class="cnt topc">{s.n}</span>{/if}
					</button>
				{/each}
			</div>

			<button
				type="button"
				class="bar"
				class:from={selectableFrom.includes(0)}
				class:sel={selectedPoint(0)}
				aria-label={barLabel}
				onpointerdown={(e) => onPointPointerDown(e, 0)}
				onclick={(e) => onPointClick(e, 0)}
			>
				<span class="bar-half" data-slot={youIsBlack ? 'bar-w' : 'bar-b'}>
					{#each Array(displayBar(botChk)) as _, j}
						<span class="chk {botChk} bar-chk" class:flying-source={hiddenBarChecker(botChk, j)} data-bar-checker="{botChk}-{j}"></span>
					{/each}
				</span>
				<span class="bar-lab">BAR</span>
				<span class="bar-half" data-slot={youIsBlack ? 'bar-b' : 'bar-w'}>
					{#each Array(displayBar(youChk)) as _, j}
						<span class="chk {youChk} bar-chk" class:flying-source={hiddenBarChecker(youChk, j)} data-bar-checker="{youChk}-{j}"></span>
					{/each}
				</span>
			</button>

			<div class="quad">
				{#each topRight as p, i}
					{@const s = displayStack(p)}
					<button
						type="button"
						class="pt top"
						class:dark={i % 2 === 0}
						class:light={i % 2 === 1}
						class:from={selectableFrom.includes(p)}
						class:to={selectableTo.includes(p)}
						class:analysis-best={analysisBestPoints.includes(p)}
						class:analysis-played={analysisPlayedPoints.includes(p)}
						class:sel={selectedPoint(p)}
						data-slot="p-{p}"
						aria-label={pointLabel(p)}
						onpointerdown={(e) => onPointPointerDown(e, p)}
						onclick={(e) => onPointClick(e, p)}
					>
						<span class="num" aria-hidden="true">{p}</span>
						{#each Array(Math.min(s.n, 5)) as _, j}
							<span class="chk {s.color}" style:--j={j}></span>
						{/each}
						{#if selectableFrom.includes(p)}<span class="point-indicator from-indicator" aria-hidden="true"></span>{/if}
						{#if selectableTo.includes(p)}<span class="point-indicator to-indicator" aria-hidden="true"></span>{/if}
						{#if s.n > 5}<span class="cnt topc">{s.n}</span>{/if}
					</button>
				{/each}
			</div>
		</div>

		<div class="mid">
			{#if showCube && cubeSide === 'centre'}
				<div
					class="cube"
					class:pending={!!pendingDouble}
					aria-label={cubeLabel}
					title={cubeLabel}
				>
					<span>{cubeFace}</span>
				</div>
			{/if}
			<!-- Key forces a full remount on every roll so a shared face still re-animates as a fresh die -->
			{#if showDice}
				<div
					class="dice"
					class:bot-roll={!yourTurn}
					role="status"
					aria-live="polite"
					aria-label={diceStatus}
				>
					{#key `${diceKey}-${dice[0]}-${dice[1]}-${turn}`}
						{#each dice as d, i}
							<div class="die toss" class:used={diceUsed[i]} style:--d={i} aria-hidden="true">
								{#each diePips(d) as pip}
									<span class="pip" style:grid-area={pip}></span>
								{/each}
							</div>
						{/each}
					{/key}
				</div>
			{/if}
			{#if movesLeft > 0 && yourTurn && !gameOver}
				<span class="moves">{movesLeft} left</span>
			{/if}
			<span class="pill" class:you={yourTurn && !gameOver} class:bot={!yourTurn && !gameOver} role="status">
				{#if gameOver}
					GAME OVER
				{:else if statusLine}
					{statusLine}
				{:else if yourTurn}
					YOUR MOVE
				{:else}
					BOT MOVING…
				{/if}
			</span>
		</div>

		<div class="row bot-row">
			<div class="quad">
				{#each botLeft as p, i}
					{@const s = displayStack(p)}
					<button
						type="button"
						class="pt bot"
						class:dark={i % 2 === 0}
						class:light={i % 2 === 1}
						class:from={selectableFrom.includes(p)}
						class:to={selectableTo.includes(p)}
						class:sel={selectedPoint(p)}
						class:analysis-best={analysisBestPoints.includes(p)}
						class:analysis-played={analysisPlayedPoints.includes(p)}
						data-slot="p-{p}"
						aria-label={pointLabel(p)}
						onpointerdown={(e) => onPointPointerDown(e, p)}
						onclick={(e) => onPointClick(e, p)}
					>
						{#each Array(Math.min(s.n, 5)) as _, j}
							<span class="chk {s.color}" style:--j={j}></span>
						{/each}
						{#if selectableFrom.includes(p)}<span class="point-indicator from-indicator" aria-hidden="true"></span>{/if}
						{#if selectableTo.includes(p)}<span class="point-indicator to-indicator" aria-hidden="true"></span>{/if}
						{#if s.n > 5}<span class="cnt botc">{s.n}</span>{/if}
						<span class="num" aria-hidden="true">{p}</span>
					</button>
				{/each}
			</div>

			<div class="bar bar-bot" aria-hidden="true"></div>

			<div class="quad">
				{#each botRight as p, i}
					{@const s = displayStack(p)}
					<button
						type="button"
						class="pt bot"
						class:dark={i % 2 === 0}
						class:light={i % 2 === 1}
						class:from={selectableFrom.includes(p)}
						class:to={selectableTo.includes(p)}
						class:analysis-best={analysisBestPoints.includes(p)}
						class:analysis-played={analysisPlayedPoints.includes(p)}
						class:sel={selectedPoint(p)}
						data-slot="p-{p}"
						aria-label={pointLabel(p)}
						onpointerdown={(e) => onPointPointerDown(e, p)}
						onclick={(e) => onPointClick(e, p)}
					>
						{#each Array(Math.min(s.n, 5)) as _, j}
							<span class="chk {s.color}" style:--j={j}></span>
						{/each}
						{#if selectableFrom.includes(p)}<span class="point-indicator from-indicator" aria-hidden="true"></span>{/if}
						{#if selectableTo.includes(p)}<span class="point-indicator to-indicator" aria-hidden="true"></span>{/if}
						{#if s.n > 5}<span class="cnt botc">{s.n}</span>{/if}
						<span class="num" aria-hidden="true">{p}</span>
					</button>
				{/each}
			</div>
		</div>
	</div>

	<!-- Both bear-off trays on the right, split top (bot) / bottom (you) -->
	<div class="offs">
		<button
			type="button"
			class="tray bot-tray"
			class:glow={botOffPoint !== null}
			data-slot={botOffSlot}
			aria-label={trayAriaLabel(blackLab === 'YOU' ? 'you' : 'bot', botOffN)}
			onclick={(e) => {
				if (ignoreNextClick) {
					ignoreNextClick = false;
					e.preventDefault();
					return;
				}
				if (botOffPoint !== null) onPoint(botOffPoint);
			}}
			title={!yourTurn
				? selectableTo.includes(0)
					? 'Bot bear off'
					: `Bot bears off only when all checkers are in home (${botHome})`
				: undefined}
		>
			<span class="tray-lab">{blackLab}</span>
			<div
				class="tray-chks"
				class:dense={botOffN > 5}
				class:full={botOffN >= 12}
				style:--n={botOffN}
				aria-hidden="true"
			>
				{#each Array(Math.min(botOffN, 15)) as _, j}
					<span class="chk {botChk}" style:--j={j}></span>
				{/each}
			</div>
			<div class="tray-foot">
				{#if showCube && cubeSide === botCubeSide}
					<div
						class="cube docked"
						class:owned-b={botCubeSide === 'black'}
						class:pending={!!pendingDouble}
						aria-label={cubeLabel}
						title={cubeLabel}
					>
						<span>{cubeFace}</span>
					</div>
				{/if}
				<span class="tray-n bot">{botOffN}/15</span>
			</div>
		</button>
		<button
			type="button"
			class="tray you-tray"
			class:glow={youOffPoint !== null}
			class:off-locked={youOffPoint === null}
			data-slot={youOffSlot}
			aria-label={trayAriaLabel(whiteLab === 'YOU' ? 'you' : 'bot', youOff)}
			onclick={(e) => {
				if (ignoreNextClick) {
					ignoreNextClick = false;
					e.preventDefault();
					return;
				}
				if (youOffPoint !== null) onPoint(youOffPoint);
			}}
			title={yourTurn
				? selectableTo.includes(0)
					? 'Bear off'
					: `Bear off only when all checkers are in home (${youHome})`
				: undefined}
		>
			<span class="tray-lab">{whiteLab}</span>
			<div
				class="tray-chks"
				class:dense={youOff > 5}
				class:full={youOff >= 12}
				style:--n={youOff}
				aria-hidden="true"
			>
				{#each Array(Math.min(youOff, 15)) as _, j}
					<span class="chk {youChk}" style:--j={j}></span>
				{/each}
			</div>
			<div class="tray-foot">
				{#if showCube && cubeSide === youCubeSide}
					<div
						class="cube docked"
						class:owned-b={youCubeSide === 'black'}
						class:pending={!!pendingDouble}
						aria-label={cubeLabel}
						title={cubeLabel}
					>
						<span>{cubeFace}</span>
					</div>
				{/if}
				<span class="tray-n you">{youOff}/15</span>
			</div>
		</button>
	</div>
</div>

<style>
	.fly-layer {
		position: fixed;
		inset: 0;
		z-index: 9999;
		pointer-events: none;
		overflow: visible;
	}
	.fly {
		position: fixed !important;
		z-index: 10000;
		pointer-events: none;
		margin: 0 !important;
		margin-left: 0 !important;
		left: 0;
		top: 0;
		border-radius: 50%;
		filter: drop-shadow(0 10px 16px #000a);
		will-change: left, top, transform;
		aspect-ratio: 1;
		/* no CSS transition — WAAPI owns the motion */
		transition: none !important;
	}

	.table {
		/* colors come from parent theme vars */
		position: relative;
		box-sizing: border-box;
		width: 100%;
		height: 100%;
		min-height: 0;
		display: grid;
		grid-template-columns: 1fr clamp(56px, 7.5vw, 96px);
		gap: clamp(4px, 0.6vw, 10px);
		padding: clamp(2px, 0.5vw, 8px);
		padding-bottom: max(2px, env(safe-area-inset-bottom, 0px));
		background: radial-gradient(
			ellipse at 50% 40%,
			var(--table-bg0) 0%,
			var(--table-bg1) 55%,
			var(--table-bg2) 100%
		);
		overflow: hidden;
	}
	.table.disabled .pt,
	.table.disabled .you-tray,
	.table.disabled .bot-tray,
	.table.disabled .bar:not(.bar-bot) {
		pointer-events: none;
	}
	.table.dragging {
		user-select: none;
		touch-action: none;
		cursor: grabbing;
	}
	.pt.from,
	.bar.from {
		touch-action: none;
	}

	.offs {
		display: grid;
		grid-template-rows: 1fr 1fr;
		gap: var(--ui-2, 0.5rem);
		min-height: 0;
		height: 100%;
	}



	.board {
		display: grid;
		grid-template-rows: 1fr auto 1fr;
		min-height: 0;
		height: 100%;
		background: var(--felt);
		border: clamp(5px, 0.7vw, 10px) solid var(--wood);
		border-radius: 8px;
		box-shadow:
			inset 0 0 60px color-mix(in srgb, var(--felt-deep) 55%, transparent),
			inset 0 1px 0 #ffffff12,
			0 0 0 1px var(--wood-deep),
			0 10px 28px #00000088;
		overflow: hidden;
	}

	.row {
		display: grid;
		grid-template-columns: 1fr clamp(44px, 5vw, 64px) 1fr;
		min-height: 0;
		height: 100%;
	}

	.quad {
		display: grid;
		grid-template-columns: repeat(6, 1fr);
		min-height: 0;
		height: 100%;
	}

	.pt {
		position: relative;
		overflow: visible;
		border: 0;
		padding: 0;
		margin: 0;
		background: transparent;
		cursor: pointer;
		min-width: 0;
		min-height: 0;
		height: 100%;
		transition: background 0.2s ease;
		-webkit-user-drag: none;
	}
	/* Solid points — no hardcoded tip colors (that caused the red tip bug) */
	.pt::before {
		content: '';
		position: absolute;
		left: 6%;
		width: 88%;
		height: 90%;
		z-index: 0;
		pointer-events: none;
		transition: filter 0.2s ease, transform 0.2s ease;
	}
	.pt.top.dark::before {
		top: 0;
		background: var(--point-dark);
		clip-path: polygon(0 0, 100% 0, 50% 100%);
	}
	.pt.top.light::before {
		top: 0;
		background: var(--point-light);
		clip-path: polygon(0 0, 100% 0, 50% 100%);
	}
	.pt.bot.dark::before {
		bottom: 0;
		background: var(--point-dark);
		clip-path: polygon(50% 0, 0 100%, 100% 100%);
	}
	.pt.bot.light::before {
		bottom: 0;
		background: var(--point-light);
		clip-path: polygon(50% 0, 0 100%, 100% 100%);
	}

	/* Explicit indicators stay in the point's top stacking layer, above checkers. */
	.point-indicator {
		position: absolute;
		display: block;
		left: 50%;
		pointer-events: none;
		z-index: 20;
	}
	.from-indicator {
		width: 62%;
		height: 5px;
		margin-left: -31%;
		border-radius: 99px;
		background: var(--ui-from, var(--accent));
		box-shadow: 0 0 0 1px #0006, 0 0 14px var(--ui-from-glow, var(--accent));
		animation: glow 1.2s ease-in-out infinite;
	}
	.pt.top .from-indicator {
		top: 1.15rem;
	}
	.pt.bot .from-indicator {
		bottom: 1.15rem;
	}

	.to-indicator {
		width: clamp(14px, 2vw, 20px);
		height: clamp(14px, 2vw, 20px);
		margin-left: calc(clamp(14px, 2vw, 20px) / -2);
		border-radius: 50%;
		background: var(--ui-to, var(--target));
		box-shadow: 0 0 0 1px #0005, 0 0 16px var(--ui-to-glow, var(--target-glow));
		border: 2px solid color-mix(in srgb, var(--ui-to, var(--target)) 40%, #fff);
	}
	.pt.top .to-indicator {
		bottom: 12%;
	}
	.pt.bot .to-indicator {
		top: 12%;
	}

	/* Selection follows the triangle — no square outline */
	.pt.sel {
		outline: none;
		box-shadow: none;
		z-index: 3;
	}
	.pt.sel::before {
		filter:
			brightness(1.14)
			drop-shadow(0 0 1.5px var(--ui-select, var(--accent)))
			drop-shadow(0 0 6px var(--ui-from-glow, var(--accent)))
			drop-shadow(0 0 12px color-mix(in srgb, var(--ui-select, var(--accent)) 55%, transparent));
	}
	.pt.analysis-best::after,
	.pt.analysis-played::after {
		content: '';
		position: absolute;
		inset: 5%;
		border: 2px solid;
		border-radius: 10px;
		pointer-events: none;
		z-index: 8;
	}
	.pt.analysis-best::after { border-color: #69e39a; box-shadow: 0 0 12px #69e39a99; }
	.pt.analysis-played::after { border-color: #ff9b66; box-shadow: 0 0 12px #ff9b6699; }
	.pt.top.sel::before {
		transform: scale(1.05);
		transform-origin: 50% 0%;
	}
	.pt.bot.sel::before {
		transform: scale(1.05);
		transform-origin: 50% 100%;
	}

	.num {
		position: absolute;
		left: 50%;
		transform: translateX(-50%);
		font: 700 clamp(0.6rem, 1.15vw, 0.85rem) / 1 system-ui, sans-serif;
		color: var(--ui-num, var(--ink));
		opacity: 1;
		z-index: 6;
		pointer-events: none;
		/* no box — just the digit, soft shadow for contrast */
		background: none;
		padding: 0;
		text-shadow:
			0 1px 2px var(--ui-num-shadow, #000a),
			0 0 4px var(--ui-num-shadow, #0008);
		letter-spacing: 0.02em;
	}
	.pt.top .num {
		top: 3px;
	}
	.pt.bot .num {
		bottom: 3px;
	}

	.chk {
		position: absolute;
		left: 50%;
		width: min(52px, 78%);
		aspect-ratio: 1;
		margin-left: calc(min(52px, 78%) / -2);
		border-radius: 50%;
		z-index: 2;
		pointer-events: none;
		box-shadow:
			inset 0 -3px 5px #0006,
			inset 0 2px 3px #fff5,
			0 2px 5px #0008;
		/* no position transitions — those caused the janky “drop into place” */
		transition: none;
	}
	.chk.w {
		background: radial-gradient(
			circle at 32% 28%,
			var(--chk-w0, #fff) 0%,
			var(--chk-w1, #ede6dc) 45%,
			var(--chk-w2, #c8b8a0) 100%
		);
		border: 1px solid color-mix(in srgb, var(--chk-w2, #c8b8a0) 80%, #000);
	}
	.chk.b {
		background: radial-gradient(
			circle at 32% 28%,
			var(--chk-b0, #4a4a4e) 0%,
			var(--chk-b1, #1a1a1c) 50%,
			var(--chk-b2, #050506) 100%
		);
		border: 1px solid #000;
	}
	.pt.top .chk {
		top: calc(12% + var(--j, 0) * clamp(22px, 4.2vh, 38px));
	}
	.pt.bot .chk {
		bottom: calc(12% + var(--j, 0) * clamp(22px, 4.2vh, 38px));
		top: auto;
	}

	.cnt {
		position: absolute;
		left: 50%;
		transform: translateX(-50%);
		z-index: 4;
		font: 800 0.7rem/1 system-ui;
		color: var(--count-badge, #fff);
		background: var(--count-badge-bg, #000b);
		padding: 2px 5px;
		border-radius: 4px;
		pointer-events: none;
		border: 1px solid color-mix(in srgb, var(--ui-from, #fff) 35%, transparent);
		box-shadow: 0 1px 3px #0008;
	}
	.cnt.topc {
		top: calc(12% + 5 * clamp(22px, 4.2vh, 38px));
	}
	.cnt.botc {
		bottom: calc(12% + 5 * clamp(22px, 4.2vh, 38px));
	}

	.bar {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: space-between;
		gap: 3px;
		padding: 8px 2px;
		border: 0;
		background: linear-gradient(90deg, var(--wood-deep), var(--wood-mid), var(--wood), var(--wood-mid), var(--wood-deep));
		box-shadow: inset 0 0 16px #00000066;
		cursor: pointer;
		min-width: 0;
	}
	.bar-bot {
		cursor: default;
		pointer-events: none;
	}
	.bar.from {
		box-shadow:
			inset 0 0 0 3px var(--ui-bar-from, var(--ui-from, var(--accent))),
			inset 0 0 18px color-mix(in srgb, var(--ui-bar-from, var(--accent)) 35%, transparent);
	}
	.bar.sel {
		box-shadow:
			inset 0 0 0 3px var(--ui-select, var(--accent)),
			inset 0 0 16px color-mix(in srgb, var(--ui-select, var(--accent)) 30%, transparent);
	}
	.bar-lab {
		font: 700 0.6rem/1 system-ui;
		letter-spacing: 0.15em;
		color: var(--ui-from, var(--accent));
		margin: 4px 0;
		opacity: 1;
		text-shadow: 0 1px 2px #000a;
	}
	.bar-half {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 2px;
		min-height: 24px;
		width: 100%;
	}
	.bar-chk {
		position: relative;
		left: auto;
		margin-left: 0;
		width: 72%;
		max-width: 40px;
	}
	.bar-chk.flying-source {
		visibility: hidden;
	}

	.mid {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: var(--ui-4, 1rem);
		padding: var(--ui-2, 0.5rem);
		background: linear-gradient(90deg, var(--mid-0) 0%, var(--mid-1) 50%, var(--mid-0) 100%);
		border-top: 1px solid var(--mid-edge);
		border-bottom: 1px solid var(--felt-deep);
		min-height: 52px;
		box-shadow: inset 0 1px 0 #ffffff10;
	}
	.cube {
		flex-shrink: 0;
		width: 44px;
		height: 44px;
		border-radius: var(--control-radius, 0.5625rem);
		display: grid;
		place-items: center;
		font: 800 1.05rem/1 system-ui, sans-serif;
		font-variant-numeric: tabular-nums;
		color: #2a2420;
		background: linear-gradient(145deg, #fffdf8, #efe6d4);
		box-shadow:
			0 3px 0 #c4b59a,
			0 6px 14px #00000055,
			inset 0 1px 0 #fff;
	}
	.cube.owned-b {
		background: linear-gradient(145deg, #f8f0e8, #e0d0b8);
		box-shadow:
			0 3px 0 #a89880,
			0 6px 14px #00000055,
			inset 0 1px 0 #fff8;
	}
	.tray-foot {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 0.3rem;
		flex-shrink: 0;
		width: 100%;
	}
	.cube.docked {
		position: static;
		width: 1.35rem;
		height: 1.35rem;
		font-size: 0.65rem;
		border-radius: 5px;
		box-shadow:
			0 2px 0 #c4b59a,
			0 3px 6px #0006,
			inset 0 1px 0 #fff;
	}
	.cube.docked.owned-b {
		box-shadow:
			0 2px 0 #a89880,
			0 3px 6px #0006,
			inset 0 1px 0 #fff8;
	}
	.cube.pending {
		animation: pulse 1.1s ease-in-out infinite;
	}
	.dice {
		display: flex;
		gap: var(--ui-2, 0.5rem);
	}
	.die {
		position: relative;
		width: 44px;
		height: 44px;
		background: linear-gradient(145deg, #fffdf8, #efe6d4);
		border-radius: var(--control-radius, 0.5625rem);
		display: grid;
		grid-template-areas:
			'tl tm tr'
			'ml c mr'
			'bl bm br';
		grid-template-columns: 1fr 1fr 1fr;
		grid-template-rows: 1fr 1fr 1fr;
		padding: 6px;
		box-shadow:
			0 3px 0 #c4b59a,
			0 6px 14px #00000055,
			inset 0 1px 0 #fff;
	}
	.dice.bot-roll .die {
		background: linear-gradient(145deg, #f8f0e8, #e0d0b8);
		box-shadow:
			0 3px 0 #a89880,
			0 6px 14px #00000055,
			inset 0 1px 0 #fff8;
	}
	/* Always toss both dice on a new roll (keyed remount), not only bot turns */
	.die.toss {
		animation: dieToss 0.48s ease;
		animation-delay: calc(var(--d, 0) * 0.07s);
	}
	.pip {
		width: 8px;
		height: 8px;
		margin: auto;
		border-radius: 50%;
		background: #2a2420;
		box-shadow: inset 0 1px 1px #0006;
	}
	.moves {
		color: var(--ui-to, var(--target));
		font-size: 0.85rem;
		font-weight: 700;
		text-shadow: 0 1px 2px #0008;
	}
	.pill {
		font: 800 0.72rem/1 system-ui;
		letter-spacing: 0.06em;
		padding: var(--ui-2, 0.5rem) var(--ui-3, 0.75rem);
		border-radius: 999px;
		background: #1a1612;
		color: #c4b5a4;
		border: 1px solid #3d3228;
		max-width: 46vw;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.pill.you {
		background: linear-gradient(180deg, #fffaf0, #ebe0cc);
		color: #2a2018;
		border-color: #d4c4a8;
	}
	.pill.bot {
		background: #16120e;
		color: var(--accent);
		border-color: #5a4830;
		animation: pulse 1.1s ease-in-out infinite;
	}

	.tray {
		position: relative;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--ui-1, 0.25rem);
		padding: var(--ui-2, 0.5rem) var(--ui-1, 0.25rem);
		background: linear-gradient(180deg, var(--wood-mid), var(--wood-deep));
		border: 3px solid var(--wood);
		border-radius: 10px;
		color: var(--ink);
		min-height: 0;
		height: 100%;
		box-shadow: inset 0 1px 0 #ffffff14, 0 8px 20px #00000055;
		transition: box-shadow 0.25s ease;
		width: 100%;
		box-sizing: border-box;
	}
	.bot-tray {
		cursor: default;
		font: inherit;
		appearance: none;
		-webkit-appearance: none;
		border: 3px solid var(--wood);
	}
	.die.used {
		opacity: 0.32;
		filter: saturate(0.25);
		transform: scale(0.9);
	}
	.bot-tray.glow {
		cursor: pointer;
	}
	.you-tray {
		/* button reset — keep same wood border as bot tray */
		cursor: pointer;
		font: inherit;
		appearance: none;
		-webkit-appearance: none;
		/* do not set border: none — that made YOU off look borderless vs BOT */
		border: 3px solid var(--wood);
	}
	.you-tray.off-locked {
		cursor: default;
		opacity: 0.85;
	}
	.tray.glow {
		box-shadow:
			0 0 0 3px var(--ui-to, var(--target)),
			0 0 20px var(--ui-to-glow, var(--target-glow)),
			inset 0 1px 0 #ffffff14;
		animation: glow 1.2s ease-in-out infinite;
	}
	.tray-lab {
		font: 700 0.65rem/1 system-ui;
		letter-spacing: 0.1em;
		color: var(--accent);
		opacity: 0.95;
		text-align: center;
	}
	.tray-chks {
		flex: 1;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: flex-start;
		gap: 2px;
		width: 100%;
		min-height: 0;
		/* clip was hiding checkers once ~8+ were stacked full-size */
		overflow: hidden;
		padding: 2px 0;
	}
	.you-tray .tray-chks {
		justify-content: flex-end;
	}
	/* 6–11: vertical stack with overlap so all stay visible */
	.tray-chks.dense {
		gap: 0;
		justify-content: center;
	}
	.you-tray .tray-chks.dense {
		justify-content: center;
	}
	.tray-chks.dense .chk:not(:first-child) {
		margin-top: calc(-0.45 * clamp(14px, 3.2vh, 28px));
	}
	/* 12–15: compact 3-column grid — all 15 fit without clipping */
	.tray-chks.full {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		grid-auto-rows: min-content;
		gap: 2px 3px;
		align-content: center;
		justify-items: center;
		padding: 4px 3px;
	}
	.tray-chks.full .chk {
		margin-top: 0 !important;
		width: 88%;
		max-width: 26px;
	}
	.tray-chks .chk {
		position: relative;
		left: auto;
		margin-left: 0;
		/* shrink when many borne off so a full stack still fits */
		width: clamp(12px, calc(72% * 7 / max(var(--n), 5)), 40px);
		max-width: 40px;
		aspect-ratio: 1;
		flex-shrink: 0;
		z-index: calc(2 + var(--j, 0));
	}
	.tray-n {
		font: 800 0.95rem/1 system-ui;
		text-shadow: 0 1px 2px #000a;
		flex-shrink: 0;
	}
	.tray-n.you {
		color: var(--count-you, var(--ui-num, #f5e6c8));
	}
	.tray-n.bot {
		color: var(--count-bot, var(--muted, #c8d4e0));
	}

	@keyframes popIn {
		from {
			transform: scale(0.5);
			opacity: 0.3;
		}
		to {
			transform: scale(1);
			opacity: 1;
		}
	}
	@keyframes glow {
		50% {
			opacity: 0.7;
			filter: brightness(1.15);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.from-indicator,
		.tray.glow {
			animation: none;
		}
	}
	@keyframes bounce {
		50% {
			transform: translateX(-50%) scale(1.15);
		}
	}
	@keyframes pulse {
		50% {
			opacity: 0.55;
		}
	}
	@keyframes dieToss {
		0% {
			transform: rotate(-18deg) scale(0.85);
		}
		50% {
			transform: rotate(12deg) scale(1.08);
		}
		100% {
			transform: rotate(0) scale(1);
		}
	}
	@media (max-width: 640px) {
		.table {
			grid-template-columns: 1fr 44px;
		}
		.row {
			grid-template-columns: 1fr 32px 1fr;
		}
	}

	/* Landscape phone — board fills short height; desktop unchanged */
	@media (max-height: 520px) and (orientation: landscape),
		(max-width: 900px) and (max-height: 500px) {
		.table {
			grid-template-columns: 1fr clamp(40px, 6.5vw, 64px);
			gap: 2px;
			padding: 1px 2px;
			padding-left: max(2px, env(safe-area-inset-left));
		}
		.board {
			border-width: 4px;
			border-radius: 6px;
		}
		.row {
			grid-template-columns: 1fr clamp(28px, 4vw, 44px) 1fr;
		}
		.mid {
			min-height: 44px;
			padding: 0.15rem 0.25rem;
			gap: 0.35rem;
		}
		.cube {
			width: 30px;
			height: 30px;
			border-radius: 6px;
			font-size: 0.78rem;
		}
		.cube.docked {
			width: 1.1rem;
			height: 1.1rem;
			font-size: 0.55rem;
		}
		.die {
			width: 44px;
			height: 44px;
			border-radius: 6px;
			padding: 4px;
		}
		.pip {
			width: 5px;
			height: 5px;
		}
		.pill {
			font-size: 0.58rem;
			padding: 0.22rem 0.45rem;
			max-width: 36vw;
		}
		.moves {
			font-size: 0.7rem;
		}
		.tray {
			padding: 0.2rem 0.1rem;
			border-width: 2px;
			border-radius: 7px;
			gap: 0.12rem;
		}
		.tray-lab {
			font-size: 0.52rem;
		}
		.tray-n {
			font-size: 0.72rem;
		}
		.tray-chks .chk {
			max-width: 28px;
		}
		.tray-chks.full .chk {
			max-width: 20px;
		}
		.num {
			font-size: 0.55rem;
		}
		.pt.top .chk {
			top: calc(6% + var(--j, 0) * clamp(12px, 3.2vh, 26px));
		}
		.pt.bot .chk {
			bottom: calc(6% + var(--j, 0) * clamp(12px, 3.2vh, 26px));
		}
		.chk {
			width: min(40px, 72%);
			margin-left: calc(min(40px, 72%) / -2);
		}
	}

	/* Portrait phone: full-width board, trays under it, larger checkers. */
	@media (max-width: 720px) and (orientation: portrait) {
		.table {
			grid-template-columns: 1fr;
			grid-template-rows: minmax(0, 1fr) 2.75rem;
			gap: 4px;
			padding-bottom: max(4px, env(safe-area-inset-bottom, 0px));
		}
		.offs {
			grid-template-columns: 1fr 1fr;
			grid-template-rows: 1fr;
			gap: 0.35rem;
			height: 2.75rem;
		}
		.tray {
			flex-direction: row;
			padding: 0.15rem 0.4rem;
			border-width: 2px;
			border-radius: 8px;
			gap: 0.35rem;
			height: 100%;
		}
		.tray-lab {
			font-size: 0.58rem;
		}
		.tray-n {
			font-size: 0.8rem;
		}
		.tray-chks {
			flex-direction: row;
			width: auto;
			flex: 1;
			padding: 0;
			justify-content: flex-start;
		}
		.you-tray .tray-chks {
			justify-content: flex-end;
		}
		.tray-chks.dense {
			justify-content: center;
		}
		.tray-chks.dense .chk:not(:first-child) {
			margin-top: 0;
			margin-left: -0.45rem;
		}
		.tray-chks.full {
			display: flex;
			flex-direction: row;
			flex-wrap: wrap;
			grid-template-columns: none;
			align-content: center;
			padding: 0;
			gap: 1px;
		}
		.tray-chks.full .chk {
			max-width: 18px;
			width: 18px;
		}
		.tray-chks .chk {
			max-width: 22px;
			width: clamp(12px, 4vw, 22px);
		}
		.row {
			grid-template-columns: 1fr 36px 1fr;
		}
		.mid {
			min-height: 44px;
			padding: 0.2rem 0.35rem;
			gap: 0.45rem;
		}
		.die {
			width: 44px;
			height: 44px;
		}
		.chk {
			width: min(48px, 92%);
			margin-left: calc(min(48px, 92%) / -2);
		}
		.pt.top .chk {
			top: calc(8% + var(--j, 0) * clamp(16px, 3.8vw, 34px));
		}
		.pt.bot .chk {
			bottom: calc(8% + var(--j, 0) * clamp(16px, 3.8vw, 34px));
		}
		.cnt.topc {
			top: calc(8% + 5 * clamp(16px, 3.8vw, 34px));
		}
		.cnt.botc {
			bottom: calc(8% + 5 * clamp(16px, 3.8vw, 34px));
		}
	}
</style>
