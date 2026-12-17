import { describe, expect, it } from 'vitest';
import {
	THEME_CONTRAST_PAIRS,
	TEXT_CONTRAST_MIN,
	UI_CONTRAST_MIN,
	measureThemeVars,
	unexplainedLowContrast,
	type KnownLowContrast
} from './contrast';
import { THEMES } from './themes';

/**
 * Text at 4.5:1: ink, muted, banner, botlog, count-badge.
 * Large numbers / UI at 3:1: ui-num on point-dark and point-light.
 *
 * Current fails (ui-num on pale points; navy/indigo gold points) — Elliot
 * decides whether to fix, relax, or accept. Do not recolour here.
 */
export const KNOWN_LOW_CONTRAST: KnownLowContrast[] = [
	{ theme: 'tournament', pair: 'ui-num/point-light', ratio: 1.27 },
	{ theme: 'ebony', pair: 'ui-num/point-light', ratio: 1.17 },
	{ theme: 'navy', pair: 'ui-num/point-dark', ratio: 2.15 },
	{ theme: 'navy', pair: 'ui-num/point-light', ratio: 1.07 },
	{ theme: 'mahogany', pair: 'ui-num/point-light', ratio: 1.58 },
	{ theme: 'olive', pair: 'ui-num/point-light', ratio: 1.12 },
	{ theme: 'ivory', pair: 'ui-num/point-light', ratio: 1.25 },
	{ theme: 'indigo', pair: 'ui-num/point-dark', ratio: 2.19 },
	{ theme: 'indigo', pair: 'ui-num/point-light', ratio: 1.1 },
	{ theme: 'burgundy', pair: 'ui-num/point-light', ratio: 1.37 },
	{ theme: 'slate', pair: 'ui-num/point-light', ratio: 1.27 },
	{ theme: 'walnut', pair: 'ui-num/point-light', ratio: 1.32 },
	{ theme: 'ember', pair: 'ui-num/point-light', ratio: 1.47 },
	{ theme: 'arctic', pair: 'ui-num/point-light', ratio: 1.08 }
];

function allRows() {
	return THEMES.flatMap((theme) => measureThemeVars(theme.id, theme.vars));
}

describe('theme contrast', () => {
	it('uses 4.5:1 for text pairs and 3:1 for ui-num on points', () => {
		const text = THEME_CONTRAST_PAIRS.filter((p) => p.min === TEXT_CONTRAST_MIN).map((p) => p.id);
		const ui = THEME_CONTRAST_PAIRS.filter((p) => p.min === UI_CONTRAST_MIN).map((p) => p.id);
		expect(text).toEqual([
			'ink/app-bg',
			'muted/app-bg',
			'banner-fg/banner-bg',
			'botlog-fg/botlog-bg',
			'count-badge/count-badge-bg'
		]);
		expect(ui).toEqual(['ui-num/point-dark', 'ui-num/point-light']);
	});

	it('evaluates all 12 themes × listed pairs and allowlists current lows', () => {
		expect(THEMES).toHaveLength(12);
		const rows = allRows();
		expect(rows).toHaveLength(12 * THEME_CONTRAST_PAIRS.length);
		expect(unexplainedLowContrast(rows, KNOWN_LOW_CONTRAST)).toEqual([]);
		const low = rows.filter((row) => !row.ok);
		expect(low.map((row) => `${row.theme}:${row.pair}`).sort()).toEqual(
			KNOWN_LOW_CONTRAST.map((k) => `${k.theme}:${k.pair}`).sort()
		);
	});

	it('fails when a theme --ink contrast drops below 4.5 (new pair)', () => {
		const theme = THEMES[0];
		const rows = measureThemeVars(theme.id, { ...theme.vars, '--ink': theme.vars['--app-bg'] });
		const problems = unexplainedLowContrast(rows, KNOWN_LOW_CONTRAST);
		expect(problems.some((p) => p.pair === 'ink/app-bg' && p.kind === 'new')).toBe(true);
	});

	it('fails when a known low pair gets worse', () => {
		const theme = THEMES.find((t) => t.id === 'tournament')!;
		const rows = measureThemeVars(theme.id, { ...theme.vars, '--ui-num': theme.vars['--point-light'] });
		const problems = unexplainedLowContrast(rows, KNOWN_LOW_CONTRAST);
		expect(problems.some((p) => p.pair === 'ui-num/point-light' && p.kind === 'worse')).toBe(true);
	});
});
