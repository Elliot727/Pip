<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import Board from '$lib/components/Board.svelte';
	import {
		applyPlay,
		applyPlays,
		cloneBoard,
		formatPlay,
		isTurnComplete,
		legalFroms,
		legalTos,
		matchingMoves,
		playsToDestination,
		startingBoard,
		type FlySpec,
		type LocalBoard
	} from '$lib/boardLogic';
	import { describeApiError, fetchQuizRating, type Move, type Play } from '$lib/api';
	import { playShortcut } from '$lib/keyboard';
	import {
		applyGradeToQuizHud,
		fetchQuizBoard,
		fetchQuizNext,
		lastQuizChange,
		quizHudCopy,
		quizPlayPrompt,
		QUIZ_LOADING,
		submitQuizAnswer,
		type QuizGrade,
		type QuizPosition
	} from '$lib/quiz';
	import { quizRatingText } from '$lib/analyze';
	import { getTheme, loadThemeId, themeStyle } from '$lib/themes';

	const themeCss = themeStyle(getTheme(loadThemeId()));

	let board = $state(null as LocalBoard | null);
	let startBoard = $state(null as LocalBoard | null);
	let position = $state(null as QuizPosition | null);
	let moves = $state([] as Move[]);
	let grade = $state(null as QuizGrade | null);
	let empty = $state('');
	let errMsg = $state(null as string | null);
	let loading = $state(true);
	let animating = $state(false);
	let selectedFrom = $state(null as number | null);
	let partial = $state([] as Play[]);
	let fly = $state(null as FlySpec | null);
	let flyWait = $state(null as (() => void) | null);
	let flyId = 0;
	let statusLine = $state('');
	let displayDice = $state([1, 1] as [number, number]);
	let diceRollId = $state(0);
	let quizTurn = $state('white' as 'white' | 'black');
	let liveRating = $state(null as number | null);
	let lastChange = $state(null as number | null);
	let ratingSeq = 0;
	const hud = $derived(quizHudCopy(liveRating, lastChange));

	const yourTurn = $derived(
		!!position && !grade && !empty && !loading && !animating && !!board
	);
	const selectableFrom = $derived(
		yourTurn && selectedFrom === null ? legalFroms(moves, partial) : selectedFrom !== null ? [selectedFrom] : []
	);
	const selectableTo = $derived(
		yourTurn && selectedFrom !== null ? legalTos(moves, partial, selectedFrom) : []
	);
	const bannerMsg = $derived.by(() => {
		if (errMsg) return errMsg;
		if (empty) return empty;
		if (grade) {
			const best = grade.best ? `Best: ${grade.best}` : 'Best play';
			const rating = quizRatingText(grade.rating, grade.ratingChange);
			if (grade.grade === 'top') return `Correct · top · rank ${grade.rank} · ${best}${rating}`;
			return `${grade.grade} · loss ${grade.loss.toFixed(3)} · rank ${grade.rank} · ${best}${rating}`;
		}
		if (position) return quizPlayPrompt(position);
		return QUIZ_LOADING;
	});

	onMount(() => {
		void loadRating();
		void loadNext();
	});

	async function loadRating() {
		const seq = ++ratingSeq;
		try {
			const data = await fetchQuizRating();
			if (seq !== ratingSeq) return;
			liveRating = data.rating;
			lastChange = lastQuizChange(data.attempts);
		} catch {
			// Keep the last known HUD rating; the board still loads.
		}
	}

	function movesLeft(): number {
		const matches = matchingMoves(moves, partial);
		if (!matches.length) return 0;
		return Math.max(0, (matches[0].plays?.length ?? 0) - partial.length);
	}

	function onFlyEnd() {
		const done = flyWait;
		if (!done) return;
		flyWait = null;
		done();
	}

	function animateFly(play: Play): Promise<void> {
		return new Promise((resolve) => {
			flyId += 1;
			const id = flyId;
			flyWait = resolve;
			fly = { id, play, color: 'w' };
			setTimeout(() => {
				if (fly?.id === id && flyWait) onFlyEnd();
			}, 1100);
		});
	}

	async function loadNext() {
		partial = [];
		selectedFrom = null;
		grade = null;
		empty = '';
		errMsg = null;
		statusLine = '';
		fly = null;
		loading = true;
		try {
			const next = await fetchQuizNext();
			if (next.kind === 'empty') {
				position = null;
				moves = [];
				startBoard = null;
				board = startingBoard();
				quizTurn = 'white';
				empty = 'The ranked quiz bank is empty. Curated positions will appear here once the bank is populated.';
				return;
			}
			const loaded = await fetchQuizBoard(next.position);
			position = next.position;
			moves = loaded.legalMoves;
			startBoard = loaded.board;
			board = cloneBoard(loaded.board);
			quizTurn = loaded.turn;
			displayDice = [...next.position.dice];
			diceRollId += 1;
		} catch (e) {
			position = null;
			moves = [];
			startBoard = null;
			board = null;
			quizTurn = 'white';
			errMsg = describeApiError(e);
		} finally {
			loading = false;
		}
	}

	async function score(plays: Play[]) {
		if (!position) return;
		loading = true;
		errMsg = null;
		try {
			const result = await submitQuizAnswer(position, plays);
			grade = result;
			ratingSeq += 1;
			const nextHud = applyGradeToQuizHud({ rating: liveRating, lastChange }, result);
			liveRating = nextHud.rating;
			lastChange = nextHud.lastChange;
		} catch (e) {
			errMsg = describeApiError(e);
			partial = [];
			selectedFrom = null;
			if (startBoard) board = cloneBoard(startBoard);
		} finally {
			loading = false;
		}
	}

	async function onPoint(id: number) {
		if (!yourTurn || !board) return;
		errMsg = null;
		const asFrom = id === 25 ? -999 : id;
		const asTo = id === 25 ? 0 : id;
		if (selectedFrom === null) {
			if (legalFroms(moves, partial).includes(asFrom) || (id === 0 && legalFroms(moves, partial).includes(0))) {
				selectedFrom = id === 25 ? null : id;
			}
			return;
		}
		if (id === selectedFrom) {
			selectedFrom = null;
			return;
		}
		const chain = playsToDestination(moves, partial, selectedFrom, asTo);
		if (!chain?.length) {
			const froms = legalFroms(moves, partial);
			selectedFrom = froms.includes(asFrom) ? asFrom : null;
			return;
		}
		selectedFrom = null;
		animating = true;
		let next = [...partial];
		try {
			for (const play of chain) {
				statusLine = `You: ${formatPlay(play)}`;
				await animateFly(play);
				if (!board) break;
				board = applyPlay(board, play, 'white');
				fly = null;
				next = [...next, play];
				partial = next;
			}
			const done = isTurnComplete(moves, next);
			if (done) await score(done.plays);
		} finally {
			animating = false;
			fly = null;
			statusLine = '';
		}
	}

	function undoPartial() {
		if (animating || !partial.length || grade || !startBoard) return;
		partial = partial.slice(0, -1);
		board = applyPlays(cloneBoard(startBoard), partial);
		selectedFrom = null;
	}

	function onPlayKey(e: KeyboardEvent) {
		const action = playShortcut(e);
		if (action === 'escape') selectedFrom = null;
		else if (action === 'undo') undoPartial();
	}
</script>

<svelte:window onkeydown={onPlayKey} />

<div class="app" style={themeCss}>
	<header class="chrome">
		<div class="brand">
			<span class="logo">PIP</span>
			<span class="mode">Ranked quiz</span>
		</div>
		<div class="hud">
			<div class="hud-card quiet">
				<strong>{hud.primary}</strong>
				<span>{hud.secondary}</span>
			</div>
		</div>
		<div class="actions">
			{#if partial.length && !grade}
				<button type="button" class="ghost" aria-label="Undo last play" onclick={undoPartial} disabled={animating}>Undo</button>
			{/if}
			{#if errMsg}
				<button type="button" class="new" aria-label="Retry quiz" onclick={() => loadNext()} disabled={loading || animating}>Retry</button>
			{:else if grade || empty}
				<button type="button" class="new" aria-label="Next quiz" onclick={() => loadNext()} disabled={loading || animating}>Next</button>
			{:else}
				<button type="button" class="ghost" aria-label="Skip quiz" onclick={() => loadNext()} disabled={loading || animating || !!partial.length}>
					Skip
				</button>
			{/if}
			<button type="button" class="ghost" aria-label="Exit quiz" onclick={() => goto('/')}>Exit</button>
		</div>
	</header>

	<div class="banner" class:err={!!errMsg} class:info={!errMsg && !!bannerMsg} class:empty={!bannerMsg}>
		<div class="banner-main">
			<span class="banner-cluster">
				{#if bannerMsg}
					<span class="banner-msg">{bannerMsg}</span>
				{:else}
					&nbsp;
				{/if}
			</span>
		</div>
		<div class="banner-rail" aria-hidden="true"></div>
	</div>

	<div class="stage">
		{#if board}
			<Board
				{board}
				dice={position ? [...displayDice] : []}
				diceKey={diceRollId}
				movesLeft={movesLeft()}
				{selectableFrom}
				{selectableTo}
				{selectedFrom}
				turn={quizTurn}
				youOnRoll={true}
				gameOver={false}
				disabled={!yourTurn}
				{fly}
				statusLine={empty ? 'No ranked positions stored' : statusLine}
				{onFlyEnd}
				onPoint={onPoint}
			/>
		{:else}
			<div class="loading">
				{#if errMsg}
					<p>{errMsg}</p>
					<button type="button" class="new" aria-label="Retry quiz" onclick={() => loadNext()} disabled={loading || animating}>Retry</button>
				{:else}
					{QUIZ_LOADING}
				{/if}
			</div>
		{/if}
	</div>
</div>

<style>
	:global(html),
	:global(body) {
		margin: 0;
		height: 100%;
		overflow: hidden;
		background: #0e0c0a;
		color: #f3ebe0;
		font-family: Inter, ui-sans-serif, -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif;
		font-size: 16px;
		font-weight: 400;
		-webkit-font-smoothing: antialiased;
		text-rendering: optimizeLegibility;
	}

	.app {
		--ui-1: 0.25rem;
		--ui-2: 0.5rem;
		--ui-3: 0.75rem;
		--ui-4: 1rem;
		--control-h: 2.125rem;
		--control-radius: 0.5625rem;
		height: 100%;
		max-height: 100%;
		display: grid;
		grid-template-rows: auto auto minmax(0, 1fr);
		min-height: 0;
		background: var(--app-bg, #0e0c0a);
		color: var(--ink, #f3ebe0);
		overflow: hidden;
	}

	.chrome {
		display: grid;
		grid-template-columns: 1fr auto 1fr;
		align-items: center;
		gap: 1.25rem 2rem;
		padding: 0.7rem clamp(1.25rem, 2.4vw, 2.5rem);
		background: linear-gradient(180deg, var(--chrome-0), var(--chrome-1));
		border-bottom: 1px solid var(--chrome-border);
		flex-shrink: 0;
		position: relative;
		z-index: 50;
		overflow: visible;
		min-height: 4rem;
	}
	.brand {
		display: flex;
		align-items: center;
		gap: 0.7rem;
		min-width: 0;
		justify-self: start;
	}
	.logo {
		font-weight: 900;
		font-size: 1.2rem;
		letter-spacing: 0.18em;
		color: var(--accent);
		line-height: 1;
	}
	.mode {
		font-size: 0.78rem;
		font-weight: 650;
		color: var(--muted);
		white-space: nowrap;
	}
	.hud {
		justify-self: center;
		min-width: 0;
	}
	.hud-card {
		display: flex;
		align-items: center;
		gap: 1.15rem;
		padding: 0.42rem 1rem;
		border-radius: 999px;
		border: 1px solid color-mix(in srgb, var(--chrome-border) 85%, transparent);
		background: color-mix(in srgb, var(--chrome-1) 55%, #000);
		box-shadow: inset 0 1px 0 #fff1;
		white-space: nowrap;
	}
	.hud-card.quiet {
		gap: 0.85rem;
		color: var(--muted);
		font-size: 0.82rem;
	}
	.hud-card.quiet strong {
		color: var(--ink);
		font-weight: 750;
	}
	.actions {
		display: flex;
		gap: var(--ui-2);
		align-items: center;
		justify-self: end;
		justify-content: flex-end;
		min-width: 0;
	}
	.new,
	.ghost {
		border: none;
		border-radius: var(--control-radius);
		min-height: var(--control-h);
		padding: 0.4rem 0.8rem;
		cursor: pointer;
		font-family: inherit;
		font-size: 0.8125rem;
		font-weight: 650;
		line-height: 1.15;
		letter-spacing: 0.005em;
	}
	.new {
		background: linear-gradient(180deg, var(--btn-hi), var(--btn));
		color: #f4fff9;
		box-shadow: 0 1px 0 #ffffff22 inset, 0 2px 8px #0006;
	}
	.new:hover:not(:disabled) {
		filter: brightness(1.08);
	}
	.new:disabled {
		opacity: 0.5;
		cursor: wait;
	}
	.ghost {
		background: transparent;
		color: var(--accent);
		border: 1px solid color-mix(in srgb, var(--accent) 45%, transparent);
	}
	.ghost:hover:not(:disabled) {
		background: color-mix(in srgb, var(--accent) 10%, transparent);
		border-color: color-mix(in srgb, var(--accent) 70%, transparent);
	}
	.new:focus-visible,
	.ghost:focus-visible {
		outline: 2px solid var(--accent);
		outline-offset: 2px;
	}

	.banner {
		display: grid;
		grid-template-columns: 1fr clamp(56px, 7.5vw, 96px);
		gap: clamp(4px, 0.6vw, 10px);
		align-items: center;
		margin: 0;
		padding: 0 clamp(2px, 0.5vw, 8px);
		height: 1.65rem;
		font-size: 0.75rem;
		overflow: hidden;
		white-space: nowrap;
		background: var(--banner-bg);
		color: var(--banner-fg);
		flex-shrink: 0;
	}
	.banner-main {
		display: flex;
		justify-content: center;
		align-items: center;
		min-width: 0;
		height: 100%;
	}
	.banner-cluster {
		display: flex;
		align-items: baseline;
		justify-content: center;
		gap: 0.45rem;
		min-width: 0;
		max-width: 100%;
		overflow: hidden;
	}
	.banner-msg {
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.banner-rail {
		min-width: 0;
	}
	.banner.err {
		background: #3d1818;
		color: #f0b4b4;
	}
	.banner.info {
		background: var(--banner-bg);
		color: var(--banner-fg);
	}
	.banner.empty {
		background: var(--chrome-1);
		color: transparent;
	}

	.stage {
		min-height: 0;
		height: 100%;
		max-height: 100%;
		overflow: hidden;
		position: relative;
		z-index: 1;
		display: flex;
		flex-direction: column;
	}
	.stage > :global(*) {
		flex: 1;
		min-height: 0;
	}
	.loading {
		height: 100%;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: var(--ui-3);
		color: var(--muted);
		font-size: 1.1rem;
		text-align: center;
		padding: var(--ui-4);
	}
	.loading p {
		margin: 0;
		max-width: 22rem;
	}

	@media (max-width: 1280px) {
		.chrome {
			grid-template-columns: auto 1fr auto;
			gap: 0.75rem 1rem;
			padding: 0.5rem 1rem;
			min-height: 3.4rem;
		}
		.hud-card {
			gap: 0.75rem;
			padding: 0.32rem 0.75rem;
		}
	}
	@media (max-width: 720px) {
		.app {
			--control-h: 2.75rem;
			padding-top: env(safe-area-inset-top, 0);
		}
		.chrome {
			display: grid;
			grid-template-columns: auto minmax(0, 1fr) auto;
			align-items: center;
			gap: 0.35rem 0.45rem;
			padding: 0.35rem 0.55rem;
			padding-left: max(0.55rem, env(safe-area-inset-left));
			padding-right: max(0.55rem, env(safe-area-inset-right));
			min-height: 0;
		}
		.brand {
			min-width: 0;
			gap: 0.35rem;
		}
		.logo {
			font-size: 1.05rem;
		}
		.hud {
			min-width: 0;
			width: auto;
			justify-self: center;
		}
		.hud-card {
			width: auto;
			max-width: 100%;
			justify-content: center;
			border-radius: 10px;
			padding: 0.28rem 0.55rem;
			gap: 0.4rem;
			overflow: hidden;
		}
		.actions {
			flex-wrap: wrap;
			justify-content: flex-end;
			gap: 0.35rem;
			margin-left: 0;
		}
		.new,
		.ghost {
			min-height: 44px;
			min-width: 44px;
			padding: 0.38rem 0.65rem;
			font-size: 0.78rem;
		}
		.banner {
			height: 1.25rem;
			line-height: 1.25rem;
			font-size: 0.68rem;
		}
	}
	@media (min-width: 721px) and (max-height: 820px) {
		.chrome {
			min-height: 0;
			padding-top: 0.35rem;
			padding-bottom: 0.3rem;
			row-gap: 0.35rem;
		}
		.app {
			--control-h: 2rem;
		}
		.hud-card {
			padding: 0.28rem 0.8rem;
		}
		.banner {
			height: 1.25rem;
			line-height: 1.25rem;
		}
	}
</style>
