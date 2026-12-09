<script lang="ts">
	import type { HistoryDetail } from '$lib/api';
	import { prettyTag, type TaggedDecision } from '$lib/coach';
	import { cubeEventLabel, isCubeKind, type ReplayFrame } from '$lib/replay';
	import { gradeLoss, kindLabel, playLabel, sideLabel, wgbLabel } from '$lib/historyPanelFormat';
	import { isHumanEventSide, type HumanSide } from '$lib/humanSide';

	type Props = {
		detail: HistoryDetail;
		frame: ReplayFrame;
		selectedEventIndex: number | null;
		currentTags: TaggedDecision[];
		human: HumanSide;
		onJump: (eventIndex: number) => void;
	};

	let { detail, frame, selectedEventIndex, currentTags, human, onJump }: Props = $props();
</script>

<aside class="log-pane">
	<ol class="log">
		{#each detail.log?.events ?? [] as ev, i}
			<li class:active={selectedEventIndex === i || (selectedEventIndex === null && frame.eventIndex === i)}>
				<button type="button" class="log-btn" onclick={() => onJump(i)}>
					<span class="i">{i + 1}.</span>
					<span class="k">{kindLabel(ev.kind)}</span>
					{#if ev.kind === 1 || ev.kind === 2}
						<span class="s">{sideLabel(ev.side, human)}</span>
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
						{#if ev.kind === 1 && isHumanEventSide(ev.side, human) && ev.candidates?.length && ev.decision}
							<span class="delta negative">loss {((ev.lossMilli ?? 0) / 1000).toFixed(3)}</span>
							<span class="grade" class:blunder={gradeLoss(ev.lossMilli ?? 0) === 'blunder'}>{gradeLoss(ev.lossMilli ?? 0)}</span>
						{/if}
					{:else if isCubeKind(ev.kind)}
						<span class="s">{sideLabel(ev.side, human)}</span>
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
							>winner {ev.winner === 1 || ev.winner === 2
								? isHumanEventSide(ev.winner, human)
									? 'you'
									: 'bot'
								: '—'}</span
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

<style>
	.log-pane {
		min-height: 0;
		overflow: auto;
		border-left: 1px solid var(--chrome-border, #3d2e22);
		background: var(--chrome-0, #1a1410);
		padding: var(--ui-2, 0.5rem);
	}
	.analysis-list {
		padding: 0.45rem 0.65rem 0.6rem 2.3rem;
		font-size: 0.73rem;
		line-height: 1.5;
		color: var(--muted);
		background: color-mix(in srgb, var(--panel) 82%, transparent);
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
	.tag-line { margin: 0.3rem 0; color: var(--ink); }
	@media (max-width: 800px) {
		.log-pane {
			border-left: none;
			border-top: 1px solid var(--chrome-border, #3d2e22);
		}
		.log-btn {
			min-height: 44px;
			align-items: center;
		}
	}
</style>
