<script lang="ts">
	import { trapFocus } from '$lib/a11y';
	import {
		AVATARS,
		DEFAULT_AVATAR_ID,
		HANDLE_COOLDOWN_DAYS,
		authErrorMessage,
		countryError,
		formatAccountDate,
		formatLeagueTier,
		formatOnlineRating,
		handleError
	} from '$lib/account';
	import {
		fetchMyProfile,
		signOut,
		updateMyProfile,
		type Account,
		type Profile
	} from '$lib/api';

	type Props = {
		open: boolean;
		account: Account | null;
		onClose: () => void;
		onSignedOut: () => void;
		onAccount: (account: Account) => void;
	};

	let { open, account, onClose, onSignedOut, onAccount }: Props = $props();
	let profile = $state(null as Profile | null);
	let handle = $state('');
	let country = $state('');
	let avatarId = $state(DEFAULT_AVATAR_ID);
	let busy = $state(false);
	let loading = $state(false);
	let err = $state(null as string | null);
	let saved = $state(null as string | null);
	let panelEl: HTMLDivElement | undefined = $state();

	const handleLabel = $derived(account?.handle ?? profile?.handle ?? '');

	$effect(() => {
		if (open) void load();
	});

	$effect(() => {
		if (!open || !panelEl) return;
		return trapFocus(panelEl, onClose);
	});

	function applyProfile(next: Profile) {
		profile = next;
		handle = next.handle;
		country = next.country ?? '';
		avatarId = AVATARS.some((a) => a.id === next.avatarId) ? next.avatarId : DEFAULT_AVATAR_ID;
	}

	async function load() {
		loading = true;
		err = null;
		saved = null;
		try {
			applyProfile(await fetchMyProfile());
		} catch (e) {
			err = authErrorMessage(e, 'profile');
			if (account) {
				handle = account.handle;
				if (!profile) {
					profile = {
						handle: account.handle,
						joinedAt: account.createdAt,
						avatarId: DEFAULT_AVATAR_ID,
						online: { rating: null, leagueTier: null, gamesPlayed: 0 }
					};
				}
			}
		} finally {
			loading = false;
		}
	}

	function patchBody() {
		const body: { handle?: string; country?: string; avatarId?: string } = {};
		const nextHandle = handle.trim();
		const nextCountry = country.trim().toUpperCase();
		if (nextHandle && nextHandle !== profile?.handle) body.handle = nextHandle;
		if (nextCountry !== (profile?.country ?? '').toUpperCase()) body.country = nextCountry;
		if (avatarId !== (profile?.avatarId ?? DEFAULT_AVATAR_ID)) body.avatarId = avatarId;
		return body;
	}

	async function save() {
		const handleErr = handleError(handle);
		if (handleErr) {
			err = handleErr;
			return;
		}
		const countryErr = countryError(country);
		if (countryErr) {
			err = countryErr;
			return;
		}
		const body = patchBody();
		if (!Object.keys(body).length) {
			saved = 'No changes.';
			err = null;
			return;
		}
		busy = true;
		err = null;
		saved = null;
		try {
			const next = await updateMyProfile(body);
			applyProfile(next);
			if (account && next.handle !== account.handle) {
				onAccount({ ...account, handle: next.handle });
			}
			saved = 'Saved.';
		} catch (e) {
			err = authErrorMessage(e, 'profile');
		} finally {
			busy = false;
		}
	}

	async function logout() {
		busy = true;
		err = null;
		try {
			await signOut();
			onSignedOut();
			onClose();
		} catch (e) {
			err = authErrorMessage(e, 'signout');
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
	<button type="button" class="backdrop" aria-label="Close profile" onclick={onClose}></button>
	<div
		class="panel"
		bind:this={panelEl}
		role="dialog"
		aria-modal="true"
		aria-labelledby="profile-title"
		tabindex="-1"
	>
		<header>
			<div>
				<h2 id="profile-title">{handleLabel || 'Account'}</h2>
				<p class="sub">
					{#if profile}
						Joined {formatAccountDate(profile.joinedAt)} · handle changes once every {HANDLE_COOLDOWN_DAYS} days
					{:else}
						Your handle, online rating, and league standing
					{/if}
				</p>
			</div>
			<button type="button" class="ghost" onclick={onClose}>Close</button>
		</header>

		{#if loading && !profile}
			<p class="muted">Loading…</p>
		{:else}
			<div class="quiz-summary">
				<div><span>Online rating</span><strong>{formatOnlineRating(profile?.online.rating)}</strong></div>
				<div><span>League</span><strong>{formatLeagueTier(profile?.online.leagueTier)}</strong></div>
				<div><span>Games</span><strong>{profile?.online.gamesPlayed ?? 0}</strong></div>
			</div>

			<form
				onsubmit={(e) => {
					e.preventDefault();
					void save();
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
						aria-invalid={err != null && !!handleError(handle)}
						aria-describedby="profile-err"
						bind:value={handle}
					/>
				</label>
				<label class="field">
					<span>Country <em>(optional)</em></span>
					<input
						class="in"
						type="text"
						name="country"
						autocomplete="country"
						spellcheck="false"
						autocapitalize="characters"
						maxlength="2"
						placeholder="GB"
						aria-invalid={err != null && !!countryError(country)}
						aria-describedby="profile-err"
						bind:value={country}
					/>
				</label>
				<div class="field">
					<span id="avatar-label">Avatar</span>
					<div class="picker" role="group" aria-labelledby="avatar-label">
						{#each AVATARS as opt (opt.id)}
							<button
								type="button"
								class="opt"
								class:on={avatarId === opt.id}
								aria-pressed={avatarId === opt.id}
								onclick={() => (avatarId = opt.id)}
							>
								{opt.label}
							</button>
						{/each}
					</div>
				</div>

				{#if err}
					<p id="profile-err" class="err" role="alert">{err}</p>
				{:else if saved}
					<p id="profile-err" class="ok" role="status">{saved}</p>
				{:else}
					<p id="profile-err" class="sr" role="status"></p>
				{/if}

				<div class="actions">
					<button type="button" class="ghost" onclick={() => void logout()} disabled={busy}>Sign out</button>
					<button type="submit" class="new" disabled={busy || loading}>
						{busy ? '…' : 'Save'}
					</button>
				</div>
			</form>
		{/if}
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
	.muted {
		font-size: 0.72rem;
		color: var(--muted, #a89888);
	}
	.quiz-summary {
		display: flex;
		gap: 0.5rem;
		margin-bottom: 1rem;
	}
	.quiz-summary div {
		flex: 1;
		padding: 0.65rem;
		border: 1px solid var(--chrome-border, #3d2e22);
		border-radius: 0.6rem;
	}
	.quiz-summary span {
		display: block;
		color: var(--muted, #a89888);
		font-size: 0.68rem;
	}
	.quiz-summary strong {
		display: block;
		margin-top: 0.2rem;
		color: var(--accent, #e8c57a);
		font-variant-numeric: tabular-nums;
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
	.picker {
		display: flex;
		flex-wrap: wrap;
		gap: 2px;
		padding: 2px;
		border-radius: var(--control-radius, 0.5625rem);
		border: 1px solid var(--chrome-border, #3d2e22);
		background: color-mix(in srgb, var(--chrome-1, #16110d) 90%, #000);
	}
	.opt {
		min-width: 3.2rem;
		padding: 0.28rem 0.55rem;
		border: none;
		border-radius: 6px;
		background: transparent;
		color: var(--muted, #a89888);
		cursor: pointer;
		font-family: inherit;
		font-size: 0.72rem;
		font-weight: 800;
		letter-spacing: 0.03em;
		text-transform: uppercase;
		line-height: 1.15;
	}
	.opt:hover {
		color: var(--ink, #f3ebe0);
		background: color-mix(in srgb, var(--accent, #e8c57a) 10%, transparent);
	}
	.opt.on {
		color: var(--ink, #f3ebe0);
		background: color-mix(in srgb, var(--accent, #e8c57a) 22%, transparent);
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
	.new:disabled,
	.ghost:disabled {
		opacity: 0.5;
		cursor: wait;
	}
	.err {
		color: #f08080;
		font-size: 0.78rem;
		margin: 0 0 var(--ui-3, 0.75rem);
	}
	.ok {
		color: var(--ui-to, #7dcea0);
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
		flex-wrap: wrap;
		gap: var(--ui-2, 0.5rem);
	}
	.new:focus-visible,
	.ghost:focus-visible,
	.opt:focus-visible {
		outline: 2px solid var(--accent, #e8c57a);
		outline-offset: 2px;
	}
	@media (max-width: 720px) {
		.new,
		.ghost,
		.opt,
		.in {
			min-height: 44px;
		}
		.quiz-summary {
			flex-direction: column;
		}
	}
</style>
