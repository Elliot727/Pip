<script lang="ts">
	import favicon from '$lib/assets/favicon.svg';
	import { page } from '$app/state';

	let { children } = $props();
	const showQuiz = $derived(page.url.pathname !== '/quiz');
</script>

<svelte:head>
	<title>Pip — Backgammon</title>
	<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover" />
	<link rel="icon" href={favicon} />
</svelte:head>

<div class="root">
	{#if showQuiz}
		<a class="quiz-link" href="/quiz">Quiz</a>
	{/if}
	{@render children()}
</div>

<style>
	:global(*),
	:global(*::before),
	:global(*::after) {
		box-sizing: border-box;
	}
	:global(html),
	:global(body) {
		margin: 0;
		padding: 0;
		height: 100%;
		max-height: 100%;
		overflow: hidden;
		background: #0c0907;
	}
	.root {
		height: 100%;
		max-height: 100dvh;
		max-height: 100svh;
		overflow: hidden;
		display: flex;
		flex-direction: column;
	}
	.root > :global(*) {
		flex: 1 1 auto;
		min-height: 0;
		max-height: 100%;
	}
	/* Stand-in until the ··· menu can own this. Same ghost-button metrics as the play screen. */
	.root > .quiz-link {
		position: fixed;
		z-index: 80;
		top: 0.78rem;
		left: 6.5rem;
		flex: 0 0 auto;
		min-height: 2.125rem;
		max-height: none;
		display: inline-flex;
		align-items: center;
		padding: 0.4rem 0.8rem;
		border: 1px solid color-mix(in srgb, var(--accent, #d4b06a) 45%, transparent);
		border-radius: 0.5625rem;
		background: transparent;
		color: var(--accent, #d4b06a);
		font-family: Inter, ui-sans-serif, -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif;
		font-size: 0.8125rem;
		font-weight: 650;
		line-height: 1.15;
		letter-spacing: 0.005em;
		text-decoration: none;
	}
	.quiz-link:hover {
		background: color-mix(in srgb, var(--accent, #d4b06a) 10%, transparent);
		border-color: color-mix(in srgb, var(--accent, #d4b06a) 70%, transparent);
	}
	@media (max-width: 720px) {
		.root > .quiz-link {
			top: auto;
			bottom: 0.6rem;
			left: 0.6rem;
		}
	}
</style>
