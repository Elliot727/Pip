<script lang="ts">
	import {
		describeApiError,
		getHistory,
		importMat,
		importXG,
		looksLikeMat,
		listAllHistory,
		listHistory,
		type HistoryDetail,
		type HistoryGradeFilter,
		type HistoryListOpts,
		type HistoryResultFilter,
		type HistorySummary,
		type Play
	} from '$lib/api';
	import { BOTS } from '$lib/bots';
	import {
		applyPlay,
		cloneBoard,
		formatEquity,
		type FlySpec,
		type LocalBoard,
		type Side
	} from '$lib/boardLogic';
	import {
		buildReplayFrames,
		cubeEventLabel,
		equitySeries,
		formatGameMoves,
		formatPositionExport,
		frameXGID,
		isCubeKind,
		type ReplayFrame
	} from '$lib/replay';
	import Board from '$lib/components/Board.svelte';
	import EquityGraph from '$lib/components/EquityGraph.svelte';
	import { prettyTag, summarizeSkills, tagGame, type SkillSummary, type TaggedDecision } from '$lib/coach';
	import { careerFromDetails, mixPct, type CareerStats, type GradeBand } from '$lib/analytics';
	import { gradeFromMilli } from '$lib/grades';
	import { gradeMixDots, gradeMixTitle, historyResultLabel, historyRowMeta } from '$lib/historyRows';
	import { extractBlunders, loadBank, mergeCards, saveBank } from '$lib/blunderBank';
	import { trapFocus } from '$lib/a11y';

	type Props = {
		open: boolean;
		onClose: () => void;
		onPlayPosition: (xgid: string) => void;
		onStartDrill: (item: { gameId: string; eventIndex: number }) => void;
		openGameId?: string | null;
	};

	let { open, onClose, onPlayPosition, onStartDrill, openGameId = null }: Props = $props();
	let panelEl: HTMLDivElement | undefined = $state();
	let loading = $state(false);
	let err = $state(null as string | null);
	let games = $state([] as HistorySummary[]);
	let detail = $state(null as HistoryDetail | null);
	let frames = $state([] as ReplayFrame[]);
	let scrub = $state(0);
	let playing = $state(false);
	let animating = $state(false);
	let displayBoard = $state(null as LocalBoard | null);
	let displayDice = $state([0, 0] as [number, number]);
	let statusLine = $state('');
	let fly = $state(null as FlySpec | null);
	let flyWait = $state(null as (() => void) | null);
	let flyId = 0;
	let showLog = $state(true);
	let playGen = 0; // cancel token for async nav
	let copyMsg = $state(null as string | null);
	let selectedEventIndex = $state(null as number | null);
	let exporting = $state(false);
	let exportProgress = $state('');
	let insightsOpen = $state(false);
	let insightsLoading = $state(false);
	let skillSummaries = $state([] as SkillSummary[]);
	let practiceQueue = $state([] as TaggedDecision[]);
	let career = $state(null as CareerStats | null);
	let insightsAt = $state('');
	let nextCursor = $state('');
	let loadingMore = $state(false);
	let listGen = 0;
	let loadedFilterKey = '';
	let filterBot = $state('');
	let filterResult = $state('' as '' | HistoryResultFilter);
	let filterFrom = $state('');
	let filterTo = $state('');
	let filterMinGrade = $state('' as '' | HistoryGradeFilter);
	let importOpen = $state(false);
	let importText = $state('');
	let importing = $state(false);
	let importFileEl = $state(null as HTMLInputElement | null);

	const GRADE_FILTERS: { value: HistoryGradeFilter; label: string }[] = [
		{ value: 'top', label: 'Top' },
		{ value: 'good', label: 'Good' },
		{ value: 'doubtful', label: 'Doubtful' },
		{ value: 'error', label: 'Error' },
		{ value: 'blunder', label: 'Blunder' }
	];

	const hasFilters = $derived(
		!!(filterBot || filterResult || filterFrom || filterTo || filterMinGrade)
	);
	const filterKey = $derived(
		`${filterBot}|${filterResult}|${filterFrom}|${filterTo}|${filterMinGrade}`
	);

	function listOpts(): HistoryListOpts {
		return {
			bot: filterBot || undefined,
			result: filterResult || undefined,
			from: filterFrom || undefined,
			to: filterTo || undefined,
			minGrade: filterMinGrade || undefined
		};
	}

	function clearFilters() {
		filterBot = '';
		filterResult = '';
		filterFrom = '';
		filterTo = '';
		filterMinGrade = '';
	}

	async function onImportFile(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		input.value = '';
		if (!file) return;
		importText = await file.text();
		importOpen = true;
	}

	async function submitImport() {
		const text = importText.trim();
		if (!text || importing) return;
		importing = true;
		err = null;
		try {
			if (looksLikeMat(text)) {
				const res = await importMat(text);
				importText = '';
				importOpen = false;
				await loadList(listOpts());
				const first = res.games?.[0];
				if (first?.id) await openGame(first.id);
			} else {
				const detail = await importXG(text);
				importText = '';
				importOpen = false;
				await loadList(listOpts());
				if (detail?.id) await openGame(detail.id);
			}
		} catch (e) {
			err = describeApiError(e);
		} finally {
			importing = false;
		}
	}

	const MIX_ORDER: { key: GradeBand; label: string }[] = [
		{ key: 'top', label: 'Top' },
		{ key: 'good', label: 'Good' },
		{ key: 'doubtful', label: 'Doubtful' },
		{ key: 'error', label: 'Error' },
		{ key: 'blunder', label: 'Blunder' }
	];

	const frame = $derived(frames[scrub] ?? null);
	const maxStep = $derived(Math.max(0, frames.length - 1));
	const series = $derived(equitySeries(frames));
	const shownEq = $derived(series.hasData ? series.values[scrub] : frame?.equity);
	const currentTags = $derived(detail ? tagGame(detail) : []);
	const performance = $derived.by(() => {
		const analyzed = (detail?.log?.events ?? []).filter(
			(ev) => ev.kind === 1 && ev.side === 1 && ev.decision && !!ev.candidates?.length
		);
		const legacy = (detail?.log?.events ?? []).filter(
			(ev) => ev.kind === 1 && ev.side === 1 && ev.decision && ev.deltaMilli != null
		);
		const decisions = analyzed.length ? analyzed : legacy;
		const lossMilli = analyzed.length
			? analyzed.reduce((sum, ev) => sum + (ev.lossMilli ?? 0), 0)
			: legacy.reduce((sum, ev) => sum + Math.max(0, -(ev.deltaMilli ?? 0)), 0);
		return {
			decisions: decisions.length,
			loss: lossMilli / 1000,
			score: decisions.length ? lossMilli / decisions.length : 0,
			proper: analyzed.length > 0
		};
	});

	function gradeLoss(lossMilli?: number) {
		if (lossMilli == null) return null;
		const label = gradeFromMilli(lossMilli);
		// The log has always printed this band as "optimal".
		return label === 'top' ? 'optimal' : label;
	}

	function playLabel(plays: Play[]) {
		return plays.map((p) => `${p.from || 'bar'}→${p.to || 'off'}`).join(' ');
	}

	function wgbLabel(c: { winMilli?: number; gammonMilli?: number; bgMilli?: number }) {
		if (c.winMilli == null) return '';
		const pct = (m?: number) => `${Math.round((m ?? 0) / 10)}%`;
		return ` · W ${pct(c.winMilli)} G ${pct(c.gammonMilli)} BG ${pct(c.bgMilli)}`;
	}

	$effect(() => {
		if (!open) {
			listGen += 1;
			cancelNav();
			detail = null;
			frames = [];
			scrub = 0;
			displayBoard = null;
			selectedEventIndex = null;
			err = null;
			fly = null;
			return;
		}
		void loadList({
			bot: filterBot || undefined,
			result: filterResult || undefined,
			from: filterFrom || undefined,
			to: filterTo || undefined,
			minGrade: filterMinGrade || undefined
		});
	});

	$effect(() => {
		if (!open || !openGameId) return;
		void openGame(openGameId);
	});

	$effect(() => {
		if (!open || !panelEl) return;
		return trapFocus(panelEl, onClose);
	});

	function onKey(e: KeyboardEvent) {
		if (open && e.key === 'Escape') onClose();
	}

	function cancelNav() {
		playing = false;
		playGen++;
		flyWait = null;
		fly = null;
		animating = false;
	}

	function sleep(ms: number) {
		return new Promise((r) => setTimeout(r, ms));
	}

	function onFlyEnd() {
		const done = flyWait;
		if (!done) return;
		flyWait = null;
		done();
	}

	function animateFly(play: Play, color: 'w' | 'b', reverse = false): Promise<void> {
		const safetyMs = reverse ? 700 : color === 'b' ? 850 : 600;
		return new Promise((resolve) => {
			flyId += 1;
			const id = flyId;
			flyWait = resolve;
			fly = { id, play, color, reverse };
			setTimeout(() => {
				if (fly?.id === id && flyWait) onFlyEnd();
			}, safetyMs);
		});
	}

	async function loadList(opts: HistoryListOpts) {
		const key = `${opts.bot ?? ''}|${opts.result ?? ''}|${opts.from ?? ''}|${opts.to ?? ''}|${opts.minGrade ?? ''}`;
		const gen = ++listGen;
		loading = true;
		err = null;
		if (!openGameId) {
			detail = null;
			frames = [];
			scrub = 0;
			displayBoard = null;
			selectedEventIndex = null;
			cancelNav();
		}
		if (loadedFilterKey !== key) {
			games = [];
			nextCursor = '';
		}
		try {
			const res = await listHistory(opts);
			if (gen !== listGen) return;
			games = res.games ?? [];
			nextCursor = res.nextCursor ?? '';
			loadedFilterKey = key;
			if (insightsOpen) void loadInsights();
		} catch (e) {
			if (gen !== listGen) return;
			err = e instanceof Error ? e.message : String(e);
		} finally {
			if (gen === listGen) loading = false;
		}
	}

	async function loadMore() {
		if (!nextCursor || loadingMore || loading) return;
		const gen = listGen;
		loadingMore = true;
		err = null;
		try {
			const res = await listHistory({ ...listOpts(), cursor: nextCursor });
			if (gen !== listGen) return;
			games = [...games, ...(res.games ?? [])];
			nextCursor = res.nextCursor ?? '';
		} catch (e) {
			if (gen !== listGen) return;
			err = e instanceof Error ? e.message : String(e);
		} finally {
			if (gen === listGen) loadingMore = false;
		}
	}

	async function openGame(id: string) {
		loading = true;
		err = null;
		copyMsg = null;
		showLog = typeof window === 'undefined' || !window.matchMedia('(max-width: 720px)').matches;
		cancelNav();
		try {
			detail = await getHistory(id);
			frames = buildReplayFrames(detail);
			scrub = 0;
			const f = frames[0];
			displayBoard = f ? cloneBoard(f.board) : null;
			displayDice = f?.dice ?? [0, 0];
			statusLine = f?.label ?? '';
		} catch (e) {
			err = e instanceof Error ? e.message : String(e);
		} finally {
			loading = false;
		}
	}

	async function copyText(text: string, ok: string) {
		try {
			await navigator.clipboard.writeText(text);
			copyMsg = ok;
		} catch {
			// Fallback for older Safari / non-secure contexts
			try {
				const ta = document.createElement('textarea');
				ta.value = text;
				ta.style.position = 'fixed';
				ta.style.left = '-9999px';
				document.body.appendChild(ta);
				ta.select();
				document.execCommand('copy');
				document.body.removeChild(ta);
				copyMsg = ok;
			} catch {
				copyMsg = 'Copy failed';
			}
		}
		setTimeout(() => {
			if (copyMsg === ok || copyMsg === 'Copy failed') copyMsg = null;
		}, 1600);
	}

	async function copyMoves() {
		if (!detail) return;
		await copyText(formatGameMoves(detail), 'Moves copied');
	}

	async function copyPosition() {
		if (!frame) return;
		await copyText(formatPositionExport(frame, scrub, maxStep), 'Position copied');
	}

	function playFromHere() {
		if (!frame || animating) return;
		onPlayPosition(frameXGID(frame));
	}

	function mdCell(value: string) {
		return value.replaceAll('|', '\\|').replaceAll('\n', ' ');
	}

	async function loadInsights() {
		insightsOpen = true;
		const stamp = `${filterKey}|${games[0]?.id ?? ''}|${nextCursor}`;
		if (career && insightsAt === stamp && !insightsLoading) return;
		insightsLoading = true;
		err = null;
		try {
			const all = await listAllHistory(listOpts());
			const details: HistoryDetail[] = [];
			const decisions: TaggedDecision[] = [];
			for (let start = 0; start < all.length; start += 6) {
				const settled = await Promise.allSettled(all.slice(start, start + 6).map((g) => getHistory(g.id)));
				for (const item of settled) {
					if (item.status !== 'fulfilled') continue;
					details.push(item.value);
					decisions.push(...tagGame(item.value));
				}
			}
			career = careerFromDetails(details);
			skillSummaries = summarizeSkills(decisions);
			practiceQueue = decisions.filter((d) => !d.accurate).sort((a, b) => b.lossMilli - a.lossMilli).slice(0, 30);
			insightsAt = stamp;
			let bank = loadBank();
			for (const d of details) bank = mergeCards(bank, extractBlunders(d), d.id);
			saveBank(bank);
		} catch (e) {
			err = e instanceof Error ? e.message : String(e);
		} finally {
			insightsLoading = false;
		}
	}

	async function exportAllMarkdown() {
		if (exporting) return;
		exporting = true;
		exportProgress = 'Loading history…';
		err = null;
		try {
			const all = await listAllHistory(listOpts());
			const details: HistoryDetail[] = [];
			for (let start = 0; start < all.length; start += 6) {
				const batch = all.slice(start, start + 6);
				const settled = await Promise.allSettled(batch.map((g) => getHistory(g.id)));
				for (const item of settled) if (item.status === 'fulfilled') details.push(item.value);
				exportProgress = `Exporting ${Math.min(start + batch.length, all.length)}/${all.length}…`;
			}

			const lines = ['# Pip game history', '', `Exported: ${new Date().toLocaleString()}`, `Games: ${details.length}`, '', '## Summary', '', '| Date | Opponent | Result | Plies | Equity |', '|---|---|---:|---:|---:|'];
			for (const game of details) {
				const result = game.winner === 'white' ? 'Won' : game.winner === 'black' ? 'Lost' : game.status;
				lines.push(`| ${mdCell(fmtTime(game.createdAt))} | ${mdCell(game.botName)} | ${result} | ${game.plyCount} | ${Number(game.equity).toFixed(3)} |`);
			}
			for (const game of details) {
				lines.push('', '---', '', `## ${fmtTime(game.createdAt)} — ${game.botName}`, '', '```text', formatGameMoves(game), '```');
				const tagged = tagGame(game);
				if (tagged.length) {
					lines.push('', '### Coaching tags', '');
					for (const d of tagged) lines.push(`- Move ${d.eventIndex + 1}: **${d.bestTags.join(' · ') || 'GENERAL'}** — ${d.accurate ? 'accurate' : `loss ${(d.lossMilli / 1000).toFixed(3)}`} (played: ${d.playedTags.join(' · ') || 'GENERAL'})`);
				}
			}
			const skills = summarizeSkills(details.flatMap(tagGame));
			if (skills.length) {
				lines.splice(5, 0, '', '## Skill summary', '', '| Skill | Accuracy | Positions | Average loss | Confidence |', '|---|---:|---:|---:|---|', ...skills.map((s) => `| ${s.tag} | ${Math.round(s.accuracy * 100)}% | ${s.decisions} | ${s.averageLoss.toFixed(3)} | ${s.severity} |`));
			}
			const blob = new Blob([`${lines.join('\n')}\n`], { type: 'text/markdown;charset=utf-8' });
			const url = URL.createObjectURL(blob);
			const a = document.createElement('a');
			a.href = url;
			a.download = `pip-history-${new Date().toISOString().slice(0, 10)}.md`;
			document.body.appendChild(a); a.click(); a.remove(); setTimeout(() => URL.revokeObjectURL(url), 1000);
			exportProgress = '';
		} catch (e) {
			err = e instanceof Error ? e.message : String(e);
			exportProgress = '';
		} finally { exporting = false; }
	}

	function backToList() {
		cancelNav();
		detail = null;
		frames = [];
		scrub = 0;
		displayBoard = null;
		selectedEventIndex = null;
	}

	function fmtTime(unix: number) {
		try {
			return new Date(unix * 1000).toLocaleString();
		} catch {
			return String(unix);
		}
	}

	function kindLabel(k: number) {
		if (k === 1) return 'move';
		if (k === 2) return 'pass';
		if (k === 3) return 'end';
		if (isCubeKind(k)) return cubeEventLabel(k);
		return `k${k}`;
	}

	function sideLabel(s?: number) {
		if (s === 1) return 'You';
		if (s === 2) return 'Bot';
		return '';
	}

	function snapTo(i: number) {
		const f = frames[i];
		if (!f) return;
		scrub = i;
		displayBoard = cloneBoard(f.board);
		displayDice = f.dice[0] ? f.dice : [0, 0];
		statusLine = f.label;
		fly = null;
	}

	async function animateForward(fromBoard: LocalBoard, target: ReplayFrame, gen: number) {
		if (!target.plays?.length || !target.side) {
			if (gen === playGen) {
				const idx = frames.indexOf(target);
				if (idx >= 0) snapTo(idx);
			}
			return;
		}
		const c: 'w' | 'b' = target.side === 'white' ? 'w' : 'b';
		let b = cloneBoard(fromBoard);
		displayBoard = b;
		displayDice = target.dice[0] ? target.dice : [0, 0];
		statusLine = target.label;
		for (const play of target.plays) {
			if (gen !== playGen) return;
			await animateFly(play, c, false);
			if (gen !== playGen) return;
			b = applyPlay(b, play, target.side);
			displayBoard = b;
			fly = null;
			await sleep(70);
		}
		if (gen === playGen) {
			const idx = frames.findIndex((f) => f.step === target.step && f.eventIndex === target.eventIndex);
			if (idx >= 0) scrub = idx;
			displayBoard = cloneBoard(target.board);
			statusLine = target.label;
		}
	}

	async function animateBackward(leaving: ReplayFrame, toIdx: number, gen: number) {
		const prev = frames[toIdx];
		if (!prev || !leaving.plays?.length || !leaving.side) {
			if (gen === playGen) snapTo(toIdx);
			return;
		}
		const c: 'w' | 'b' = leaving.side === 'white' ? 'w' : 'b';
		const side = leaving.side as Side;
		displayDice = leaving.dice[0] ? leaving.dice : [0, 0];
		statusLine = prev.label;

		for (let i = leaving.plays.length - 1; i >= 0; i--) {
			if (gen !== playGen) return;
			const p = leaving.plays[i];
			const rev: Play = { from: p.to, to: p.from };
			// Board state before reversing this hop = prev + plays[0..i]
			let before = cloneBoard(prev.board);
			for (const pl of leaving.plays.slice(0, i + 1)) {
				before = applyPlay(before, pl, side);
			}
			displayBoard = before;
			await animateFly(rev, c, true);
			if (gen !== playGen) return;
			// After hop: prev + plays[0..i-1]
			let mid = cloneBoard(prev.board);
			for (const pl of leaving.plays.slice(0, i)) {
				mid = applyPlay(mid, pl, side);
			}
			displayBoard = mid;
			fly = null;
			await sleep(50);
		}
		if (gen === playGen) {
			scrub = toIdx;
			displayBoard = cloneBoard(prev.board);
			displayDice = prev.dice[0] ? prev.dice : [0, 0];
			statusLine = prev.label;
		}
	}

	async function holdPass(target: ReplayFrame, gen: number) {
		displayDice = target.dice[0] ? target.dice : [0, 0];
		statusLine = `${target.side === 'white' ? 'You cannot move' : 'Bot cannot move'} — pass`;
		await sleep(1100);
		if (gen === playGen) snapTo(frames.indexOf(target));
	}

	/**
	 * @param sharedGen — when set (autoplay), do not bump playGen so the loop stays alive.
	 */
	async function goTo(target: number, animate = true, sharedGen?: number, keepSelection = false) {
		if (!frames.length) return;
		if (!keepSelection) selectedEventIndex = null;
		// Block re-entry only for manual clicks while animating
		if (animating && sharedGen === undefined) return;

		const to = Math.max(0, Math.min(maxStep, target));
		if (to === scrub && !animating) {
			snapTo(to);
			return;
		}
		const from = scrub;
		// Manual nav cancels autoplay; autoplay reuses one gen for the whole run
		const gen = sharedGen ?? ++playGen;
		if (sharedGen === undefined) {
			playing = false;
		}
		animating = true;
		try {
			if (animate && to === from + 1) {
				const next = frames[to];
				const prevBoard = frames[from]?.board ?? displayBoard;
				if (next && prevBoard && next.kind === 'turn' && next.plays?.length) {
					await animateForward(prevBoard, next, gen);
					return;
				}
				if (next?.kind === 'pass') {
					await holdPass(next, gen);
					return;
				}
				// End: quick snap
				if (gen === playGen) snapTo(to);
				return;
			}
			if (animate && to === from - 1) {
				const leaving = frames[from];
				if (leaving?.kind === 'turn' && leaving.plays?.length) {
					await animateBackward(leaving, to, gen);
					return;
				}
				if (gen === playGen) snapTo(to);
				return;
			}
			if (gen === playGen) snapTo(to);
		} finally {
			if (gen === playGen) animating = false;
		}
	}

	async function togglePlay() {
		if (playing) {
			playing = false;
			playGen++; // cancel in-flight step
			animating = false;
			fly = null;
			flyWait = null;
			return;
		}
		playing = true;
		const gen = ++playGen;
		if (scrub >= maxStep) {
			snapTo(0);
			await sleep(250);
		}
		while (playing && gen === playGen && scrub < maxStep) {
			const before = scrub;
			await goTo(scrub + 1, true, gen);
			if (!playing || gen !== playGen) break;
			// safety: if step didn't advance (e.g. empty), force snap forward
			if (scrub === before) {
				snapTo(Math.min(maxStep, before + 1));
			}
			if (scrub >= maxStep) break;
			await sleep(400);
		}
		if (gen === playGen) playing = false;
	}

	function onScrubInput(e: Event) {
		const v = Number((e.target as HTMLInputElement).value);
		void goTo(Number.isFinite(v) ? v : 0, false);
	}

	async function jumpToEvent(eventIndex: number) {
		const idx = frames.findIndex((f) => f.eventIndex === eventIndex);
		if (idx < 0) return;
		const target = frames[idx];
		if (target.kind === 'end' || idx === 0) {
			selectedEventIndex = eventIndex;
			await goTo(idx, false, undefined, true);
			return;
		}
		// A log click means “show me this move”: reset to the position immediately
		// before it, then use the same forward animation as step/play controls.
		cancelNav();
		snapTo(idx - 1);
		selectedEventIndex = eventIndex;
		await sleep(80);
		await goTo(idx, true, undefined, true);
	}
</script>

<svelte:window onkeydown={onKey} />

{#if open}
	<div class="overlay" class:replay-mode={!!detail} role="presentation">
		{#if !detail}
			<button type="button" class="scrim" aria-label="Close history" onclick={onClose}></button>
		{/if}

		<div
			class="panel"
			class:wide={!!detail}
			class:fullscreen={!!detail}
			bind:this={panelEl}
			role="dialog"
			aria-modal="true"
			aria-label="Game history"
			tabindex="-1"
		>
			{#if !detail}
				<header class="ph">
					<h2>Game history</h2>
					<div class="ph-actions">
						{#if exportProgress}<span class="muted">{exportProgress}</span>{/if}
						<button type="button" class="ghost" onclick={() => (importOpen = !importOpen)} aria-expanded={importOpen} aria-controls="match-import">{importOpen ? 'Hide import' : 'Import match'}</button>
						<button type="button" class="ghost" onclick={exportAllMarkdown} disabled={exporting || !games.length}>{exporting ? 'Exporting…' : 'Export all (.md)'}</button>
						<button type="button" class="x" aria-label="Close history" onclick={onClose}>✕</button>
					</div>
				</header>
				{#if importOpen}
					<form id="match-import" class="import-box" onsubmit={(e) => { e.preventDefault(); void submitImport(); }} aria-label="Import match file">
						<textarea
							class="import-in"
							bind:value={importText}
							spellcheck="false"
							placeholder="Paste a .mat file or XGID dump"
							aria-label="Match file"
						></textarea>
						<div class="import-actions">
							<input
								bind:this={importFileEl}
								type="file"
								accept=".mat,.txt,.xgid,text/plain"
								hidden
								onchange={onImportFile}
							/>
							<button type="button" class="ghost" onclick={() => importFileEl?.click()}>Choose file</button>
							<button type="submit" class="ghost" disabled={importing || !importText.trim()}>{importing ? 'Importing…' : 'Import'}</button>
						</div>
					</form>
				{/if}
				<form class="filters" onsubmit={(e) => e.preventDefault()} aria-label="Filter games">
					<label>
						<span>Bot</span>
						<select bind:value={filterBot}>
							<option value="">Any bot</option>
							{#each BOTS as bot}
								<option value={bot.id}>{bot.name}</option>
							{/each}
						</select>
					</label>
					<label>
						<span>Result</span>
						<select bind:value={filterResult}>
							<option value="">Any result</option>
							<option value="win">Win</option>
							<option value="loss">Loss</option>
							<option value="resigned">Resigned</option>
						</select>
					</label>
					<label>
						<span>From</span>
						<input type="date" bind:value={filterFrom} />
					</label>
					<label>
						<span>To</span>
						<input type="date" bind:value={filterTo} />
					</label>
					<label>
						<span>Min grade</span>
						<select bind:value={filterMinGrade} title="Games with this grade or worse">
							<option value="">Any grade</option>
							{#each GRADE_FILTERS as band}
								<option value={band.value}>{band.label}</option>
							{/each}
						</select>
					</label>
					{#if hasFilters}
						<button type="button" class="ghost clear" onclick={clearFilters}>Clear filters</button>
					{/if}
				</form>
				{#if games.length || hasFilters || insightsOpen}
					<nav class="history-tabs" aria-label="History sections">
						<button class:active={!insightsOpen} onclick={() => (insightsOpen = false)}>Games</button>
						<button class:active={insightsOpen} onclick={loadInsights}>Analytics</button>
					</nav>
				{/if}
			{/if}

			{#if err}
				<p class="err">{err}</p>
			{/if}

			{#if loading && !detail && !games.length}
				<p class="muted">Loading…</p>
			{:else if detail && displayBoard && frame}
				<div class="replay-fs">
					<header class="replay-chrome">
						<div class="rc-left">
							<button type="button" class="ghost" onclick={backToList}>← History</button>
							<span class="title">{fmtTime(detail.createdAt)}</span>
							<span class="muted"
								>vs {detail.botName}
								{#if detail.winner}
									· {detail.winner === 'white' ? 'you won' : 'bot won'}
								{/if}
							</span>
							{#if performance.decisions}
								<span class="performance" title={performance.proper ? 'Estimated Checker PR: average best-vs-played equity loss ×1000; lower is better. Full static heuristic analysis.' : 'Legacy estimate from position swings; newer games use best-vs-played analysis.'}>
									{performance.proper ? 'Checker PR' : 'Legacy est.'} {performance.score.toFixed(1)} · {performance.decisions} decisions
								</span>
							{/if}
						</div>
						<div class="rc-right">
							{#if copyMsg}
								<span class="copy-msg">{copyMsg}</span>
							{/if}
							<button
								type="button"
								class="ghost"
								onclick={copyPosition}
								disabled={animating}
								title="Copy this step as text for an AI, plus an XGID you can load back"
							>
								Copy position
							</button>
							<button
								type="button"
								class="ghost"
								onclick={playFromHere}
								disabled={animating}
								title="Close history and start a live game from this position"
							>
								Play from here
							</button>
							<button type="button" class="ghost" onclick={copyMoves} title="Copy full move list">
								Copy moves
							</button>
							<button type="button" class="ghost" onclick={() => (showLog = !showLog)}>
								{showLog ? 'Hide log' : 'Show log'}
							</button>
							<button type="button" class="x" aria-label="Close history" onclick={onClose}>✕</button>
						</div>
					</header>

					<div class="replay-body" class:with-log={showLog}>
						<div class="board-stage">
							<Board
								board={displayBoard}
								dice={displayDice[0] ? [...displayDice] : [1, 1]}
								movesLeft={0}
								selectableFrom={[]}
								selectableTo={[]}
								selectedFrom={null}
								turn={frame.side === 'black' ? 'black' : 'white'}
								gameOver={frame.kind === 'end'}
								disabled={true}
								{fly}
								{onFlyEnd}
								{statusLine}
								onPoint={() => {}}
								cubeValue={frame.cubeValue ?? 1}
								cubeOwner={frame.cubeOwner ?? 'centre'}
							/>
						</div>

						{#if showLog}
							<aside class="log-pane">
								<ol class="log">
									{#each detail.log?.events ?? [] as ev, i}
									<li class:active={selectedEventIndex === i || (selectedEventIndex === null && frame.eventIndex === i)}>
											<button type="button" class="log-btn" onclick={() => jumpToEvent(i)}>
												<span class="i">{i + 1}.</span>
												<span class="k">{kindLabel(ev.kind)}</span>
												{#if ev.kind === 1 || ev.kind === 2}
													<span class="s">{sideLabel(ev.side)}</span>
													<span class="d">{ev.d1}–{ev.d2}</span>
													{#if ev.plays?.length}
														<span class="p">
															{ev.plays.map((p) => `${p.from}→${p.to || 'off'}`).join(' ')}
														</span>
													{/if}
											{#if ev.kind === 1 && ev.equityMilli != null}
												<span class="e">eq {(ev.equityMilli / 1000).toFixed(2)}</span>
											{/if}
											{#if ev.kind === 1 && ev.deltaMilli != null}
												<span class="delta" class:negative={ev.deltaMilli < 0} title="Position swing, including dice luck">swing {(ev.deltaMilli / 1000).toFixed(3)}</span>
											{/if}
			{#if ev.kind === 1 && ev.side === 1 && ev.candidates?.length && ev.decision}
				<span class="delta negative">loss {((ev.lossMilli ?? 0) / 1000).toFixed(3)}</span>
				<span class="grade" class:blunder={gradeLoss(ev.lossMilli ?? 0) === 'blunder'}>{gradeLoss(ev.lossMilli ?? 0)}</span>
											{/if}
												{:else if isCubeKind(ev.kind)}
													<span class="s">{sideLabel(ev.side)}</span>
													{#if ev.cube}
														<span class="p"
															>cube {ev.cube}{ev.owner === 1
																? ' on White'
																: ev.owner === 2
																	? ' on Black'
																	: ' centred'}</span
														>
													{/if}
													{#if ev.bestAction && ev.bestAction !== (ev.cubeAction ?? cubeEventLabel(ev.kind))}
														<span class="p">best {ev.bestAction}</span>
													{/if}
													{#if ev.decision}
														<span class="delta negative">loss {((ev.lossMilli ?? 0) / 1000).toFixed(3)}</span>
														<span class="grade" class:blunder={gradeLoss(ev.lossMilli ?? 0) === 'blunder'}>{gradeLoss(ev.lossMilli ?? 0)}</span>
													{/if}
												{:else if ev.kind === 3}
													<span class="s"
														>winner {ev.winner === 1 ? 'you' : ev.winner === 2 ? 'bot' : '—'}</span
													>
												{/if}
										</button>
						{#if (selectedEventIndex === i || (selectedEventIndex === null && frame.eventIndex === i)) && isCubeKind(ev.kind)}
							<div class="analysis-list">
								<div>Cube market · best {ev.bestAction || '—'}</div>
								<div>no double {((ev.noDoubleMilli ?? 0) / 1000).toFixed(3)} · double-take {((ev.doubleTakeMilli ?? 0) / 1000).toFixed(3)} · double-pass {((ev.doublePassMilli ?? 0) / 1000).toFixed(3)}</div>
							</div>
						{:else if (selectedEventIndex === i || (selectedEventIndex === null && frame.eventIndex === i)) && ev.candidates?.length}
							{@const tagged = currentTags.find((d) => d.eventIndex === i)}
							<div class="analysis-list">
								<div>Top checker plays · cubeless W/G/BG · roll luck {((ev.luckMilli ?? 0) / 1000).toFixed(3)}</div>
								{#if tagged}<div class="tag-line"><b>Best:</b> {tagged.bestTags.map(prettyTag).join(' · ') || 'General checker play'} · <b>Played:</b> {tagged.playedTags.map(prettyTag).join(' · ') || 'General checker play'}</div>{/if}
												{#each ev.candidates as candidate, rank}
													<div>{rank + 1}. {playLabel(candidate.plays)} · eq {(candidate.equityMilli / 1000).toFixed(3)}{candidate.lossMilli ? ` · loss ${(candidate.lossMilli / 1000).toFixed(3)}` : ' · best'}{wgbLabel(candidate)}</div>
												{/each}
											</div>
										{/if}
									</li>
									{/each}
								</ol>
							</aside>
						{/if}
					</div>

					<footer class="scrub-bar">
						<div class="scrub-meta">
							<span class="step">Step {scrub} / {maxStep}</span>
							<span class="frame-lab">{statusLine || frame.label}</span>
							{#if shownEq != null}
								<span
									class="eq"
									class:up={shownEq > 0.02}
									class:down={shownEq < -0.02}
									title="White cubeless money equity after this step"
								>
									eq {formatEquity(shownEq)}
								</span>
							{/if}
							{#if frame.delta != null}
								<span class="eq">Δ {frame.delta.toFixed(3)}</span>
							{/if}
						</div>
						{#if series.hasData && frames.length > 1}
							<EquityGraph
								{series}
								current={scrub}
								disabled={animating}
								onJump={(i) => goTo(i, false)}
							/>
						{/if}
						<input
							class="slider"
							type="range"
							min="0"
							max={maxStep}
							value={scrub}
							oninput={onScrubInput}
							disabled={animating}
							aria-label="Replay step"
						/>
						<div class="controls">
							<button type="button" class="ctl" aria-label="First step" onclick={() => goTo(0, false)} disabled={animating}
								>⏮</button
							>
							<button
								type="button"
								class="ctl"
								aria-label="Previous step"
								onclick={() => goTo(scrub - 1, true)}
								disabled={animating || scrub <= 0}>◀</button
							>
							<button type="button" class="ctl play" aria-label={playing ? 'Pause replay' : 'Play replay'} onclick={togglePlay}>
								{playing ? '⏸' : '▶'}
							</button>
							<button
								type="button"
								class="ctl"
								aria-label="Next step"
								onclick={() => goTo(scrub + 1, true)}
								disabled={animating || scrub >= maxStep}>▶</button
							>
							<button
								type="button"
								class="ctl"
								aria-label="Last step"
								onclick={() => goTo(maxStep, false)}
								disabled={animating}>⏭</button
							>
						</div>
					</footer>
				</div>
			{:else if insightsOpen}
				<section class="insights">
					{#if insightsLoading}
						<p class="muted">Analysing your games…</p>
					{:else if !career || !career.games}
						<p class="muted">{hasFilters ? 'No analysed games match these filters.' : 'Finish a few analysed games to build a record.'}</p>
					{:else}
							<div class="stat-grid">
								<div class="stat"><b>{career.wins}–{career.losses}</b><span>Record</span></div>
								<div class="stat"><b>{career.games ? Math.round((career.wins / career.games) * 100) : 0}%</b><span>Win rate</span></div>
								<div class="stat" title="Average equity loss ×1000 on checker decisions. Lower is better."><b>{career.pr.toFixed(0)}</b><span>Checker PR</span></div>
								<div class="stat"><b>{Math.round(career.errorRate * 100)}%</b><span>Error+blunder</span></div>
							</div>
							<p class="stat-line">
								{career.decisions} decisions · avg loss {career.avgLoss.toFixed(3)}
								{#if career.luck}
									· luck {career.luck >= 0 ? '+' : ''}{career.luck.toFixed(3)}
								{/if}
							</p>

							<h4>Grade mix</h4>
							<div class="mix" title="Share of your checker decisions">
								{#each MIX_ORDER as band}
									{#if mixPct(career.mix, band.key) > 0}
										<span
											class="mix-seg {band.key}"
											style:width="{Math.max(mixPct(career.mix, band.key), 2)}%"
											title="{band.label}: {career.mix[band.key]} ({mixPct(career.mix, band.key).toFixed(0)}%)"
										></span>
									{/if}
								{/each}
							</div>
							<ul class="mix-legend">
								{#each MIX_ORDER as band}
									<li>
										<i class={band.key}></i>
										{band.label}
										<b>{career.mix[band.key]}</b>
									</li>
								{/each}
							</ul>

							{#if career.byBot.length}
								<h4>By opponent</h4>
								<table class="bot-table">
									<thead>
										<tr>
											<th>Bot</th>
											<th>W–L</th>
											<th>PR</th>
										</tr>
									</thead>
									<tbody>
										{#each career.byBot as row}
											<tr>
												<td>{row.name}</td>
												<td>{row.wins}–{row.losses}</td>
												<td>{row.decisions ? (row.avgLoss * 1000).toFixed(0) : '—'}</td>
											</tr>
										{/each}
									</tbody>
								</table>
							{/if}

							{#if skillSummaries.length}
								<h4>Weakest skills</h4>
								<div class="skill-grid">
									{#each skillSummaries.slice(0, 8) as skill}
										<div class="skill-card">
											<span class="confidence">{skill.severity} weakness</span>
											<strong>{prettyTag(skill.tag)}</strong>
											<span>{Math.round(skill.accuracy * 100)}% accuracy · {skill.decisions} positions</span>
											<span>Average loss {skill.averageLoss.toFixed(3)}</span>
											{#if skill.missedFor.length}
												<small>You often chose {skill.missedFor.map(prettyTag).join(' or ')} instead.</small>
											{/if}
										</div>
									{/each}
								</div>
							{/if}

							{#if practiceQueue.length}
								<h4>Blunder bank</h4>
								<p class="stat-line">Quiz is Drill mistakes (···) — FSRS repeats these positions until the miss rate drops. Open Drill to play them.</p>
								<div class="practice-list">
									{#each practiceQueue.slice(0, 10) as item}
										<button type="button" onclick={() => onStartDrill(item)}>
											<b>{item.bestTags.map(prettyTag).join(' · ') || 'Checker play'}</b>
											<span>{item.dice[0]}–{item.dice[1]} · loss {(item.lossMilli / 1000).toFixed(3)}</span>
										</button>
									{/each}
								</div>
							{/if}
						{/if}
					</section>
				{:else if !games.length}
					<p class="muted">{hasFilters ? 'No games match these filters.' : 'No finished games yet. Complete a game, or import an XGID dump, to see it here.'}</p>
				{:else}
				<ul class="list">
					{#each games as g}
						{@const mix = gradeMixDots(g.gradeCounts)}
						<li>
							<button type="button" class="row" onclick={() => openGame(g.id)}>
								<span class="when">{fmtTime(g.createdAt)}</span>
								<span class="res">{historyResultLabel(g)}</span>
								<span class="meta">{historyRowMeta(g)}</span>
								{#if mix.length}
									<span class="row-mix" title={gradeMixTitle(mix)}>
										{#each mix as band}
											<i class={band.key} title="{band.label}: {band.count}"></i>
										{/each}
									</span>
								{/if}
							</button>
						</li>
					{/each}
				</ul>
				{#if nextCursor}
					<button type="button" class="ghost more" onclick={loadMore} disabled={loadingMore}>
						{loadingMore ? 'Loading…' : 'Load more'}
					</button>
				{/if}
				{/if}
		</div>
	</div>
{/if}

<style>
	.overlay {
		position: fixed;
		inset: 0;
		z-index: 30000;
		display: flex;
		justify-content: flex-end;
	}
	.overlay.replay-mode {
		justify-content: stretch;
	}
	.scrim {
		position: absolute;
		inset: 0;
		border: 0;
		background: #0008;
		cursor: pointer;
	}
	.panel {
		position: relative;
		width: min(420px, 100%);
		height: 100%;
		background: var(--chrome-0, #1a1410);
		border-left: 1px solid var(--chrome-border, #3d2e22);
		color: var(--ink, #f3ebe0);
		padding: var(--ui-4, 1rem);
		overflow: auto;
		box-shadow: -12px 0 40px #000a;
	}
	.panel.fullscreen {
		width: 100%;
		border: none;
		padding: 0;
		overflow: hidden;
		box-shadow: none;
		display: flex;
		flex-direction: column;
		background: var(--app-bg, #0e0c0a);
	}
	.ph {
		display: flex;
		align-items: center;
		justify-content: space-between;
		margin-bottom: 0.75rem;
	}
	.ph h2 {
		margin: 0;
		font-size: 1.1rem;
		white-space: nowrap;
		flex-shrink: 0;
	}
	.ph-actions { display: flex; align-items: center; gap: var(--ui-2, 0.5rem); flex-wrap: wrap; justify-content: flex-end; }
	.import-box {
		display: grid;
		gap: 0.45rem;
		margin: 0 0 var(--ui-3, 0.75rem);
	}
	.import-in {
		min-height: 4.5rem;
		width: 100%;
		resize: vertical;
		border: 1px solid var(--chrome-border, #3d2e22);
		border-radius: var(--control-radius, 0.5625rem);
		background: var(--chrome-1, #100c0a);
		color: var(--ink, #f3ebe0);
		padding: 0.5rem;
		font: inherit;
		font-size: 0.72rem;
		font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
		font-weight: 650;
	}
	.import-in:focus {
		outline: 2px solid color-mix(in srgb, var(--accent, #e8c57a) 55%, transparent);
		outline-offset: 1px;
	}
	.import-actions {
		display: flex;
		gap: var(--ui-2, 0.5rem);
		flex-wrap: wrap;
	}
	.filters {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 0.45rem 0.5rem;
		margin: 0 0 var(--ui-3, 0.75rem);
	}
	.filters label {
		display: grid;
		gap: 0.2rem;
	}
	.filters label span {
		font-size: 0.62rem;
		font-weight: 700;
		letter-spacing: 0.05em;
		text-transform: uppercase;
		color: var(--muted, #a89888);
	}
	.filters select,
	.filters input {
		min-height: var(--control-h, 2rem);
		width: 100%;
		border: 1px solid var(--chrome-border, #3d2e22);
		border-radius: var(--control-radius, 0.5625rem);
		background: var(--chrome-1, #100c0a);
		color: var(--ink, #f3ebe0);
		padding: 0 0.5rem;
		font: inherit;
		font-size: 0.78rem;
		font-weight: 650;
		color-scheme: dark;
	}
	.filters .clear {
		grid-column: 1 / -1;
		justify-self: start;
	}
	.more {
		width: 100%;
		margin-top: var(--ui-2, 0.5rem);
	}
	.history-tabs { display: grid; grid-template-columns: 1fr 1fr; gap: var(--ui-1, 0.25rem); margin: 0 0 var(--ui-3, 0.75rem); padding: var(--ui-1, 0.25rem); border-radius: 12px; background: #0003; }
	.history-tabs button { border: 0; border-radius: 7px; padding: 0.5rem; background: transparent; color: var(--muted); font-weight: 700; cursor: pointer; }
	.history-tabs button.active { background: color-mix(in srgb, var(--accent) 18%, transparent); color: var(--ink); }
	.x,
	.ghost {
		background: transparent;
		border: 1px solid var(--chrome-border, #3d2e22);
		color: var(--ink, #eee);
		border-radius: var(--control-radius, 0.5625rem);
		padding: var(--ui-2, 0.5rem) var(--ui-3, 0.75rem);
		cursor: pointer;
		font-size: 0.8rem;
		font-weight: 600;
	}
	.ghost:hover,
	.x:hover {
		border-color: var(--accent, #e8c57a);
	}
	.ghost:disabled {
		opacity: 0.45;
		cursor: not-allowed;
	}
	.err {
		color: #f0a0a0;
		padding: 0 1rem;
	}
	.muted {
		color: var(--muted, #a89888);
		font-size: 0.85rem;
	}
	.list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--ui-2, 0.5rem);
	}
	.row {
		width: 100%;
		text-align: left;
		display: flex;
		flex-direction: column;
		gap: 0.15rem;
		padding: var(--ui-3, 0.75rem);
		border-radius: 10px;
		border: 1px solid var(--chrome-border, #3d2e22);
		background: color-mix(in srgb, var(--chrome-1, #100c0a) 80%, #000);
		color: inherit;
		cursor: pointer;
	}
	.row:hover {
		border-color: var(--accent, #e8c57a);
	}
	.when {
		font-weight: 700;
		font-size: 0.85rem;
	}
	.res {
		color: var(--ui-from, var(--accent));
		font-size: 0.8rem;
		font-weight: 600;
	}
	.meta {
		font-size: 0.75rem;
		color: var(--muted, #a89888);
	}
	.row-mix {
		display: flex;
		align-items: center;
		gap: 0.22rem;
		margin-top: 0.12rem;
	}
	.row-mix i {
		width: 0.5rem;
		height: 0.5rem;
		border-radius: 2px;
		flex-shrink: 0;
	}

	/* —— Fullscreen replay —— */
	.replay-fs {
		height: 100%;
		display: grid;
		grid-template-rows: auto 1fr auto;
		min-height: 0;
	}
	.replay-chrome {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--ui-3, 0.75rem);
		padding: var(--ui-2, 0.5rem) var(--ui-4, 1rem);
		background: linear-gradient(180deg, var(--chrome-0), var(--chrome-1));
		border-bottom: 1px solid var(--chrome-border);
		flex-wrap: wrap;
	}
	.rc-left,
	.rc-right {
		display: flex;
		align-items: center;
		gap: var(--ui-2, 0.5rem);
		flex-wrap: wrap;
	}
	.copy-msg {
		font-size: 0.75rem;
		font-weight: 700;
		color: var(--accent, #e8c57a);
	}
	.title {
		font-weight: 700;
		font-size: 0.9rem;
	}
	.performance {
		font-size: 0.75rem;
		font-weight: 700;
		color: var(--ui-from, var(--accent));
	}

	.analysis-list {
		padding: 0.45rem 0.65rem 0.6rem 2.3rem;
		font-size: 0.73rem;
		line-height: 1.5;
		color: var(--muted);
		background: color-mix(in srgb, var(--panel) 82%, transparent);
	}
	.replay-body {
		min-height: 0;
		display: grid;
		grid-template-columns: 1fr;
	}
	.replay-body.with-log {
		grid-template-columns: 1fr min(280px, 32vw);
	}
	.board-stage {
		min-height: 0;
		height: 100%;
		overflow: hidden;
	}
	.log-pane {
		min-height: 0;
		overflow: auto;
		border-left: 1px solid var(--chrome-border, #3d2e22);
		background: var(--chrome-0, #1a1410);
		padding: var(--ui-2, 0.5rem);
	}
	.scrub-bar {
		display: flex;
		flex-direction: column;
		gap: var(--ui-2, 0.5rem);
		padding: var(--ui-2, 0.5rem) var(--ui-4, 1rem) var(--ui-3, 0.75rem);
		background: linear-gradient(0deg, var(--chrome-0), var(--chrome-1));
		border-top: 1px solid var(--chrome-border);
	}
	.scrub-meta {
		display: flex;
		align-items: baseline;
		gap: 0.75rem 1.25rem;
		flex-wrap: wrap;
		font-size: 0.8rem;
	}
	.step {
		font-weight: 700;
		color: var(--muted);
		font-variant-numeric: tabular-nums;
	}
	.frame-lab {
		font-weight: 600;
		flex: 1;
		min-width: 12rem;
	}
	.eq {
		color: var(--ui-from, var(--accent));
		font-weight: 700;
		font-variant-numeric: tabular-nums;
	}
	.eq.up {
		color: var(--ui-to, #7dcea0);
	}
	.eq.down {
		color: #e07070;
	}
	.slider {
		width: 100%;
		accent-color: var(--accent, #e8c57a);
		cursor: pointer;
	}
	.controls {
		display: flex;
		justify-content: center;
		gap: var(--ui-2, 0.5rem);
	}
	.ctl {
		min-width: 2.6rem;
		padding: var(--ui-2, 0.5rem) var(--ui-3, 0.75rem);
		border-radius: var(--control-radius, 0.5625rem);
		border: 1px solid var(--chrome-border, #3d2e22);
		background: var(--chrome-1, #100c0a);
		color: var(--ink, #eee);
		cursor: pointer;
		font-size: 0.95rem;
	}
	.ctl:hover:not(:disabled) {
		border-color: var(--accent, #e8c57a);
	}
	.ctl:disabled {
		opacity: 0.4;
		cursor: not-allowed;
	}
	.ctl.play {
		min-width: 3.2rem;
		background: color-mix(in srgb, var(--btn, #2a7a58) 85%, #000);
		font-weight: 700;
	}

	.log {
		margin: 0;
		padding: 0;
		list-style: none;
		display: flex;
		flex-direction: column;
		gap: 0.3rem;
		font-size: 0.75rem;
		font-variant-numeric: tabular-nums;
	}
	.log li {
		border-radius: 6px;
		background: #0003;
	}
	.log li.active {
		outline: 1px solid var(--accent, #e8c57a);
		background: color-mix(in srgb, var(--accent, #e8c57a) 14%, #000);
	}
	.log-btn {
		display: flex;
		flex-wrap: wrap;
		gap: 0.3rem 0.45rem;
		width: 100%;
		padding: 0.4rem 0.45rem;
		border: none;
		background: transparent;
		color: inherit;
		cursor: pointer;
		text-align: left;
		font: inherit;
	}
	.i {
		opacity: 0.45;
		min-width: 1.3rem;
	}
	.k {
		text-transform: uppercase;
		font-size: 0.62rem;
		letter-spacing: 0.04em;
		color: var(--muted);
		font-weight: 700;
	}
	.s {
		font-weight: 700;
	}
	.d {
		color: var(--ui-from, var(--accent));
		font-weight: 700;
	}
	.p {
		color: var(--ink);
	}
	.e {
		color: var(--muted);
	}
	.delta {
		margin-left: auto;
		font-weight: 700;
		color: #77c995;
	}
	.delta.negative {
		color: #efb06f;
	}
	.grade {
		padding: 0.05rem 0.28rem;
		border-radius: 4px;
		background: #a86024;
		color: white;
		font-size: 0.6rem;
		font-weight: 800;
		text-transform: uppercase;
	}
	.grade.blunder {
		background: #a93636;
	}

	@media (max-width: 800px) {
		.replay-body.with-log {
			grid-template-columns: 1fr;
			grid-template-rows: minmax(0, 1fr) min(18vh, 132px);
		}
		.log-pane {
			border-left: none;
			border-top: 1px solid var(--chrome-border, #3d2e22);
		}
		.ghost,
		.x,
		.ctl {
			min-height: 44px;
			min-width: 44px;
		}
		.ctl.play {
			min-width: 3.2rem;
		}
		.history-tabs button {
			min-height: 44px;
		}
		.filters select,
		.filters input,
		.filters .clear {
			min-height: 44px;
		}
		.slider {
			min-height: 44px;
		}
		.scrub-bar {
			padding: var(--ui-2, 0.5rem) var(--ui-3, 0.75rem) max(var(--ui-3, 0.75rem), env(safe-area-inset-bottom));
		}
		.replay-chrome {
			padding: var(--ui-2, 0.5rem) var(--ui-3, 0.75rem);
			gap: var(--ui-2, 0.5rem);
		}
		.rc-left .muted,
		.performance {
			display: none;
		}
		.frame-lab {
			min-width: 0;
		}
		.log-btn {
			min-height: 44px;
			align-items: center;
		}
	}
	.insights { margin: 0 0 var(--ui-4, 1rem); padding: var(--ui-3, 0.75rem); border: 1px solid var(--chrome-border); border-radius: 12px; background: color-mix(in srgb, var(--accent) 6%, transparent); }
	.insights h4 { margin: 1.15rem 0 0.7rem; }
	.insights h4:first-of-type { margin-top: 0.35rem; }
	.stat-grid {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 0.45rem;
		margin-bottom: 0.55rem;
	}
	.stat {
		display: grid;
		gap: 0.1rem;
		padding: 0.55rem 0.65rem;
		border-radius: 8px;
		background: #0003;
	}
	.stat b {
		font-size: 1.05rem;
		font-variant-numeric: tabular-nums;
	}
	.stat span {
		font-size: 0.65rem;
		font-weight: 700;
		letter-spacing: 0.05em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.stat-line {
		margin: 0 0 0.85rem;
		font-size: 0.75rem;
		color: var(--muted);
	}
	.mix {
		display: flex;
		height: 10px;
		border-radius: 99px;
		overflow: hidden;
		background: #0004;
		margin-bottom: 0.55rem;
	}
	.mix-seg { height: 100%; min-width: 2px; }
	.mix-seg.top, i.top { background: #7dcea0; }
	.mix-seg.good, i.good { background: #b8d47a; }
	.mix-seg.doubtful, i.doubtful { background: var(--accent, #e8c57a); }
	.mix-seg.error, i.error { background: #e09050; }
	.mix-seg.blunder, i.blunder { background: #e07070; }
	.mix-legend {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 0.25rem 0.75rem;
		margin: 0 0 0.4rem;
		padding: 0;
		list-style: none;
		font-size: 0.72rem;
		color: var(--muted);
	}
	.mix-legend li {
		display: flex;
		align-items: center;
		gap: 0.35rem;
	}
	.mix-legend i {
		width: 0.55rem;
		height: 0.55rem;
		border-radius: 2px;
		flex-shrink: 0;
	}
	.mix-legend b {
		margin-left: auto;
		color: var(--ink);
		font-variant-numeric: tabular-nums;
	}
	.bot-table {
		width: 100%;
		border-collapse: collapse;
		font-size: 0.78rem;
	}
	.bot-table th {
		text-align: left;
		font-size: 0.62rem;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--muted);
		padding: 0.25rem 0.35rem 0.4rem;
	}
	.bot-table td {
		padding: 0.32rem 0.35rem;
		border-top: 1px solid color-mix(in srgb, var(--chrome-border) 70%, transparent);
		font-variant-numeric: tabular-nums;
	}
	.bot-table td:nth-child(2),
	.bot-table td:nth-child(3),
	.bot-table th:nth-child(2),
	.bot-table th:nth-child(3) {
		text-align: right;
	}
	.skill-grid { display: grid; gap: var(--ui-2, 0.5rem); }
	.skill-card { display: grid; gap: var(--ui-1, 0.25rem); padding: var(--ui-3, 0.75rem); border-radius: var(--control-radius, 0.5625rem); background: #0002; font-size: 0.78rem; }
	.skill-card strong { color: var(--accent); font-size: 0.9rem; }
	.skill-card small { color: var(--muted); line-height: 1.35; }
	.confidence { text-transform: uppercase; letter-spacing: 0.06em; font-size: 0.62rem; color: var(--muted); }
	.practice-list { display: grid; gap: 0.35rem; }
	.practice-list button { display: flex; justify-content: space-between; gap: 0.5rem; text-align: left; border: 1px solid var(--chrome-border); border-radius: 8px; padding: 0.5rem; background: transparent; color: var(--ink); cursor: pointer; }
	.practice-list span { color: var(--muted); white-space: nowrap; }
	.tag-line { margin: 0.3rem 0; color: var(--ink); }
</style>
