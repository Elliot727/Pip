/** WCAG 2 relative luminance and contrast ratio for theme hex colours. */

export type Rgba = { r: number; g: number; b: number; a: number };

export type ContrastPair = {
	/** Stable id for reports and KNOWN_LOW_CONTRAST. */
	id: string;
	fgVar: string;
	bgVar: string;
	/** 4.5 for body text; 3 for large numbers and UI parts. */
	min: number;
};

export const TEXT_CONTRAST_MIN = 4.5;
export const UI_CONTRAST_MIN = 3;

export const THEME_CONTRAST_PAIRS: ContrastPair[] = [
	{ id: 'ink/app-bg', fgVar: '--ink', bgVar: '--app-bg', min: TEXT_CONTRAST_MIN },
	{ id: 'muted/app-bg', fgVar: '--muted', bgVar: '--app-bg', min: TEXT_CONTRAST_MIN },
	{ id: 'banner-fg/banner-bg', fgVar: '--banner-fg', bgVar: '--banner-bg', min: TEXT_CONTRAST_MIN },
	{ id: 'botlog-fg/botlog-bg', fgVar: '--botlog-fg', bgVar: '--botlog-bg', min: TEXT_CONTRAST_MIN },
	{ id: 'count-badge/count-badge-bg', fgVar: '--count-badge', bgVar: '--count-badge-bg', min: TEXT_CONTRAST_MIN },
	{ id: 'ui-num/point-dark', fgVar: '--ui-num', bgVar: '--point-dark', min: UI_CONTRAST_MIN },
	{ id: 'ui-num/point-light', fgVar: '--ui-num', bgVar: '--point-light', min: UI_CONTRAST_MIN }
];

export type ContrastRow = {
	theme: string;
	pair: string;
	fg: string;
	bg: string;
	ratio: number;
	min: number;
	ok: boolean;
};

export type KnownLowContrast = {
	theme: string;
	pair: string;
	/** Recorded ratio (2 d.p.); the test fails if a pair drops below this. */
	ratio: number;
};

/** Parse `#rgb`, `#rrggbb`, and 4/8-digit hex with alpha (0–1). */
export function parseHex(color: string): Rgba {
	let hex = color.trim();
	if (hex.startsWith('#')) hex = hex.slice(1);
	if (hex.length === 3 || hex.length === 4) {
		hex = [...hex].map((ch) => ch + ch).join('');
	}
	if (!/^[0-9a-fA-F]{6}([0-9a-fA-F]{2})?$/.test(hex)) {
		throw new Error(`invalid colour ${color}`);
	}
	const r = parseInt(hex.slice(0, 2), 16);
	const g = parseInt(hex.slice(2, 4), 16);
	const b = parseInt(hex.slice(4, 6), 16);
	const a = hex.length === 8 ? parseInt(hex.slice(6, 8), 16) / 255 : 1;
	return { r, g, b, a };
}

function srgbToLinear(channel: number): number {
	const s = channel / 255;
	return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
}

export function relativeLuminance(color: string | Rgba): number {
	const { r, g, b } = typeof color === 'string' ? parseHex(color) : color;
	return 0.2126 * srgbToLinear(r) + 0.7152 * srgbToLinear(g) + 0.0722 * srgbToLinear(b);
}

/** Src-over: `fg` (may have alpha) onto opaque `bg`. */
export function blendOver(fg: Rgba, bg: Rgba): Rgba {
	const a = fg.a;
	return {
		r: Math.round(fg.r * a + bg.r * (1 - a)),
		g: Math.round(fg.g * a + bg.g * (1 - a)),
		b: Math.round(fg.b * a + bg.b * (1 - a)),
		a: 1
	};
}

/**
 * Contrast ratio 1–21. Alpha on `fg` blends onto `bg`; alpha on `bg` blends
 * onto opaque `bg` RGB (the paired background).
 */
export function contrastRatio(fg: string, bg: string): number {
	const parsedFg = parseHex(fg);
	const parsedBg = parseHex(bg);
	const opaqueBg: Rgba = { r: parsedBg.r, g: parsedBg.g, b: parsedBg.b, a: 1 };
	const displayed = parsedFg.a < 1 ? blendOver(parsedFg, opaqueBg) : parsedFg;
	const l1 = relativeLuminance(displayed);
	const l2 = relativeLuminance(opaqueBg);
	const lighter = Math.max(l1, l2);
	const darker = Math.min(l1, l2);
	return (lighter + 0.05) / (darker + 0.05);
}

export function roundRatio(ratio: number): number {
	return Math.round(ratio * 100) / 100;
}

export function measureThemeVars(themeId: string, vars: Record<string, string>): ContrastRow[] {
	return THEME_CONTRAST_PAIRS.map((pair) => {
		const fg = vars[pair.fgVar];
		const bg = vars[pair.bgVar];
		if (!fg || !bg) {
			throw new Error(`${themeId} missing ${pair.fgVar} or ${pair.bgVar}`);
		}
		const ratio = contrastRatio(fg, bg);
		return {
			theme: themeId,
			pair: pair.id,
			fg,
			bg,
			ratio,
			min: pair.min,
			ok: ratio + 1e-9 >= pair.min
		};
	});
}

export type ContrastProblem = {
	theme: string;
	pair: string;
	ratio: number;
	min: number;
	kind: 'new' | 'worse';
	known?: number;
};

/** New fails, or known fails whose ratio dropped by more than 0.01. */
export function unexplainedLowContrast(
	rows: ContrastRow[],
	known: KnownLowContrast[]
): ContrastProblem[] {
	const byKey = new Map(known.map((k) => [`${k.theme}\0${k.pair}`, k.ratio]));
	const problems: ContrastProblem[] = [];
	for (const row of rows) {
		if (row.ok) continue;
		const recorded = byKey.get(`${row.theme}\0${row.pair}`);
		if (recorded == null) {
			problems.push({
				theme: row.theme,
				pair: row.pair,
				ratio: row.ratio,
				min: row.min,
				kind: 'new'
			});
			continue;
		}
		if (row.ratio + 0.01 < recorded) {
			problems.push({
				theme: row.theme,
				pair: row.pair,
				ratio: row.ratio,
				min: row.min,
				kind: 'worse',
				known: recorded
			});
		}
	}
	return problems;
}

export function formatThemeReport(rows: ContrastRow[]): string {
	const themeW = Math.max(5, ...rows.map((r) => r.theme.length));
	const pairW = Math.max(4, ...rows.map((r) => r.pair.length));
	const header = `${'theme'.padEnd(themeW)}  ${'pair'.padEnd(pairW)}  ratio   min   status`;
	const lines = [header, '-'.repeat(header.length)];
	for (const row of rows) {
		const status = row.ok ? 'ok' : 'LOW';
		lines.push(
			`${row.theme.padEnd(themeW)}  ${row.pair.padEnd(pairW)}  ${roundRatio(row.ratio).toFixed(2).padStart(5)}  ${row.min.toFixed(1).padStart(4)}  ${status}`
		);
	}
	return lines.join('\n');
}
