<script lang="ts">
	import { tick } from 'svelte';
	import BotPicker from '$lib/components/BotPicker.svelte';
	import ColorPicker from '$lib/components/ColorPicker.svelte';
	import FormatPicker from '$lib/components/FormatPicker.svelte';
	import StylePicker from '$lib/components/StylePicker.svelte';
	import ThemePicker from '$lib/components/ThemePicker.svelte';
	import SpectatorPanel from '$lib/components/SpectatorPanel.svelte';
	import { placeFixedMenu } from '$lib/placeMenu';
	import type { AnalysisView, AnalyzeKind } from '$lib/analyze';
	import type { BotStyle, Difficulty, GameState, Play, ResignLevel, SpectatorMatch } from '$lib/api';
	import type { BlunderBank, BlunderCard } from '$lib/blunderBank';
	import { prettyTag } from '$lib/coach';
	import { BOTS } from '$lib/bots';
	import { matchHudLine } from '$lib/cube';
	import { formatEquity, formatWGB, pipCount, type LocalBoard } from '$lib/boardLogic';
	import type { ThemeId } from '$lib/themes';

	type TrainerResult = { label: string; lossMilli: number; rating: number };

	type Props = {
		spectatorOpen: boolean;
		trainerOpen: boolean;
		analyzeOpen: boolean;
		spectator: SpectatorMatch | null;
		spectatorIndex: number;
		spectatorPlaying: boolean;
		spectatorSpeed: number;
		onSpectatorStep: (delta: number) => void;
		onSpectatorExit: () => void;
		drillDue: number;
		game: GameState | null;
		onOpenRatings: () => void;
		analyzeBoard: LocalBoard | null;
		analyzeKind: AnalyzeKind;
		analyzeTurn: 'white' | 'black';
		drillBank: BlunderBank;
		drillErr: number;
		drillCard: BlunderCard | null;
		drillCardErr: number;
		local: LocalBoard | null;
		pipYou: number;
		pipYouPct: number;
		pipBotN: number;
		raceText: string;
		liveEquity: number;
		liveWinPct: number;
		liveGammon: number | undefined;
		liveBg: number | undefined;
		liveYou: 'white' | 'black';
		partial: Play[];
		drillTag: string;
		drillTagOptions: string[];
		bankListOpen: boolean;
		trainerResult: TrainerResult | null;
		drillEmpty: string;
		animating: boolean;
		loading: boolean;
		errMsg: string | null;
		onUndoPartial: () => void;
		onNextTrainer: () => void;
		onCloseTrainer: () => void;
		analyzePartial: Play[];
		analyzeResult: AnalysisView | null;
		analyzeBusy: boolean;
		analyzeGameOver: boolean;
		analyzeDepth: string;
		onAnalyzeDepth: (id: string) => void;
		onUndoAnalyze: () => void;
		onRunAnalyze: () => void;
		onContinueAnalyze: () => void;
		onCloseAnalyze: () => void;
		liveCanDouble: boolean;
		liveAwaitingRoll: boolean;
		liveCanResignBackgammon: boolean;
		resignArmed: boolean;
		onDouble: () => void;
		onRoll: () => void;
		onResign: (level: ResignLevel) => void;
		onNewGame: () => void;
		moreOpen: boolean;
		themeId: ThemeId;
		onTheme: (id: ThemeId) => void;
		onSpectate: () => void;
		onStartTrainer: () => void;
		onOpenAnalyze: () => void;
		onOpenHistory: () => void;
		onToggleXgid: () => void;
		matchLength: number;
		humanColor: 'white' | 'black';
		difficulty: Difficulty;
		botStyle: BotStyle;
		onMatchLength: (n: 0 | 7) => void;
		onSeat: (id: 'white' | 'black') => void;
		onBot: (id: Difficulty) => void;
		onStyle: (id: BotStyle) => void;
		accountHandle?: string | null;
		onOpenAccount?: () => void;
		onOpenProfile?: () => void;
	};

	let {
		spectatorOpen,
		trainerOpen,
		analyzeOpen,
		spectator,
		spectatorIndex,
		spectatorPlaying = $bindable(),
		spectatorSpeed = $bindable(),
		onSpectatorStep,
		onSpectatorExit,
		drillDue,
		game,
		onOpenRatings,
		analyzeBoard,
		analyzeKind,
		analyzeTurn,
		drillBank,
		drillErr,
		drillCard,
		drillCardErr,
		local,
		pipYou,
		pipYouPct,
		pipBotN,
		raceText,
		liveEquity,
		liveWinPct,
		liveGammon,
		liveBg,
		liveYou,
		partial,
		drillTag = $bindable(),
		drillTagOptions,
		bankListOpen = $bindable(),
		trainerResult,
		drillEmpty,
		animating,
		loading,
		errMsg,
		onUndoPartial,
		onNextTrainer,
		onCloseTrainer,
		analyzePartial,
		analyzeResult,
		analyzeBusy,
		analyzeGameOver,
		analyzeDepth,
		onAnalyzeDepth,
		onUndoAnalyze,
		onRunAnalyze,
		onContinueAnalyze,
		onCloseAnalyze,
		liveCanDouble,
		liveAwaitingRoll,
		liveCanResignBackgammon,
		resignArmed = $bindable(),
		onDouble,
		onRoll,
		onResign,
		onNewGame,
		moreOpen = $bindable(),
		themeId,
		onTheme,
		onSpectate,
		onStartTrainer,
		onOpenAnalyze,
		onOpenHistory,
		onToggleXgid,
		matchLength,
		humanColor,
		difficulty,
		botStyle,
		onMatchLength,
		onSeat,
		onBot,
		onStyle,
		accountHandle = null,
		onOpenAccount,
		onOpenProfile
	}: Props = $props();

	let moreBtn: HTMLButtonElement | undefined = $state();
	let moreMenuStyle = $state('');

	function placeMoreMenu() {
		if (!moreBtn) return;
		if (window.innerWidth <= 720) {
			moreMenuStyle = '';
			return;
		}
		moreMenuStyle = placeFixedMenu(moreBtn, { width: 280, minHeight: 220, overflow: 'visible' });
	}

	$effect(() => {
		if (!moreOpen) return;
		void tick().then(() => placeMoreMenu());
	});
</script>

<svelte:window onresize={() => moreOpen && placeMoreMenu()} />

<header class="chrome" class:has-setup={!spectatorOpen && !trainerOpen && !analyzeOpen}>
	{#if spectatorOpen}
		<SpectatorPanel
			{spectator}
			{spectatorIndex}
			bind:spectatorPlaying
			bind:spectatorSpeed
			onStep={onSpectatorStep}
			onExit={onSpectatorExit}
		/>
	{:else}
	<div class="brand">
		<span class="logo">PIP</span>
		{#if accountHandle}
			<button
				type="button"
				class="you-elo"
				title="Your account"
				aria-label="Account {accountHandle}"
				onclick={() => onOpenProfile?.()}
			>
				{accountHandle}
			</button>
		{/if}
		{#if trainerOpen}
			<span class="mode">Drill · {drillDue} due</span>
		{:else if analyzeOpen}
			<span class="mode">Analyze</span>
		{:else if game?.yourElo}
			<button
				type="button"
				class="you-elo"
				title="Your Glicko-2 rating (click for ladder)"
				onclick={onOpenRatings}
			>
				{game.yourElo}
				{#if game.yourRd}<span class="rd">±{Math.round(game.yourRd)}</span>{/if}
			</button>
		{/if}
	</div>

	<div class="hud">
		{#if analyzeOpen && analyzeBoard}
			<div class="hud-card quiet">
				<strong>Analyze</strong>
				<span
					>{analyzeKind === 'cube'
						? `Cube before the roll · ${pipCount(analyzeBoard, 'white')}–${pipCount(analyzeBoard, 'black')}`
						: `${analyzeTurn === 'black' ? 'Black' : 'White'} to play · ${pipCount(analyzeBoard, 'white')}–${pipCount(analyzeBoard, 'black')}`}</span
				>
			</div>
		{:else if trainerOpen}
			<div class="hud-card quiet">
				<strong>Blunder bank</strong>
				<span>{drillBank.cards.length} cards · {(drillErr * 100).toFixed(0)}% recent misses{#if drillCard && drillCard.reviews.length} · this {(drillCardErr * 100).toFixed(0)}%{/if}</span>
			</div>
		{:else if game && local}
			<div class="hud-card" title="Pip race and cubeless money equity (W + G + BG − opponent)">
				<div class="race">
					<span class="you-lab">You <b>{pipYou}</b></span>
					<div class="race-bar">
						<div class="race-you" style:width="{pipYouPct}%"></div>
					</div>
					<span class="bot-lab">Bot <b>{pipBotN}</b></span>
					<span class="race-mid">{raceText}</span>
				</div>
				<span class="hud-split" aria-hidden="true"></span>
				<div class="equity">
					<span
						class="eq-val"
						class:up={liveEquity > 0.02}
						class:down={liveEquity < -0.02}
					>
						{formatEquity(liveEquity)}
					</span>
					<span class="eq-pct" title="Chance you win, including gammons">{liveWinPct.toFixed(0)}%</span>
					{#if game && !partial.length && liveGammon != null}
						<span class="eq-wgb" title={formatWGB(liveYou === 'black' ? 1 - (game.win ?? 0) : game.win, liveGammon, liveBg)}
							>G {(liveGammon * 100).toFixed(0)}% · BG {((liveBg ?? 0) * 100).toFixed(0)}%</span
						>
					{/if}
				</div>
				{#if game.match}
					<span class="hud-split" aria-hidden="true"></span>
					<div class="equity" title={matchHudLine(game.match)}>
						<span class="eq-val">{game.match.scoreWhite}–{game.match.scoreBlack}</span>
						<span class="eq-pct"
							>{#if game.match.crawford}Crawford · {/if}{#if game.match.over}match over{:else}game {game.match.game}{/if}</span
						>
					</div>
				{/if}
			</div>
		{/if}
	</div>

	<div class="actions">
		{#if trainerOpen}
			<select
				class="speed"
				aria-label="Filter by tag"
				value={drillTag}
				onchange={(e) => (drillTag = (e.currentTarget as HTMLSelectElement).value)}
			>
				<option value="">All tags</option>
				{#each drillTagOptions as tag}
					<option value={tag}>{prettyTag(tag)}</option>
				{/each}
			</select>
			<button type="button" class="ghost" aria-label={bankListOpen ? 'Hide blunder bank' : 'Show blunder bank'} onclick={() => (bankListOpen = !bankListOpen)}>
				{bankListOpen ? 'Hide bank' : 'Bank'}
			</button>
			{#if partial.length && !trainerResult}
				<button type="button" class="ghost" aria-label="Undo last play" onclick={onUndoPartial} disabled={animating}>Undo</button>
			{/if}
			{#if errMsg}
				<button type="button" class="new" aria-label="Retry drill" onclick={onNextTrainer} disabled={loading || animating}>Retry</button>
			{:else if trainerResult || drillEmpty}
				<button type="button" class="new" aria-label="Next drill" onclick={onNextTrainer} disabled={loading || animating}>Next</button>
			{:else}
				<button type="button" class="ghost" aria-label="Skip drill" onclick={onNextTrainer} disabled={loading || animating || !!partial.length}>Skip</button>
			{/if}
			<button type="button" class="ghost" aria-label="Exit drill" onclick={onCloseTrainer}>Exit drill</button>
		{:else if analyzeOpen}
			{#if analyzePartial.length && !analyzeResult}
				<button type="button" class="ghost" onclick={onUndoAnalyze} disabled={animating || analyzeBusy}>Undo</button>
			{/if}
			{#if analyzeKind !== 'cube'}
				<select
					class="speed"
					aria-label="Analyze depth"
					title="Static cubeless ranking, or a ladder bot's search"
					value={analyzeDepth}
					disabled={analyzeBusy || animating}
					onchange={(e) => onAnalyzeDepth((e.currentTarget as HTMLSelectElement).value)}
				>
					<option value="">Static</option>
					{#each BOTS as bot}
						<option value={bot.id}>{bot.name}</option>
					{/each}
				</select>
			{/if}
			<button type="button" class="new" onclick={onRunAnalyze} disabled={analyzeBusy || animating || analyzeGameOver}>Analyze</button>
			<button
				type="button"
				class="new"
				onclick={onContinueAnalyze}
				disabled={analyzeBusy || animating || analyzeKind === 'cube' || !analyzeResult || analyzeGameOver}
			>Continue</button>
			<button type="button" class="ghost" onclick={onCloseAnalyze}>Exit</button>
		{:else}
		{#if partial.length && !animating}
			<button type="button" class="ghost" onclick={onUndoPartial}>Undo</button>
		{/if}
		{#if liveCanDouble}
			<button type="button" class="ghost" onclick={onDouble} disabled={loading || animating}>Double</button>
		{/if}
		{#if liveAwaitingRoll}
			<button type="button" class="ghost" onclick={onRoll} disabled={loading || animating}>Roll</button>
		{/if}
		{#if game && !game.gameOver}
			{#if resignArmed}
				<button type="button" class="ghost" onclick={() => (resignArmed = false)} disabled={loading || animating}>Cancel</button>
				<button type="button" class="ghost" onclick={() => onResign(1)} disabled={loading || animating}>Single</button>
				<button type="button" class="ghost" onclick={() => onResign(2)} disabled={loading || animating}>Gammon</button>
				<button type="button" class="ghost" onclick={() => onResign(3)} disabled={loading || animating || !liveCanResignBackgammon}>Backgammon</button>
			{:else}
				<button type="button" class="ghost" onclick={() => (resignArmed = true)} disabled={loading || animating}>Resign</button>
			{/if}
		{/if}
		<button type="button" class="new" aria-label={errMsg && !game ? 'Retry' : 'New game'} onclick={onNewGame} disabled={loading || animating}>
			{errMsg && !game ? 'Retry' : 'New game'}
		</button>
		{#if !accountHandle}
			<button type="button" class="ghost" onclick={() => onOpenAccount?.()}>Sign in</button>
		{/if}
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
				<div class="more-pop" style={moreMenuStyle}>
				<ul class="more-menu" role="menu">
					<li><a href="/quiz" role="menuitem">Quiz</a></li>
					<li><a href="/cube" role="menuitem">Cube</a></li>
					<li><a href="/openings" role="menuitem">Openings</a></li>
					<li><button type="button" role="menuitem" onclick={onSpectate}>Spectator mode</button></li>
					<li>
						<button type="button" role="menuitem" onclick={() => { moreOpen = false; onStartTrainer(); }}>Drill mistakes</button>
					</li>
					<li>
						<button type="button" role="menuitem" onclick={() => { moreOpen = false; onOpenAnalyze(); }}>Analyze</button>
					</li>
					<li>
						<button
							type="button"
							role="menuitem"
							onclick={() => {
								moreOpen = false;
								onOpenHistory();
							}}>History</button
						>
					</li>
					<li>
						<button
							type="button"
							role="menuitem"
							onclick={() => {
								moreOpen = false;
								onOpenRatings();
							}}>Ratings</button
						>
					</li>
					<li>
						{#if accountHandle}
							<button
								type="button"
								role="menuitem"
								onclick={() => {
									moreOpen = false;
									onOpenProfile?.();
								}}>Account</button
							>
						{:else}
							<button
								type="button"
								role="menuitem"
								onclick={() => {
									moreOpen = false;
									onOpenAccount?.();
								}}>Sign in</button
							>
						{/if}
					</li>
					<li>
						<button
							type="button"
							role="menuitem"
							onclick={() => {
								moreOpen = false;
								onToggleXgid();
							}}>XGID</button
						>
					</li>
				</ul>
				<div class="more-theme">
					<span class="more-lab">Theme</span>
					<ThemePicker
						value={themeId}
						onChange={(id) => {
							onTheme(id);
							moreOpen = false;
						}}
					/>
				</div>
				</div>
			{/if}
		</div>
		{/if}
	</div>
	{#if !spectatorOpen && !trainerOpen && !analyzeOpen}
		<div class="setup" aria-label="Game setup">
			<FormatPicker value={matchLength} onChange={onMatchLength} disabled={loading || animating} />
			<ColorPicker value={humanColor} onChange={onSeat} disabled={loading || animating} />
			<BotPicker value={difficulty} onChange={onBot} disabled={loading || animating} />
			<StylePicker value={botStyle} onChange={onStyle} disabled={loading || animating} />
		</div>
	{/if}
	{/if}
</header>

<style>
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
	.chrome.has-setup {
		grid-template-areas:
			'brand hud tools'
			'setup setup setup';
	}
	@media (min-width: 1800px) {
		.chrome {
			padding: 0.8rem 2.75rem;
			min-height: 0;
			gap: 1.5rem 2.5rem;
		}
		.race-bar {
			width: 13.5rem;
		}
		.logo {
			font-size: 1.28rem;
		}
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
	.you-elo {
		border: 1px solid color-mix(in srgb, var(--accent) 38%, var(--chrome-border));
		background: color-mix(in srgb, var(--accent) 10%, transparent);
		color: var(--ink);
		font-size: 0.72rem;
		font-weight: 800;
		padding: 0.22rem 0.55rem;
		border-radius: 999px;
		cursor: pointer;
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
		flex-shrink: 0;
	}
	.you-elo:hover {
		border-color: var(--accent);
	}
	.you-elo .rd {
		font-weight: 600;
		opacity: 0.65;
		margin-left: 0.15rem;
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
	.race {
		display: flex;
		align-items: center;
		gap: 0.7rem;
	}
	.you-lab {
		color: var(--count-you, var(--ink));
		font-weight: 700;
		font-size: 0.82rem;
	}
	.you-lab b,
	.bot-lab b {
		font-variant-numeric: tabular-nums;
	}
	.bot-lab {
		color: var(--count-bot, var(--muted));
		font-weight: 700;
		font-size: 0.82rem;
	}
	.race-mid {
		color: var(--ui-from, var(--accent));
		font-size: 0.72rem;
		font-weight: 700;
		letter-spacing: 0.02em;
	}
	.race-bar {
		height: 8px;
		width: 11rem;
		min-width: 7rem;
		max-width: 16rem;
		border-radius: 99px;
		background: var(--race-dark);
		overflow: hidden;
		box-shadow: inset 0 1px 3px #0008;
		border: 1px solid color-mix(in srgb, var(--ui-from, var(--accent)) 25%, transparent);
	}
	.race-you {
		height: 100%;
		background: linear-gradient(
			90deg,
			var(--point-light),
			var(--race-light),
			var(--ui-from, var(--accent))
		);
		border-radius: 99px;
		transition: width 0.45s cubic-bezier(0.2, 0.8, 0.2, 1);
	}
	.hud-split {
		width: 1px;
		align-self: stretch;
		margin: 0.15rem 0;
		background: color-mix(in srgb, var(--chrome-border) 80%, transparent);
	}
	.equity {
		display: flex;
		align-items: baseline;
		gap: 0.45rem;
		min-width: 5.2rem;
	}
	.eq-val {
		font-weight: 800;
		font-variant-numeric: tabular-nums;
		color: var(--ink);
		font-size: 0.95rem;
	}
	.eq-val.up {
		color: var(--ui-to, #7dcea0);
	}
	.eq-val.down {
		color: #e07070;
	}
	.eq-pct {
		color: var(--muted);
		font-variant-numeric: tabular-nums;
		font-size: 0.75rem;
		font-weight: 650;
	}
	.eq-wgb {
		color: var(--muted);
		font-variant-numeric: tabular-nums;
		font-size: 0.68rem;
		font-weight: 650;
		white-space: nowrap;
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
	.setup {
		grid-area: setup;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: flex-end;
		gap: 0.4rem 0.55rem;
		min-width: 0;
		padding-top: 0.5rem;
		border-top: 1px solid color-mix(in srgb, var(--chrome-border) 70%, transparent);
		overflow-x: auto;
		scrollbar-width: thin;
	}
	.setup :global(.picker) {
		flex: 0 1 auto;
		min-width: 0;
		max-width: 100%;
	}
	@media (max-width: 1280px) {
		.chrome {
			gap: 0.45rem 0.85rem;
			padding: 0.45rem 1rem 0.55rem;
		}
		.setup {
			justify-content: flex-start;
		}
		.race-mid {
			display: none;
		}
		.eq-wgb {
			display: none;
		}
		.race-bar {
			width: 6.5rem;
			min-width: 4.5rem;
		}
		.hud-card {
			gap: 0.75rem;
			padding: 0.32rem 0.75rem;
		}
	}
	.new,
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
	.ghost:focus-visible,
	.you-elo:focus-visible {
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
	.more-pop {
		position: fixed;
		z-index: 20001;
		display: flex;
		flex-direction: column;
		min-width: 12rem;
		max-height: min(70dvh, calc(100dvh - 5rem));
		overflow: visible;
		background: var(--chrome-0, #241810);
		border: 1px solid var(--chrome-border, #3d2e22);
		border-radius: 10px;
		box-shadow: 0 12px 32px #000c;
	}
	.more-menu {
		position: relative;
		z-index: 0;
		flex: 1 1 auto;
		min-height: 0;
		margin: 0;
		padding: var(--ui-2);
		list-style: none;
		overflow-x: hidden;
		overflow-y: auto;
		-webkit-overflow-scrolling: touch;
		overscroll-behavior: contain;
	}
	.more-menu button,
	.more-menu a {
		display: block;
		width: 100%;
		text-align: left;
		border: none;
		background: transparent;
		color: var(--ink, #f3ebe0);
		padding: var(--ui-2) var(--ui-3);
		border-radius: var(--control-radius);
		font: inherit;
		font-weight: 700;
		font-size: 0.9rem;
		cursor: pointer;
		text-decoration: none;
	}
	.more-menu button:hover,
	.more-menu a:hover {
		background: color-mix(in srgb, var(--accent, #e8c57a) 18%, transparent);
	}
	.more-theme {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--ui-2);
		flex: 0 0 auto;
		padding: var(--ui-2) var(--ui-3);
		padding-bottom: max(var(--ui-2), env(safe-area-inset-bottom, 0px));
		border-top: 1px solid color-mix(in srgb, var(--chrome-border, #3d2e22) 80%, transparent);
		background: var(--chrome-0, #241810);
		min-width: 0;
		z-index: 1;
	}
	.more-theme :global(.picker),
	.more-theme :global(.trigger) {
		min-width: 0;
		flex: 1 1 auto;
		max-width: 100%;
	}
	.more-lab {
		font-size: 0.7rem;
		font-weight: 700;
		color: var(--muted, #a89888);
		text-transform: uppercase;
		letter-spacing: 0.06em;
	}
	@media (max-width: 720px) {
		.chrome {
			grid-template-columns: auto minmax(0, 1fr);
			grid-template-areas:
				'brand tools'
				'hud hud';
			gap: 0.4rem 0.45rem;
			padding: 0.4rem 0.55rem 0.5rem;
			padding-left: max(0.55rem, env(safe-area-inset-left));
			padding-right: max(0.55rem, env(safe-area-inset-right));
			min-height: 0;
		}
		.chrome.has-setup {
			grid-template-areas:
				'brand tools'
				'setup setup';
		}
		.chrome.has-setup .hud {
			display: none;
		}
		.brand {
			flex: 0 1 auto;
			min-width: 0;
			gap: 0.35rem;
		}
		.logo {
			font-size: 1.05rem;
		}
		.you-elo {
			font-size: 0.65rem;
			padding: 0.15rem 0.45rem;
		}
		.hud {
			justify-self: stretch;
			width: 100%;
		}
		.hud-card {
			width: 100%;
			max-width: 100%;
			justify-content: space-between;
			border-radius: 10px;
			padding: 0.18rem 0.55rem;
			gap: 0.45rem;
			overflow: hidden;
		}
		.hud-card.quiet {
			gap: 0.35rem;
			font-size: 0.72rem;
		}
		.hud-card.quiet span {
			overflow: hidden;
			text-overflow: ellipsis;
		}
		.race {
			gap: 0.4rem;
			min-width: 0;
			flex: 1 1 auto;
		}
		.you-lab,
		.bot-lab {
			font-size: 0.72rem;
		}
		.eq-wgb {
			display: none;
		}
		.race-mid {
			display: none;
		}
		.race-bar {
			width: auto;
			min-width: 5.5rem;
			max-width: 12rem;
			height: 6px;
			flex: 1 1 7rem;
		}
		.equity {
			min-width: 0;
			flex-shrink: 0;
			gap: 0.25rem;
		}
		.actions {
			flex-wrap: nowrap;
			justify-content: flex-end;
			gap: 0.35rem;
			min-width: 0;
		}
		.setup {
			justify-content: flex-start;
			padding-top: 0.4rem;
		}
		.new,
		.ghost,
		.speed,
		.more-btn {
			min-height: 44px;
			min-width: 44px;
		}
		.new {
			padding: 0.38rem 0.65rem;
			font-size: 0.78rem;
		}
		.more-backdrop {
			background: #0008;
		}
		.more-pop {
			top: auto;
			right: 0;
			left: 0;
			bottom: 0;
			min-width: 0;
			width: auto;
			max-height: min(72dvh, calc(100dvh - 4.5rem));
			border-radius: 10px 10px 0 0;
			box-shadow: 0 -12px 32px #000c;
		}
		.more-menu {
			padding: var(--ui-3) var(--ui-3) var(--ui-2);
		}
		.more-menu button,
		.more-menu a {
			min-height: 44px;
			display: flex;
			align-items: center;
		}
		.more-theme {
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
		.hud-card { padding: 0.28rem 0.8rem; }
	}
</style>
