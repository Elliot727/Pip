<script lang="ts">
	import { onMount, tick } from 'svelte';
	import Board from '$lib/components/Board.svelte';
	import AnalyzeMode from '$lib/components/AnalyzeMode.svelte';
	import BotPicker from '$lib/components/BotPicker.svelte';
	import ColorPicker from '$lib/components/ColorPicker.svelte';
	import StylePicker from '$lib/components/StylePicker.svelte';
	import HistoryPanel from '$lib/components/HistoryPanel.svelte';
	import RatingsPanel from '$lib/components/RatingsPanel.svelte';
	import ThemePicker from '$lib/components/ThemePicker.svelte';
	import { placeFixedMenu } from '$lib/placeMenu';
	import {
		chromeDensity,
		chromeShowsColor,
		chromeShowsMatch,
		chromeShowsPlayExtras,
		chromeShowsStyle
	} from '$lib/chromeDensity';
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
		matchHudLine,
		shouldAutoRoll
	} from '$lib/cube';
	import {
		analyzePayload,
		boardFromPosition,
		continuePlays,
		cubeActionLabel,
		cubeHighlight,
		cubeKindLabel,
		diceFromXgid,
		dicePair,
		formatCubeValue,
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
		formatEquity,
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
	import { resultHeadline, resultShareFacts, resultShareTitle, resultStoryLead } from '$lib/liveResult';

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
	let moreBtn: HTMLButtonElement | undefined = $state();
	let moreMenuStyle = $state('');
	let viewportW = $state(1280);
	const density = $derived(chromeDensity(viewportW));
	const showMatch = $derived(chromeShowsMatch(density));
	const showColor = $derived(chromeShowsColor(density));
	const showStyle = $derived(chromeShowsStyle(density));
	const showPlayExtras = $derived(chromeShowsPlayExtras(density));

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
			if (turn.plays?.length) board = await playSequence(turn.plays, liveBot, board);
			else {
				await holdLivePass('bot');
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

	function dieFace(e: Event): number {
		return Number((e.currentTarget as HTMLSelectElement).value);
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

<svelte:window
	bind:innerWidth={viewportW}
	onkeydown={onPlayKey}
	onresize={() => moreOpen && placeMoreMenu()}
/>

<div class="app" class:analyze={analyzeOpen || (trainerOpen && bankListOpen)} data-theme={themeId} style={themeCss}>
	<header class="chrome">
		<div class="brand">
			<span class="logo">PIP</span>
			{#if spectatorOpen}
				<span class="mode">Spectator</span>
			{:else if trainerOpen}
				<span class="mode">Drill · {drillDue} due</span>
			{:else if analyzeOpen}
				<span class="mode">Analyze</span>
			{:else if game?.yourElo}
				<button
					type="button"
					class="you-elo"
					title="Your Glicko-2 rating (click for ladder)"
					onclick={() => (ratingsOpen = true)}
				>
					{game.yourElo}
					{#if game.yourRd}<span class="rd">±{Math.round(game.yourRd)}</span>{/if}
				</button>
			{/if}
		</div>

		<div class="hud">
			{#if spectatorOpen && spectator}
				<div class="hud-card quiet">
					<strong>{spectator.whiteName} vs {spectator.blackName}</strong>
					<span>Turn {spectatorIndex + 1}/{spectator.frames.length} · {spectatorFrame?.pipWhite}–{spectatorFrame?.pipBlack} · {spectator.matchLength && spectator.matchLength > 0 ? `${spectator.matchLength}-pt` : 'Money'}</span>
				</div>
			{:else if analyzeOpen && analyzeBoard}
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
						<span class="race-mid">{raceLabel()}</span>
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
			{#if spectatorOpen}
				<button type="button" class="ghost" aria-label="Previous turn" onclick={() => spectatorStep(-1)}>‹</button>
				<button type="button" class="ghost" aria-label={spectatorPlaying ? 'Pause replay' : 'Play replay'} onclick={() => spectatorPlaying = !spectatorPlaying}>{spectatorPlaying ? 'Pause' : 'Play'}</button>
				<button type="button" class="ghost" aria-label="Next turn" onclick={() => spectatorStep(1)}>›</button>
				<select class="speed" bind:value={spectatorSpeed} aria-label="Playback speed"><option value={1200}>0.5×</option><option value={700}>1×</option><option value={320}>2×</option><option value={120}>4×</option></select>
				<button type="button" class="new" aria-label="Exit spectator" onclick={closeSpectator}>Exit</button>
			{:else if trainerOpen}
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
					<button type="button" class="ghost" aria-label="Undo last play" onclick={undoPartial} disabled={animating}>Undo</button>
				{/if}
				{#if errMsg}
					<button type="button" class="new" aria-label="Retry drill" onclick={() => nextTrainer()} disabled={loading || animating}>Retry</button>
				{:else if trainerResult || drillEmpty}
					<button type="button" class="new" aria-label="Next drill" onclick={() => nextTrainer()} disabled={loading || animating}>Next</button>
				{:else}
					<button type="button" class="ghost" aria-label="Skip drill" onclick={() => nextTrainer()} disabled={loading || animating || !!partial.length}>Skip</button>
				{/if}
				<button type="button" class="ghost" aria-label="Exit drill" onclick={closeTrainer}>Exit drill</button>
			{:else if analyzeOpen}
				{#if analyzePartial.length && !analyzeResult}
					<button type="button" class="ghost" onclick={undoAnalyze} disabled={animating || analyzeBusy}>Undo</button>
				{/if}
				{#if analyzeKind !== 'cube'}
					<select
						class="speed"
						aria-label="Analyze depth"
						title="Static cubeless ranking, or a ladder bot's search"
						value={analyzeDepth}
						disabled={analyzeBusy || animating}
						onchange={(e) => {
							analyzeDepth = (e.currentTarget as HTMLSelectElement).value;
							analyzeResult = null;
							analyzeChosen = 0;
						}}
					>
						<option value="">Static</option>
						{#each BOTS as bot}
							<option value={bot.id}>{bot.name}</option>
						{/each}
					</select>
				{/if}
				<button type="button" class="new" onclick={runAnalyze} disabled={analyzeBusy || animating || analyzeGameOver}>Analyze</button>
				<button
					type="button"
					class="new"
					onclick={continueAnalyze}
					disabled={analyzeBusy || animating || analyzeKind === 'cube' || !analyzeResult || analyzeGameOver}
				>Continue</button>
				<button type="button" class="ghost" onclick={closeAnalyze}>Exit</button>
			{:else}
			{#if showMatch}
				<select
					class="speed"
					aria-label="Game type"
					title="Money game or 7-point Crawford match"
					value={String(matchLength)}
					disabled={loading || animating}
					onchange={(e) => {
						const v = Number((e.currentTarget as HTMLSelectElement).value);
						setMatchLength(v === 7 ? 7 : 0);
					}}
				>
					<option value="0">Money</option>
					<option value="7">7-pt</option>
				</select>
			{/if}
			{#if showColor}
				<ColorPicker value={humanColor} onChange={pickSeat} disabled={loading || animating} />
			{/if}
			<BotPicker value={difficulty} onChange={pickBot} disabled={loading || animating} />
			{#if showStyle}
				<StylePicker value={botStyle} onChange={pickStyle} disabled={loading || animating} />
			{/if}
			{#if showPlayExtras && partial.length && !animating}
				<button type="button" class="ghost" onclick={undoPartial}>Undo</button>
			{/if}
			{#if showPlayExtras && liveCanDouble}
				<button type="button" class="ghost" onclick={offerDouble} disabled={loading || animating}>Double</button>
			{/if}
			{#if showPlayExtras && liveAwaitingRoll}
				<button type="button" class="ghost" onclick={rollNow} disabled={loading || animating}>Roll</button>
			{/if}
			{#if showPlayExtras && game && !game.gameOver}
				{#if resignArmed}
					<button type="button" class="ghost" onclick={() => (resignArmed = false)} disabled={loading || animating}>Cancel</button>
					<button type="button" class="ghost" onclick={() => resign(1)} disabled={loading || animating}>Single</button>
					<button type="button" class="ghost" onclick={() => resign(2)} disabled={loading || animating}>Gammon</button>
					<button type="button" class="ghost" onclick={() => resign(3)} disabled={loading || animating || !liveCanResignBackgammon}>Backgammon</button>
				{:else}
					<button type="button" class="ghost" onclick={() => (resignArmed = true)} disabled={loading || animating}>Resign</button>
				{/if}
			{/if}
			<button type="button" class="new" aria-label={errMsg && !game ? 'Retry' : 'New game'} onclick={() => newGame()} disabled={loading || animating}>
				{errMsg && !game ? 'Retry' : 'New game'}
			</button>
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
						{#if !showMatch}
							<li class="more-chrome">
								<span class="more-lab">Game</span>
								<select
									class="speed"
									aria-label="Game type"
									value={String(matchLength)}
									disabled={loading || animating}
									onchange={(e) => {
										const v = Number((e.currentTarget as HTMLSelectElement).value);
										setMatchLength(v === 7 ? 7 : 0);
										moreOpen = false;
									}}
								>
									<option value="0">Money</option>
									<option value="7">7-pt</option>
								</select>
							</li>
						{/if}
						{#if !showColor}
							<li class="more-chrome">
								<span class="more-lab">Seat</span>
								<ColorPicker
									value={humanColor}
									onChange={(id) => {
										pickSeat(id);
										moreOpen = false;
									}}
									disabled={loading || animating}
								/>
							</li>
						{/if}
						{#if !showStyle}
							<li class="more-chrome">
								<span class="more-lab">Style</span>
								<StylePicker
									value={botStyle}
									onChange={(id) => {
										pickStyle(id);
										moreOpen = false;
									}}
									disabled={loading || animating}
								/>
							</li>
						{/if}
						{#if !showPlayExtras && partial.length && !animating}
							<li>
								<button type="button" role="menuitem" onclick={() => { moreOpen = false; undoPartial(); }}>Undo</button>
							</li>
						{/if}
						{#if !showPlayExtras && liveCanDouble}
							<li>
								<button type="button" role="menuitem" disabled={loading || animating} onclick={() => { moreOpen = false; void offerDouble(); }}>Double</button>
							</li>
						{/if}
						{#if !showPlayExtras && liveAwaitingRoll}
							<li>
								<button type="button" role="menuitem" disabled={loading || animating} onclick={() => { moreOpen = false; void rollNow(); }}>Roll</button>
							</li>
						{/if}
						{#if !showPlayExtras && game && !game.gameOver}
							{#if resignArmed}
								<li>
									<button type="button" role="menuitem" disabled={loading || animating} onclick={() => (resignArmed = false)}>Cancel resign</button>
								</li>
								<li>
									<button type="button" role="menuitem" disabled={loading || animating} onclick={() => { moreOpen = false; void resign(1); }}>Resign single</button>
								</li>
								<li>
									<button type="button" role="menuitem" disabled={loading || animating} onclick={() => { moreOpen = false; void resign(2); }}>Resign gammon</button>
								</li>
								<li>
									<button
										type="button"
										role="menuitem"
										disabled={loading || animating || !liveCanResignBackgammon}
										onclick={() => { moreOpen = false; void resign(3); }}>Resign backgammon</button
									>
								</li>
							{:else}
								<li>
									<button type="button" role="menuitem" disabled={loading || animating} onclick={() => (resignArmed = true)}>Resign</button>
								</li>
							{/if}
						{/if}
						<li><a href="/quiz" role="menuitem">Quiz</a></li>
						<li><a href="/cube" role="menuitem">Cube</a></li>
						<li><a href="/openings" role="menuitem">Openings</a></li>
						<li><button type="button" role="menuitem" onclick={startSpectating}>Spectator mode</button></li>
						<li>
							<button type="button" role="menuitem" onclick={() => { moreOpen = false; void startTrainer(); }}>Drill mistakes</button>
						</li>
						<li>
							<button type="button" role="menuitem" onclick={() => { moreOpen = false; void openAnalyze(); }}>Analyze</button>
						</li>
						<li>
							<button
								type="button"
								role="menuitem"
								onclick={() => {
									moreOpen = false;
									historyGameId = null;
									historyOpen = true;
								}}>History</button
							>
						</li>
						<li>
							<button
								type="button"
								role="menuitem"
								onclick={() => {
									moreOpen = false;
									ratingsOpen = true;
								}}>Ratings</button
							>
						</li>
						<li>
							<button
								type="button"
								role="menuitem"
								onclick={() => {
									moreOpen = false;
									xgidOpen = !xgidOpen;
								}}>XGID</button
							>
						</li>
					</ul>
					<div class="more-theme">
						<span class="more-lab">Theme</span>
						<ThemePicker
							value={themeId}
							onChange={(id) => {
								setTheme(id);
								moreOpen = false;
							}}
						/>
					</div>
					</div>
				{/if}
			</div>
			{/if}
		</div>
	</header>

	{#if analyzeOpen}
		<div class="xgid-bar">
			<input
				class="xgid-in"
				type="text"
				placeholder="Paste XGID=… here"
				bind:value={analyzeXgid}
				spellcheck="false"
				onpaste={(e) => prefillDiceFromXgid(e.clipboardData?.getData('text') ?? '')}
			/>
			<AnalyzeMode value={analyzeKind} onChange={setAnalyzeKind} disabled={analyzeBusy} />
			{#if analyzeKind !== 'cube'}
				<span>Dice</span>
				<select
					class="speed"
					aria-label="First die"
					value={String(analyzeD1)}
					onchange={(e) => setAnalyzeDie(0, dieFace(e))}
				>
					{#each [1, 2, 3, 4, 5, 6] as face}
						<option value={String(face)}>{face}</option>
					{/each}
				</select>
				<select
					class="speed"
					aria-label="Second die"
					value={String(analyzeD2)}
					onchange={(e) => setAnalyzeDie(1, dieFace(e))}
				>
					{#each [1, 2, 3, 4, 5, 6] as face}
						<option value={String(face)}>{face}</option>
					{/each}
				</select>
			{/if}
			<button
				type="button"
				class="ghost"
				onclick={() => loadAnalyzePosition(analyzeXgid)}
				disabled={analyzeBusy || !analyzeXgid.trim()}
			>Load</button>
		</div>
	{:else if xgidOpen}
		<div class="xgid-bar">
			<input
				class="xgid-in"
				type="text"
				placeholder="Paste XGID=… here"
				bind:value={xgidInput}
				spellcheck="false"
			/>
			<button type="button" class="ghost" onclick={() => applyXGID()} disabled={loading || !xgidInput.trim()}
				>Load</button
			>
			<button type="button" class="ghost" onclick={copyXGID} disabled={!game?.id}>Copy</button>
			<input
				class="xgid-in"
				type="text"
				inputmode="numeric"
				placeholder="Seed"
				aria-label="Dice seed"
				bind:value={seedInput}
				spellcheck="false"
			/>
			<button
				type="button"
				class="ghost"
				aria-label="Play seed"
				onclick={playSeed}
				disabled={loading || animating || parseDiceSeed(seedInput) == null}
				>Play seed</button
			>
			<button type="button" class="ghost" onclick={() => (xgidOpen = false)}>Close</button>
			{#if xgidMsg}
				<span class="xgid-msg">{xgidMsg}</span>
			{/if}
		</div>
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
		<dialog
			bind:this={resultDialog}
			class="result-card"
			aria-labelledby="result-title"
			onclose={() => (resultOpen = false)}
		>
			<span class="result-kicker">Game story</span>
			<h2 id="result-title">{resultHeadline(game)}</h2>
			<p>{gameStory()}</p>
			<div class="result-stats">
				{#if game.match}
					<span><b>{game.match.scoreWhite}–{game.match.scoreBlack}</b> match{game.match.over ? '' : ` · game ${game.match.game}`}</span>
				{/if}
				{#if game.result}
					<span><b>{game.result.points}</b> {game.result.points === 1 ? 'point' : 'points'}</span>
				{/if}
				<span><b>{game.offWhite}–{game.offBlack}</b> borne off</span>
				<span><b>{game.pipWhite}–{game.pipBlack}</b> pips</span>
				{#if game.deltaElo !== undefined}<span><b>{game.deltaElo >= 0 ? '+' : ''}{game.deltaElo}</b> rating</span>{/if}
				{#if game.seed != null && game.seed !== ''}<span><b>{game.seed}</b> seed</span>{/if}
			</div>
			<div class="result-actions">
				<button type="button" class="ghost" aria-label="Close result" onclick={() => resultDialog?.close()}>Close</button>
				<button type="button" class="ghost" aria-label="Review this game" onclick={reviewThisGame}>Review this game</button>
				<button type="button" class="ghost" aria-label="Drill its misses" onclick={drillThisGame} disabled={resultBusy}>Drill its misses</button>
				{#if game.seed != null && game.seed !== ''}
					<button type="button" class="ghost" aria-label="Copy seed" onclick={copySeed}>{seedCopied ? 'Copied' : 'Copy seed'}</button>
				{/if}
				<button type="button" class="new" aria-label="Export result card" onclick={shareResult}>Export result card</button>
				<button type="button" class="new" aria-label="New game" onclick={() => newGame()}>New game</button>
				<button type="button" class="new" aria-label="Rematch (same dice)" onclick={rematch} disabled={game.seed == null || game.seed === ''}>Rematch (same dice)</button>
			</div>
		</dialog>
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
				<aside class="cand-pane" class:collapsed={analyzeListCollapsed} aria-label={analyzeKind === 'cube' ? 'Cube market' : 'Ranked moves'}>
					<button
						type="button"
						class="ghost cand-toggle"
						onclick={() => (analyzeListCollapsed = !analyzeListCollapsed)}
					>
						{analyzeListCollapsed
							? analyzeKind === 'cube'
								? 'Show cube'
								: 'Show moves'
							: analyzeKind === 'cube'
								? 'Hide cube'
								: 'Hide moves'}
					</button>
					{#if analyzeKind === 'cube'}
						{#if analyzeCubeView}
							{@const mark = cubeHighlight(analyzeCubeView.action)}
							<div class="cube-market">
								<p class="cube-kicker">{cubeKindLabel(analyzeCubeView.equityType)}</p>
								<p class="cube-action">{cubeActionLabel(analyzeCubeView.action)}</p>
								<ol class="cand-list">
									<li>
										<div class="cube-row" class:chosen={mark === 'noDouble'}>
											<span>No double</span>
											<span>{formatCubeValue(analyzeCubeView.noDouble, analyzeCubeView.equityType)}</span>
										</div>
									</li>
									<li>
										<div class="cube-row" class:chosen={mark === 'take'}>
											<span>Take</span>
											<span>{formatCubeValue(analyzeCubeView.doubleTake, analyzeCubeView.equityType)}</span>
										</div>
									</li>
									<li>
										<div class="cube-row" class:chosen={mark === 'pass'}>
											<span>Pass</span>
											<span>{formatCubeValue(analyzeCubeView.doublePass, analyzeCubeView.equityType)}</span>
										</div>
									</li>
								</ol>
							</div>
						{:else}
							<p class="cand-empty">Analyze the cube before the roll.</p>
						{/if}
					{:else}
						{#if analyzeResult}
							<div class="analysis-legend" aria-label="Board comparison legend">
								<span><i class="legend-swatch best"></i>Best move</span>
								{#if analyzeResult.playedIndex != null}<span><i class="legend-swatch played"></i>Played move</span>{/if}
							</div>
						{/if}
						{#if analyzeResult && analyzeResult.candidates.length === 0}
							<p class="cand-empty">No legal move</p>
						{:else if analyzeResult}
							<ol class="cand-list">
								{#each analyzeResult.candidates as candidate, i}
									{@const label = moveGrade(candidate.loss)}
									<li>
										<button
											type="button"
											class:played={i === analyzePlayedRank}
											class:chosen={i === analyzeChosen}
											aria-pressed={i === analyzeChosen}
											onclick={() => (analyzeChosen = i)}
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
											{#if i === analyzePlayedRank}<span>Played</span>{/if}
										</button>
									</li>
								{/each}
							</ol>
						{:else}
							<p class="cand-empty">Play a move on the board, or analyze the position.</p>
						{/if}
					{/if}
				</aside>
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
	@media (min-width: 1800px) {
		.chrome {
			padding: 0.8rem 2.75rem;
			min-height: 4.35rem;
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
		display: flex;
		flex-wrap: nowrap;
		gap: var(--ui-2);
		align-items: center;
		justify-self: end;
		justify-content: flex-end;
		min-width: 0;
		max-width: 100%;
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
	.xgid-in {
		flex: 1;
		min-width: 12rem;
		background: #0006;
		border: 1px solid var(--chrome-border, #3d2e22);
		border-radius: var(--control-radius);
		color: var(--ink, #f3ebe0);
		padding: var(--ui-2) var(--ui-3);
		font-family: ui-monospace, monospace;
		font-size: 0.75rem;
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
	.result-card {
		position: fixed;
		z-index: 21001;
		left: 50%; top: 50%; transform: translate(-50%, -50%);
		margin: 0;
		width: min(34rem, calc(100vw - 2rem));
		padding: 1.5rem;
		border: 1px solid var(--chrome-border);
		border-radius: 16px;
		background: linear-gradient(145deg, var(--chrome-0), var(--chrome-1));
		color: var(--ink);
		box-shadow: 0 24px 70px #000d;
	}
	.result-card::backdrop {
		background: #000a;
		backdrop-filter: blur(4px);
	}
	.result-kicker { color: var(--accent); font-size: 0.7rem; font-weight: 800; letter-spacing: 0.1em; text-transform: uppercase; }
	.result-card h2 { margin: var(--ui-2) 0; font-size: 1.75rem; }
	.result-card p { margin: 0 0 var(--ui-4); color: var(--muted); line-height: 1.55; }
	.result-stats { display: grid; grid-template-columns: repeat(auto-fit, minmax(6.5rem, 1fr)); gap: var(--ui-2); margin-bottom: var(--ui-4); }
	.result-stats span { padding: var(--ui-3); border-radius: var(--control-radius); background: #0003; color: var(--muted); font-size: 0.75rem; }
	.result-stats b { display: block; color: var(--ink); font-size: 1rem; }
	.result-actions { display: flex; justify-content: flex-end; flex-wrap: wrap; gap: var(--ui-2); }
	@keyframes alert-in { from { opacity: 0; transform: translate(-50%, -8px); } }

	.app.analyze {
		grid-template-rows: auto auto auto minmax(0, 1fr);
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
	.cube-market {
		padding: 0.2rem 0.1rem;
	}
	.cube-kicker {
		margin: 0 0 0.2rem;
		color: var(--muted);
		font-size: 0.7rem;
		font-weight: 800;
		letter-spacing: 0.08em;
		text-transform: uppercase;
	}
	.cube-action {
		margin: 0 0 var(--ui-2);
		color: var(--ink);
		font-size: 1rem;
		font-weight: 700;
	}
	.cube-row {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		gap: 0.55rem;
		padding: var(--ui-3);
		border-radius: 10px;
		border: 1px solid var(--chrome-border);
		background: color-mix(in srgb, var(--chrome-1) 80%, #000);
		font-size: 0.8rem;
		font-variant-numeric: tabular-nums;
	}
	.cube-row.chosen {
		border-color: var(--accent);
		outline: 1px solid var(--accent);
		background: color-mix(in srgb, var(--accent) 14%, #000);
	}
	.cand-toggle {
		display: none;
	}
	@media (max-width: 720px) {
		.stage.split {
			grid-template-columns: 1fr;
			grid-template-rows: minmax(0, 1fr) auto;
		}
		.cand-pane {
			position: relative;
			left: auto;
			right: auto;
			bottom: auto;
			z-index: 8;
			height: auto;
			max-height: min(28vh, 12.5rem);
			border-left: none;
			border-top: 1px solid var(--chrome-border);
			background: color-mix(in srgb, var(--chrome-0) 94%, transparent);
			padding-bottom: max(var(--ui-2), env(safe-area-inset-bottom));
		}
		.cand-pane.collapsed {
			max-height: none;
			overflow: hidden;
			padding-bottom: max(var(--ui-1), env(safe-area-inset-bottom));
		}
		.cand-pane.collapsed .analysis-legend,
		.cand-pane.collapsed .cand-list,
		.cand-pane.collapsed .cand-empty,
		.cand-pane.collapsed .cube-market {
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
		.cand-list button,
		.cube-row {
			min-height: 44px;
		}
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
		.chrome > .brand,
		.chrome > .actions {
			flex-wrap: nowrap;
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
			order: 3;
			flex: 1 1 100%;
			width: 100%;
			min-width: 0;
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
			flex: 1 1 auto;
			flex-wrap: nowrap;
			justify-content: flex-end;
			gap: 0.35rem;
			margin-left: auto;
			max-width: 100%;
			min-width: 0;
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
		.banner {
			height: 1.25rem;
			line-height: 1.25rem;
			font-size: 0.68rem;
		}
		.xgid-bar {
			padding: 0.35rem 0.55rem;
			flex-wrap: wrap;
		}
		.xgid-in {
			min-width: 0;
			flex: 1 1 100%;
			font-size: 0.7rem;
			min-height: 44px;
		}
		.result-stats {
			grid-template-columns: 1fr;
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

	/* Short laptop displays (for example a 13-inch MacBook with browser chrome). */
	@media (min-width: 721px) and (max-height: 820px) {
		.chrome {
			min-height: 0;
			padding-top: 0.35rem;
			padding-bottom: 0.3rem;
			row-gap: 0.35rem;
		}
		.app { --control-h: 2rem; }
		.hud-card { padding: 0.28rem 0.8rem; }
		.banner {
			height: 1.25rem;
			line-height: 1.25rem;
		}
	}
</style>
