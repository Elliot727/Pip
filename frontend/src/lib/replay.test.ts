import { describe, expect, it } from 'vitest';
import { encodeXGID, startingBoard, type LocalBoard } from './boardLogic';
import {
	CUBE_EXPORT_IGNORED,
	buildReplayFrames,
	formatCubeMatchExport,
	formatGameMoves,
	formatPositionExport,
	frameXGID,
	type ReplayFrame
} from './replay';
import type { HistoryDetail } from './api';

function detail(over: Partial<HistoryDetail> = {}): HistoryDetail {
	return {
		id: 'g1',
		createdAt: 0,
		status: 'finished',
		botName: 'Ply-2',
		botLevel: 2,
		first: 'white',
		plyCount: 1,
		equity: 0,
		openW: 3,
		openB: 1,
		log: { header: { version: 4, first: 1, botLevel: 2, openW: 3, openB: 1 }, events: [] },
		...over
	};
}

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

	it('writes cube and match from the frame, not a money 1-cube', () => {
		const opening = frame({
			kind: 'start',
			cubeValue: 2,
			cubeOwner: 'black',
			match: {
				length: 7,
				scoreWhite: 3,
				scoreBlack: 2,
				crawford: true,
				game: 6,
				over: false
			}
		});
		const id = frameXGID(opening);
		expect(id).not.toBe(encodeXGID(startingBoard(), 'white', [3, 1]));
		expect(id).toBe(
			encodeXGID(startingBoard(), 'white', [3, 1], {
				cubeValue: 2,
				cubeOwner: 'black',
				match: opening.match
			})
		);
		expect(id).toMatch(/:1:-1:1:31:3:2:1:7:10$/);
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

describe('formatCubeMatchExport', () => {
	it('does not claim a money game with no cube when the log has neither field', () => {
		const line = formatCubeMatchExport({});
		expect(line).toContain(CUBE_EXPORT_IGNORED);
		expect(line).toContain('Cubeless equity is (2W−1)+(G−g)+(BG−bg).');
		expect(line).not.toMatch(/no doubling cube/i);
		expect(line).not.toMatch(/Money game, no doubling cube/i);
	});

	it('prints match score and cube when those fields are present', () => {
		expect(
			formatCubeMatchExport({
				cubeValue: 2,
				cubeOwner: 'black',
				match: {
					length: 7,
					scoreWhite: 3,
					scoreBlack: 2,
					crawford: true,
					game: 6,
					over: false
				}
			})
		).toBe(
			'7-point match 3–2, Crawford, game 6. Cube 2, on Black. Cubeless equity is (2W−1)+(G−g)+(BG−bg).'
		);
	});

	it('prints a money-game cube when there is no match length', () => {
		expect(formatCubeMatchExport({ cubeValue: 4, cubeOwner: 'white' })).toBe(
			'Money game. Cube 4, on White. Cubeless equity is (2W−1)+(G−g)+(BG−bg).'
		);
	});
});

describe('history export copy', () => {
	it('replaces the false no-cube sentence in a position card', () => {
		const text = formatPositionExport(frame({ kind: 'start', label: 'Opening position' }), 0, 4);
		expect(text).toContain(CUBE_EXPORT_IGNORED);
		expect(text).not.toContain('Money game, no doubling cube');
	});

	it('puts cube and match on a position card when the frame has them', () => {
		const text = formatPositionExport(
			frame({
				kind: 'start',
				label: 'Opening position',
				cubeValue: 1,
				cubeOwner: 'centre',
				match: {
					length: 7,
					scoreWhite: 0,
					scoreBlack: 0,
					crawford: false,
					game: 1,
					over: false
				}
			}),
			0,
			4
		);
		expect(text).toContain('7-point match 0–0, game 1.');
		expect(text).toContain('Cube 1, centred.');
		expect(text).not.toContain(CUBE_EXPORT_IGNORED);
	});

	it('puts the same cube/match line on a move-list export', () => {
		const ignored = formatGameMoves(detail());
		expect(ignored).toContain(CUBE_EXPORT_IGNORED);
		expect(ignored).not.toContain('Money game, no doubling cube');

		const withMatch = formatGameMoves(
			detail({
				cubeValue: 2,
				cubeOwner: 'white',
				match: {
					length: 7,
					scoreWhite: 7,
					scoreBlack: 4,
					crawford: false,
					game: 8,
					over: true
				}
			})
		);
		expect(withMatch).toContain('7-point match 7–4, match over. Cube 2, on White.');
	});

	it('lists a cube decision with its grade in the move export', () => {
		const text = formatGameMoves(
			detail({
				log: {
					header: { version: 5, first: 1, botLevel: 2, openW: 3, openB: 1 },
					events: [
						{
							kind: 4,
							side: 1,
							decision: true,
							cubeAction: 'double',
							bestAction: 'no double',
							lossMilli: 60
						},
						{ kind: 3, winner: 1, equityMilli: 1000 }
					]
				}
			})
		);
		expect(text).toContain('You double · best no double · loss 0.060');
		expect(text).toContain('You win');
	});

	it('lists double and take with cube face in the move export', () => {
		const text = formatGameMoves(
			detail({
				cubeValue: 2,
				cubeOwner: 'black',
				log: {
					header: { version: 5, first: 1, botLevel: 2, openW: 3, openB: 1 },
					events: [
						{ kind: 4, side: 1, cube: 1, owner: 0 },
						{ kind: 5, side: 2, cube: 2, owner: 2 }
					]
				}
			})
		);
		expect(text).toContain('You double · cube 1, centred');
		expect(text).toContain('Bot take · cube 2, on Black');
		expect(text).toContain('Money game. Cube 2, on Black.');
	});
});

describe('buildReplayFrames cube events', () => {
	it('keeps the board and names the cube action', () => {
		const frames = buildReplayFrames({
			id: 'g1',
			createdAt: 0,
			status: 'finished',
			botName: 'Ply-2',
			botLevel: 2,
			first: 'white',
			plyCount: 0,
			equity: 0,
			openW: 3,
			openB: 1,
			log: {
				header: { version: 5, first: 1, botLevel: 2, openW: 3, openB: 1 },
				events: [
					{
						kind: 7,
						side: 1,
						decision: true,
						cubeAction: 'no double',
						bestAction: 'no double',
						lossMilli: 0
					}
				]
			}
		});
		const cube = frames.find((f) => f.kind === 'cube');
		expect(cube?.label).toBe('You no double');
		expect(cube?.board).toEqual(startingBoard());
	});

	it('walks cube events onto later replay frames', () => {
		const frames = buildReplayFrames(
			detail({
				cubeValue: 2,
				cubeOwner: 'black',
				log: {
					header: { version: 5, first: 1, botLevel: 2, openW: 3, openB: 1 },
					events: [
						{ kind: 4, side: 1, cube: 1, owner: 0 },
						{ kind: 5, side: 2, cube: 2, owner: 2 },
						{
							kind: 1,
							side: 1,
							d1: 3,
							d2: 1,
							plays: [{ from: 8, to: 5 }, { from: 6, to: 5 }]
						}
					]
				}
			})
		);
		expect(frames[0]?.cubeValue).toBe(1);
		expect(frames[0]?.cubeOwner).toBe('centre');
		const after = frames.find((f) => f.kind === 'turn');
		expect(after?.cubeValue).toBe(2);
		expect(after?.cubeOwner).toBe('black');
		expect(frameXGID(after!)).toContain(':1:-1:');
	});
});
