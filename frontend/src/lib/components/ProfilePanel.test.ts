import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { fetchMyProfile, signOut, updateMyProfile } from '$lib/api';
import ProfilePanel from './ProfilePanel.svelte';

vi.mock('$lib/api', async (importOriginal) => {
	const actual = await importOriginal<typeof import('$lib/api')>();
	return {
		...actual,
		fetchMyProfile: vi.fn(),
		updateMyProfile: vi.fn(),
		signOut: vi.fn()
	};
});

const fetchMyProfileMock = vi.mocked(fetchMyProfile);
const updateMyProfileMock = vi.mocked(updateMyProfile);
const signOutMock = vi.mocked(signOut);

const account = { id: 'a1', handle: 'pip_ok', createdAt: '2026-12-01T00:00:00.000Z' };
const profile = {
	handle: 'pip_ok',
	joinedAt: '2026-12-01T00:00:00.000Z',
	avatarId: 'pip',
	online: { rating: null, leagueTier: null, gamesPlayed: 0 }
};

describe('ProfilePanel', () => {
	afterEach(() => {
		cleanup();
		vi.clearAllMocks();
	});

	it('shows handle, online placeholders, and signs out', async () => {
		fetchMyProfileMock.mockResolvedValue(profile);
		signOutMock.mockResolvedValue(undefined);
		const onSignedOut = vi.fn();
		const onClose = vi.fn();
		render(ProfilePanel, {
			props: { open: true, account, onClose, onSignedOut, onAccount: vi.fn() }
		});

		await waitFor(() => {
			expect(screen.getByRole('dialog', { name: 'pip_ok' })).toBeTruthy();
		});
		expect(screen.getByText('Online rating').parentElement?.textContent).toContain('—');
		expect(screen.getByText('League').parentElement?.textContent).toContain('—');
		expect(screen.getByText('Games').parentElement?.textContent).toContain('0');

		await fireEvent.click(screen.getByRole('button', { name: 'Sign out' }));
		await waitFor(() => {
			expect(signOutMock).toHaveBeenCalled();
			expect(onSignedOut).toHaveBeenCalled();
			expect(onClose).toHaveBeenCalled();
		});
	});

	it('saves a handle change and surfaces a taken-handle error', async () => {
		const { ApiError } = await import('$lib/api');
		fetchMyProfileMock.mockResolvedValue(profile);
		updateMyProfileMock.mockRejectedValueOnce(new ApiError('handle taken', 'http', 409));
		const onAccount = vi.fn();
		render(ProfilePanel, {
			props: { open: true, account, onClose: vi.fn(), onSignedOut: vi.fn(), onAccount }
		});
		await waitFor(() => {
			expect(screen.getByLabelText('Handle')).toBeTruthy();
		});

		await fireEvent.input(screen.getByLabelText('Handle'), { target: { value: 'new_ok' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		await waitFor(() => {
			expect(screen.getByRole('alert').textContent).toBe('handle taken');
		});

		updateMyProfileMock.mockResolvedValueOnce({ ...profile, handle: 'new_ok' });
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		await waitFor(() => {
			expect(onAccount).toHaveBeenCalledWith({ ...account, handle: 'new_ok' });
			expect(screen.getByRole('status').textContent).toBe('Saved.');
		});
	});
});
