<script lang="ts">
	import favicon from '$lib/assets/favicon.svg';

	let { children } = $props();
</script>

<svelte:head>
	<title>Pip — Backgammon</title>
	<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover" />
	<link rel="icon" href={favicon} />
</svelte:head>

<div class="root">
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
</style>
