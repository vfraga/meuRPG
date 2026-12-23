import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { cwd } from 'node:process';
import { Route, Routes } from '@angular/router';

import { routes } from '../../app.routes';
import { BROWSERS, ERROR_CLASSES } from './browser-report';

// The server takes only the values of this file; the app must not send another.
const LISTS: { classes: string[]; routes: string[]; browsers: string[] } = JSON.parse(
  readFileSync(
    join(cwd(), '..', 'backend', 'internal', 'platform', 'browsererror', 'lists.json'),
    'utf8',
  ),
);

/** The patterns of the pages under `list`, with the lazy child files loaded. */
async function patterns(list: Routes, parents: string[] = []): Promise<string[]> {
  const found = await Promise.all(list.map((route) => patternsOf(route, parents)));
  return found.flat();
}

async function patternsOf(route: Route, parents: string[]): Promise<string[]> {
  const path = route.path ? [...parents, route.path] : parents;
  const lazy = route.loadChildren ? ((await route.loadChildren()) as Routes) : undefined;
  const children = route.children ?? lazy;
  return children ? patterns(children, path) : [path.join('/') || '/'];
}

describe('the lists of the browser errors endpoint', () => {
  it('has the pattern of every page of the app, and "other"', async () => {
    const pages = new Set([...(await patterns(routes)), 'other']);
    expect([...LISTS.routes].sort()).toEqual([...pages].sort());
  });

  it('has the classes and the browsers the reporter sends', () => {
    expect([...LISTS.classes].sort()).toEqual([...ERROR_CLASSES].sort());
    expect([...LISTS.browsers].sort()).toEqual([...BROWSERS].sort());
  });
});
