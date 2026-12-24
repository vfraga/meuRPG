// Adds or replaces findings: import { add } from './find.mjs'
import { readFileSync, writeFileSync, existsSync } from 'node:fs'; const f = new URL('../findings.json', import.meta.url);
export const add = (...n) => { const l = existsSync(f) ? JSON.parse(readFileSync(f)) : []; for (const x of n) { const i = l.findIndex(y => y.id === x.id); if (i >= 0) l[i] = x; else l.push(x); } writeFileSync(f, JSON.stringify(l, null, 2) + '\n'); console.log(l.length, 'findings'); };
