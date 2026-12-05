import { describe, expect, it } from 'vitest';
import { playShortcut, typingInField } from './keyboard';

describe('typingInField', () => {
	it('treats XGID and other form fields as typing', () => {
		expect(typingInField({ tagName: 'INPUT' } as unknown as EventTarget)).toBe(true);
		expect(typingInField({ tagName: 'input' } as unknown as EventTarget)).toBe(true);
		expect(typingInField({ tagName: 'TEXTAREA' } as unknown as EventTarget)).toBe(true);
		expect(typingInField({ tagName: 'SELECT' } as unknown as EventTarget)).toBe(true);
		expect(typingInField({ tagName: 'DIV', isContentEditable: true } as unknown as EventTarget)).toBe(
			true
		);
	});

	it('leaves the board and chrome alone', () => {
		expect(typingInField(null)).toBe(false);
		expect(typingInField({ tagName: 'BUTTON' } as unknown as EventTarget)).toBe(false);
		expect(typingInField({ tagName: 'DIV' } as unknown as EventTarget)).toBe(false);
	});
});

describe('playShortcut', () => {
	it('maps Escape, u/z, and spectator arrows', () => {
		expect(playShortcut({ key: 'Escape' })).toBe('escape');
		expect(playShortcut({ key: 'u' })).toBe('undo');
		expect(playShortcut({ key: 'U' })).toBe('undo');
		expect(playShortcut({ key: 'z' })).toBe('undo');
		expect(playShortcut({ key: 'Z' })).toBe('undo');
		expect(playShortcut({ key: 'ArrowLeft' })).toBe('spectator-prev');
		expect(playShortcut({ key: 'ArrowRight' })).toBe('spectator-next');
	});

	it('does not steal keys while the XGID field is focused', () => {
		const xgid = { tagName: 'INPUT' } as unknown as EventTarget;
		expect(playShortcut({ key: 'Escape', target: xgid })).toBeNull();
		expect(playShortcut({ key: 'u', target: xgid })).toBeNull();
		expect(playShortcut({ key: 'z', target: xgid })).toBeNull();
		expect(playShortcut({ key: 'ArrowLeft', target: xgid })).toBeNull();
	});

	it('does not steal modified keys or unrelated letters', () => {
		expect(playShortcut({ key: 'z', ctrlKey: true })).toBeNull();
		expect(playShortcut({ key: 'z', metaKey: true })).toBeNull();
		expect(playShortcut({ key: 'u', altKey: true })).toBeNull();
		expect(playShortcut({ key: 'a' })).toBeNull();
		expect(playShortcut({ key: 'Enter' })).toBeNull();
	});
});
