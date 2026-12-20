import { afterEach, beforeEach, vi } from 'vitest';
import { noShadowedScrollIntoView } from './test-setup-guard';

/**
 * Runs before every spec file (the `setupFiles` of the `test` target in angular.json).
 *
 * The Angular unit-test builder runs Vitest without isolation between spec files (`isolate: false`), so a global that one
 * file stubs (`vi.stubGlobal('matchMedia', …)`) stays in place for the next file the same worker runs: a test that passes
 * alone fails after another one, depending on which files share a worker. The hooks below restore the stubbed globals
 * after every test, but with `--coverage` they reach only the first file of each worker (see the end of this comment):
 * a spec that stubs a global undoes it in its own `afterEach`, and the hooks here are the backstop. jsdom's own
 * `window.matchMedia` is captured once per worker and put back after every test: a spec that assigns or deletes it
 * (jsdom 31 defines it, as a 1024 px window) does not take it from the files that follow.
 *
 * jsdom has no `Element.prototype.scrollIntoView`, which components call (a question brought into view, the field a
 * refusal points at). Every test starts with a fresh no-op mock of it: a spec never depends on another file having
 * defined it first, and a mock one test changes never reaches the next. The same goes for `window.scrollTo`, which jsdom
 * only answers with a "Not implemented" line that buried the real output of a run.
 *
 * jsdom has no touch screen and no pen: only the mouse pointer is active, so `setPointerCapture` and
 * `releasePointerCapture` throw for the touch and pen pointers the specs dispatch. In a browser the pointer of a real
 * event is always active. A no-op mock of both is installed once per worker, so it holds in every file whether the
 * hooks run per file or per worker (no spec reads its calls).
 *
 * With `--coverage` this file runs once per worker instead of once per spec file (measured on 07/10/2026: 9 runs for 381
 * files, so these hooks reached 358 of 4,757 tests), and `test-setup.spec.ts` fails. That is why CI decides with a plain
 * `npm test` and runs the coverage only for its report (see `.github/workflows/web.yml`).
 *
 * Going back to the real clock first lets jsdom finish a frame it started on a fake one (below).
 */
// jsdom runs its rendering update (its focus fixup among it) on a global setTimeout, one frame after it is asked for.
// Started on a fake clock, its handle outlives that clock, and no later requestAnimationFrame in the worker fires.
// So before a clock that fakes setTimeout goes away, the setup advances it one frame at a time, until a frame goes by in
// which nothing asked jsdom for another: a frame can change the page, and the change asks for the next one.
// A clock goes away on `vi.useRealTimers`, and on `vi.useFakeTimers` while a fake clock is on (Vitest replaces it).
// It watches jsdom's `_renderingScheduler`, which is private jsdom API: test-setup.spec.ts fails if a jsdom release drops it.
// Wrapping both functions covers a spec's own calls as well as the afterEach below.
const FRAME_MS = 1000 / 60 + 1;
const MAX_FRAMES = 10;

interface RenderingScheduler {
  requestFrame(document: unknown): void;
  requestStyleUpdate(): void;
}

/** Advances the fake clock one frame, and says whether anything asked jsdom for a frame meanwhile. */
function advanceOneFrame(scheduler: RenderingScheduler | undefined): boolean {
  if (!scheduler) {
    vi.advanceTimersByTime(FRAME_MS);
    return false;
  }
  let asked = false;
  const { requestFrame, requestStyleUpdate } = scheduler;
  scheduler.requestFrame = (document) => {
    asked = true;
    requestFrame.call(scheduler, document);
  };
  scheduler.requestStyleUpdate = () => {
    asked = true;
    requestStyleUpdate.call(scheduler);
  };
  try {
    vi.advanceTimersByTime(FRAME_MS);
  } finally {
    scheduler.requestFrame = requestFrame;
    scheduler.requestStyleUpdate = requestStyleUpdate;
  }
  return asked;
}

function finishFrames(): void {
  const view = document.defaultView as unknown as {
    _renderingScheduler?: RenderingScheduler;
  } | null;
  const scheduler = view?._renderingScheduler;
  for (let frame = 1; advanceOneFrame(scheduler); frame++) {
    if (frame === MAX_FRAMES) {
      throw new Error(
        `Every one of ${MAX_FRAMES} frames asked jsdom for the next one: stop the animation before the test ends.`,
      );
    }
  }
}

const marker = Symbol.for('meurpg.test-setup.frame-before-real-timers');
const scope = globalThis as unknown as Record<symbol, true | undefined>;
if (!scope[marker]) {
  scope[marker] = true;
  const realSetTimeout = globalThis.setTimeout;
  const finishFramesOfAFakeTimeout = () => {
    if (vi.isFakeTimers() && globalThis.setTimeout !== realSetTimeout) {
      finishFrames();
    }
  };
  const useRealTimers = vi.useRealTimers.bind(vi);
  vi.useRealTimers = () => {
    try {
      finishFramesOfAFakeTimeout();
    } finally {
      useRealTimers();
    }
    return vi;
  };
  const useFakeTimers = vi.useFakeTimers.bind(vi);
  vi.useFakeTimers = (config) => {
    try {
      finishFramesOfAFakeTimeout();
    } finally {
      useFakeTimers(config);
    }
    return vi;
  };
}

// jsdom defines matchMedia on the window itself, so `delete window.matchMedia` removes it for the rest of the worker.
const matchMediaMarker = Symbol.for('meurpg.test-setup.jsdom-match-media');
const worker = globalThis as unknown as Record<symbol, typeof window.matchMedia | undefined>;
worker[matchMediaMarker] ??= window.matchMedia;
const jsdomMatchMedia = worker[matchMediaMarker];

// jsdom throws for the touch and pen pointers: a no-op in every file of the worker, even where the hooks below do not run.
const pointerCaptureMarker = Symbol.for('meurpg.test-setup.pointer-capture');
if (!scope[pointerCaptureMarker]) {
  scope[pointerCaptureMarker] = true;
  Element.prototype.setPointerCapture = () => undefined;
  Element.prototype.releasePointerCapture = () => undefined;
}

beforeEach(() => {
  Element.prototype.scrollIntoView = vi.fn();
  window.scrollTo = vi.fn();
});

afterEach(() => {
  noShadowedScrollIntoView();
  vi.unstubAllGlobals();
  if (jsdomMatchMedia && window.matchMedia !== jsdomMatchMedia) {
    window.matchMedia = jsdomMatchMedia;
  }
  // A fake clock one test turns on (vi.useFakeTimers) never reaches the next file either.
  vi.useRealTimers();
});
