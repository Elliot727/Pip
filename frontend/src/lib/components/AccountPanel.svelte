<script lang="ts">
	import { trapFocus } from '$lib/a11y';
	import {
		authErrorMessage,
		handleError,
		passwordError
	} from '$lib/account';
	import { signIn, signUp, type Account } from '$lib/api';

	type Mode = 'signin' | 'signup';

	type Props = {
		open: boolean;
		onClose: () => void;
		onSignedIn: (account: Account) => void;
	};

	let { open, onClose, onSignedIn }: Props = $props();
	let mode = $state('signin' as Mode);
	let handle = $state('');
	let password = $state('');
	let email = $state('');
	let busy = $state(false);
	let err = $state(null as string | null);
	let panelEl: HTMLDivElement | undefined = $state();

	const title = $derived(mode === 'signup' ? 'Create account' : 'Sign in');

	$effect(() => {
		if (!open) return;
		mode = 'signin';
		handle = '';
		password = '';
		email = '';
		err = null;
		busy = false;
	});

	$effect(() => {
		if (!open || !panelEl) return;
		return trapFocus(panelEl, onClose);
	});

	function setMode(next: Mode) {
		mode = next;
		err = null;
	}

	function localError(): string | null {
		if (mode === 'signup') return handleError(handle) ?? passwordError(password);
		if (!handle.trim()) return 'Enter a handle.';
		if (!password) return 'Enter a password.';
		return null;
	}

	async function submit() {
		const local = localError();
		if (local) {
			err = local;
			return;
		}
		busy = true;
		err = null;
		try {
			const account =
				mode === 'signup'
					? await signUp({
							handle: handle.trim(),
							password,
							email: email.trim() || undefined
						})
					: await signIn({ handle: handle.trim(), password });
			onSignedIn(account);
			onClose();
		} catch (e) {
			err = authErrorMessage(e, mode);
		} finally {
			busy = false;
		}
	}

	function onKey(e: KeyboardEvent) {
		if (open && e.key === 'Escape') onClose();
	}
</script>

<svelte:window onkeydown={onKey} />

{#if open}
	<button type="button" class="backdrop" aria-label="Close account" onclick={onClose}></button>
	<div
		class="panel"
		bind:this={panelEl}
		role="dialog"
		aria-modal="true"
		aria-labelledby="account-title"
		tabindex="-1"
	>
		<header>
			<div>
				<h2 id="account-title">{title}</h2>
				<p class="sub">Play online with a handle. Bot play, quiz, and analysis stay available signed out.</p>
			</div>
			<button type="button" class="ghost" onclick={onClose}>Close</button>
		</header>

		<div class="tabs" role="tablist" aria-label="Account">
			<button
				type="button"
				role="tab"
				aria-selected={mode === 'signin'}
				class:on={mode === 'signin'}
				onclick={() => setMode('signin')}>Sign in</button
			>
			<button
				type="button"
				role="tab"
				aria-selected={mode === 'signup'}
				class:on={mode === 'signup'}
				onclick={() => setMode('signup')}>Sign up</button
			>
		</div>

		<form
			onsubmit={(e) => {
				e.preventDefault();
				void submit();
			}}
		>
			<label class="field">
				<span>Handle</span>
				<input
					class="in"
					type="text"
					name="username"
					autocomplete="username"
					spellcheck="false"
					autocapitalize="off"
					maxlength="20"
					aria-required="true"
					aria-invalid={err != null && (mode === 'signup' ? !!handleError(handle) : !handle.trim())}
					aria-describedby="account-err"
					bind:value={handle}
				/>
			</label>
			<label class="field">
				<span>Password</span>
				<input
					class="in"
					type="password"
					name="password"
					autocomplete={mode === 'signup' ? 'new-password' : 'current-password'}
					aria-required="true"
					aria-invalid={err != null && !!passwordError(password)}
					aria-describedby="account-err"
					bind:value={password}
				/>
			</label>
			{#if mode === 'signup'}
				<label class="field">
					<span>Email <em>(optional)</em></span>
					<input
						class="in"
						type="email"
						name="email"
						autocomplete="email"
						bind:value={email}
					/>
				</label>
			{/if}

			{#if err}
				<p id="account-err" class="err" role="alert">{err}</p>
			{:else}
				<p id="account-err" class="sr" role="status"></p>
			{/if}

			<div class="actions">
				<button type="submit" class="new" disabled={busy}>
					{busy ? '…' : mode === 'signup' ? 'Create account' : 'Sign in'}
				</button>
			</div>
		</form>
	</div>
{/if}

<style>
	.backdrop {
		position: fixed;
		inset: 0;
		z-index: 30000;
		border: none;
		background: #000a;
		cursor: default;
	}
	.panel {
		position: fixed;
		z-index: 30001;
		top: 50%;
		left: 50%;
		transform: translate(-50%, -50%);
		width: min(32rem, calc(100vw - 1.5rem));
		max-height: min(80vh, 640px);
		overflow: auto;
		background: var(--chrome-0, #1c1410);
		border: 1px solid var(--chrome-border, #3d2e22);
		border-radius: 12px;
		box-shadow: 0 24px 60px #000c;
		padding: var(--ui-4, 1rem);
		color: var(--ink, #f3ebe0);
	}
	header {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
		gap: var(--ui-4, 1rem);
		margin-bottom: var(--ui-3, 0.75rem);
	}
	h2 {
		margin: 0;
		font-size: 1.15rem;
	}
	.sub {
		margin: var(--ui-1, 0.25rem) 0 0;
		font-size: 0.72rem;
		color: var(--muted, #a89888);
	}
	.tabs {
		display: flex;
		flex-wrap: wrap;
		gap: var(--ui-1, 0.25rem);
		margin-bottom: var(--ui-3, 0.75rem);
		align-items: center;
	}
	.tabs button {
		border: 1px solid var(--chrome-border, #3d2e22);
		background: transparent;
		color: var(--ink, #f3ebe0);
		padding: var(--ui-2, 0.5rem) var(--ui-3, 0.75rem);
		border-radius: var(--control-radius, 0.5625rem);
		cursor: pointer;
		font-size: 0.78rem;
		font-weight: 700;
	}
	.tabs button.on {
		background: color-mix(in srgb, var(--accent, #e8c57a) 22%, transparent);
		border-color: var(--accent, #e8c57a);
	}
	.ghost,
	.new {
		border: none;
		border-radius: var(--control-radius, 0.5625rem);
		min-height: var(--control-h, 2.125rem);
		padding: 0.4rem 0.8rem;
		font-weight: 650;
		cursor: pointer;
		font-family: inherit;
		font-size: 0.8125rem;
		line-height: 1.15;
	}
	.ghost {
		background: transparent;
		color: var(--ink, #f3ebe0);
		border: 1px solid var(--chrome-border, #3d2e22);
		font-size: 0.78rem;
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
	.field {
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
		margin-bottom: var(--ui-3, 0.75rem);
		font-size: 0.72rem;
		font-weight: 700;
		color: var(--muted, #a89888);
	}
	.field em {
		font-style: normal;
		font-weight: 600;
		opacity: 0.8;
	}
	.in {
		width: 100%;
		min-height: var(--control-h, 2.125rem);
		border: 1px solid var(--chrome-border, #3d2e22);
		border-radius: var(--control-radius, 0.5625rem);
		background: var(--chrome-1, #100c0a);
		color: var(--ink, #f3ebe0);
		padding: 0.4rem 0.65rem;
		font: inherit;
		font-size: 0.9rem;
		font-weight: 650;
	}
	.in:focus {
		outline: 2px solid color-mix(in srgb, var(--accent, #e8c57a) 55%, transparent);
		outline-offset: 1px;
	}
	.err {
		color: #f08080;
		font-size: 0.78rem;
		margin: 0 0 var(--ui-3, 0.75rem);
	}
	.sr {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip: rect(0, 0, 0, 0);
	}
	.actions {
		display: flex;
		justify-content: flex-end;
		gap: var(--ui-2, 0.5rem);
	}
	.new:focus-visible,
	.ghost:focus-visible,
	.tabs button:focus-visible {
		outline: 2px solid var(--accent, #e8c57a);
		outline-offset: 2px;
	}
	@media (max-width: 720px) {
		.new,
		.ghost,
		.tabs button,
		.in {
			min-height: 44px;
		}
	}
</style>
