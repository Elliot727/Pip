#!/usr/bin/env node
import { THEMES } from '../src/lib/themes.ts';
import { formatThemeReport, measureThemeVars } from '../src/lib/contrast.ts';

const rows = THEMES.flatMap((theme) => measureThemeVars(theme.id, theme.vars));
console.log(formatThemeReport(rows));
const low = rows.filter((row) => !row.ok).length;
console.log(`\n${rows.length} pairs · ${low} below threshold (needs Elliot: fix, relax, or accept)`);
