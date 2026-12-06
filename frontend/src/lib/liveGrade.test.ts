import { describe, expect, it } from 'vitest';
import { clearLiveGrade, emptyLiveGrade, pinLiveGrade, type LiveGrade } from './liveGrade';

const top: LiveGrade = { label: 'top', loss: 0, rank: 1 };
const blunder: LiveGrade = { label: 'blunder', loss: 0.12, rank: 4 };

describe('live grade toast pin', () => {
	it('stays up when the next response has no lastGrade', () => {
		const pinned = pinLiveGrade(emptyLiveGrade, top, 1);
		expect(pinned.grade).toEqual(top);
		expect(pinLiveGrade(pinned, undefined, 1).grade).toEqual(top);
		expect(pinLiveGrade(pinned, undefined).grade).toEqual(top);
	});

	it('replaces on the next checker or cube grade', () => {
		const pinned = pinLiveGrade(emptyLiveGrade, top, 1);
		expect(pinLiveGrade(pinned, blunder, 1).grade).toEqual(blunder);
		const cube: LiveGrade = { label: 'good', loss: 0.015, rank: 2, kind: 'cube', cubeAction: 'double' };
		expect(pinLiveGrade(pinned, cube, 1).grade).toEqual(cube);
	});

	it('clears on a new match game without a grade', () => {
		const pinned = pinLiveGrade(emptyLiveGrade, top, 1);
		expect(pinLiveGrade(pinned, undefined, 2)).toEqual(emptyLiveGrade);
	});

	it('clears on dismiss or a new game', () => {
		const pinned = pinLiveGrade(emptyLiveGrade, blunder, 3);
		expect(clearLiveGrade()).toEqual(emptyLiveGrade);
		expect(pinned.grade).toEqual(blunder);
	});
});
