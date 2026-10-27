/** FSRS-4.5 scheduler (open-spaced-repetition). Days internally; due is epoch ms. */

import { gradeFromMilli } from './grades';

export type Rating = 1 | 2 | 3 | 4; // Again, Hard, Good, Easy

export type FsrsState = 'new' | 'learning' | 'review' | 'relearning';

export type FsrsCard = {
	due: number;
	stability: number;
	difficulty: number;
	elapsedDays: number;
	scheduledDays: number;
	reps: number;
	lapses: number;
	state: FsrsState;
	lastReview: number;
};

const W = [0.4, 0.6, 2.4, 5.8, 4.93, 0.94, 0.86, 0.01, 1.49, 0.14, 0.94, 2.18, 0.05, 0.34, 1.26, 0.29, 2.61];
const DECAY = -0.5;
const FACTOR = 19 / 81;
const REQUEST_RETENTION = 0.9;
const MIN_AGAIN_MS = 0;

export function newFsrsCard(now = Date.now()): FsrsCard {
	return {
		due: now,
		stability: 0,
		difficulty: 0,
		elapsedDays: 0,
		scheduledDays: 0,
		reps: 0,
		lapses: 0,
		state: 'new',
		lastReview: 0
	};
}

function clampD(d: number) {
	return Math.min(10, Math.max(1, d));
}

function initStability(g: Rating) {
	return Math.max(0.1, W[g - 1]);
}

function initDifficulty(g: Rating) {
	return clampD(W[4] - Math.exp(W[5] * (g - 1)) + 1);
}

export function retrievability(elapsedDays: number, stability: number) {
	if (stability <= 0) return 0;
	return Math.pow(1 + FACTOR * elapsedDays / stability, DECAY);
}

function nextDifficulty(d: number, g: Rating) {
	const next = d - W[6] * (g - 3);
	return clampD(W[7] * initDifficulty(3) + (1 - W[7]) * next);
}

function nextRecallStability(d: number, s: number, r: number, g: Rating) {
	const hard = g === 2 ? W[15] : 1;
	const easy = g === 4 ? W[16] : 1;
	return s * (Math.exp(W[8]) * (11 - d) * Math.pow(s, -W[9]) * (Math.exp((1 - r) * W[10]) - 1) * hard * easy + 1);
}

function nextForgetStability(d: number, s: number, r: number) {
	return W[11] * Math.pow(d, -W[12]) * (Math.pow(s + 1, W[13]) - 1) * Math.exp((1 - r) * W[14]);
}

function intervalDays(stability: number) {
	const days = (stability / FACTOR) * (REQUEST_RETENTION ** (1 / DECAY) - 1);
	return Math.max(days, 1 / 1440);
}

export function review(card: FsrsCard, rating: Rating, now = Date.now()): FsrsCard {
	const elapsed =
		card.lastReview > 0 ? Math.max(0, (now - card.lastReview) / 86400000) : 0;
	let { stability, difficulty, reps, lapses, state } = card;

	if (state === 'new' || stability <= 0) {
		stability = initStability(rating);
		difficulty = initDifficulty(rating);
	} else {
		const r = retrievability(elapsed, stability);
		difficulty = nextDifficulty(difficulty, rating);
		if (rating === 1) {
			stability = Math.min(stability, nextForgetStability(difficulty, stability, r));
		} else {
			stability = nextRecallStability(difficulty, stability, r, rating);
		}
	}

	reps += 1;
	if (rating === 1) {
		lapses += 1;
		state = reps === 1 ? 'learning' : 'relearning';
	} else {
		state = 'review';
	}

	let days = intervalDays(stability);
	if (rating === 1) days = MIN_AGAIN_MS / 86400000;
	else if (rating === 2) days = Math.max(days, 0.5);
	days = Math.min(days, 365);

	return {
		due: now + days * 86400000,
		stability,
		difficulty,
		elapsedDays: elapsed,
		scheduledDays: days,
		reps,
		lapses,
		state,
		lastReview: now
	};
}

export function ratingFromLoss(lossMilli: number, originalLossMilli: number): Rating {
	const band = gradeFromMilli(lossMilli);
	if (band === 'top') return 3;
	if (band === 'good' || lossMilli < originalLossMilli * 0.5) return 2;
	return 1;
}
