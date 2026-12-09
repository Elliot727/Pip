import assert from 'node:assert/strict';
import { describe, it } from 'node:test';
import { compareBudget } from './bundle-size.mjs';

describe('compareBudget', () => {
	const budget = { totalJsGzip: 1000, totalCssGzip: 200, largestChunkGzip: 400 };

	it('passes when every gzip total is within budget', () => {
		assert.deepEqual(
			compareBudget(
				{
					totalJsGzip: 1000,
					totalCssGzip: 200,
					largestChunkGzip: 400,
					largestChunk: 'entry/app.js'
				},
				budget
			),
			[]
		);
	});

	it('names the largest chunk when that budget is exceeded', () => {
		assert.deepEqual(
			compareBudget(
				{
					totalJsGzip: 900,
					totalCssGzip: 100,
					largestChunkGzip: 401,
					largestChunk: '_app/immutable/nodes/2.abc.js'
				},
				budget
			),
			[
				{
					name: 'largestChunkGzip',
					actual: 401,
					budget: 400,
					chunk: '_app/immutable/nodes/2.abc.js'
				}
			]
		);
	});

	it('lists every exceeded total', () => {
		const issues = compareBudget(
			{
				totalJsGzip: 1001,
				totalCssGzip: 201,
				largestChunkGzip: 50,
				largestChunk: 'tiny.js'
			},
			budget
		);
		assert.deepEqual(
			issues.map((i) => i.name),
			['totalJsGzip', 'totalCssGzip']
		);
	});
});
