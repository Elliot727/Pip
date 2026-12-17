import js from '@eslint/js';
import diffPlugin from 'eslint-plugin-diff';
import svelte from 'eslint-plugin-svelte';
import globals from 'globals';
import ts from 'typescript-eslint';

const svelteProcessor = svelte.processors.svelte ?? svelte.processors['.svelte'];

// New-code only (PIP-174 / Elliot): existing findings stay until a cleanup ticket.
export default ts.config(
	js.configs.recommended,
	...ts.configs.recommended,
	...svelte.configs.recommended,
	...diffPlugin.configs['flat/diff'].map((config) => ({
		...config,
		ignores: ['**/*.svelte']
	})),
	{
		files: ['**/*.svelte'],
		processor: diffPlugin.composeProcessor(svelteProcessor, 'diff')
	},
	{
		languageOptions: {
			parserOptions: {
				extraFileExtensions: ['.svelte']
			},
			globals: {
				...globals.browser,
				...globals.node
			}
		}
	},
	{
		files: ['**/*.svelte', '**/*.svelte.ts', '**/*.svelte.js'],
		languageOptions: {
			parserOptions: {
				parser: ts.parser
			}
		}
	},
	{
		ignores: ['build/', '.svelte-kit/', 'node_modules/', 'coverage/']
	}
);
