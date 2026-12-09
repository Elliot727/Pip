import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { svelteTesting } from '@testing-library/svelte/vite';
import { defineConfig } from 'vitest/config';

export default defineConfig({
	plugins: [
		sveltekit({
			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},

			// Static SPA: Caddy serves /srv and reverse-proxies /api. Leave
			// VITE_API_URL unset so the browser stays same-origin.
			adapter: adapter({
				fallback: 'index.html'
			})
		}),
		svelteTesting()
	],
	server: {
		proxy: {
			'/api': 'http://localhost:8080',
			'/health': 'http://localhost:8080'
		}
	},
	test: {
		environment: 'jsdom',
		include: ['src/**/*.{test,spec}.{js,ts}'],
		setupFiles: ['./vitest.setup.ts'],
		alias: {
			'$app/navigation': new URL('./src/test/app-navigation.ts', import.meta.url).pathname,
			'$app/environment': new URL('./src/test/app-environment.ts', import.meta.url).pathname,
			'$app/paths': new URL('./src/test/app-paths.ts', import.meta.url).pathname,
			'$app/stores': new URL('./src/test/app-stores.ts', import.meta.url).pathname
		},
		coverage: {
			provider: 'v8',
			include: ['src/lib/**/*.ts'],
			exclude: ['src/lib/**/*.{test,spec}.ts', 'src/lib/**/*.svelte'],
			reporter: ['text', 'text-summary']
		}
	}
});
