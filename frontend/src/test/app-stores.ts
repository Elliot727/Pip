/** Generic SvelteKit `$app/stores` stub for route tests (quiz, cube, …). */

import { readable } from 'svelte/store';

export const page = readable({
	url: new URL('http://localhost/'),
	params: {},
	route: { id: null as string | null },
	status: 200,
	error: null,
	data: {},
	form: null
});

export const navigating = readable(null);

const updatedReadable = readable(false);
export const updated = {
	subscribe: updatedReadable.subscribe,
	check: async () => false
};
