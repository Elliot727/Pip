import { render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { startingBoard, type FlySpec } from '$lib/boardLogic';
import Board from './Board.svelte';

function renderBoard(
	props: {
		cubeValue?: number;
		cubeOwner?: string;
		pendingDouble?: string;
		humanColor?: 'white' | 'black';
		fly?: FlySpec | null;
		onFlyEnd?: () => void;
	} = {}
) {
	return render(Board, {
		props: {
			board: startingBoard(),
			dice: [0, 0],
			movesLeft: 0,
			selectableFrom: [],
			selectableTo: [],
			selectedFrom: null,
			turn: 'white',
			gameOver: false,
			onPoint: vi.fn(),
			...props
		}
	});
}

describe('Board cube', () => {
	it('hides the cube when no value is passed', () => {
		renderBoard();
		expect(screen.queryByLabelText(/Doubling cube/)).toBeNull();
	});

	it('draws a centred 1 in the mid-bar', () => {
		renderBoard({ cubeValue: 1, cubeOwner: 'centre' });
		const cube = screen.getByLabelText('Doubling cube 1, centred');
		expect(cube.textContent?.trim()).toBe('1');
		expect(cube.classList.contains('docked')).toBe(false);
		expect(cube.closest('.mid')).toBeTruthy();
	});

	it('docks White’s cube on the YOU tray', () => {
		renderBoard({ cubeValue: 4, cubeOwner: 'white' });
		const cube = screen.getByLabelText('Doubling cube 4, on White');
		expect(cube.textContent?.trim()).toBe('4');
		expect(cube.classList.contains('docked')).toBe(true);
		expect(cube.closest('.you-tray')).toBeTruthy();
	});

	it('docks Black’s cube on the BOT tray with a pending pulse', () => {
		renderBoard({ cubeValue: 2, cubeOwner: 'black', pendingDouble: 'white' });
		const cube = screen.getByLabelText('Doubling cube 2, on Black, White offers a double');
		expect(cube.classList.contains('docked')).toBe(true);
		expect(cube.classList.contains('pending')).toBe(true);
		expect(cube.closest('.bot-tray')).toBeTruthy();
	});

	it('docks White’s cube on the BOT tray when the person sits as Black', () => {
		renderBoard({ cubeValue: 8, cubeOwner: 'white', humanColor: 'black' });
		const cube = screen.getByLabelText('Doubling cube 8, on White');
		expect(cube.closest('.bot-tray')).toBeTruthy();
	});
});

function mockReduce(matches: boolean) {
	window.matchMedia = (query: string) =>
		({
			matches: query.includes('prefers-reduced-motion: reduce') && matches,
			media: query,
			addEventListener() {},
			removeEventListener() {},
			addListener() {},
			removeListener() {},
			dispatchEvent: () => false,
			onchange: null
		}) as MediaQueryList;
}

describe('Board reduced motion', () => {
	afterEach(() => {
		vi.restoreAllMocks();
	});

	it('does not start WAAPI flight when reduced motion is on', async () => {
		mockReduce(true);
		const animate = vi.spyOn(Element.prototype, 'animate');
		const onFlyEnd = vi.fn();
		const fly: FlySpec = { id: 1, play: { from: 13, to: 7 }, color: 'w' };
		renderBoard({ fly, onFlyEnd });
		await vi.waitFor(() => expect(onFlyEnd).toHaveBeenCalled());
		expect(animate).not.toHaveBeenCalled();
	});
});
