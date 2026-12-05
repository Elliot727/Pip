import { describe, expect, it } from 'vitest';
import { encodeXGID, startingBoard, type LocalBoard } from './boardLogic';
import { frameXGID, formatPositionExport, type ReplayFrame } from './replay';

function frame(partial: Partial<ReplayFrame> & Pick<ReplayFrame, 'kind'>): ReplayFrame {
	return {
		eventIndex: 0,
		step: 1,
		board: startingBoard(),
		dice: [3, 1],
		side: 'white',
		label: 'test',
		...partial
	};
}

describe('frameXGID', () => {
	it('keeps opening dice on the side to play', () => {
		const opening = frame({
			eventIndex: -1,
			step: 0,
			kind: 'start',
			label: 'Opening position'
		});
		expect(frameXGID(opening)).toBe(encodeXGID(startingBoard(), 'white', [3, 1]));
	});

	it('hands the position to the other side after a turn, with dice spent', () => {
		const after: ReplayFrame = frame({ kind: 'turn', side: 'white' });
		expect(frameXGID(after)).toBe(encodeXGID(startingBoard(), 'black', null));
	});

	it('is the last line of the copyable export', () => {
		const opening = frame({ kind: 'start', label: 'Opening position' });
		const text = formatPositionExport(opening, 0, 4);
		const lines = text.trim().split('\n');
		expect(lines.at(-1)).toBe(frameXGID(opening));
	});

	it('encodes a mid-game board as-is', () => {
		const board: LocalBoard = {
			points: Array(25).fill(0),
			barWhite: 1,
			barBlack: 0,
			offWhite: 2,
			offBlack: 0
		};
		board.points[6] = 5;
		const mid = frame({ kind: 'turn', side: 'black', board, dice: [6, 5] });
		expect(frameXGID(mid)).toBe(encodeXGID(board, 'white', null));
	});
});
