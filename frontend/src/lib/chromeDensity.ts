/** How much play/quiz chrome sits in the top-bar row vs the ··· menu. */
export type ChromeDensity = 'full' | 'mid' | 'narrow';

/** Desktop keeps every play control in the row; tablet then phone peel extras into ···. */
export function chromeDensity(width: number): ChromeDensity {
	if (width >= 1280) return 'full';
	if (width >= 768) return 'mid';
	return 'narrow';
}

export function chromeShowsMatch(d: ChromeDensity): boolean {
	return d !== 'narrow';
}

export function chromeShowsColor(d: ChromeDensity): boolean {
	return d !== 'narrow';
}

export function chromeShowsStyle(d: ChromeDensity): boolean {
	return d === 'full';
}

export function chromeShowsPlayExtras(d: ChromeDensity): boolean {
	return d !== 'narrow';
}

export function chromeShowsQuizFilters(d: ChromeDensity): boolean {
	return d !== 'narrow';
}
