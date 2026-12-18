import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { NETWORK_ERROR_MESSAGE, signIn, signUp } from '$lib/api';
import AccountPanel from './AccountPanel.svelte';

vi.mock('$lib/api', async (importOriginal) => {
	const actual = await importOriginal<typeof import('$lib/api')>();
	return {
		...actual,
		signIn: vi.fn(),
		signUp: vi.fn()
	};
});

const signInMock = vi.mocked(signIn);
const signUpMock = vi.mocked(signUp);
const account = { id: 'a1', handle: 'pip_ok', createdAt: '2026-12-18T12:00:00.000Z' };

describe('AccountPanel', () => {
	afterEach(() => {
		cleanup();
		vi.clearAllMocks();
	});

	it('signs in and announces a wrong-password error', async () => {
		const { ApiError } = await import('$lib/api');
		const onSignedIn = vi.fn();
		const onClose = vi.fn();
		signInMock.mockRejectedValueOnce(new ApiError('Unauthorized', 'http', 401));
		render(AccountPanel, { props: { open: true, onClose, onSignedIn } });

		expect(screen.getByRole('dialog', { name: 'Sign in' })).toBeTruthy();
		await fireEvent.input(screen.getByLabelText('Handle'), { target: { value: 'pip_ok' } });
		await fireEvent.input(screen.getByLabelText('Password'), { target: { value: 'abcdefghij' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Sign in' }));

		await waitFor(() => {
			expect(screen.getByRole('alert').textContent).toBe('Wrong handle or password.');
		});
		expect(onSignedIn).not.toHaveBeenCalled();

		signInMock.mockResolvedValueOnce(account);
		await fireEvent.click(screen.getByRole('button', { name: 'Sign in' }));
		await waitFor(() => {
			expect(onSignedIn).toHaveBeenCalledWith(account);
		});
		expect(onClose).toHaveBeenCalled();
	});

	it('blocks a reserved handle on sign-up and shows a taken-handle error', async () => {
		const { ApiError } = await import('$lib/api');
		signUpMock.mockRejectedValueOnce(new ApiError('handle taken', 'http', 409));
		render(AccountPanel, { props: { open: true, onClose: vi.fn(), onSignedIn: vi.fn() } });

		await fireEvent.click(screen.getByRole('tab', { name: 'Sign up' }));
		expect(screen.getByRole('dialog', { name: 'Create account' })).toBeTruthy();

		await fireEvent.input(screen.getByLabelText('Handle'), { target: { value: 'pip' } });
		await fireEvent.input(screen.getByLabelText('Password'), { target: { value: 'abcdefghij' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Create account' }));
		expect(screen.getByRole('alert').textContent).toBe('That handle is reserved.');
		expect(signUpMock).not.toHaveBeenCalled();

		await fireEvent.input(screen.getByLabelText('Handle'), { target: { value: 'pip_ok' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Create account' }));
		await waitFor(() => {
			expect(screen.getByRole('alert').textContent).toBe('handle taken');
		});
		expect(signUpMock).toHaveBeenCalledWith({
			handle: 'pip_ok',
			password: 'abcdefghij',
			email: undefined
		});
	});

	it('shows the network error inline', async () => {
		const { ApiError } = await import('$lib/api');
		signInMock.mockRejectedValueOnce(new ApiError(NETWORK_ERROR_MESSAGE, 'network'));
		render(AccountPanel, { props: { open: true, onClose: vi.fn(), onSignedIn: vi.fn() } });
		await fireEvent.input(screen.getByLabelText('Handle'), { target: { value: 'pip_ok' } });
		await fireEvent.input(screen.getByLabelText('Password'), { target: { value: 'abcdefghij' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Sign in' }));
		await waitFor(() => {
			expect(screen.getByRole('alert').textContent).toBe(NETWORK_ERROR_MESSAGE);
		});
	});
});
