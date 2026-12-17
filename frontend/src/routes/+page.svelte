<script lang="ts">
	import { onMount, tick } from 'svelte';
	import Board from '$lib/components/Board.svelte';
	import HistoryPanel from '$lib/components/HistoryPanel.svelte';
	import RatingsPanel from '$lib/components/RatingsPanel.svelte';
	import ResultCard from '$lib/components/ResultCard.svelte';
	import XgidBar from '$lib/components/XgidBar.svelte';
	import PlayHeader from '$lib/components/PlayHeader.svelte';
	import AnalyzePanel from '$lib/components/AnalyzePanel.svelte';
	import {
		analyzeCube,
		analyzePosition as rankPosition,
		applyTurn,
		describeApiError,
		loadXGID,
		liveCopyXGID,
		fetchLegalMoves,
		getHistory,
		listAllHistory,
		parseDiceSeed,
		parseXgid,
		doubleGame,
		resignGame,
		type ResignLevel,
		rollDice,
		startGame,
		startSpectatorMatch,
		submitMove,
		type BotStyle,
		type Difficulty,
		type GameState, type Move,
		type Play,
		type Position,
		type SpectatorMatch
	} from '$lib/api';
	import {
		awaitingRoll,
		canOfferDouble,
		cubeFromXgid,
		diceRolled,
		humanSide,
		shouldAutoRoll
	} from '$lib/cube';
	import {
		analyzePayload,
		boardFromPosition,
		continuePlays,
		cubeActionLabel,
		cubeKindLabel,
		diceFromXgid,
		dicePair,
		highlightedRank,
		moveGrade,
		normalizeAnalysis,
		normalizeCube,
		normalizeLegalMoves,
		playedPlays,
		quizRatingText,
		type AnalysisView,
		type AnalyzeKind,
		type CubeView
	} from '$lib/analyze';
	import {
		applyPlay,
		applyPlays,
		canResignBackgammon,
		cloneBoard,
		encodeXGID,
		equityEstimate,
		formatPlay,
		formatWGB,
		fromGame,
		isTurnComplete,
		legalFroms,
		legalTos,
		matchingMoves,
		pipCount,
		playsToDestination,
		startingBoard,
		usedDiceForPlays,
		winPctFromEquity,
		type FlySpec,
		type LocalBoard
	} from '$lib/boardLogic';
	import { BOTS } from '$lib/bots';
	import {
		applyReview,
		bankErrorRate,
		bankForGame,
		bankTags,
		cardsMatchingTag,
		deleteCard,
		dueCards,
		exportBankJson,
		gradeAttempt,
		harvestFailureNote,
		harvestGames,
		loadBank,
		nextDueAt,
		parseBankJson,
		pickCard,
		saveBank,
		updateCard,
		type BlunderBank,
		type BlunderCard
	} from '$lib/blunderBank';
	import { botMoveLiveText, gradeLiveText } from '$lib/a11y';
	import { prettyTag } from '$lib/coach';
	import { clearLiveGrade, pinLiveGrade } from '$lib/liveGrade';
	import {
		getTheme,
		loadThemeId,
		saveThemeId,
		themeStyle,
		type ThemeId
	} from '$lib/themes';
	import { playShortcut } from '$lib/keyboard';
	import { resultShareFacts, resultShareTitle, resultStoryLead } from '$lib/liveResult';

	let themeId = $state(loadThemeId() as ThemeId);
	const themeCss = $derived(themeStyle(getTheme(themeId)));

	function setTheme(id: ThemeId) {
		themeId = id;
		saveThemeId(id);
	}

	let game = $state(null as GameState | null);
	let local = $state(null as LocalBoard | null);
	let errMsg = $state(null as string | null);
	let loading = $state(false);
	let animating = $state(false);
	let selectedFrom = $state(null as number | null);
	let partial = $state([] as Play[]);
	let fly = $state(null as FlySpec | null);
	let flyWait = $state(null as (() => void) | null);
	let statusLine = $state('');
	let flyId = 0;
	/** Dice shown on the board — bot's roll while it animates, then yours */
	let displayDice = $state([1, 1] as [number, number]);
	let diceOwner = $state('you' as 'you' | 'bot');
	/** Monotonic key so Board remounts dice on every fresh roll (even if a face matches). */
	let diceRollId = $state(0);
	let historyOpen = $state(false);
	let ratingsOpen = $state(false);
	let trainerOpen = $state(false);
	let trainerMoves = $state([] as Move[]);
	let trainerBoard = $state(startingBoard() as LocalBoard);
	let trainerResult = $state(null as null | { label: string; lossMilli: number; rating: number });
	let trainerReturn = $state(null as null | { board: LocalBoard; partial: Play[]; selected: number | null; dice: [number, number]; owner: 'you' | 'bot' });
	let drillBank = $state(loadBank() as BlunderBank);
	let drillCard = $state(null as BlunderCard | null);
	let drillEmpty = $state('');
	let bankListOpen = $state(false);
	let drillTag = $state('');
	let drillTarget = $state(null as null | { gameId: string; eventIndex: number });
	let importInput: HTMLInputElement | undefined = $state();
	let drillGameId = $state(null as string | null);
	let historyGameId = $state(null as string | null);
	let resultBusy = $state(false);
	let difficulty = $state('ply2-full' as Difficulty);
	let botStyle = $state('standard' as BotStyle);
	let humanColor = $state('white' as 'white' | 'black');
	let matchLength = $state(0);
	let xgidInput = $state('');
	let xgidOpen = $state(false);
	let xgidMsg = $state(null as string | null);
	let seedInput = $state('');
	let seedCopied = $state(false);
	let seedCopyTimer: ReturnType<typeof setTimeout> | null = null;
	let resignArmed = $state(false);
	let analyzeOpen = $state(false);
	let analyzeXgid = $state('');
	let analyzeXgidLoaded = $state('');
	let analyzeD1 = $state(3);
	let analyzeD2 = $state(1);
	let analyzeDepth = $state('');
	let analyzeDiceKey = $state(0);
	let analyzeBusy = $state(false);
	let analyzeBoard = $state(null as LocalBoard | null);
	let analyzeBase = $state(null as LocalBoard | null);
	let analyzePosition = $state(null as Position | null);
	let analyzeTurn = $state('white' as 'white' | 'black');
	let analyzeMoves = $state([] as Move[]);
	let analyzePartial = $state([] as Play[]);
	let analyzeSelected = $state(null as number | null);
	let analyzeResult = $state(null as AnalysisView | null);
	let analyzeCubeView = $state(null as CubeView | null);
	let analyzeKind = $state('checkers' as AnalyzeKind);
	let analyzeChosen = $state(0);
	let analyzeGameOver = $state(false);
	let analyzeWinner = $state(null as string | null);
	let analyzeListCollapsed = $state(false);
	/** Overflow menu (Quiz / Cube / History / Ratings / XGID / Theme) */
	let moreOpen = $state(false);
	let raceSeen = $state(false);
	let raceAlert = $state(false);
	let equityTrail = $state([] as number[]);
	let resultOpen = $state(false);
	let resultDialog: HTMLDialogElement | undefined = $state();
	let spectatorOpen = $state(false);
	let spectator = $state(null as SpectatorMatch | null);
	let spectatorIndex = $state(0);
	let spectatorPlaying = $state(false);
	let spectatorSpeed = $state(700);
	let spectatorTimer: ReturnType<typeof setTimeout> | null = null;
	let shownGrade = $state(null as GameState['lastGrade'] | null);
	let gradeMatchGame = $state(null as number | null);
	let gradeFading = $state(false);
	let gradeTimer: ReturnType<typeof setTimeout> | null = null;
	const GRADE_FADE_MS = 400;
	let liveAnnounce = $state('');

	function announceLive(text: string) {
		if (!text) return;
		liveAnnounce = text;
	}

	function hitPoints(board: LocalBoard, plays: Play[], side: 'white' | 'black'): number[] {
		const hits: number[] = [];
		let b = board;
		for (const p of plays) {
			if (
				p.to !== 0 &&
				((side === 'white' && b.points[p.to] === -1) || (side === 'black' && b.points[p.to] === 1))
			) {
				hits.push(p.to);
			}
			b = applyPlay(b, p, side);
		}
		return hits;
	}

	function clearGradeTimer() {
		if (gradeTimer) {
			clearTimeout(gradeTimer);
			gradeTimer = null;
		}
	}

	function applyGradePin(next: { grade: GameState['lastGrade'] | null; matchGame: number | null }) {
		shownGrade = next.grade ?? null;
		gradeMatchGame = next.matchGame;
	}

	function hideGrade() {
		clearGradeTimer();
		gradeFading = false;
		applyGradePin(clearLiveGrade());
	}

	function revealGrade(g: GameState['lastGrade'] | undefined, matchGame?: number) {
		clearGradeTimer();
		gradeFading = false;
		applyGradePin(pinLiveGrade({ grade: shownGrade ?? null, matchGame: gradeMatchGame }, g, matchGame));
		if (g) announceLive(gradeLiveText(g.label, Math.round(g.loss * 1000)));
	}

	function dismissGrade() {
		if (!shownGrade || gradeFading) return;
		gradeFading = true;
		gradeTimer = setTimeout(() => {
			applyGradePin(clearLiveGrade());
			gradeFading = false;
			gradeTimer = null;
		}, GRADE_FADE_MS);
	}

	$effect(() => {
		return () => clearGradeTimer();
	});

	const liveYou = $derived(humanSide(game?.humanColor ?? humanColor));
	const liveBot = $derived(liveYou === 'black' ? 'white' : 'black');
	const yourTurn = $derived(
		analyzeOpen
			? analyzeKind !== 'cube' &&
				!!analyzeBoard &&
				!analyzeBusy &&
				!animating &&
				!analyzeResult &&
				!analyzeGameOver
			: trainerOpen
				? !loading && !animating && !trainerResult && !!drillCard
				: !!game && !game.gameOver && game.turn === liveYou && !loading && !animating
	);
	const liveCanDouble = $derived(
		yourTurn && !!game && canOfferDouble(game) && !analyzeOpen && !trainerOpen && !spectatorOpen
	);
	const liveAwaitingRoll = $derived(
		yourTurn && !!game && awaitingRoll(game) && !analyzeOpen && !trainerOpen && !spectatorOpen
	);
	const liveCanResignBackgammon = $derived(
		!!game && !game.gameOver && canResignBackgammon(fromGame(game), liveYou)
	);
	const activeMoves = $derived(analyzeOpen ? analyzeMoves : trainerOpen ? trainerMoves : game?.legalMoves);
	const movePartial = $derived(analyzeOpen ? analyzePartial : partial);
	const moveFrom = $derived(analyzeOpen ? analyzeSelected : selectedFrom);
	const selectableFrom = $derived(
		yourTurn && moveFrom === null ? legalFroms(activeMoves, movePartial) : moveFrom !== null ? [moveFrom] : []
	);
	const selectableTo = $derived(
		yourTurn && moveFrom !== null ? legalTos(activeMoves, movePartial, moveFrom) : []
	);
	function pointsInPlays(plays: Play[]): number[] {
		return [...new Set(plays.flatMap((p) => [p.from, p.to]).filter((p) => p > 0))];
	}
	const analysisBestPoints = $derived(
		analyzeResult?.candidates[analyzeResult.bestIndex]?.plays ? pointsInPlays(analyzeResult.candidates[analyzeResult.bestIndex].plays) : []
	);
	const analysisPlayedPoints = $derived(
		analyzeResult?.playedIndex != null && analyzeResult.candidates[analyzeResult.playedIndex]?.plays
			? pointsInPlays(analyzeResult.candidates[analyzeResult.playedIndex].plays)
			: []
	);
	const spectatorFrame = $derived(spectator?.frames[spectatorIndex] ?? null);
	const boardTurn = $derived(
		spectatorOpen
			? (spectatorFrame?.side ?? 'white')
			: analyzeOpen
				? analyzeTurn
				: trainerOpen
					? 'white'
					: diceOwner === 'bot' || (animating && !statusLine.startsWith('You'))
						? liveBot
						: (game?.turn ?? liveYou)
	);
	const boardHuman = $derived(
		analyzeOpen || trainerOpen || spectatorOpen ? 'white' : liveYou
	);
	const boardDice = $derived(
		spectatorOpen
			? [...(spectatorFrame?.dice ?? [1, 1])]
			: analyzeOpen
				? analyzeKind === 'cube'
					? []
					: [analyzeD1, analyzeD2]
				: game || trainerOpen
					? [...displayDice]
					: []
	);
	const spectatorBoard = $derived(spectatorFrame ? { points: [...spectatorFrame.points], barWhite: spectatorFrame.barWhite, barBlack: spectatorFrame.barBlack, offWhite: spectatorFrame.offWhite, offBlack: spectatorFrame.offBlack } : null);
	const shownBoard = $derived(
		spectatorOpen ? spectatorBoard : analyzeOpen ? analyzeBoard : trainerOpen ? trainerBoard : local
	);
	/** Same Board face in live, analyze, spectator, and trainer. Spectate/openings never double. */
	const boardCube = $derived.by(() => {
		if (analyzeOpen) {
			if (analyzePosition?.cubeValue != null) {
				return {
					value: analyzePosition.cubeValue,
					owner: analyzePosition.cubeOwner ?? 'centre',
					pending: ''
				};
			}
			const parsed = cubeFromXgid(analyzeXgidLoaded || analyzeXgid);
			return {
				value: parsed?.value ?? 1,
				owner: parsed?.owner ?? 'centre',
				pending: ''
			};
		}
		if (trainerOpen || spectatorOpen) {
			return { value: 1, owner: 'centre', pending: '' };
		}
		return {
			value: game?.cubeValue,
			owner: game?.cubeOwner ?? 'centre',
			pending: game?.pendingDouble ?? ''
		};
	});
	const drillBankView = $derived(drillGameId ? bankForGame(drillBank, drillGameId) : drillBank);
	const drillDue = $derived(dueCards(drillBankView).length);
	const drillErr = $derived(bankErrorRate(drillBank));
	const drillCardErr = $derived(drillCard ? drillCard.reviews.slice(-8).filter((r) => r.rating === 1).length / Math.max(1, drillCard.reviews.slice(-8).length) : 0);
	const drillTagOptions = $derived(bankTags(drillBank));
	const filteredBankCards = $derived(cardsMatchingTag(drillBank.cards, drillTag));

	const pipW = $derived(local ? pipCount(local, 'white') : 0);
	const pipB = $derived(local ? pipCount(local, 'black') : 0);
	const pipYou = $derived(liveYou === 'black' ? pipB : pipW);
	const pipBotN = $derived(liveYou === 'black' ? pipW : pipB);
	const pipDiff = $derived(pipBotN - pipYou); // positive = you ahead in race
	const pipTotal = $derived(Math.max(1, pipW + pipB));
	const pipYouPct = $derived(Math.round((pipBotN / pipTotal) * 100)); // more bot pips ⇒ you “ahead” bar

	function fromYourSeat(whiteView: number): number {
		return liveYou === 'black' ? -whiteView : whiteView;
	}

	// Live equity while you hop; server equity after full turns (White view, flipped for Black)
	const liveEquity = $derived(
		local
			? fromYourSeat(
					partial.length > 0 ? equityEstimate(local) : (game?.equity ?? equityEstimate(local))
				)
			: 0
	);
	const liveWinPct = $derived(
		partial.length > 0
			? winPctFromEquity(liveEquity)
			: liveYou === 'black'
				? 100 - (game?.winPct ?? winPctFromEquity(-liveEquity))
				: (game?.winPct ?? winPctFromEquity(liveEquity))
	);
	const liveGammon = $derived(liveYou === 'black' ? game?.loseGammon : game?.gammon);
	const liveBg = $derived(liveYou === 'black' ? game?.loseBg : game?.bg);
	const pureRace = $derived(!!local && local.barWhite === 0 && local.barBlack === 0 && (() => {
		let furthestWhite = 0, furthestBlack = 25;
		for (let p = 1; p <= 24; p++) { if (local!.points[p] > 0) furthestWhite = Math.max(furthestWhite, p); if (local!.points[p] < 0) furthestBlack = Math.min(furthestBlack, p); }
		return furthestWhite < furthestBlack;
	})());

	$effect(() => {
		if (pureRace && !raceSeen && !trainerOpen && !spectatorOpen && !analyzeOpen && game && !game.gameOver) {
			raceSeen = true; raceAlert = true;
			setTimeout(() => (raceAlert = false), 3200);
		}
	});

	$effect(() => {
		if (!spectatorPlaying || !spectator) return;
		if (spectatorIndex >= spectator.frames.length - 1) { spectatorPlaying = false; return; }
		spectatorTimer = setTimeout(() => spectatorIndex += 1, spectatorSpeed);
		return () => { if (spectatorTimer) clearTimeout(spectatorTimer); };
	});

	$effect(() => {
		const el = resultDialog;
		if (!resultOpen || !game?.gameOver || !el) return;
		if (!el.open) el.showModal();
	});

	onMount(() => {
		try {
			const saved = localStorage.getItem('pip-bot-v1');
			if (saved && BOTS.some((b) => b.id === saved)) difficulty = saved as Difficulty;
			if (localStorage.getItem('pip-match-v1') === '7') matchLength = 7;
			if (localStorage.getItem('pip-color-v1') === 'black') humanColor = 'black';
			const style = localStorage.getItem('pip-style-v1');
			if (style === 'prime' || style === 'race' || style === 'contact' || style === 'standard') {
				botStyle = style;
			}
		} catch { /* ignore */ }
		drillBank = loadBank();
		local = startingBoard();
	});

	function trainerNotation(plays: Play[]) {
		return plays.map((p) => formatPlay(p)).join(' · ');
	}

	async function harvestBlunders(games?: { id: string }[]) {
		const all = games ?? (await listAllHistory());
		const result = await harvestGames(loadBank(), all, getHistory);
		saveBank(result.bank);
		drillBank = result.bank;
		return result;
	}

	async function startTrainer(target?: { gameId: string; eventIndex?: number }) {
		if ((loading || animating) && !game?.gameOver) return;
		drillGameId = target && target.eventIndex == null ? target.gameId : null;
		if (local) trainerReturn = { board: cloneBoard(local), partial: [...partial], selected: selectedFrom, dice: [...displayDice], owner: diceOwner };
		trainerOpen = true;
		historyOpen = false;
		moreOpen = false;
		xgidOpen = false;
		partial = [];
		selectedFrom = null;
		cancelFly();
		errMsg = null;
		drillEmpty = '';
		bankListOpen = false;
		drillTarget =
			target && target.eventIndex != null
				? { gameId: target.gameId, eventIndex: target.eventIndex }
				: null;
		await nextTrainer(true);
	}

	function closeTrainer() {
		trainerOpen = false;
		partial = [];
		selectedFrom = null;
		trainerResult = null;
		errMsg = null;
		statusLine = '';
		drillCard = null;
		drillEmpty = '';
		bankListOpen = false;
		drillTag = '';
		drillTarget = null;
		drillGameId = null;
		if (trainerReturn) {
			local = cloneBoard(trainerReturn.board);
			partial = [...trainerReturn.partial];
			selectedFrom = trainerReturn.selected;
			displayDice = [...trainerReturn.dice];
			diceOwner = trainerReturn.owner;
			diceRollId += 1;
		} else if (game) {
			local = fromGame(game);
			showYourDice(game);
		}
		trainerReturn = null;
	}

	async function loadDrillCard(card: BlunderCard) {
		drillCard = card;
		trainerBoard = cloneBoard(card.board);
		displayDice = [...card.dice];
		diceOwner = 'you';
		diceRollId += 1;
		trainerMoves = (await fetchLegalMoves({ ...card.board, dice: card.dice, turn: 'white' })).legalMoves ?? [];
		statusLine = '';
	}

	async function nextTrainer(initial = false) {
		partial = [];
		selectedFrom = null;
		trainerResult = null;
		drillEmpty = '';
		loading = true;
		errMsg = null;
		try {
			let failedIds: string[] = [];
			let bank = loadBank();
			if (initial) {
				const result = await harvestBlunders(drillGameId ? [{ id: drillGameId }] : undefined);
				bank = result.bank;
				failedIds = result.failedIds;
			} else {
				drillBank = bank;
			}
			const scoped = drillGameId ? bankForGame(bank, drillGameId) : bank;
			const pool = { ...scoped, cards: cardsMatchingTag(scoped.cards, drillTag) };
			const target = drillTarget;
			drillTarget = null;
			const card = target
				? (bank.cards.find((c) => c.gameId === target.gameId && c.eventIndex === target.eventIndex) ??
					pickCard(pool, drillCard?.id))
				: pickCard(pool, drillCard?.id);
			if (!card) {
				drillCard = null;
				trainerMoves = [];
				const next = nextDueAt(pool);
				const harvest = harvestFailureNote(failedIds.length);
				if (drillGameId) {
					drillEmpty = scoped.cards.length
						? `Caught up on this game's misses. Next review ${next ? 'in ' + formatDue(next) : 'soon'}.`
						: harvest || 'No misses from this game. Errors and blunders become drill cards.';
				} else {
					drillEmpty = pool.cards.length
						? `Caught up. Next review ${next ? 'in ' + formatDue(next) : 'soon'}. Error rate ${(bankErrorRate(bank) * 100).toFixed(0)}%.${harvest ? ' ' + harvest : ''}`
						: bank.cards.length
							? `No ${prettyTag(drillTag) || 'matching'} cards.${harvest ? ' ' + harvest : ''}`
							: harvest ||
								'No misses stored yet. Play a game — errors and blunders become your only quiz source.';
				}
				statusLine = drillEmpty;
				return;
			}
			await loadDrillCard(card);
		} catch (e) {
			errMsg = describeApiError(e);
		} finally {
			loading = false;
		}
	}

	async function drillListedCard(card: BlunderCard) {
		if (loading || animating) return;
		bankListOpen = false;
		partial = [];
		selectedFrom = null;
		trainerResult = null;
		drillEmpty = '';
		loading = true;
		errMsg = null;
		try {
			await loadDrillCard(card);
		} catch (e) {
			errMsg = describeApiError(e);
		} finally {
			loading = false;
		}
	}

	function removeBankCard(id: string) {
		drillBank = deleteCard(drillBank, id);
		saveBank(drillBank);
		if (drillTag && !bankTags(drillBank).includes(drillTag)) drillTag = '';
		if (drillCard?.id === id) void nextTrainer(false);
	}

	function exportBankFile() {
		const blob = new Blob([exportBankJson(drillBank)], { type: 'application/json;charset=utf-8' });
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		a.href = url;
		a.download = `pip-blunder-bank.json`;
		document.body.appendChild(a);
		a.click();
		a.remove();
		setTimeout(() => URL.revokeObjectURL(url), 1000);
	}

	async function importBankFile(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		input.value = '';
		if (!file) return;
		try {
			const parsed = parseBankJson(await file.text());
			if (!parsed) {
				errMsg = 'That file is not a Pip blunder bank.';
				return;
			}
			saveBank(parsed);
			drillBank = parsed;
			if (drillTag && !bankTags(parsed).includes(drillTag)) drillTag = '';
			if (trainerOpen) await nextTrainer(false);
		} catch {
			errMsg = 'Could not read that file.';
		}
	}

	function formatDue(at: number) {
		const ms = Math.max(0, at - Date.now());
		const min = Math.round(ms / 60000);
		if (min < 60) return `${Math.max(1, min)}m`;
		const hr = Math.round(min / 60);
		if (hr < 48) return `${hr}h`;
		return `${Math.round(hr / 24)}d`;
	}

	function scoreTrainer(plays: Play[]) {
		if (!drillCard) return;
		const grade = gradeAttempt(drillCard, plays);
		const updated = applyReview(drillCard, grade.rating, grade.lossMilli);
		drillBank = updateCard(drillBank, updated);
		saveBank(drillBank);
		drillCard = updated;
		trainerResult = { label: grade.label, lossMilli: grade.lossMilli, rating: grade.rating };
	}

	function sleep(ms: number) {
		return new Promise((r) => setTimeout(r, ms));
	}

	async function holdLivePass(who: 'you' | 'bot') {
		statusLine = `${who === 'you' ? 'You' : 'Bot'} cannot move — pass`;
		await sleep(1300);
	}

	function onFlyEnd() {
		const done = flyWait;
		if (!done) return;
		flyWait = null;
		// Resolve only — keep fly painted until board updates under it
		done();
	}

	function cancelFly() {
		onFlyEnd();
		fly = null;
	}

	function animateFly(play: Play, color: 'w' | 'b', reverse = false, toBar = false): Promise<void> {
		const isBot = (color === 'b') === (liveYou === 'white');
		const safetyMs = reverse ? 900 : isBot ? 1600 : 1100;
		return new Promise((resolve) => {
			flyId += 1;
			const id = flyId;
			flyWait = resolve;
			fly = { id, play, color, reverse, toBar };
			setTimeout(() => {
				if (flyWait === resolve) onFlyEnd();
			}, safetyMs);
		});
	}

	async function playSequence(plays: Play[], side: 'white' | 'black', board: LocalBoard) {
		const color = side === 'white' ? 'w' : 'b';
		const isBot = side !== liveYou;
		let b = cloneBoard(board);
		for (const p of plays) {
			if (trainerOpen) return b;
			const captured =
				p.to !== 0 &&
				((side === 'black' && b.points[p.to] === 1) ||
					(side === 'white' && b.points[p.to] === -1));
			statusLine = `${isBot ? 'Bot' : 'You'}: ${formatPlay(p)}`;
			await animateFly(p, color);
			if (trainerOpen) return b;
			// Landed at exact stack slot → commit board and drop fly together
			b = applyPlay(b, p, side);
			local = b;
			fly = null;
			if (captured) {
				const victim = color === 'b' ? 'w' : 'b';
				statusLine = `${isBot ? 'Bot' : 'You'} hit a checker`;
				await animateFly({ from: p.to, to: 0 }, victim, false, true);
				if (trainerOpen) return b;
				fly = null;
			}
			await sleep(isBot ? 300 : 120);
			if (trainerOpen) return b;
		}
		if (isBot) await sleep(200);
		if (trainerOpen) return b;
		return b;
	}

	async function newGame(seed?: number | string) {
		closeSpectator();
		errMsg = null;
		loading = true;
		animating = true;
		selectedFrom = null;
		partial = [];
		raceSeen = false; raceAlert = false; equityTrail = []; resultOpen = false;
		if (seedCopyTimer) { clearTimeout(seedCopyTimer); seedCopyTimer = null; }
		seedCopied = false;
		resignArmed = false;
		hideGrade();
		statusLine = 'Starting…';
		try {
			try { localStorage.setItem('pip-bot-v1', difficulty); } catch { /* ignore */ }
			try { localStorage.setItem('pip-color-v1', humanColor); } catch { /* ignore */ }
			try { localStorage.setItem('pip-style-v1', botStyle); } catch { /* ignore */ }
			const startOpts = {
				...(seed != null && seed !== '' ? { seed } : {}),
				...(matchLength > 0 ? { matchLength } : {}),
				humanColor,
				style: botStyle
			};
			const g = await withRoll(await startGame(difficulty, startOpts));
			game = g;
			equityTrail = [fromYourSeat(g.equity ?? 0)];
			// If bot moved first, animate from opening with bot's dice
			if (g.botTurns?.length || g.lastBotPlays?.length) {
				local = startingBoard();
				await animateBotResponse(g, local);
				local = fromGame(g);
				showTurnDice(g);
			} else {
				local = fromGame(g);
				showTurnDice(g);
			}
			await autoPassIfNeeded();
		} catch (e) {
			errMsg = describeApiError(e);
			if (!game) local = null;
		} finally {
			finishLiveBusy();
		}
	}

	function restoreTurnStatus() {
		if (trainerOpen) return;
		if (game && awaitingRoll(game)) {
			statusLine = canOfferDouble(game) ? 'Double or roll' : 'Roll';
		} else {
			statusLine = '';
		}
	}

	function finishLiveBusy() {
		animating = false;
		if (trainerOpen) return;
		loading = false;
		restoreTurnStatus();
	}

	function setMatchLength(n: 0 | 7) {
		if (n === matchLength) {
			if (!game || game.gameOver) void newGame();
			return;
		}
		matchLength = n;
		try {
			localStorage.setItem('pip-match-v1', n === 7 ? '7' : 'money');
		} catch {
			/* ignore */
		}
		void newGame();
	}

	function pickSeat(id: 'white' | 'black') {
		if (id === humanColor) {
			if (!game || game.gameOver) void newGame();
			return;
		}
		humanColor = id;
		try {
			localStorage.setItem('pip-color-v1', id);
		} catch {
			/* ignore */
		}
		void newGame();
	}

	function pickBot(id: Difficulty) {
		if (id === difficulty) {
			if (!game || game.gameOver) void newGame();
			return;
		}
		difficulty = id;
		try {
			localStorage.setItem('pip-bot-v1', id);
		} catch {
			/* ignore */
		}
		void newGame();
	}

	function pickStyle(id: BotStyle) {
		if (id === botStyle) {
			if (!game || game.gameOver) void newGame();
			return;
		}
		botStyle = id;
		try {
			localStorage.setItem('pip-style-v1', id);
		} catch {
			/* ignore */
		}
		void newGame();
	}

	async function withRoll(g: GameState): Promise<GameState> {
		if (!shouldAutoRoll(g)) return g;
		return rollDice(g.id);
	}

	function showTurnDice(g: GameState) {
		if (diceRolled(g.dice)) {
			showYourDice(g);
			statusLine = `You roll ${g.dice[0]}–${g.dice[1]}`;
			return;
		}
		displayDice = [0, 0];
		diceOwner = 'you';
		statusLine = canOfferDouble(g) ? 'Double or roll' : awaitingRoll(g) ? 'Roll' : '';
	}

	function humanCannotMove(g: GameState): boolean {
		if (g.gameOver || g.turn !== humanSide(g.humanColor)) return false;
		if (!g.dice[0] || !g.dice[1]) return false;
		if (g.canMove === false) return true;
		const moves = g.legalMoves ?? [];
		if (moves.length === 0) return true;
		return moves.length === 1 && (moves[0].plays?.length ?? 0) === 0;
	}

	function showYourDice(g: GameState) {
		// Fresh independent 2-die roll from server — remount so both dice re-toss
		// (shared faces with the previous roll used to look "stuck" / carried over)
		displayDice = [g.dice[0], g.dice[1]];
		diceOwner = 'you';
		diceRollId += 1;
	}

	function showBotDice(g: GameState) {
		const d = g.lastBotDice;
		if (d && d.length >= 2 && (d[0] || d[1])) {
			displayDice = [d[0], d[1]];
		}
		diceOwner = 'bot';
		diceRollId += 1;
	}

	async function animateBotResponse(g: GameState, base: LocalBoard) {
		const turns = g.botTurns?.length
			? g.botTurns
			: g.lastBotPlays?.length || g.lastBotDice
				? [{ dice: g.lastBotDice ?? ([0, 0] as [number, number]), plays: g.lastBotPlays ?? [] }]
				: [];
		let board = cloneBoard(base);
		for (const turn of turns) {
			if (trainerOpen) return board;
			if (turn.whitePassBefore) {
				displayDice = [turn.whitePassBefore[0], turn.whitePassBefore[1]];
				diceOwner = 'you';
				diceRollId += 1;
				await holdLivePass('you');
				if (trainerOpen) return board;
			}
			displayDice = [turn.dice[0], turn.dice[1]];
			diceOwner = 'bot';
			diceRollId += 1;
			statusLine = `Bot rolls ${displayDice[0]}–${displayDice[1]}`;
			await sleep(400);
			if (trainerOpen) return board;
			if (turn.plays?.length) {
				const hits = hitPoints(board, turn.plays, liveBot);
				board = await playSequence(turn.plays, liveBot, board);
				announceLive(botMoveLiveText(turn.plays, liveBot, hits));
			} else {
				await holdLivePass('bot');
				announceLive(botMoveLiveText([], liveBot, []));
			}
			if (trainerOpen) return board;
		}
		return board;
	}

	async function autoPassIfNeeded() {
		// If you (or chained after bot) cannot move, pass until you can or game ends
		let guard = 0;
		while (game && humanCannotMove(game) && guard < 32) {
			guard++;
			await holdLivePass('you');
			const after = local ? cloneBoard(local) : null;
			const g = await withRoll(await submitMove(game.id, []));
			game = g;
			if ((g.botTurns?.length || g.lastBotPlays?.length || g.lastBotDice) && after) {
				await animateBotResponse(g, after);
			}
			local = fromGame(g);
			showTurnDice(g);
		}
	}

	async function commit(plays: Play[]) {
		if (!game || !local) return;
		loading = true;
		animating = true;
		errMsg = null;
		// Board already shows human plays; snapshot after human for bot anim
		const afterHuman = cloneBoard(local);
		try {
			statusLine = 'Sending…';
			const g = await withRoll(await submitMove(game.id, plays));
			partial = [];
			selectedFrom = null;
			game = g;
			equityTrail = [...equityTrail, fromYourSeat(g.equity ?? 0)];
			if (g.gameOver) {
				resultOpen = true;
				void harvestBlunders([{ id: g.id }]);
			}
			revealGrade(g.lastGrade, g.match?.game);

			// Show BOT's dice while it moves — not your next roll
			if (g.botTurns?.length || g.lastBotPlays?.length || (g.lastBotDice && (g.lastBotDice[0] || g.lastBotDice[1]))) {
				await animateBotResponse(g, afterHuman);
			}
			if (trainerOpen) return;
			local = fromGame(g);
			showTurnDice(g);
			await sleep(200);
			await autoPassIfNeeded();
		} catch (e) {
			errMsg = e instanceof Error ? e.message : String(e);
			partial = [];
			selectedFrom = null;
			if (game && !trainerOpen) {
				local = fromGame(game);
				if (diceRolled(game.dice)) showYourDice(game);
				else {
					displayDice = [0, 0];
					diceOwner = 'you';
				}
			}
		} finally {
			finishLiveBusy();
		}
	}

	async function offerDouble() {
		if (!game || loading || animating || !canOfferDouble(game)) return;
		loading = true;
		animating = true;
		errMsg = null;
		const prevGameNo = game.match?.game;
		try {
			statusLine = 'Doubling…';
			let g = await doubleGame(game.id);
			g = await withRoll(g);
			const nextMatchGame = !!(prevGameNo != null && g.match && g.match.game !== prevGameNo);
			game = g;
			equityTrail = [...equityTrail, fromYourSeat(g.equity ?? 0)];
			if (g.gameOver) {
				resultOpen = true;
				void harvestBlunders([{ id: g.id }]);
			}
			revealGrade(g.lastGrade, g.match?.game);
			if (nextMatchGame && (g.botTurns?.length || g.lastBotPlays?.length)) {
				local = startingBoard();
				await animateBotResponse(g, local);
			}
			if (trainerOpen) return;
			local = fromGame(g);
			showTurnDice(g);
			await autoPassIfNeeded();
		} catch (e) {
			errMsg = e instanceof Error ? e.message : String(e);
			if (game && !trainerOpen) {
				local = fromGame(game);
				if (diceRolled(game.dice)) showYourDice(game);
			}
		} finally {
			finishLiveBusy();
		}
	}

	async function rollNow() {
		if (!game || loading || animating || !awaitingRoll(game)) return;
		loading = true;
		animating = true;
		errMsg = null;
		try {
			statusLine = 'Rolling…';
			const g = await rollDice(game.id);
			game = g;
			local = fromGame(g);
			if (g.lastGrade?.kind === 'cube') revealGrade(g.lastGrade, g.match?.game);
			showTurnDice(g);
			await autoPassIfNeeded();
		} catch (e) {
			errMsg = e instanceof Error ? e.message : String(e);
			if (game) {
				local = fromGame(game);
				if (diceRolled(game.dice)) showYourDice(game);
			}
		} finally {
			finishLiveBusy();
		}
	}

	function gameStory(): string {
		if (!game) return '';
		let swing = 0, at = 0;
		for (let i = 1; i < equityTrail.length; i++) { const d = Math.abs(equityTrail[i] - equityTrail[i - 1]); if (d > swing) { swing = d; at = i; } }
		const race = game.offWhite + game.offBlack > 0 ? `The bear-off finished ${game.offWhite}–${game.offBlack}.` : `The final pip count was ${game.pipWhite}–${game.pipBlack}.`;
		const turning = swing > 0.12 ? `The biggest momentum change came around turn ${at}, swinging winning chances by about ${Math.round(swing * 50)} points.` : 'The game stayed relatively balanced without one decisive swing.';
		const stake =
			game.result && game.result.points
				? ` The game was worth ${game.result.points} ${game.result.points === 1 ? 'point' : 'points'}.`
				: '';
		const match =
			game.match
				? game.match.over
					? ` Match over ${game.match.scoreWhite}–${game.match.scoreBlack}.`
					: ` Match ${game.match.scoreWhite}–${game.match.scoreBlack}.`
				: '';
		return `${resultStoryLead(game)} ${turning} ${race}${stake}${match}`;
	}

	async function resign(level: ResignLevel) {
		if (!game || game.gameOver || loading || animating) return;
		resignArmed = false;
		loading = true;
		errMsg = null;
		try {
			statusLine = 'Resigning…';
			const g = await resignGame(game.id, level);
			partial = [];
			selectedFrom = null;
			game = g;
			local = fromGame(g);
			resultOpen = true;
			void harvestBlunders([{ id: g.id }]);
		} catch (e) {
			errMsg = describeApiError(e);
		} finally {
			loading = false;
			statusLine = '';
		}
	}

	function rematch() {
		const seed = game?.seed;
		return newGame(seed);
	}

	function playSeed() {
		const seed = parseDiceSeed(seedInput);
		if (seed == null) return;
		return newGame(seed);
	}

	async function copySeed() {
		if (game?.seed == null || game.seed === '') return;
		try {
			await navigator.clipboard.writeText(game.seed);
			seedCopied = true;
			if (seedCopyTimer) clearTimeout(seedCopyTimer);
			seedCopyTimer = setTimeout(() => {
				seedCopied = false;
				seedCopyTimer = null;
			}, 1500);
		} catch {
			seedInput = String(game.seed);
			xgidOpen = true;
			xgidMsg = 'Copy failed — paste from the seed box';
		}
	}

	function shareResult() {
		if (!game) return;
		const c = document.createElement('canvas'); c.width = 1200; c.height = 630;
		const x = c.getContext('2d'); if (!x) return;
		const grad = x.createLinearGradient(0, 0, 1200, 630); grad.addColorStop(0, '#17110d'); grad.addColorStop(1, '#332417'); x.fillStyle = grad; x.fillRect(0, 0, 1200, 630);
		x.fillStyle = '#e8c57a'; x.font = '900 54px system-ui'; x.fillText('PIP', 72, 90);
		x.fillStyle = '#f3ebe0'; x.font = '700 64px system-ui'; x.fillText(resultShareTitle(game), 72, 190);
		x.font = '600 30px system-ui'; x.fillText(`You vs ${game.botName}`, 72, 250);
		x.fillStyle = '#b9aa9b'; x.font = '26px system-ui';
		let y = 320;
		for (const line of resultShareFacts({ ...game, winPct: game.winPct ?? liveWinPct })) {
			x.fillText(line, 72, y);
			y += 45;
		}
		x.fillStyle = '#f3ebe0'; x.font = '24px system-ui'; const story = gameStory(); x.fillText(story.slice(0, 78), 72, 495); x.fillText(story.slice(78, 156), 72, 530);
		x.fillStyle = '#e8c57a'; x.font = '600 22px system-ui'; x.fillText('pip · backgammon', 72, 585);
		const a = document.createElement('a'); a.download = `pip-result-${game.id}.png`; a.href = c.toDataURL('image/png'); a.click();
	}

	async function startSpectating() {
		if (loading) return;
		loading = true; errMsg = null; moreOpen = false;
		try {
			const seed = parseDiceSeed(seedInput);
			spectator = await startSpectatorMatch(
				difficulty,
				difficulty === 'random' ? 'ply2-full' : 'random',
				{
					...(seed != null ? { seed } : {}),
					...(matchLength > 0 ? { matchLength } : {})
				}
			);
			spectatorIndex = 0;
			spectatorOpen = true;
			spectatorPlaying = true;
			trainerOpen = false;
		}
		catch (e) { errMsg = e instanceof Error ? e.message : String(e); }
		finally { loading = false; }
	}
	function closeSpectator() { spectatorOpen = false; spectatorPlaying = false; spectator = null; if (spectatorTimer) clearTimeout(spectatorTimer); }

	async function onPoint(id: number) {
		if (analyzeOpen) { await onAnalyzePoint(id); return; }
		if (trainerOpen) { await onTrainerPoint(id); return; }
		if (!game || !yourTurn || !local) return;

		const asFrom = id === 25 ? -999 : id;
		const asTo = id === 25 ? 0 : id;

		if (selectedFrom === null) {
			const froms = legalFroms(game.legalMoves, partial);
			if (froms.includes(asFrom) || (id === 0 && froms.includes(0))) {
				selectedFrom = id === 25 ? null : id;
			}
			return;
		}

		if (id === selectedFrom) {
			selectedFrom = null;
			return;
		}

		const tos = legalTos(game.legalMoves, partial, selectedFrom);
		const dest = asTo;
		if (!tos.includes(dest)) {
			const froms = legalFroms(game.legalMoves, partial);
			if (froms.includes(asFrom)) selectedFrom = asFrom;
			else selectedFrom = null;
			return;
		}

		// One hop or full same-checker chain (e.g. 4+5 → jump straight to the 9)
		const chain = playsToDestination(game.legalMoves, partial, selectedFrom, dest);
		if (!chain?.length) {
			selectedFrom = null;
			return;
		}
		selectedFrom = null;

		animating = true;
		let nextPartial = [...partial];
		try {
			for (const play of chain) {
				statusLine = `You: ${formatPlay(play)}`;
				await animateFly(play, liveYou === 'black' ? 'b' : 'w');
				if (!local) break;
				local = applyPlay(local, play, liveYou);
				fly = null;
				nextPartial = [...nextPartial, play];
				partial = nextPartial;
			}

			const done = isTurnComplete(game.legalMoves, nextPartial);
			if (done) {
				await commit(done.plays);
				return;
			}
			if (matchingMoves(game.legalMoves, nextPartial).length === 0) {
				partial = [];
				errMsg = 'Illegal move sequence';
				local = fromGame(game);
			}
		} finally {
			animating = false;
			fly = null;
		}
	}

	async function onTrainerPoint(id: number) {
		if (!yourTurn) return;
		const point = id === 25 ? 0 : id;
		if (selectedFrom === null) { if (legalFroms(trainerMoves, partial).includes(point)) selectedFrom = point; return; }
		if (point === selectedFrom) { selectedFrom = null; return; }
		const chain = playsToDestination(trainerMoves, partial, selectedFrom, point);
		if (!chain?.length) { selectedFrom = legalFroms(trainerMoves, partial).includes(point) ? point : null; return; }
		selectedFrom = null; animating = true; let next = [...partial];
		try {
			for (const play of chain) { statusLine = `You: ${formatPlay(play)}`; await animateFly(play, 'w'); trainerBoard = applyPlay(trainerBoard, play, 'white'); fly = null; next = [...next, play]; partial = next; }
			const done = isTurnComplete(trainerMoves, next); if (done) scoreTrainer(done.plays);
		} finally { animating = false; fly = null; statusLine = ''; }
	}

	async function undoPartial() {
		if (trainerOpen) {
			if (animating || !partial.length || trainerResult || !drillCard) return;
			partial = partial.slice(0, -1);
			trainerBoard = applyPlays(cloneBoard(drillCard.board), partial);
			selectedFrom = null;
			return;
		}
		if (animating || !game || !local || partial.length === 0) return;
		animating = true;
		errMsg = null;
		selectedFrom = null;
		statusLine = 'Undo…';

		// Reverse-animate the last half-move only (smooth, step-by-step)
		const last = partial[partial.length - 1];
		const nextPartial = partial.slice(0, -1);
		const rev: Play = { from: last.to, to: last.from };

		try {
			await animateFly(rev, liveYou === 'black' ? 'b' : 'w', true);
			// Rebuild board from server start-of-turn + remaining partial
			local = applyPlays(fromGame(game), nextPartial);
			fly = null;
			partial = nextPartial;
			statusLine = nextPartial.length ? 'Undid last hop' : '';
		} catch {
			// fallback snap
			partial = [];
			local = fromGame(game);
			fly = null;
			statusLine = '';
		} finally {
			animating = false;
		}
	}

	function movesLeft(): number {
		if (!activeMoves) return 0;
		const soFar = analyzeOpen ? analyzePartial : partial;
		const matches = matchingMoves(activeMoves, soFar);
		if (!matches.length) return 0;
		return Math.max(0, (matches[0].plays?.length ?? 0) - soFar.length);
	}

	function closeAnalyze() {
		analyzeOpen = false;
		analyzeKind = 'checkers';
		analyzeCubeView = null;
		analyzePartial = [];
		analyzeSelected = null;
		errMsg = null;
		statusLine = '';
		fly = null;
	}

	function setAnalyzeKind(kind: AnalyzeKind) {
		if (kind === analyzeKind) return;
		analyzeKind = kind;
		analyzeResult = null;
		analyzeCubeView = null;
		analyzePartial = [];
		analyzeSelected = null;
		analyzeChosen = 0;
		analyzeListCollapsed = true;
		errMsg = null;
		statusLine = '';
		if (analyzeXgid.trim()) void loadAnalyzePosition(analyzeXgid);
	}

	async function loadAnalyzePosition(raw: string) {
		const xgid = raw.trim();
		const dice = analyzeKind === 'cube' ? ([0, 0] as [number, number]) : dicePair(analyzeD1, analyzeD2);
		if (!xgid) {
			errMsg = 'Paste an XGID';
			return;
		}
		if (!dice) {
			errMsg = 'Dice must be 1–6';
			return;
		}
		analyzeBusy = true;
		errMsg = null;
		try {
			const parsed = await parseXgid(xgid);
			const position = { ...parsed.position, dice };
			const side = position.turn === 'black' ? 'black' : 'white';
			analyzePosition = position;
			analyzeTurn = side;
			analyzeBase = boardFromPosition(position);
			analyzeBoard = cloneBoard(analyzeBase);
			analyzePartial = [];
			analyzeSelected = null;
			analyzeResult = null;
			analyzeCubeView = null;
			analyzeChosen = 0;
			analyzeGameOver = false;
			analyzeWinner = null;
			analyzeXgid = xgid;
			analyzeXgidLoaded = xgid;
			if (analyzeKind !== 'cube') {
				const legal = await fetchLegalMoves({
					points: position.points,
					barWhite: position.barWhite,
					barBlack: position.barBlack,
					offWhite: position.offWhite,
					offBlack: position.offBlack,
					turn: side,
					dice
				});
				analyzeMoves = normalizeLegalMoves(legal.legalMoves);
			} else {
				analyzeMoves = [];
			}
			analyzeDiceKey += 1;
			statusLine = '';
		} catch (e) {
			errMsg = e instanceof Error ? e.message : String(e);
		} finally {
			analyzeBusy = false;
		}
	}

	async function openAnalyze() {
		moreOpen = false;
		if (trainerOpen) closeTrainer();
		if (spectatorOpen) closeSpectator();
		xgidOpen = false;
		historyOpen = false;
		ratingsOpen = false;
		hideGrade();
		errMsg = null;
		if (!analyzeXgid.trim()) analyzeXgid = encodeXGID(startingBoard(), 'white');
		if (!analyzeBoard) analyzeBoard = startingBoard();
		analyzeOpen = true;
		analyzeListCollapsed = true;
		await loadAnalyzePosition(analyzeXgid);
	}

	async function setAnalyzeDie(index: 0 | 1, face: number) {
		if (analyzeBusy) return;
		const next: [number, number] = [analyzeD1, analyzeD2];
		next[index] = face;
		const pair = dicePair(next[0], next[1]);
		if (!pair) return;
		analyzeD1 = pair[0];
		analyzeD2 = pair[1];
		analyzeDiceKey += 1;
		analyzeResult = null;
		analyzeChosen = 0;
		analyzePartial = [];
		analyzeSelected = null;
		if (analyzeBase) analyzeBoard = cloneBoard(analyzeBase);
		if (!analyzePosition || !analyzeXgidLoaded || analyzeGameOver) return;
		analyzePosition = { ...analyzePosition, dice: pair };
		analyzeBusy = true;
		try {
			const legal = await fetchLegalMoves({
				points: analyzePosition.points,
				barWhite: analyzePosition.barWhite,
				barBlack: analyzePosition.barBlack,
				offWhite: analyzePosition.offWhite,
				offBlack: analyzePosition.offBlack,
				turn: analyzeTurn,
				dice: pair
			});
			analyzeMoves = normalizeLegalMoves(legal.legalMoves);
			errMsg = null;
		} catch (e) {
			errMsg = e instanceof Error ? e.message : String(e);
		} finally {
			analyzeBusy = false;
		}
	}

	function prefillDiceFromXgid(text: string) {
		const fromXgid = diceFromXgid(text);
		if (!fromXgid || (fromXgid[0] === analyzeD1 && fromXgid[1] === analyzeD2)) return;
		analyzeD1 = fromXgid[0];
		void setAnalyzeDie(1, fromXgid[1]);
	}

	async function runAnalyze() {
		if (analyzeBusy || animating || analyzeGameOver) return;
		const raw = analyzeXgid.trim();
		if (!raw) {
			errMsg = 'Paste an XGID';
			return;
		}
		if (analyzeKind === 'cube') {
			errMsg = null;
			if (raw !== analyzeXgidLoaded || !analyzePosition) {
				await loadAnalyzePosition(raw);
				if (errMsg || !analyzePosition) return;
			}
			analyzeBusy = true;
			try {
				analyzeCubeView = normalizeCube(await analyzeCube(analyzePayload(raw, [0, 0], null, false, 'cube')));
				analyzeResult = null;
				analyzeListCollapsed = false;
				if (analyzeBase) analyzeBoard = cloneBoard(analyzeBase);
				analyzePartial = [];
				analyzeSelected = null;
				statusLine = '';
			} catch (e) {
				errMsg = e instanceof Error ? e.message : String(e);
			} finally {
				analyzeBusy = false;
			}
			return;
		}
		const dice = dicePair(analyzeD1, analyzeD2);
		if (!dice) {
			errMsg = 'Dice must be 1–6';
			return;
		}
		errMsg = null;
		const same =
			raw === analyzeXgidLoaded &&
			!!analyzePosition &&
			analyzePosition.dice[0] === dice[0] &&
			analyzePosition.dice[1] === dice[1];
		let played = same ? analyzePartial : [];
		if (!same) {
			await loadAnalyzePosition(raw);
			if (errMsg || !analyzePosition) return;
			played = [];
		}
		if (played.length && !isTurnComplete(analyzeMoves, played)) {
			errMsg = 'Finish the move or undo it before analyzing';
			return;
		}
		const send = playedPlays(isTurnComplete(analyzeMoves, played));
		analyzeBusy = true;
		try {
			const result = normalizeAnalysis(
				await rankPosition(analyzePayload(raw, dice, send, true, undefined, analyzeDepth || undefined))
			);
			analyzeResult = result;
			analyzeCubeView = null;
			analyzeChosen = result.candidates.length ? Math.max(0, result.bestIndex) : 0;
			if (analyzeBase) analyzeBoard = cloneBoard(analyzeBase);
			analyzePartial = [];
			analyzeSelected = null;
			statusLine = '';
			await tick();
			document.querySelector('.cand-list .played')?.scrollIntoView({ block: 'nearest' });
		} catch (e) {
			errMsg = e instanceof Error ? e.message : String(e);
		} finally {
			analyzeBusy = false;
		}
	}

	async function continueAnalyze() {
		if (analyzeBusy || animating || !analyzeResult || !analyzePosition || analyzeGameOver) return;
		const plays = continuePlays(analyzeResult.candidates, analyzeChosen);
		analyzeBusy = true;
		errMsg = null;
		try {
			const next = await applyTurn(analyzePosition, plays);
			const dice = dicePair(analyzeD1, analyzeD2);
			const side = next.position.turn === 'black' ? 'black' : 'white';
			const positioned = dice && !next.gameOver ? { ...next.position, dice } : next.position;
			analyzeXgid = next.xgid;
			analyzeXgidLoaded = next.xgid;
			analyzeGameOver = next.gameOver;
			analyzeWinner = next.winner ?? null;
			analyzeTurn = side;
			analyzePosition = positioned;
			analyzeBase = boardFromPosition(positioned);
			analyzeBoard = cloneBoard(analyzeBase);
			analyzePartial = [];
			analyzeSelected = null;
			analyzeResult = null;
			analyzeChosen = 0;
			analyzeDiceKey += 1;
			if (!next.gameOver && dice) {
				const legal = await fetchLegalMoves({
					points: positioned.points,
					barWhite: positioned.barWhite,
					barBlack: positioned.barBlack,
					offWhite: positioned.offWhite,
					offBlack: positioned.offBlack,
					turn: side,
					dice
				});
				analyzeMoves = normalizeLegalMoves(legal.legalMoves);
			} else {
				analyzeMoves = [];
			}
			statusLine = '';
		} catch (e) {
			errMsg = e instanceof Error ? e.message : String(e);
		} finally {
			analyzeBusy = false;
		}
	}

	function undoAnalyze() {
		if (analyzeBusy || animating || !analyzePartial.length || !analyzeBase || analyzeResult) return;
		analyzePartial = analyzePartial.slice(0, -1);
		analyzeBoard = applyPlays(cloneBoard(analyzeBase), analyzePartial, analyzeTurn);
		analyzeSelected = null;
	}

	async function onAnalyzePoint(id: number) {
		if (!yourTurn || !analyzeBoard || !analyzeBase) return;
		const asFrom = id === 25 ? -999 : id;
		const asTo = id === 25 ? 0 : id;
		if (analyzeSelected === null) {
			const froms = legalFroms(analyzeMoves, analyzePartial);
			if (froms.includes(asFrom) || (id === 0 && froms.includes(0))) {
				analyzeSelected = id === 25 ? null : id;
			}
			return;
		}
		if (id === analyzeSelected) {
			analyzeSelected = null;
			return;
		}
		const tos = legalTos(analyzeMoves, analyzePartial, analyzeSelected);
		if (!tos.includes(asTo)) {
			const froms = legalFroms(analyzeMoves, analyzePartial);
			analyzeSelected = froms.includes(asFrom) ? asFrom : null;
			return;
		}
		const chain = playsToDestination(analyzeMoves, analyzePartial, analyzeSelected, asTo);
		if (!chain?.length) {
			analyzeSelected = null;
			return;
		}
		analyzeSelected = null;
		animating = true;
		let next = [...analyzePartial];
		const side = analyzeTurn;
		try {
			for (const play of chain) {
				statusLine = `You: ${formatPlay(play)}`;
				await animateFly(play, side === 'white' ? 'w' : 'b');
				if (!analyzeBoard) break;
				analyzeBoard = applyPlay(analyzeBoard, play, side);
				fly = null;
				next = [...next, play];
				analyzePartial = next;
			}
			if (matchingMoves(analyzeMoves, next).length === 0) {
				analyzePartial = [];
				analyzeBoard = cloneBoard(analyzeBase);
				errMsg = 'Illegal move sequence';
			} else {
				errMsg = null;
			}
		} finally {
			animating = false;
			fly = null;
			statusLine = '';
		}
	}

	function reviewThisGame() {
		if (!game) return;
		historyGameId = game.id;
		resultDialog?.close();
		historyOpen = true;
	}

	async function drillThisGame() {
		if (!game || resultBusy) return;
		const id = game.id;
		resultBusy = true;
		try {
			resultDialog?.close();
			await startTrainer({ gameId: id });
		} finally {
			resultBusy = false;
		}
	}

	function gradeWord(label: string) {
		switch (label) {
			case 'top':
				return 'Top';
			case 'good':
				return 'Good';
			case 'doubtful':
				return 'Doubtful';
			case 'error':
				return 'Error';
			default:
				return 'Blunder';
		}
	}

	const analyzePlayedRank = $derived(
		analyzeResult ? highlightedRank(analyzeResult.playedIndex, analyzeResult.candidates.length) : null
	);
	const boardStatusLine = $derived.by(() => {
		if (!analyzeOpen) return statusLine;
		if (statusLine) return statusLine;
		if (analyzeGameOver) return analyzeWinner === 'black' ? 'Black wins' : 'White wins';
		if (analyzeCubeView) return cubeActionLabel(analyzeCubeView.action);
		if (analyzeResult && analyzeResult.candidates.length === 0) return 'No legal move';
		if (yourTurn && analyzeTurn === 'black') return 'Your move';
		return '';
	});

	const bannerMsg = $derived.by(() => {
		if (analyzeOpen && !errMsg) {
			if (analyzeGameOver) return analyzeWinner === 'black' ? 'Black wins' : 'White wins';
			if (analyzeCubeView) {
				return `${cubeActionLabel(analyzeCubeView.action)} · ${cubeKindLabel(analyzeCubeView.equityType)}`;
			}
			if (analyzeResult && analyzeResult.candidates.length === 0) return 'No legal move';
			if (analyzeResult && analyzePlayedRank != null) {
				const played = analyzeResult.candidates[analyzePlayedRank];
				return `Your move ranked ${analyzePlayedRank + 1} · ${played.notation} · ${gradeWord(moveGrade(played.loss))} · loss ${played.loss.toFixed(3)}${quizRatingText(analyzeResult.rating, analyzeResult.ratingChange)}`;
			}
			if (analyzeResult && analyzeResult.candidates.length) {
				return `${analyzeResult.candidates.length} moves · top ${analyzeResult.candidates[0].notation}`;
			}
			if (analyzePartial.length) return analyzePartial.map((p) => formatPlay(p)).join(' · ');
			return analyzeKind === 'cube'
				? 'Analyze the cube before the roll'
				: 'Play a move on the board, or analyze the position';
		}
		if (trainerOpen && !errMsg) {
			if (drillEmpty) return drillEmpty;
			if (trainerResult && drillCard) {
				const best = trainerNotation(drillCard.best);
				if (trainerResult.rating >= 3) return `Correct · ${trainerResult.label} · Best: ${best}`;
				return `${trainerResult.label} · loss ${(trainerResult.lossMilli / 1000).toFixed(3)} · Best: ${best}`;
			}
			if (drillCard) {
				const tags = drillCard.tags.slice(0, 2).join(' · ').toLowerCase();
				return `Play the position you missed${tags ? ` (${tags})` : ''} · ${drillCard.dice[0]}–${drillCard.dice[1]}`;
			}
			return 'Loading your blunder bank…';
		}
		if (errMsg) return errMsg;
		if (!game && !spectatorOpen) return 'Choose a bot to start — or New game for the same one';
		if (animating && statusLine) return statusLine;
		if (game?.message && /double|takes|drops|Crawford/i.test(game.message)) return game.message;
		if (game?.lastBotPlays?.length) {
			return `Last bot: ${game.lastBotPlays.map((p: Play) => formatPlay(p)).join(' · ')}`;
		}
		if (game?.message) return game.message;
		return '';
	});
	const showGrade = $derived(!!shownGrade && !trainerOpen && !spectatorOpen);

	function raceLabel(): string {
		if (pipDiff > 0) return `You lead by ${pipDiff}`;
		if (pipDiff < 0) return `Bot leads by ${-pipDiff}`;
		return 'Even race';
	}

	async function copyXGID() {
		let id: string | null = null;
		try {
			id = await liveCopyXGID(game);
		} catch {
			id = game?.xgid ?? null;
		}
		if (!id) return;
		try {
			await navigator.clipboard.writeText(id);
			xgidMsg = 'XGID copied';
			setTimeout(() => (xgidMsg = null), 1500);
		} catch {
			xgidInput = id;
			xgidOpen = true;
			xgidMsg = 'Copy failed — paste from the box';
		}
	}

	async function playFromHistory(xgid: string) {
		historyOpen = false;
		moreOpen = false;
		xgidOpen = false;
		if (trainerOpen) closeTrainer();
		if (spectatorOpen) closeSpectator();
		analyzeOpen = false;
		xgidInput = xgid;
		await applyXGID(xgid);
	}

	async function applyXGID(xgid?: string) {
		const raw = (xgid ?? xgidInput).trim();
		if (!raw) return;
		hideGrade();
		errMsg = null;
		loading = true;
		animating = true;
		selectedFrom = null;
		partial = [];
		try {
			const g = await withRoll(await loadXGID(raw, difficulty, humanColor, botStyle));
			game = g;
			local = fromGame(g);
			showTurnDice(g);
			xgidOpen = false;
			xgidMsg = 'Position loaded';
			setTimeout(() => (xgidMsg = null), 1500);
			await autoPassIfNeeded();
		} catch (e) {
			errMsg = e instanceof Error ? e.message : String(e);
		} finally {
			loading = false;
			animating = false;
			restoreTurnStatus();
		}
	}

	function spectatorStep(delta: number) {
		if (!spectator) return;
		spectatorIndex = Math.max(0, Math.min(spectator.frames.length - 1, spectatorIndex + delta));
	}

	function onPlayKey(e: KeyboardEvent) {
		const action = playShortcut(e);
		if (!action) return;
		if (action === 'escape') {
			if (analyzeOpen) analyzeSelected = null;
			else selectedFrom = null;
			return;
		}
		if (action === 'undo') {
			if (analyzeOpen) undoAnalyze();
			else void undoPartial();
			return;
		}
		if (!spectatorOpen || !spectator) return;
		e.preventDefault();
		spectatorStep(action === 'spectator-prev' ? -1 : 1);
	}
</script>

<svelte:window onkeydown={onPlayKey} />

<div class="app" class:analyze={analyzeOpen || (trainerOpen && bankListOpen)} data-theme={themeId} style={themeCss}>
	<div class="sr-live" role="status" aria-live="polite" aria-atomic="true">{liveAnnounce}</div>
	<PlayHeader
		{spectatorOpen}
		{trainerOpen}
		{analyzeOpen}
		{spectator}
		{spectatorIndex}
		bind:spectatorPlaying
		bind:spectatorSpeed
		onSpectatorStep={spectatorStep}
		onSpectatorExit={closeSpectator}
		{drillDue}
		{game}
		onOpenRatings={() => (ratingsOpen = true)}
		{analyzeBoard}
		{analyzeKind}
		{analyzeTurn}
		{drillBank}
		{drillErr}
		{drillCard}
		{drillCardErr}
		{local}
		{pipYou}
		{pipYouPct}
		{pipBotN}
		raceText={raceLabel()}
		{liveEquity}
		{liveWinPct}
		{liveGammon}
		{liveBg}
		{liveYou}
		{partial}
		bind:drillTag
		{drillTagOptions}
		bind:bankListOpen
		{trainerResult}
		{drillEmpty}
		{animating}
		{loading}
		{errMsg}
		onUndoPartial={undoPartial}
		onNextTrainer={() => nextTrainer()}
		onCloseTrainer={closeTrainer}
		{analyzePartial}
		{analyzeResult}
		{analyzeBusy}
		{analyzeGameOver}
		{analyzeDepth}
		onAnalyzeDepth={(id) => {
			analyzeDepth = id;
			analyzeResult = null;
			analyzeChosen = 0;
		}}
		onUndoAnalyze={undoAnalyze}
		onRunAnalyze={runAnalyze}
		onContinueAnalyze={continueAnalyze}
		onCloseAnalyze={closeAnalyze}
		{liveCanDouble}
		{liveAwaitingRoll}
		{liveCanResignBackgammon}
		bind:resignArmed
		onDouble={offerDouble}
		onRoll={rollNow}
		onResign={resign}
		onNewGame={() => newGame()}
		bind:moreOpen
		{themeId}
		onTheme={setTheme}
		onSpectate={startSpectating}
		onStartTrainer={() => void startTrainer()}
		onOpenAnalyze={() => void openAnalyze()}
		onOpenHistory={() => {
			historyGameId = null;
			historyOpen = true;
		}}
		onToggleXgid={() => (xgidOpen = !xgidOpen)}
		{matchLength}
		{humanColor}
		{difficulty}
		{botStyle}
		onMatchLength={setMatchLength}
		onSeat={pickSeat}
		onBot={pickBot}
		onStyle={pickStyle}
	/>

	{#if analyzeOpen}
		<AnalyzePanel
			section="bar"
			bind:xgid={analyzeXgid}
			kind={analyzeKind}
			busy={analyzeBusy}
			d1={analyzeD1}
			d2={analyzeD2}
			onKindChange={setAnalyzeKind}
			onDieChange={setAnalyzeDie}
			onPaste={prefillDiceFromXgid}
			onLoad={() => loadAnalyzePosition(analyzeXgid)}
		/>
	{:else if xgidOpen}
		<XgidBar
			variant="live"
			bind:xgid={xgidInput}
			bind:seed={seedInput}
			message={xgidMsg}
			{loading}
			{animating}
			hasGame={!!game?.id}
			onLoad={() => applyXGID()}
			onCopy={copyXGID}
			onPlaySeed={playSeed}
			onClose={() => (xgidOpen = false)}
		/>
	{:else if trainerOpen && bankListOpen}
		<div class="xgid-bar bank-bar">
			<span class="xgid-msg">{filteredBankCards.length}/{drillBank.cards.length} cards</span>
			<button type="button" class="ghost" onclick={exportBankFile}>Export</button>
			<button type="button" class="ghost" onclick={() => importInput?.click()}>Import</button>
			<input
				bind:this={importInput}
				type="file"
				accept="application/json,.json"
				hidden
				onchange={importBankFile}
			/>
			<div class="bank-list">
				{#if filteredBankCards.length}
					{#each filteredBankCards as card (card.id)}
						<div class="bank-row">
							<button type="button" class="bank-card" onclick={() => void drillListedCard(card)}>
								<b>{card.tags.map(prettyTag).join(' · ') || 'Checker play'}</b>
								<span>{card.dice[0]}–{card.dice[1]} · loss {(card.lossMilli / 1000).toFixed(3)}</span>
							</button>
							<button type="button" class="ghost" aria-label="Delete card" onclick={() => removeBankCard(card.id)}>Delete</button>
						</div>
					{/each}
				{:else}
					<p class="muted">No cards{drillTag ? ' with this tag' : ' yet'}.</p>
				{/if}
			</div>
		</div>
	{/if}

	<HistoryPanel
		open={historyOpen}
		openGameId={historyGameId}
		onClose={() => {
			historyOpen = false;
			historyGameId = null;
		}}
		onPlayPosition={playFromHistory}
		onStartDrill={(item) => void startTrainer(item)}
	/>
	<RatingsPanel open={ratingsOpen} onClose={() => (ratingsOpen = false)} />

	{#if raceAlert}<div class="race-alert" role="status"><strong>Pure race</strong><span>Contact has ended — every pip counts now.</span></div>{/if}
	{#if resultOpen && game?.gameOver}
		<ResultCard
			{game}
			story={gameStory()}
			{seedCopied}
			{resultBusy}
			bind:dialog={resultDialog}
			onClose={() => (resultOpen = false)}
			onReview={reviewThisGame}
			onDrill={drillThisGame}
			onCopySeed={copySeed}
			onShare={shareResult}
			onNewGame={() => newGame()}
			onRematch={rematch}
		/>
	{/if}

	<!-- Always reserve one status row so the board never resizes mid-animation -->
	<div
		class="banner"
		class:err={!!errMsg}
		class:botlog={!analyzeOpen && !errMsg && !!game?.lastBotPlays?.length && !animating}
		class:info={!errMsg && !(game?.lastBotPlays?.length && !animating) && !!statusLine}
		class:empty={!errMsg && !bannerMsg && !showGrade}
	>
		<div class="banner-main">
			<span class="banner-cluster">
				{#if showGrade && shownGrade}
					<button
						type="button"
						class="grade-inline"
						class:gone={gradeFading}
						class:top={shownGrade.label === 'top'}
						class:good={shownGrade.label === 'good'}
						class:doubtful={shownGrade.label === 'doubtful'}
						class:error={shownGrade.label === 'error'}
						class:blunder={shownGrade.label === 'blunder'}
						aria-label={`${gradeWord(shownGrade.label)} grade. Click to dismiss`}
						title={shownGrade.kind === 'cube'
							? shownGrade.bestAction && shownGrade.bestAction !== shownGrade.cubeAction
								? `Best: ${shownGrade.bestAction}`
								: `Cube: ${shownGrade.cubeAction ?? 'decision'}`
							: shownGrade.best?.length
								? `Best: ${shownGrade.best.map((p) => formatPlay(p)).join(' · ')}${shownGrade.bestWin != null ? ` · ${formatWGB(shownGrade.bestWin, shownGrade.bestGammon, shownGrade.bestBg)}` : ''}${shownGrade.engine && shownGrade.engine !== 'static' ? ` · ${shownGrade.engine}` : ''}`
								: shownGrade.engine && shownGrade.engine !== 'static'
									? `Best play on the roll · ${shownGrade.engine}`
									: 'Best play on the roll'}
						onclick={dismissGrade}
					>
						<strong>{gradeWord(shownGrade.label)}</strong>
						{#if shownGrade.label !== 'top'}
							<span class="g-loss">−{shownGrade.loss.toFixed(3)}</span>
						{/if}
						{#if shownGrade.kind !== 'cube' && shownGrade.win != null}
							<span class="g-wgb">{formatWGB(shownGrade.win, shownGrade.gammon, shownGrade.bg)}</span>
						{/if}
					</button>
					{#if bannerMsg}<span class="g-dot" class:gone={gradeFading}>·</span>{/if}
				{/if}
				{#if bannerMsg}
					<span class="banner-msg">{bannerMsg}</span>
				{:else if !showGrade}
					&nbsp;
				{/if}
			</span>
		</div>
		<div class="banner-rail" aria-hidden="true"></div>
	</div>

	<div class="stage" class:split={analyzeOpen}>
		{#if shownBoard}
			<Board
				board={shownBoard}
				dice={boardDice}
				diceKey={analyzeOpen ? analyzeDiceKey : diceRollId}
				diceUsed={usedDiceForPlays(movePartial, boardDice, boardTurn === 'black' ? 'black' : 'white')}
				movesLeft={spectatorOpen ? 0 : movesLeft()}
				{selectableFrom}
				{selectableTo}
				selectedFrom={analyzeOpen ? analyzeSelected : selectedFrom}
				analysisBestPoints={analyzeOpen ? analysisBestPoints : []}
				analysisPlayedPoints={analyzeOpen ? analysisPlayedPoints : []}
				turn={boardTurn}
				humanColor={boardHuman}
				youOnRoll={analyzeOpen}
				gameOver={spectatorOpen ? spectatorIndex === (spectator?.frames.length ?? 1) - 1 : analyzeOpen ? analyzeGameOver : trainerOpen ? false : !!game?.gameOver}
				disabled={spectatorOpen || !yourTurn || liveAwaitingRoll}
				{fly}
				statusLine={boardStatusLine}
				{onFlyEnd}
				onPoint={onPoint}
				cubeValue={boardCube.value}
				cubeOwner={boardCube.owner}
				pendingDouble={boardCube.pending}
			/>
			{#if analyzeOpen}
				<AnalyzePanel
					section="pane"
					kind={analyzeKind}
					bind:listCollapsed={analyzeListCollapsed}
					cubeView={analyzeCubeView}
					result={analyzeResult}
					bind:chosen={analyzeChosen}
					playedRank={analyzePlayedRank}
				/>
			{/if}
		{:else}
			<div class="loading">
				{#if errMsg}
					<p>{errMsg}</p>
					<button type="button" class="new" aria-label="Retry" onclick={() => newGame()} disabled={loading || animating}>Retry</button>
				{:else}
					Starting…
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
	:global(#svelte),
	:global(body > div) {
		height: 100%;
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
		transition: background 0.35s ease, color 0.25s ease;
	}
	.sr-live {
		position: fixed;
		grid-row: 1;
		grid-column: 1;
		left: 0;
		top: 0;
		width: 1px;
		height: 1px;
		padding: 0;
		margin: -1px;
		overflow: hidden;
		clip: rect(0, 0, 0, 0);
		white-space: nowrap;
		border: 0;
		pointer-events: none;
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
	.xgid-msg {
		font-size: 0.75rem;
		color: var(--ui-to, #7dcea0);
		font-weight: 600;
	}
	.bank-bar .muted {
		color: var(--muted);
		font-size: 0.85rem;
		margin: 0;
		flex: 1 1 100%;
	}
	.bank-list {
		flex: 1 1 100%;
		display: grid;
		gap: 0.35rem;
		max-height: 11rem;
		overflow: auto;
	}
	.bank-row {
		display: flex;
		gap: 0.35rem;
		align-items: stretch;
	}
	.bank-card {
		flex: 1;
		display: flex;
		justify-content: space-between;
		gap: 0.5rem;
		text-align: left;
		border: 1px solid var(--chrome-border);
		border-radius: 8px;
		padding: 0.5rem;
		background: transparent;
		color: var(--ink);
		cursor: pointer;
		font: inherit;
	}
	.bank-card:hover {
		border-color: var(--accent);
	}
	.bank-card span {
		color: var(--muted);
		white-space: nowrap;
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
	.banner.botlog {
		background: var(--botlog-bg);
		color: var(--botlog-fg);
		font-weight: 600;
		letter-spacing: 0.02em;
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
	.grade-inline {
		display: inline-flex;
		align-items: baseline;
		gap: 0.35rem;
		flex-shrink: 0;
		opacity: 1;
		transition: opacity 0.4s ease;
		margin: 0;
		padding: 0;
		border: none;
		background: none;
		color: inherit;
		font: inherit;
		cursor: pointer;
	}
	.grade-inline:focus-visible {
		outline: 2px solid var(--accent);
		outline-offset: 2px;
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
	.grade-inline.gone,
	.g-dot.gone {
		opacity: 0;
	}
	.g-dot {
		color: var(--muted, #a89888);
		transition: opacity 0.4s ease;
	}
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
	.race-alert {
		position: fixed;
		z-index: 19000;
		top: 6.5rem;
		left: 50%;
		transform: translateX(-50%);
		display: flex;
		align-items: center;
		gap: var(--ui-3);
		padding: var(--ui-3) var(--ui-4);
		border: 1px solid color-mix(in srgb, var(--accent) 60%, transparent);
		border-radius: 999px;
		background: color-mix(in srgb, var(--chrome-0) 94%, transparent);
		box-shadow: 0 12px 32px #000a;
		animation: alert-in 0.25s ease-out;
	}
	.race-alert strong { color: var(--accent); }
	.race-alert span { color: var(--muted); font-size: 0.8125rem; }
	@keyframes alert-in { from { opacity: 0; transform: translate(-50%, -8px); } }

	.app.analyze {
		grid-template-rows: auto auto auto minmax(0, 1fr);
	}
	.stage.split {
		display: grid;
		grid-template-columns: minmax(0, 1fr) min(22rem, 34vw);
	}

	/* ========== MOBILE only ========== */
	@media (max-width: 720px) {
		.app {
			--control-h: 2.75rem;
			grid-template-rows: auto auto minmax(0, 1fr);
			padding-top: env(safe-area-inset-top, 0);
		}
		.app.analyze {
			grid-template-rows: auto auto auto minmax(0, 1fr);
		}
		.new,
		.ghost {
			min-height: 44px;
			min-width: 44px;
		}
		.new {
			padding: 0.38rem 0.65rem;
			font-size: 0.78rem;
		}
		.banner {
			height: 1.25rem;
			line-height: 1.25rem;
			font-size: 0.68rem;
		}
		.xgid-bar {
			padding: 0.35rem 0.55rem;
			flex-wrap: wrap;
		}
		.stage.split {
			grid-template-columns: 1fr;
			grid-template-rows: minmax(0, 1fr) auto;
		}
	}

	/* Short laptop displays (for example a 13-inch MacBook with browser chrome). */
	@media (min-width: 721px) and (max-height: 820px) {
		.app { --control-h: 2rem; }
		.banner {
			height: 1.25rem;
			line-height: 1.25rem;
		}
	}
</style>
