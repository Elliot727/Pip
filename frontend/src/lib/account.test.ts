import { describe, expect, it } from 'vitest';
import { ApiError, NETWORK_ERROR_MESSAGE } from './api';
import {
	AVATARS,
	DEFAULT_AVATAR_ID,
	HANDLE_MAX,
	HANDLE_MIN,
	PASSWORD_MIN,
	authErrorMessage,
	countryError,
	formatAccountDate,
	formatLeagueTier,
	formatOnlineRating,
	handleError,
	isReservedHandle,
	passwordError
} from './account';

describe('handleError', () => {
	it('accepts 3–20 letter, number, or underscore handles', () => {
		expect(handleError('pip_ok')).toBeNull();
		expect(handleError('Ab_9')).toBeNull();
		expect(handleError('a'.repeat(HANDLE_MIN))).toBeNull();
		expect(handleError('a'.repeat(HANDLE_MAX))).toBeNull();
	});

	it('rejects empty, short, long, and punctuation', () => {
		expect(handleError('')).toBe('Enter a handle.');
		expect(handleError('  ')).toBe('Enter a handle.');
		expect(handleError('ab')).toMatch(/3–20/);
		expect(handleError('a'.repeat(HANDLE_MAX + 1))).toMatch(/3–20/);
		expect(handleError('bad-handle')).toMatch(/letters, numbers, or underscores/);
		expect(handleError('has space')).toMatch(/letters, numbers, or underscores/);
	});

	it('reserves staff names and bot ladder ids', () => {
		expect(isReservedHandle('pip')).toBe(true);
		expect(isReservedHandle('Admin')).toBe(true);
		expect(isReservedHandle('SYSTEM')).toBe(true);
		expect(isReservedHandle('staff')).toBe(true);
		expect(isReservedHandle('random')).toBe(true);
		expect(isReservedHandle('basic')).toBe(true);
		expect(handleError('pip')).toBe('That handle is reserved.');
		expect(handleError('Random')).toBe('That handle is reserved.');
	});
});

describe('passwordError', () => {
	it(`requires ${PASSWORD_MIN} characters`, () => {
		expect(passwordError('short')).toMatch(/at least 10/);
		expect(passwordError('x'.repeat(PASSWORD_MIN - 1))).not.toBeNull();
		expect(passwordError('x'.repeat(PASSWORD_MIN))).toBeNull();
	});
});

describe('countryError', () => {
	it('allows blank or a 2-letter code', () => {
		expect(countryError('')).toBeNull();
		expect(countryError('  ')).toBeNull();
		expect(countryError('gb')).toBeNull();
		expect(countryError('US')).toBeNull();
		expect(countryError('g')).toMatch(/2-letter/);
		expect(countryError('gbr')).toMatch(/2-letter/);
		expect(countryError('1a')).toMatch(/2-letter/);
	});
});

describe('authErrorMessage', () => {
	it('maps taken handles, bad passwords, and network errors', () => {
		expect(authErrorMessage(new ApiError('handle taken', 'http', 409), 'signup')).toBe(
			'handle taken'
		);
		expect(authErrorMessage(new ApiError('conflict', 'http', 409), 'signup')).toBe('conflict');
		expect(authErrorMessage(new ApiError('', 'http', 409), 'signup')).toBe('That handle is taken.');
		expect(authErrorMessage(new ApiError('Unauthorized', 'http', 401), 'signin')).toBe(
			'Wrong handle or password.'
		);
		expect(authErrorMessage(new ApiError('bad creds', 'http', 401), 'signin')).toBe('bad creds');
		expect(authErrorMessage(new ApiError('weak password', 'http', 400), 'signup')).toBe(
			'weak password'
		);
		expect(
			authErrorMessage(new ApiError(NETWORK_ERROR_MESSAGE, 'network'), 'signin')
		).toBe(NETWORK_ERROR_MESSAGE);
		expect(authErrorMessage(new TypeError('Failed to fetch'), 'signin')).toBe(
			NETWORK_ERROR_MESSAGE
		);
	});
});

describe('formatAccountDate', () => {
	it('formats unix seconds and ISO stamps', () => {
		expect(formatAccountDate(1700000000)).toMatch(/2023/);
		expect(formatAccountDate('2026-12-18T12:00:00.000Z')).toMatch(/2026/);
		expect(formatAccountDate('')).toBe('');
		expect(formatAccountDate(undefined)).toBe('');
	});
});

describe('online placeholders', () => {
	it('renders em dashes until leagues fill in', () => {
		expect(formatOnlineRating(null)).toBe('—');
		expect(formatOnlineRating(1670.4)).toBe('1670');
		expect(formatLeagueTier(null)).toBe('—');
		expect(formatLeagueTier('')).toBe('—');
		expect(formatLeagueTier('gold')).toBe('gold');
	});
});

describe('AVATARS', () => {
	it('is a small built-in set with pip as default', () => {
		expect(AVATARS.length).toBeGreaterThanOrEqual(4);
		expect(AVATARS.length).toBeLessThanOrEqual(8);
		expect(DEFAULT_AVATAR_ID).toBe('pip');
		expect(AVATARS.map((a) => a.id)).toContain('pip');
	});
});
