#!/usr/bin/env node
// Report raw and gzip sizes of the SvelteKit client bundle under
// build/_app/immutable, then fail if frontend/bundle-budget.json is exceeded.
import { spawnSync } from 'node:child_process';
import { access, readdir, readFile, stat } from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { gzipSync } from 'node:zlib';

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const BUILD_DIR = path.join(ROOT, 'build');
const IMMUTABLE_DIR = path.join(BUILD_DIR, '_app', 'immutable');
const BUDGET_PATH = path.join(ROOT, 'bundle-budget.json');

/**
 * @typedef {{ name: string, actual: number, budget: number, chunk?: string }} BudgetIssue
 * @typedef {{
 *   files: { rel: string, kind: 'js' | 'css', raw: number, gzip: number }[],
 *   totalJsRaw: number,
 *   totalJsGzip: number,
 *   totalCssRaw: number,
 *   totalCssGzip: number,
 *   largestChunkGzip: number,
 *   largestChunk: string,
 * }} BundleSizes
 */

/**
 * @param {{ totalJsGzip: number, totalCssGzip: number, largestChunkGzip: number, largestChunk?: string }} actual
 * @param {{ totalJsGzip: number, totalCssGzip: number, largestChunkGzip: number }} budget
 * @returns {BudgetIssue[]}
 */
export function compareBudget(actual, budget) {
	/** @type {BudgetIssue[]} */
	const issues = [];
	if (actual.totalJsGzip > budget.totalJsGzip) {
		issues.push({ name: 'totalJsGzip', actual: actual.totalJsGzip, budget: budget.totalJsGzip });
	}
	if (actual.totalCssGzip > budget.totalCssGzip) {
		issues.push({ name: 'totalCssGzip', actual: actual.totalCssGzip, budget: budget.totalCssGzip });
	}
	if (actual.largestChunkGzip > budget.largestChunkGzip) {
		issues.push({
			name: 'largestChunkGzip',
			actual: actual.largestChunkGzip,
			budget: budget.largestChunkGzip,
			chunk: actual.largestChunk
		});
	}
	return issues;
}

export function gzipBytes(buf) {
	return gzipSync(buf).length;
}

async function walkFiles(dir) {
	const out = [];
	let names;
	try {
		names = await readdir(dir);
	} catch (err) {
		if (err && err.code === 'ENOENT') {
			throw new Error(`missing ${dir}; run npm run build`);
		}
		throw err;
	}
	for (const name of names) {
		const full = path.join(dir, name);
		const st = await stat(full);
		if (st.isDirectory()) {
			out.push(...(await walkFiles(full)));
			continue;
		}
		if (st.isFile()) out.push(full);
	}
	return out;
}

/**
 * @param {string} immutableDir
 * @returns {Promise<BundleSizes>}
 */
export async function measureImmutable(immutableDir) {
	const files = [];
	let totalJsRaw = 0;
	let totalJsGzip = 0;
	let totalCssRaw = 0;
	let totalCssGzip = 0;
	for (const full of await walkFiles(immutableDir)) {
		const ext = path.extname(full);
		if (ext !== '.js' && ext !== '.css') continue;
		const buf = await readFile(full);
		const raw = buf.length;
		const gzip = gzipBytes(buf);
		const kind = ext === '.css' ? 'css' : 'js';
		const rel = path.relative(path.join(immutableDir, '..', '..'), full).split(path.sep).join('/');
		files.push({ rel, kind, raw, gzip });
		if (kind === 'js') {
			totalJsRaw += raw;
			totalJsGzip += gzip;
		} else {
			totalCssRaw += raw;
			totalCssGzip += gzip;
		}
	}
	files.sort((a, b) => a.rel.localeCompare(b.rel));
	let largestChunkGzip = 0;
	let largestChunk = '';
	for (const f of files) {
		if (f.gzip > largestChunkGzip) {
			largestChunkGzip = f.gzip;
			largestChunk = f.rel;
		}
	}
	return {
		files,
		totalJsRaw,
		totalJsGzip,
		totalCssRaw,
		totalCssGzip,
		largestChunkGzip,
		largestChunk
	};
}

function pad(s, n, right = false) {
	s = String(s);
	if (s.length >= n) return s;
	const sp = ' '.repeat(n - s.length);
	return right ? s + sp : sp + s;
}

export function formatReport(sizes, budget, issues) {
	const lines = [];
	const nameW = Math.max(20, ...sizes.files.map((f) => f.rel.length), 'file'.length);
	lines.push(`${pad('file', nameW, true)}  ${pad('raw', 8)}  ${pad('gzip', 8)}`);
	for (const f of sizes.files) {
		lines.push(`${pad(f.rel, nameW, true)}  ${pad(f.raw, 8)}  ${pad(f.gzip, 8)}`);
	}
	lines.push('');
	lines.push(
		`JS   files=${sizes.files.filter((f) => f.kind === 'js').length}  raw=${sizes.totalJsRaw}  gzip=${sizes.totalJsGzip}`
	);
	lines.push(
		`CSS  files=${sizes.files.filter((f) => f.kind === 'css').length}  raw=${sizes.totalCssRaw}  gzip=${sizes.totalCssGzip}`
	);
	const top = [...sizes.files].sort((a, b) => b.gzip - a.gzip).slice(0, 5);
	lines.push('');
	lines.push('Five largest (gzip)');
	for (const f of top) {
		lines.push(`  ${pad(f.gzip, 8)}  ${f.rel}`);
	}
	lines.push('');
	lines.push('Budget (gzip bytes)');
	lines.push(
		`  totalJsGzip       ${sizes.totalJsGzip} / ${budget.totalJsGzip}`
	);
	lines.push(
		`  totalCssGzip      ${sizes.totalCssGzip} / ${budget.totalCssGzip}`
	);
	lines.push(
		`  largestChunkGzip  ${sizes.largestChunkGzip} / ${budget.largestChunkGzip}  (${sizes.largestChunk})`
	);
	if (issues.length) {
		lines.push('');
		lines.push('OVER BUDGET');
		for (const issue of issues) {
			const who = issue.chunk ? ` ${issue.chunk}` : '';
			lines.push(`  ${issue.name}${who}: ${issue.actual} > ${issue.budget}`);
		}
	}
	return lines.join('\n');
}

async function ensureBuild() {
	try {
		await access(BUILD_DIR);
	} catch {
		const r = spawnSync('npm', ['run', 'build'], { cwd: ROOT, stdio: 'inherit' });
		if (r.status !== 0) process.exit(r.status ?? 1);
	}
}

async function main() {
	await ensureBuild();
	const sizes = await measureImmutable(IMMUTABLE_DIR);
	const rawBudget = JSON.parse(await readFile(BUDGET_PATH, 'utf8'));
	const budget = {
		totalJsGzip: rawBudget.totalJsGzip,
		totalCssGzip: rawBudget.totalCssGzip,
		largestChunkGzip: rawBudget.largestChunkGzip
	};
	const issues = compareBudget(sizes, budget);
	console.log(formatReport(sizes, budget, issues));
	if (issues.length) process.exit(1);
}

const thisFile = fileURLToPath(import.meta.url);
if (process.argv[1] && path.resolve(process.argv[1]) === thisFile) {
	main().catch((err) => {
		console.error(err instanceof Error ? err.message : err);
		process.exit(1);
	});
}
