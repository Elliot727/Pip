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
	import {
		analyzePosition,
		describeApiError,
		fetchQuizRating,
		type Move,
		type Play
	} from '$lib/api';
	import { COACH_TAGS } from '$lib/coach';
	import { playShortcut } from '$lib/keyboard';
	import PackPicker from '$lib/components/PackPicker.svelte';
	import { loadPackId, packEmptyMessage, savePackId, type PackId } from '$lib/packs';
	import {
		afterQuizAnswer,
		applyGradeToQuizHud,
		fetchQuizBoard,
		fetchQuizNext,
		lastQuizChange,
		parseQuizSource,
		parseQuizTag,
		quizBoardEmptyStatus,
		quizEmptyCopy,
		quizHudCopy,
		quizLoadingCopy,
		quizPlayPrompt,
		quizTagLabel,
		submitQuizAnswer,
		type QuizGrade,
		type QuizPosition,
		type QuizSource
	} from '$lib/quiz';
	import {
		analyzePayload,
		highlightedRank,
		moveGrade,
		normalizeAnalysis,
		quizRatingText,
		type AnalysisView
	} from '$lib/analyze';
	import { formatEquity, formatWGB } from '$lib/boardLogic';
	import { gradeWord } from '$lib/grades';
	import { getTheme, loadThemeId, themeStyle } from '$lib/themes';
	import { placeFixedMenu } from '$lib/placeMenu';
	import { chromeDensity, chromeShowsQuizFilters } from '$lib/chromeDensity';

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
	let source = $state('ranked' as QuizSource);
	let quizTier = $state('' as '' | 'core' | 'advanced');
	let tag = $state('');
	let loadSeq = 0;
	let pack = $state(loadPackId());
	let analysis = $state(null as AnalysisView | null);
	let analysisChosen = $state(0);
	let analysisListCollapsed = $state(false);
	const hud = $derived(quizHudCopy(liveRating, lastChange));
	const analysisPlayedRank = $derived(
		analysis ? highlightedRank(analysis.playedIndex, analysis.candidates.length) : null
	);
	function pointsInPlays(plays: Play[]): number[] {
		return [...new Set(plays.flatMap((p) => [p.from, p.to]).filter((n) => n > 0))];
	}
	const analysisBestPoints = $derived(
		analysis?.candidates[analysis.bestIndex]?.plays
			? pointsInPlays(analysis.candidates[analysis.bestIndex].plays)
			: []
	);
	const analysisPlayedPoints = $derived(
		analysisPlayedRank != null && analysis?.candidates[analysisPlayedRank]?.plays
			? pointsInPlays(analysis.candidates[analysisPlayedRank].plays)
			: []
	);
	const shownBoard = $derived(analysis && startBoard ? startBoard : board);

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
		return quizLoadingCopy(source);
	});

	onMount(() => {
		readQuizPrefs();
		void loadRating();
		void loadNext();
	});

	function readQuizPrefs() {
		try {
			source = parseQuizSource(localStorage.getItem('pip-quiz-source-v1'));
			tag = parseQuizTag(localStorage.getItem('pip-quiz-tag-v1'));
		} catch {
			// private mode
		}
	}

	function persistQuizPrefs() {
		try {
			localStorage.setItem('pip-quiz-source-v1', source);
			localStorage.setItem('pip-quiz-tag-v1', tag);
		} catch {
			// private mode
		}
	}

	function onSourceChange(e: Event) {
		source = parseQuizSource((e.currentTarget as HTMLSelectElement).value);
		persistQuizPrefs();
		void loadNext();
	}

	function onTagChange(e: Event) {
		tag = parseQuizTag((e.currentTarget as HTMLSelectElement).value);
		persistQuizPrefs();
		if (source === 'ranked') return;
		void loadNext();
	}

	function onTierChange(e: Event) {
		const v = (e.currentTarget as HTMLSelectElement).value;
		const next = v === 'core' || v === 'advanced' ? v : '';
		if (next === quizTier) return;
		quizTier = next;
		if (source !== 'ranked') return;
		void loadNext();
	}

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
		const seq = ++loadSeq;
		partial = [];
		selectedFrom = null;
		grade = null;
		analysis = null;
		empty = '';
		errMsg = null;
		statusLine = '';
		fly = null;
		loading = true;
		try {
			const next = await fetchQuizNext(fetch, {
				source,
				tier: source === 'ranked' ? quizTier || undefined : undefined,
				tag: source === 'ranked' ? undefined : tag || undefined,
				family: source === 'ranked' ? pack || undefined : undefined
			});
			if (seq !== loadSeq) return;
			if (next.kind === 'empty') {
				position = null;
				moves = [];
				startBoard = null;
				board = startingBoard();
				quizTurn = 'white';
				empty =
					source === 'ranked' && pack
						? packEmptyMessage(pack)
						: quizEmptyCopy(source, source === 'ranked' ? '' : tag, source === 'ranked' ? quizTier : '');
				return;
			}
			const loaded = await fetchQuizBoard(next.position);
			if (seq !== loadSeq) return;
			position = next.position;
			moves = loaded.legalMoves;
			startBoard = loaded.board;
			board = cloneBoard(loaded.board);
			quizTurn = loaded.turn;
			displayDice = [...next.position.dice];
			diceRollId += 1;
		} catch (e) {
			if (seq !== loadSeq) return;
			position = null;
			moves = [];
			startBoard = null;
			board = null;
			quizTurn = 'white';
			errMsg = describeApiError(e);
		} finally {
			if (seq === loadSeq) loading = false;
		}
	}

	async function score(plays: Play[]) {
		if (!position) return;
		loading = true;
		errMsg = null;
		try {
			const result = await submitQuizAnswer(position, plays);
			grade = result;
			afterQuizAnswer(source, position, result);
			ratingSeq += 1;
			const nextHud = applyGradeToQuizHud({ rating: liveRating, lastChange }, result);
			liveRating = nextHud.rating;
			lastChange = nextHud.lastChange;
			try {
				const ranked = normalizeAnalysis(
					await analyzePosition(analyzePayload(position.xgid, position.dice, plays))
				);
				analysis = ranked;
				analysisChosen = highlightedRank(ranked.playedIndex, ranked.candidates.length) ?? Math.max(0, ranked.bestIndex);
				analysisListCollapsed = false;
			} catch {
				analysis = null;
			}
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

	function setPack(id: PackId) {
		if (id === pack) return;
		pack = id;
		savePackId(id);
		void loadNext();
	}

	let moreOpen = $state(false);
	let moreBtn: HTMLButtonElement | undefined = $state();
	let moreMenuStyle = $state('');
	let viewportW = $state(1280);
	const showQuizFilters = $derived(chromeShowsQuizFilters(chromeDensity(viewportW)));

	function placeMoreMenu() {
		if (!moreBtn) return;
		if (window.innerWidth <= 720) {
			moreMenuStyle = '';
			return;
		}
		moreMenuStyle = placeFixedMenu(moreBtn, { width: 280, minHeight: 180 });
	}

	$effect(() => {
		if (!moreOpen) return;
		void Promise.resolve().then(() => placeMoreMenu());
	});
</script>

<svelte:window
	bind:innerWidth={viewportW}
	onkeydown={onPlayKey}
	onresize={() => moreOpen && placeMoreMenu()}
/>

<div class="app" style={themeCss}>
	<header class="chrome">
		<div class="brand">
			<span class="logo">PIP</span>
			<span class="mode">Quiz</span>
		</div>
		<div class="hud">
			<div class="hud-card quiet">
				<strong>{hud.primary}</strong>
				<span>{hud.secondary}</span>
			</div>
		</div>
		<div class="actions">
			{#if showQuizFilters}
				<select
					class="speed"
					aria-label="Quiz source"
					title="Ranked bank or a saved decision"
					value={source}
					disabled={loading || animating}
					onchange={onSourceChange}
				>
					<option value="ranked">Ranked</option>
					<option value="mine">Mine</option>
					<option value="bot">Bot</option>
					<option value="mixed">Mixed</option>
				</select>
				<PackPicker
					value={pack}
					onChange={setPack}
					disabled={loading || animating || source !== 'ranked'}
				/>
				<select
					class="speed"
					aria-label="Quiz difficulty"
					title={source === 'ranked' ? 'Core or advanced ranked bank' : 'Difficulty applies to the ranked bank'}
					value={quizTier}
					disabled={loading || animating || source !== 'ranked'}
					onchange={onTierChange}
				>
					<option value="">All</option>
					<option value="core">Core</option>
					<option value="advanced">Advanced</option>
				</select>
				<select
					class="speed"
					aria-label="Skill tag"
					title={source === 'ranked' ? 'Skill tags apply to saved games' : 'Filter saved decisions by skill'}
					value={tag}
					disabled={loading || animating || source === 'ranked'}
					onchange={onTagChange}
				>
					<option value="">Any skill</option>
					{#each COACH_TAGS as skill}
						<option value={skill}>{quizTagLabel(skill)}</option>
					{/each}
				</select>
			{/if}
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
			{#if !showQuizFilters}
				<div class="more-wrap">
					<button
						type="button"
						class="ghost more-btn"
						bind:this={moreBtn}
						aria-expanded={moreOpen}
						aria-haspopup="menu"
						onclick={() => (moreOpen = !moreOpen)}
						title="More"
					>
						···
					</button>
					{#if moreOpen}
						<button
							type="button"
							class="more-backdrop"
							aria-label="Close menu"
							onclick={() => (moreOpen = false)}
						></button>
						<ul class="more-menu" role="menu" style={moreMenuStyle}>
							<li class="more-chrome">
								<span class="more-lab">Source</span>
								<select class="speed" aria-label="Quiz source" value={source} disabled={loading || animating} onchange={onSourceChange}>
									<option value="ranked">Ranked</option>
									<option value="mine">Mine</option>
									<option value="bot">Bot</option>
									<option value="mixed">Mixed</option>
								</select>
							</li>
							<li class="more-chrome">
								<span class="more-lab">Pack</span>
								<PackPicker
									value={pack}
									onChange={(id) => {
										setPack(id);
										moreOpen = false;
									}}
									disabled={loading || animating || source !== 'ranked'}
								/>
							</li>
							<li class="more-chrome">
								<span class="more-lab">Difficulty</span>
								<select class="speed" aria-label="Quiz difficulty" value={quizTier} disabled={loading || animating || source !== 'ranked'} onchange={onTierChange}>
									<option value="">All</option>
									<option value="core">Core</option>
									<option value="advanced">Advanced</option>
								</select>
							</li>
							<li class="more-chrome">
								<span class="more-lab">Skill</span>
								<select class="speed" aria-label="Skill tag" value={tag} disabled={loading || animating || source === 'ranked'} onchange={onTagChange}>
									<option value="">Any skill</option>
									{#each COACH_TAGS as skill}
										<option value={skill}>{quizTagLabel(skill)}</option>
									{/each}
								</select>
							</li>
						</ul>
					{/if}
				</div>
			{/if}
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

	<div class="stage" class:split={!!analysis}>
		{#if shownBoard}
			<Board
				board={shownBoard}
				dice={position ? [...displayDice] : []}
				diceKey={diceRollId}
				movesLeft={movesLeft()}
				{selectableFrom}
				{selectableTo}
				{selectedFrom}
				analysisBestPoints={analysis ? analysisBestPoints : []}
				analysisPlayedPoints={analysis ? analysisPlayedPoints : []}
				turn={quizTurn}
				youOnRoll={true}
				gameOver={false}
				disabled={!yourTurn}
				{fly}
				statusLine={empty ? quizBoardEmptyStatus(source) : statusLine}
				{onFlyEnd}
				onPoint={onPoint}
			/>
			{#if analysis}
				<aside class="cand-pane" class:collapsed={analysisListCollapsed} aria-label="Ranked moves">
					<button
						type="button"
						class="ghost cand-toggle"
						onclick={() => (analysisListCollapsed = !analysisListCollapsed)}
					>
						{analysisListCollapsed ? 'Show moves' : 'Hide moves'}
					</button>
					<div class="analysis-legend" aria-label="Board comparison legend">
						<span><i class="legend-swatch best"></i>Best move</span>
						{#if analysisPlayedRank != null}<span><i class="legend-swatch played"></i>Played move</span>{/if}
					</div>
					{#if analysis.candidates.length === 0}
						<p class="cand-empty">No legal move</p>
					{:else}
						<ol class="cand-list">
							{#each analysis.candidates as candidate, i}
								{@const label = moveGrade(candidate.loss)}
								<li>
									<button
										type="button"
										class:played={i === analysisPlayedRank}
										class:chosen={i === analysisChosen}
										aria-pressed={i === analysisChosen}
										onclick={() => (analysisChosen = i)}
									>
										<span
											class="grade-inline"
											class:top={label === 'top'}
											class:good={label === 'good'}
											class:doubtful={label === 'doubtful'}
											class:error={label === 'error'}
											class:blunder={label === 'blunder'}
										>
											<strong>{gradeWord(label)}</strong>
											<span class="g-loss">{candidate.loss.toFixed(3)}</span>
										</span>
										<span>{i + 1}. {candidate.notation || 'pass'} · {formatEquity(candidate.equity)}</span>
										<span class="g-wgb">{formatWGB(candidate.win, candidate.gammon, candidate.backgammon)}</span>
										{#if i === analysisPlayedRank}<span>Played</span>{/if}
									</button>
								</li>
							{/each}
						</ol>
					{/if}
				</aside>
			{/if}
		{:else}
			<div class="loading">
				{#if errMsg}
					<p>{errMsg}</p>
					<button type="button" class="new" aria-label="Retry quiz" onclick={() => loadNext()} disabled={loading || animating}>Retry</button>
				{:else}
					{quizLoadingCopy(source)}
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
		grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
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
		min-width: 0;
		width: 100%;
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
		flex-wrap: nowrap;
		gap: var(--ui-2);
		align-items: center;
		justify-self: end;
		justify-content: flex-end;
		min-width: 0;
		max-width: 100%;
	}
	.more-wrap {
		display: block;
		position: relative;
		flex-shrink: 0;
	}
	.more-btn {
		min-width: 2.25rem;
		padding-left: 0.45rem;
		padding-right: 0.45rem;
		letter-spacing: 0.06em;
	}
	.more-backdrop {
		position: fixed;
		inset: 0;
		z-index: 20000;
		border: none;
		padding: 0;
		margin: 0;
		background: transparent;
	}
	.more-menu {
		position: fixed;
		z-index: 20001;
		margin: 0;
		padding: var(--ui-2);
		list-style: none;
		min-width: 12rem;
		max-height: min(70dvh, calc(100dvh - 5rem));
		overflow-x: hidden;
		overflow-y: auto;
		background: var(--chrome-0, #241810);
		border: 1px solid var(--chrome-border, #3d2e22);
		border-radius: 10px;
		box-shadow: 0 12px 32px #000c;
	}
	.more-chrome {
		display: flex;
		flex-direction: column;
		align-items: stretch;
		gap: 0.35rem;
		padding: var(--ui-2) var(--ui-3);
		border-bottom: 1px solid color-mix(in srgb, var(--chrome-border, #3d2e22) 80%, transparent);
	}
	.more-chrome :global(.picker),
	.more-chrome .speed {
		width: 100%;
		max-width: 100%;
	}
	.more-lab {
		font-size: 0.7rem;
		font-weight: 700;
		color: var(--muted, #a89888);
		text-transform: uppercase;
		letter-spacing: 0.06em;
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
	.speed:disabled {
		opacity: 0.5;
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
	.stage.split {
		display: grid;
		grid-template-columns: minmax(0, 1fr) min(22rem, 34vw);
	}
	.cand-pane {
		min-height: 0;
		overflow: auto;
		border-left: 1px solid var(--chrome-border);
		background: var(--chrome-0);
		padding: var(--ui-2);
	}
	.analysis-legend {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem 0.8rem;
		padding: 0.35rem 0.2rem 0.55rem;
		color: var(--muted);
		font-size: 0.7rem;
	}
	.analysis-legend span { display: inline-flex; align-items: center; gap: 0.3rem; }
	.legend-swatch { width: 0.65rem; height: 0.65rem; border: 2px solid; border-radius: 3px; }
	.legend-swatch.best { border-color: #69e39a; }
	.legend-swatch.played { border-color: #ff9b66; }
	.cand-list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--ui-2);
	}
	.cand-list button {
		width: 100%;
		text-align: left;
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 0.35rem 0.55rem;
		padding: var(--ui-3);
		border-radius: 10px;
		border: 1px solid var(--chrome-border);
		background: color-mix(in srgb, var(--chrome-1) 80%, #000);
		color: inherit;
		cursor: pointer;
		font: inherit;
		font-size: 0.8rem;
		font-variant-numeric: tabular-nums;
	}
	.cand-list button:hover,
	.cand-list button.chosen {
		border-color: var(--accent);
	}
	.cand-list button.played {
		outline: 1px solid var(--accent);
		background: color-mix(in srgb, var(--accent) 14%, #000);
	}
	.cand-empty {
		margin: 0;
		color: var(--muted);
		font-size: 0.85rem;
		padding: var(--ui-3);
	}
	.cand-toggle {
		display: none;
	}
	.grade-inline {
		display: inline-flex;
		align-items: baseline;
		gap: 0.35rem;
		flex-shrink: 0;
	}
	.grade-inline strong {
		font-size: 0.68rem;
		font-weight: 800;
		letter-spacing: 0.07em;
		text-transform: uppercase;
	}
	.grade-inline.top strong { color: var(--ui-to, #7dcea0); }
	.grade-inline.good strong { color: #b8d47a; }
	.grade-inline.doubtful strong { color: var(--accent, #e8c57a); }
	.grade-inline.error strong { color: #e09050; }
	.grade-inline.blunder strong { color: #e07070; }
	.g-loss {
		font-variant-numeric: tabular-nums;
		font-weight: 800;
		color: var(--ink);
	}
	.g-wgb {
		font-variant-numeric: tabular-nums;
		font-weight: 650;
		font-size: 0.78em;
		color: var(--muted, #a89888);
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
			display: flex;
			flex-wrap: wrap;
			align-items: center;
			gap: 0.75rem 1rem;
			padding: 0.5rem 1rem;
			min-height: 3.4rem;
		}
		.hud {
			order: 3;
			flex: 1 1 100%;
			width: 100%;
		}
		.actions {
			flex: 1 1 auto;
			flex-wrap: nowrap;
			margin-left: auto;
			max-width: 100%;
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
			display: flex;
			flex-wrap: wrap;
			align-items: center;
			gap: 0.3rem 0.45rem;
			padding: 0.35rem 0.55rem;
			padding-left: max(0.55rem, env(safe-area-inset-left));
			padding-right: max(0.55rem, env(safe-area-inset-right));
			min-height: 0;
		}
		.brand {
			flex: 0 1 auto;
			min-width: 0;
			gap: 0.35rem;
		}
		.logo {
			font-size: 1.05rem;
		}
		.hud {
			order: 3;
			flex: 1 1 100%;
			width: 100%;
		}
		.hud-card {
			width: 100%;
			max-width: 100%;
			justify-content: space-between;
			border-radius: 10px;
			padding: 0.18rem 0.55rem;
			gap: 0.4rem;
			overflow: hidden;
		}
		.hud-card.quiet span {
			overflow: hidden;
			text-overflow: ellipsis;
			white-space: nowrap;
		}
		.actions {
			flex: 1 1 auto;
			flex-wrap: nowrap;
			justify-content: flex-end;
			gap: 0.35rem;
			margin-left: auto;
			max-width: 100%;
			min-width: 0;
		}
		.more-backdrop {
			background: #0008;
		}
		.more-menu {
			position: fixed;
			top: auto;
			right: 0;
			left: 0;
			bottom: 0;
			min-width: 0;
			width: auto;
			max-height: min(72dvh, calc(100dvh - 4.5rem));
			border-radius: 10px 10px 0 0;
			padding: var(--ui-3) var(--ui-3) max(var(--ui-4), env(safe-area-inset-bottom));
		}
		.more-btn {
			min-height: 44px;
			min-width: 44px;
		}
		.new,
		.ghost,
		.speed {
			min-height: 44px;
			min-width: 44px;
		}
		.new,
		.ghost {
			padding: 0.38rem 0.65rem;
			font-size: 0.78rem;
		}
		.banner {
			height: 1.25rem;
			line-height: 1.25rem;
			font-size: 0.68rem;
		}
		.stage.split {
			grid-template-columns: 1fr;
			grid-template-rows: minmax(0, 1fr) auto;
		}
		.cand-pane {
			position: relative;
			border-left: none;
			border-top: 1px solid var(--chrome-border);
			background: color-mix(in srgb, var(--chrome-0) 94%, transparent);
			height: auto;
			max-height: min(28vh, 12.5rem);
			padding-bottom: max(var(--ui-2), env(safe-area-inset-bottom));
		}
		.cand-pane.collapsed {
			max-height: none;
			overflow: hidden;
			padding-bottom: max(var(--ui-1), env(safe-area-inset-bottom));
		}
		.cand-pane.collapsed .analysis-legend,
		.cand-pane.collapsed .cand-list,
		.cand-pane.collapsed .cand-empty {
			display: none;
		}
		.cand-toggle {
			display: flex;
			align-items: center;
			justify-content: center;
			width: 100%;
			min-height: 44px;
			margin-bottom: 0;
		}
		.cand-pane:not(.collapsed) .cand-toggle {
			margin-bottom: var(--ui-2);
		}
		.cand-list button {
			min-height: 44px;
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
