import { describe, expect, it } from 'vitest';
import {
	analyzePayload,
	boardFromPosition,
	continuePlays,
	cubeActionLabel,
	cubeHighlight,
	cubeKindLabel,
	describeXgidFields,
	diceFromXgid,
	dicePair,
	formatCubeValue,
	highlightedRank,
	moveGrade,
	normalizeAnalysis,
	normalizeCube,
	normalizeLegalMoves,
	playedPlays,
	quizRatingText
} from './analyze';
import { GRADE_BANDS, gradeFromLoss } from './grades';

describe('analyze helpers', () => {
	it('grades with the shared bands', () => {
		for (const band of GRADE_BANDS) {
			const loss = band.maxLoss == null ? 1 : band.maxLoss - 0.0001;
			expect(moveGrade(loss)).toBe(gradeFromLoss(loss));
		}
		expect(moveGrade(0)).toBe(gradeFromLoss(0));
	});

	it('reads dice from an XGID when that field is a roll', () => {
		const pos = '-'.repeat(26);
		expect(diceFromXgid(`XGID=${pos}:0:0:1:31:0:0:0:0:10`)).toEqual([3, 1]);
		expect(diceFromXgid(`${pos}:0:0:-1:65:0:0:0:0:10`)).toEqual([6, 5]);
		expect(diceFromXgid(`XGID=${pos}:0:0:1:00:0:0:0:0:10`)).toBeNull();
		expect(diceFromXgid('not an xgid')).toBeNull();
	});

	it('describes money, owned cube, match, Crawford, and garbage for live paste', () => {
		const pos = '-'.repeat(26);
		const money = describeXgidFields(`XGID=${pos}:0:0:1:31:0:0:0:0:10`);
		expect(money.dice).toEqual([3, 1]);
		expect(money.cubeValue).toBe(1);
		expect(money.cubeOwner).toBe('centre');
		expect(money.matchLength).toBe(0);
		expect(money.crawford).toBe(false);
		expect(money.message).toBe('Dice 3–1 · money applied');
		expect(money.message).not.toMatch(/ignored/);

		const owned = describeXgidFields(`XGID=${pos}:1:1:1:00:0:0:0:0:10`);
		expect(owned.dice).toBeNull();
		expect(owned.cubeValue).toBe(2);
		expect(owned.cubeOwner).toBe('white');
		expect(owned.message).toBe('cube 2 on White applied · money applied');
		expect(owned.message).not.toMatch(/ignored/);

		const match = describeXgidFields(`XGID=${pos}:0:0:1:52:6:3:0:7:10`);
		expect(match.dice).toEqual([5, 2]);
		expect(match.matchLength).toBe(7);
		expect(match.scoreWhite).toBe(6);
		expect(match.scoreBlack).toBe(3);
		expect(match.crawford).toBe(false);
		expect(match.message).toBe('Dice 5–2 · 7-pt 6–3 applied');
		expect(match.message).not.toMatch(/ignored/);

		const crawford = describeXgidFields(`XGID=${pos}:1:-1:1:00:6:2:1:7:10`);
		expect(crawford.cubeValue).toBe(2);
		expect(crawford.cubeOwner).toBe('black');
		expect(crawford.matchLength).toBe(7);
		expect(crawford.crawford).toBe(true);
		expect(crawford.message).toBe('cube 2 on Black applied · 7-pt 6–2 Crawford applied');
		expect(crawford.message).not.toMatch(/ignored/);

		expect(describeXgidFields('not an xgid').message).toBe('');
		expect(describeXgidFields('not an xgid').dice).toBeNull();
		expect(describeXgidFields(`XGID=${pos}`).message).toBe('');
		expect(describeXgidFields('garbage:0:0:1:31').message).toBe('');
	});

	it('accepts only dice faces 1–6', () => {
		expect(dicePair(3, 1)).toEqual([3, 1]);
		expect(dicePair(1, 6)).toEqual([1, 6]);
		expect(dicePair(0, 3)).toBeNull();
		expect(dicePair(3, 7)).toBeNull();
		expect(dicePair(1.5, 2)).toBeNull();
	});

	it('omits an empty played move and trims the XGID', () => {
		expect(analyzePayload('  XGID=abc  ', [3, 1], null)).toEqual({ xgid: 'XGID=abc', dice: [3, 1] });
		expect(analyzePayload('XGID=abc', [6, 6], [])).toEqual({ xgid: 'XGID=abc', dice: [6, 6] });
		expect(analyzePayload('XGID=abc', [3, 1], [{ from: 13, to: 10 }])).toEqual({
			xgid: 'XGID=abc',
			dice: [3, 1],
			played: { plays: [{ from: 13, to: 10 }] }
		});
		expect(analyzePayload('XGID=abc', [3, 1], [{ from: 13, to: 10 }], true)).toEqual({
			xgid: 'XGID=abc',
			dice: [3, 1],
			played: { plays: [{ from: 13, to: 10 }] },
			ranked: true
		});
		expect(analyzePayload('  XGID=abc  ', [3, 1], [{ from: 13, to: 10 }], true, 'cube')).toEqual({
			xgid: 'XGID=abc',
			dice: [0, 0],
			mode: 'cube'
		});
		expect(analyzePayload('XGID=abc', [5, 4], null, false, undefined, 'ply1-full')).toEqual({
			xgid: 'XGID=abc',
			dice: [5, 4],
			depth: 'ply1-full'
		});
		expect(analyzePayload('XGID=abc', [5, 4], null, false, undefined, '  ')).toEqual({
			xgid: 'XGID=abc',
			dice: [5, 4]
		});
	});

	it('formats cube-mode market rows', () => {
		expect(formatCubeValue(0.432, 'cubeful-money')).toBe('0.432');
		expect(formatCubeValue(0.5, 'cubeful-match')).toBe('50.0%');
		expect(cubeKindLabel('cubeful-match')).toBe('Match winning chance');
		expect(cubeKindLabel('cubeful-money')).toBe('Money, current stake');
		expect(cubeActionLabel('no double')).toBe('No double');
		expect(cubeActionLabel('double-take')).toBe('Take');
		expect(cubeActionLabel('double-pass')).toBe('Pass');
		expect(cubeActionLabel('too good')).toBe('Too good');
		expect(cubeHighlight('double-take')).toBe('take');
		expect(cubeHighlight('double-pass')).toBe('pass');
		expect(cubeHighlight('no double')).toBe('noDouble');
		expect(cubeHighlight('too good')).toBe('noDouble');
		expect(cubeHighlight('beaver')).toBeNull();
		expect(
			normalizeCube({
				equityType: 'cubeful-money',
				noDouble: 0.1,
				doubleTake: 0.2,
				doublePass: 1,
				action: 'no double'
			})
		).toEqual({
			equityType: 'cubeful-money',
			noDouble: 0.1,
			doubleTake: 0.2,
			doublePass: 1,
			action: 'no double'
		});
	});

	it('drops a pass and keeps a finished move', () => {
		expect(playedPlays(null)).toBeNull();
		expect(playedPlays({ plays: [] })).toBeNull();
		expect(playedPlays({ plays: [{ from: 8, to: 5 }] })).toEqual([{ from: 8, to: 5 }]);
	});

	it('normalizes null move lists', () => {
		expect(normalizeLegalMoves(null)).toEqual([]);
		expect(normalizeLegalMoves([{ plays: null }, { plays: [{ from: 1, to: 2 }] }])).toEqual([
			{ plays: [] },
			{ plays: [{ from: 1, to: 2 }] }
		]);
		const view = normalizeAnalysis({
			equityType: 'cubeless-money',
			candidates: null,
			bestIndex: -1
		});
		expect(view.candidates).toEqual([]);
		expect(
			normalizeAnalysis({
				equityType: 'cubeless-money',
				candidates: [
					{
						plays: null,
						notation: '',
						equity: 0,
						loss: 0,
						win: 0,
						gammon: 0,
						backgammon: 0,
						grade: 'top'
					}
				],
				bestIndex: 0,
				playedIndex: 0
			}).candidates[0].plays
		).toEqual([]);
	});

	it('copies the position onto a board', () => {
		const points = Array<number>(25).fill(0);
		points[6] = 5;
		const board = boardFromPosition({
			points,
			barWhite: 1,
			barBlack: 0,
			offWhite: 2,
			offBlack: 3
		});
		points[6] = 0;
		expect(board.points[6]).toBe(5);
		expect(board).toMatchObject({ barWhite: 1, barBlack: 0, offWhite: 2, offBlack: 3 });
	});

	it('highlights only an in-range played index', () => {
		expect(highlightedRank(undefined, 4)).toBeNull();
		expect(highlightedRank(null, 4)).toBeNull();
		expect(highlightedRank(-1, 4)).toBeNull();
		expect(highlightedRank(4, 4)).toBeNull();
		expect(highlightedRank(2, 4)).toBe(2);
		expect(highlightedRank(0, 0)).toBeNull();
	});

	it('continues with the chosen move, the top move, or a pass', () => {
		const candidates = [
			{ plays: [{ from: 8, to: 5 }] },
			{ plays: [{ from: 13, to: 10 }] },
			{ plays: null }
		];
		expect(continuePlays([], 0)).toEqual([]);
		expect(continuePlays(candidates, 1)).toEqual([{ from: 13, to: 10 }]);
		expect(continuePlays(candidates, 99)).toEqual([{ from: 8, to: 5 }]);
		expect(continuePlays(candidates, -1)).toEqual([{ from: 8, to: 5 }]);
		expect(continuePlays(candidates, 2)).toEqual([]);
	});

	it('appends the quiz rating suffix, not HUD copy', () => {
		expect(quizRatingText()).toBe('');
		expect(quizRatingText(1500)).toBe('');
		expect(quizRatingText(undefined, 16.4)).toBe('');
		expect(quizRatingText(1516.4, 16.4)).toBe(' · rating 1516.4 (+16.4)');
		expect(quizRatingText(1482, -18)).toBe(' · rating 1482.0 (-18.0)');
		expect(quizRatingText(1500, 0)).toBe(' · rating 1500.0 (+0.0)');
		// quizHudCopy uses "1516.4 · +16.4". A quiz-page regex on that HUD
		// shape would still pass if this suffix vanished.
		expect(quizRatingText(1516.4, 16.4)).not.toBe('1516.4 · +16.4');
		expect(quizRatingText(1516.4, 16.4)).toMatch(/^ · rating \d+\.\d+ \(\+\d+\.\d+\)$/);
	});
});
