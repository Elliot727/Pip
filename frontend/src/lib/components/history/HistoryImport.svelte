<script lang="ts">
	type Props = {
		importText: string;
		importing: boolean;
		onImportText: (value: string) => void;
		onFile: (e: Event) => void;
		onSubmit: () => void;
	};

	let { importText, importing, onImportText, onFile, onSubmit }: Props = $props();
	let importFileEl = $state(null as HTMLInputElement | null);
</script>

<form
	id="match-import"
	class="import-box"
	onsubmit={(e) => {
		e.preventDefault();
		void onSubmit();
	}}
	aria-label="Import match file"
>
	<textarea
		class="import-in"
		value={importText}
		oninput={(e) => onImportText((e.currentTarget as HTMLTextAreaElement).value)}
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
			onchange={onFile}
		/>
		<button type="button" class="ghost" onclick={() => importFileEl?.click()}>Choose file</button>
		<button type="submit" class="ghost" disabled={importing || !importText.trim()}
			>{importing ? 'Importing…' : 'Import'}</button
		>
	</div>
</form>

<style>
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
	.ghost:hover {
		border-color: var(--accent, #e8c57a);
	}
	.ghost:disabled {
		opacity: 0.45;
		cursor: not-allowed;
	}
</style>
