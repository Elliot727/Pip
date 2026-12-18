import { BOTS } from '$lib/bots';
import { ApiError, describeApiError, NETWORK_ERROR_MESSAGE } from '$lib/api';

export const HANDLE_MIN = 3;
export const HANDLE_MAX = 20;
export const PASSWORD_MIN = 10;
export const HANDLE_PATTERN = /^[a-zA-Z0-9_]+$/;
export const HANDLE_COOLDOWN_DAYS = 14;

const STAFF_RESERVED = ['pip', 'admin', 'system', 'staff'] as const;

function foldHandle(value: string): string {
	return value.replace(/[^a-zA-Z0-9_]/g, '').toLowerCase();
}

function reservedHandles(): Set<string> {
	const reserved = new Set<string>(STAFF_RESERVED);
	for (const bot of BOTS) {
		reserved.add(bot.id.toLowerCase());
		reserved.add(foldHandle(bot.name));
	}
	return reserved;
}

const RESERVED = reservedHandles();

export type AvatarOption = { id: string; label: string };

/** Small built-in set — no uploads (PIP-229). */
export const AVATARS: AvatarOption[] = [
	{ id: 'pip', label: 'Pip' },
	{ id: 'blot', label: 'Blot' },
	{ id: 'cube', label: 'Cube' },
	{ id: 'ace', label: 'Ace' },
	{ id: 'prime', label: 'Prime' },
	{ id: 'race', label: 'Race' }
];

export const DEFAULT_AVATAR_ID = AVATARS[0].id;

export function isReservedHandle(handle: string): boolean {
	return RESERVED.has(handle.toLowerCase()) || RESERVED.has(foldHandle(handle));
}

function handleShapeError(handle: string): string | null {
	const trimmed = handle.trim();
	if (!trimmed) return 'Enter a handle.';
	if (trimmed.length < HANDLE_MIN || trimmed.length > HANDLE_MAX) {
		return `Handle must be ${HANDLE_MIN}–${HANDLE_MAX} letters, numbers, or underscores.`;
	}
	if (!HANDLE_PATTERN.test(trimmed)) {
		return `Handle must be ${HANDLE_MIN}–${HANDLE_MAX} letters, numbers, or underscores.`;
	}
	return null;
}

export function handleError(handle: string): string | null {
	return handleShapeError(handle) ?? (isReservedHandle(handle.trim()) ? 'That handle is reserved.' : null);
}

export function passwordError(password: string): string | null {
	if (password.length < PASSWORD_MIN) {
		return `Password must be at least ${PASSWORD_MIN} characters.`;
	}
	return null;
}

export function countryError(country: string): string | null {
	const trimmed = country.trim();
	if (!trimmed) return null;
	if (!/^[A-Za-z]{2}$/.test(trimmed)) return 'Use a 2-letter country code, or leave it blank.';
	return null;
}

export type AuthAction = 'signin' | 'signup' | 'signout' | 'profile';

/** Inline copy for taken handles, bad passwords, and network errors. */
export function authErrorMessage(err: unknown, action: AuthAction): string {
	if (err instanceof ApiError) {
		if (err.kind === 'network') return NETWORK_ERROR_MESSAGE;
		if (err.status === 409) return err.message || 'That handle is taken.';
		if (err.status === 401 && action === 'signin') {
			return err.message && err.message !== 'Unauthorized' ? err.message : 'Wrong handle or password.';
		}
		if (err.status === 400) return err.message || 'Check the form and try again.';
		return describeApiError(err);
	}
	if (err instanceof TypeError) return NETWORK_ERROR_MESSAGE;
	return describeApiError(err);
}

const DATE_FMT: Intl.DateTimeFormatOptions = {
	day: 'numeric',
	month: 'short',
	year: 'numeric'
};

/** Account `createdAt` / profile `joinedAt` may be ISO or unix seconds. */
export function formatAccountDate(value: string | number | undefined | null): string {
	if (value == null || value === '') return '';
	if (typeof value === 'number' && Number.isFinite(value)) {
		const ms = value < 1e12 ? value * 1000 : value;
		return new Date(ms).toLocaleDateString(undefined, DATE_FMT);
	}
	const text = String(value).trim();
	if (/^\d+$/.test(text)) {
		const n = Number(text);
		const ms = n < 1e12 ? n * 1000 : n;
		return new Date(ms).toLocaleDateString(undefined, DATE_FMT);
	}
	const parsed = new Date(text);
	if (Number.isNaN(parsed.getTime())) return text;
	return parsed.toLocaleDateString(undefined, DATE_FMT);
}

export function formatOnlineRating(rating: number | null | undefined): string {
	return rating == null || !Number.isFinite(rating) ? '—' : String(Math.round(rating));
}

export function formatLeagueTier(tier: string | null | undefined): string {
	return tier && tier.trim() ? tier.trim() : '—';
}
