<script lang="ts">
	import { prettyTag, type SkillSummary, type TaggedDecision } from '$lib/coach';
	import { mixPct, type CareerStats } from '$lib/analytics';
	import { MIX_ORDER } from '$lib/historyPanelFormat';

	type Props = {
		loading: boolean;
		hasFilters: boolean;
		career: CareerStats | null;
		skillSummaries: SkillSummary[];
		practiceQueue: TaggedDecision[];
		onStartDrill: (item: { gameId: string; eventIndex: number }) => void;
	};

	let { loading, hasFilters, career, skillSummaries, practiceQueue, onStartDrill }: Props = $props();
</script>

<section class="insights">
	{#if loading}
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

<style>
	.muted {
		color: var(--muted, #a89888);
		font-size: 0.85rem;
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
</style>
