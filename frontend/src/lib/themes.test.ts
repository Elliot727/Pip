import { afterEach, describe, expect, it, vi } from 'vitest';
import { THEMES, getTheme, loadThemeId, saveThemeId, themeStyle, type ThemeId } from './themes';

const THEME_IDS: ThemeId[] = [
	'tournament',
	'ebony',
	'navy',
	'mahogany',
	'olive',
	'ivory',
	'indigo',
	'burgundy',
	'slate',
	'walnut',
	'ember',
	'arctic'
];

afterEach(() => {
	vi.unstubAllGlobals();
	localStorage.removeItem('pip-theme');
	localStorage.removeItem('pip-theme-v1');
});

describe('themes', () => {
	it('has 12 ids that all share the same 52 CSS vars', () => {
		expect(THEMES.map((t) => t.id)).toEqual(THEME_IDS);
		expect(new Set(THEMES.map((t) => t.id)).size).toBe(12);
		const keys = Object.keys(THEMES[0].vars);
		expect(keys).toHaveLength(52);
		for (const theme of THEMES) {
			expect(Object.keys(theme.vars)).toEqual(keys);
			expect(theme.swatches).toHaveLength(3);
			expect(theme.name.length).toBeGreaterThan(0);
		}
	});

	it('falls back to tournament for a missing or unknown id', () => {
		expect(getTheme(null).id).toBe('tournament');
		expect(getTheme(undefined).id).toBe('tournament');
		expect(getTheme('').id).toBe('tournament');
		expect(getTheme('nope').id).toBe('tournament');
		expect(getTheme('navy').id).toBe('navy');
		expect(getTheme('navy').name).toBe('Navy & Ivory');
	});

	it('serializes every CSS var as name:value', () => {
		const theme = getTheme('tournament');
		const style = themeStyle(theme);
		const parts = style.split(';');
		expect(parts).toHaveLength(52);
		expect(style).toContain('--felt:#1B5E4A');
		expect(style).toContain('--count-badge-bg:#00000099');
		for (const [name, value] of Object.entries(theme.vars)) {
			expect(parts).toContain(`${name}:${value}`);
		}
	});

	it('round-trips pip-theme, not a v1 key', () => {
		expect(loadThemeId()).toBe('tournament');
		saveThemeId('arctic');
		expect(localStorage.getItem('pip-theme')).toBe('arctic');
		expect(localStorage.getItem('pip-theme-v1')).toBeNull();
		expect(loadThemeId()).toBe('arctic');
	});

	it('ignores an unknown stored id and the v1 key', () => {
		localStorage.setItem('pip-theme', 'not-a-theme');
		expect(loadThemeId()).toBe('tournament');
		localStorage.removeItem('pip-theme');
		localStorage.setItem('pip-theme-v1', 'navy');
		expect(loadThemeId()).toBe('tournament');
	});

	it('falls back when localStorage is missing or throws', () => {
		vi.stubGlobal('localStorage', undefined);
		expect(loadThemeId()).toBe('tournament');
		vi.unstubAllGlobals();

		vi.stubGlobal('localStorage', {
			getItem() {
				throw new Error('blocked');
			},
			setItem() {
				throw new Error('blocked');
			}
		});
		expect(loadThemeId()).toBe('tournament');
		expect(() => saveThemeId('navy')).not.toThrow();
	});
});
