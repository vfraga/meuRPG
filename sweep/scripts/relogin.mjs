// Signs everybody in again and writes the state file.
import { signIn } from './lib.mjs'; import { readFileSync, writeFileSync } from 'node:fs'; const f = process.env.HOME + '/p1-notes/st.json'; const s = JSON.parse(readFileSync(f)); s.ck = await Promise.all([1,2,3,4,5,6,7].map(i => signIn('devidp-mesa-' + i))); writeFileSync(f, JSON.stringify(s));
