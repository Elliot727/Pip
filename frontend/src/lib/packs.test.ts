import { describe, expect, it } from 'vitest';
import { isPackId, packEmptyMessage } from './packs';

describe('position packs', () => {
	it('keeps colour theme names off the pack list', () => {
		expect(isPackId('holding')).toBe(true);
		expect(isPackId('backgame')).toBe(true);
		expect(isPackId('prime')).toBe(true);
		expect(isPackId('blitz')).toBe(true);
		expect(isPackId('race')).toBe(true);
		expect(isPackId('opening')).toBe(true);
		expect(isPackId('')).toBe(true);
		expect(isPackId('olive')).toBe(false);
		expect(isPackId('tournament')).toBe(false);
	});

	it('names the empty bank for all packs and for one family', () => {
		expect(packEmptyMessage('')).toMatch(/ranked quiz bank is empty/);
		expect(packEmptyMessage('holding')).toBe('No holding positions in the ranked bank yet.');
		expect(packEmptyMessage('backgame')).toBe('No backgame positions in the ranked bank yet.');
		expect(packEmptyMessage('prime')).toBe('No prime positions in the ranked bank yet.');
		expect(packEmptyMessage('opening')).toBe('No opening positions in the ranked bank yet.');
	});
});
