// Hands one step to the table (a16/table.mjs) and prints what it read.
import fs from 'node:fs'; import os from 'node:os'; import path from 'node:path';
const D = path.join(os.homedir(), 'sweep-5-notes', 'a16'); const f = process.argv[2]; const id = path.basename(f, '.js');
fs.copyFileSync(f, path.join(D, 'tmp-in')); fs.renameSync(path.join(D, 'tmp-in'), path.join(D, 'in-' + id));
const end = Date.now() + 100000; const o = path.join(D, 'done-' + id); while (!fs.existsSync(o)) { if (Date.now() > end) { console.log('still playing'); process.exit(1); } await new Promise((r) => setTimeout(r, 60)); }
const s = fs.readFileSync(o, 'utf8'); fs.unlinkSync(o); fs.writeFileSync(path.join(D, id + '.txt'), s); console.log(s);
