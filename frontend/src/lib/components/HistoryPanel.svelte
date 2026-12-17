<script lang="ts">
	import {
		describeApiError,
		getHistory,
		importMat,
		importXG,
		looksLikeMat,
		listAllHistoryDetails,
		listHistory,
		type HistoryDetail,
		type HistoryGradeFilter,
		type HistoryListOpts,
		type HistoryResultFilter,
		type HistorySummary
	} from '$lib/api';
	import { formatGameMoves } from '$lib/replay';
	import { summarizeSkills, tagGame, type SkillSummary, type TaggedDecision } from '$lib/coach';
	import { careerFromDetails, type CareerStats } from '$lib/analytics';
	import { extractBlunders, loadBank, mergeCards, saveBank } from '$lib/blunderBank';
	import { botWon, humanSideOf, humanWon } from '$lib/humanSide';
	import { trapFocus } from '$lib/a11y';
	import { fmtTime, mdCell } from '$lib/historyPanelFormat';
	import HistoryImport from './history/HistoryImport.svelte';
	import HistoryInsights from './history/HistoryInsights.svelte';
	import HistoryReplay from './history/HistoryReplay.svelte';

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
				const imported = await importXG(text);
				importText = '';
				importOpen = false;
				await loadList(listOpts());
				if (imported?.id) await openGame(imported.id);
			}
		} catch (e) {
			err = describeApiError(e);
		} finally {
			importing = false;
		}
	}

	$effect(() => {
		if (!open) {
			listGen += 1;
			detail = null;
			err = null;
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

	async function loadList(opts: HistoryListOpts) {
		const key = `${opts.bot ?? ''}|${opts.result ?? ''}|${opts.from ?? ''}|${opts.to ?? ''}|${opts.minGrade ?? ''}`;
		const gen = ++listGen;
		loading = true;
		err = null;
		if (!openGameId) {
			detail = null;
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
		try {
			detail = await getHistory(id);
		} catch (e) {
			err = e instanceof Error ? e.message : String(e);
		} finally {
			loading = false;
		}
	}

	async function loadInsights() {
		insightsOpen = true;
		const stamp = `${filterKey}|${games[0]?.id ?? ''}|${nextCursor}`;
		if (career && insightsAt === stamp && !insightsLoading) return;
		insightsLoading = true;
		err = null;
		try {
			const details = await listAllHistoryDetails(listOpts());
			const decisions: TaggedDecision[] = [];
			for (const d of details) decisions.push(...tagGame(d));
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
			const details = await listAllHistoryDetails(listOpts());
			exportProgress = `Exporting ${details.length}…`;

			const lines = ['# Pip game history', '', `Exported: ${new Date().toLocaleString()}`, `Games: ${details.length}`, '', '## Summary', '', '| Date | Opponent | Result | Plies | Equity |', '|---|---|---:|---:|---:|'];
			for (const game of details) {
				const result = humanWon(game.winner, humanSideOf(game))
					? 'Won'
					: botWon(game.winner, humanSideOf(game))
						? 'Lost'
						: game.status;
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
		detail = null;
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
					<HistoryImport
						{importText}
						{importing}
						onImportText={(v) => (importText = v)}
						onFile={onImportFile}
						onSubmit={submitImport}
					/>
				{/if}
				{#await import('./history/HistoryList.svelte') then { default: HistoryList }}
					<HistoryList
						{games}
						{filterBot}
						{filterResult}
						{filterFrom}
						{filterTo}
						{filterMinGrade}
						{hasFilters}
						{nextCursor}
						{loadingMore}
						onFilterBot={(v) => (filterBot = v)}
						onFilterResult={(v) => (filterResult = v)}
						onFilterFrom={(v) => (filterFrom = v)}
						onFilterTo={(v) => (filterTo = v)}
						onFilterMinGrade={(v) => (filterMinGrade = v)}
						onClearFilters={clearFilters}
						onOpenGame={(id) => void openGame(id)}
						onLoadMore={() => void loadMore()}
						showRows={!insightsOpen && !(loading && !games.length)}
						showTabs={!!(games.length || hasFilters || insightsOpen)}
						{insightsOpen}
						onGamesTab={() => (insightsOpen = false)}
						onInsightsTab={() => void loadInsights()}
						err={err}
					/>
				{/await}
			{/if}

			{#if loading && !detail && !games.length}
				<p class="muted">Loading…</p>
			{:else if detail}
				{#if err}
					<p class="err">{err}</p>
				{/if}
				{#key detail.id}
					<HistoryReplay {detail} {onClose} {onPlayPosition} onBack={backToList} />
				{/key}
			{:else if insightsOpen}
				<HistoryInsights
					loading={insightsLoading}
					{hasFilters}
					{career}
					{skillSummaries}
					{practiceQueue}
					{onStartDrill}
				/>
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
	@media (max-width: 800px) {
		.ghost,
		.x {
			min-height: 44px;
			min-width: 44px;
		}
	}
</style>
