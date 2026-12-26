import { expect, type Page, type Request, type Route } from '@playwright/test';

const readPath = '/meurpg.play.v1.CombatService/GetEncounter';
const playPath = '/meurpg.play.v1.';
// The live streams of the package (`returns (stream ...)` in its protos) never end.
const streamPaths = [`${playPath}PlayService/WatchGameSession`, `${playPath}TableScreenService/WatchTableScreen`];

/**
 * Jumps the page's clock (`fastForward`) over a wait whose start is the server's, such as a reaction window.
 *
 * A bare `fastForward` is wrong there: it moves every waiting timer to the new time and fires them one by one, with a
 * real task of the page between two of them. An answer with the fight that lands in such a gap, before the app's count
 * fires, is stamped at the new time with the server's small age of the wait, so the count finds the whole wait still
 * left and the pass is never sent. The app is right (the age is the server's), so the test jumps only when no call that
 * can carry the fight is open (a write answers with the fight too): every unary call of `meurpg.play.v1` is waited for,
 * and new `GetEncounter` reads are held until the jump ended (not the writes: the pass the jump sends must go out).
 */
export async function jumpPastTheWait(page: Page, ms: number): Promise<void> {
  const url = `**${readPath}`;
  const held = new Set<Request>();
  const handled: Promise<void>[] = [];
  let release: () => void = () => undefined;
  const released = new Promise<void>((resolve) => {
    release = resolve;
  });
  // `fallback`, not `continue`: another route of the test on the same call still sees the read.
  const hold = (route: Route): Promise<void> => {
    held.add(route.request());
    const done = released.then(() => route.fallback());
    handled.push(done);
    return done;
  };
  await page.route(url, hold);
  try {
    // A call has ended once its body is in (`responseEnd`) or it failed; `existingResponse()` only
    // says that the headers came. Both are filled by the request events, which `diagnostics.ts` listens to on every page
    // from its start. A read begun after the route but not yet at the handler counts until the handler holds it.
    const carriesFight = (r: Request): boolean => {
      const path = new URL(r.url()).pathname;
      return path.startsWith(playPath) && !streamPaths.includes(path);
    };
    const open = async (): Promise<number> =>
      (await page.requests()).filter((r) => carriesFight(r) && !held.has(r) && r.failure() === null && r.timing().responseEnd < 0).length;
    await expect.poll(open, { message: `the play calls open at ${page.url()} should end before the clock jumps (a write answers with the fight too)` }).toBe(0);
    // An answer that ended on the network may not be applied yet: the page's code still has to read its body. The page's
    // own request, begun after and read to the end, normally ends behind it.
    await page.evaluate(async () => {
      await (await fetch('/favicon.svg', { cache: 'no-store' })).text();
    });
    await page.clock.fastForward(ms);
  } finally {
    release();
    await Promise.all(handled);
    await page.unroute(url, hold);
  }
}
