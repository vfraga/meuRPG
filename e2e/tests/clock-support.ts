import { expect, type Page, type Request, type Route } from '@playwright/test';

const readPath = '/meurpg.play.v1.CombatService/GetEncounter';

/**
 * Jumps the page's clock (`fastForward`) over a wait whose start is the server's, such as a reaction window.
 *
 * A bare `fastForward` is wrong there: it moves every waiting timer to the new time and fires them one by one, with a
 * real task of the page between two of them. A `GetEncounter` answer that lands in such a gap, before the app's count
 * fires, is stamped at the new time with the server's small age of the wait, so the count finds the whole wait still
 * left and the pass is never sent. The app is right (the age is the server's), so the test jumps only when no read of
 * the fight is on its way: new reads are held until the jump ended, and the older ones are waited for.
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
    // A read begun before the route has ended once its body is in (`responseEnd`) or it failed; `existingResponse()` only
    // says that the headers came. Both are filled by the request events, which `diagnostics.ts` listens to on every page
    // from its start. A read begun after the route but not yet at the handler counts until the handler holds it.
    const open = async (): Promise<number> =>
      (await page.requests()).filter((r) => new URL(r.url()).pathname === readPath && !held.has(r) && r.failure() === null && r.timing().responseEnd < 0).length;
    await expect.poll(open, { message: `the reads of the fight (GetEncounter) on their way at ${page.url()} should end before the clock jumps` }).toBe(0);
    // An answer that ended on the network may not be applied yet: the page's code still has to read its body. A request of
    // the page's own, begun now and read to the end, goes through the same steps behind it.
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
