<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import Board from '$lib/components/Board.svelte';
	import { startingBoard, type LocalBoard } from '$lib/boardLogic';
	import { describeApiError } from '$lib/api';
	import {
		CUBE_QUIZ_LOADING,
		cubeActionLabel,
		cubeQuizActions,
		cubeQuizBanner,
		cubeQuizPrompt,
		fetchCubeQuizBoard,
		fetchCubeQuizNext,
		isCubeQuizAction,
		submitCubeQuizAnswer,
		type CubeQuizAction,
		type CubeQuizPosition
	} from '$lib/cubeQuiz';
	import { getTheme, loadThemeId, themeStyle } from '$lib/themes';
	import type { QuizGrade } from '$lib/quiz';

	const themeCss = themeStyle(getTheme(loadThemeId()));

	let board = $state(null as LocalBoard | null);
	let position = $state(null as CubeQuizPosition | null);
	let grade = $state(null as QuizGrade | null);
	let empty = $state('');
	let errMsg = $state(null as string | null);
	let loading = $state(true);
	let quizTurn = $state('white' as 'white' | 'black');
	let cubeValue = $state(1);
	let cubeOwner = $state('centre');
	let pendingDouble = $state('');
	const deciding = $derived(!!position && !grade && !empty && !loading && !!board);
	const actions = $derived(position ? cubeQuizActions(position.role) : []);
	const hudSecondary = $derived(
		grade
			? isCubeQuizAction(grade.best)
				? cubeActionLabel(grade.best)
				: grade.best
			: position
				? cubeQuizPrompt(position.role)
				: '—'
	);
	const bannerMsg = $derived.by(() => {
		if (errMsg) return errMsg;
		if (empty) return empty;
		if (grade) return cubeQuizBanner(grade);
		if (position) return cubeQuizPrompt(position.role);
		return CUBE_QUIZ_LOADING;
	});

	onMount(() => {
		void loadNext();
	});

	async function loadNext() {
		grade = null;
		empty = '';
		errMsg = null;
		loading = true;
		pendingDouble = '';
		try {
			const next = await fetchCubeQuizNext();
			if (next.kind === 'empty') {
				position = null;
				board = startingBoard();
				quizTurn = 'white';
				cubeValue = 1;
				cubeOwner = 'centre';
				empty =
					'The cube quiz bank is empty. Curated cube positions will appear here once the bank is populated.';
				return;
			}
			const loaded = await fetchCubeQuizBoard(next.position);
			position = next.position;
			board = loaded.board;
			quizTurn = loaded.turn;
			cubeValue = loaded.cubeValue;
			cubeOwner = loaded.cubeOwner;
			pendingDouble = loaded.pendingDouble;
		} catch (e) {
			position = null;
			board = null;
			quizTurn = 'white';
			errMsg = describeApiError(e);
		} finally {
			loading = false;
		}
	}

	async function choose(action: CubeQuizAction) {
		if (!position || !deciding) return;
		loading = true;
		errMsg = null;
		try {
			grade = await submitCubeQuizAnswer(position, action);
		} catch (e) {
			errMsg = describeApiError(e);
		} finally {
			loading = false;
		}
	}
</script>

<div class="app" style={themeCss}>
	<header class="chrome">
		<div class="brand">
			<span class="logo">PIP</span>
			<span class="mode">Cube quiz</span>
		</div>
		<div class="hud">
			<div class="hud-card quiet">
				<strong>Cube quiz</strong>
				<span>{hudSecondary}</span>
			</div>
		</div>
		<div class="actions">
			{#if deciding}
				{#each actions as action (action)}
					<button
						type="button"
						class="ghost"
						aria-label={cubeActionLabel(action)}
						onclick={() => choose(action)}
						disabled={loading}
					>
						{cubeActionLabel(action)}
					</button>
				{/each}
			{/if}
			{#if errMsg}
				<button type="button" class="new" aria-label="Retry cube quiz" onclick={() => loadNext()} disabled={loading}>Retry</button>
			{:else if grade || empty}
				<button type="button" class="new" aria-label="Next cube quiz" onclick={() => loadNext()} disabled={loading}>Next</button>
			{:else}
				<button
					type="button"
					class="ghost"
					aria-label="Skip cube quiz"
					onclick={() => loadNext()}
					disabled={loading || !position}
				>
					Skip
				</button>
			{/if}
			<button type="button" class="ghost" aria-label="Exit cube quiz" onclick={() => goto('/')}>Exit</button>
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
				dice={[]}
				movesLeft={0}
				selectableFrom={[]}
				selectableTo={[]}
				selectedFrom={null}
				turn={quizTurn}
				youOnRoll={true}
				gameOver={false}
				disabled={true}
				statusLine={empty ? 'No cube positions stored' : ''}
				onPoint={() => {}}
				{cubeValue}
				{cubeOwner}
				{pendingDouble}
			/>
		{:else}
			<div class="loading">
				{#if errMsg}
					<p>{errMsg}</p>
					<button type="button" class="new" aria-label="Retry cube quiz" onclick={() => loadNext()} disabled={loading}>Retry</button>
				{:else}
					{CUBE_QUIZ_LOADING}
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
		grid-template-columns: auto minmax(0, 1fr) auto;
		grid-template-areas: 'brand hud tools';
		align-items: center;
		gap: 0.55rem 1.25rem;
		padding: 0.55rem clamp(1.25rem, 2.4vw, 2.5rem) 0.65rem;
		background: linear-gradient(180deg, var(--chrome-0), var(--chrome-1));
		border-bottom: 1px solid var(--chrome-border);
		flex-shrink: 0;
		position: relative;
		z-index: 50;
		overflow: visible;
		min-height: 0;
		min-width: 0;
		width: 100%;
	}
	.brand {
		grid-area: brand;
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
		grid-area: hud;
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
		grid-area: tools;
		display: flex;
		flex-wrap: nowrap;
		gap: var(--ui-2);
		align-items: center;
		justify-self: end;
		justify-content: flex-end;
		min-width: 0;
		max-width: 100%;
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
			grid-template-columns: auto minmax(0, 1fr);
			grid-template-areas:
				'brand hud'
				'tools tools';
			gap: 0.45rem 0.85rem;
			padding: 0.45rem 1rem 0.55rem;
		}
		.actions {
			justify-self: end;
			flex-wrap: wrap;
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
			grid-template-columns: auto minmax(0, 1fr);
			grid-template-areas:
				'brand hud'
				'tools tools';
			gap: 0.35rem 0.45rem;
			padding: 0.35rem 0.55rem 0.45rem;
			padding-left: max(0.55rem, env(safe-area-inset-left));
			padding-right: max(0.55rem, env(safe-area-inset-right));
		}
		.brand {
			min-width: 0;
			gap: 0.35rem;
		}
		.logo {
			font-size: 1.05rem;
		}
		.hud {
			justify-self: stretch;
			width: 100%;
			min-width: 0;
		}
		.hud-card {
			width: 100%;
			max-width: 100%;
			justify-content: center;
			border-radius: 10px;
			padding: 0.28rem 0.55rem;
			gap: 0.4rem;
			overflow: hidden;
		}
		.actions {
			justify-self: stretch;
			flex-wrap: wrap;
			justify-content: flex-end;
			gap: 0.35rem;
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
