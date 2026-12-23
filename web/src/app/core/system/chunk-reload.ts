import { DOCUMENT } from '@angular/common';
import {
  DestroyRef,
  ErrorHandler,
  Injectable,
  InjectionToken,
  Injector,
  inject,
} from '@angular/core';

import { BROWSER_REPORTS, ReporterLoad } from './browser-report-loader';
import { isChunkLoadError } from './chunk-load-error';

export { isChunkLoadError };

/** The `history.state` key that marks an entry whose page was already reloaded for a chunk load error. */
export const CHUNK_RELOAD_MARKER = 'chunkReloaded';

// WebKit rejects a pending `import()` right after `beforeunload` when a navigation cancels it. That rejection is not a
// stale deploy, so the page neither reloads nor logs it. The flag lasts this long, in case the page stays.
const LEAVING_MS = 2000;

/** Reloads the page. Tests replace it, because a test page cannot reload. */
export const PAGE_RELOAD = new InjectionToken<() => void>('PAGE_RELOAD', {
  factory: () => {
    const view = inject(DOCUMENT).defaultView;
    return () => view?.location.reload();
  },
});

/**
 * Reloads the page once when a lazy part fails to load after a deploy.
 * The router rewrites `history.state` after every navigation, failed ones included, and drops the marker.
 * So the service reads the marker when the app starts, before the first navigation, and keeps it in memory.
 * A page that started on a marked entry never reloads again.
 * A load that fails because the page is already leaving (`beforeunload` fired) is no deploy: it neither reloads
 * (a reload would replace the navigation the page is making) nor reaches the default handler.
 */
@Injectable({ providedIn: 'root' })
export class ChunkReload {
  private readonly history = inject(DOCUMENT).defaultView?.history;
  private readonly reload = inject(PAGE_RELOAD);
  private readonly markedAtStart = isMarked(this.history?.state);
  private pageLeaving = false;

  constructor() {
    const view = inject(DOCUMENT).defaultView;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const onLeaving = () => {
      this.pageLeaving = true;
      clearTimeout(timer);
      timer = setTimeout(() => (this.pageLeaving = false), LEAVING_MS);
    };
    view?.addEventListener('beforeunload', onLeaving);
    inject(DestroyRef).onDestroy(() => {
      clearTimeout(timer);
      view?.removeEventListener('beforeunload', onLeaving);
    });
  }

  /** Whether a navigation away from the page began: what fails then is no fault of the app. */
  get leaving(): boolean {
    return this.pageLeaving;
  }

  /**
   * Returns true when `err` is a chunk load error that was handled: the page reloaded for it, or is leaving.
   * Returns false for every other error, and for a chunk load error on a page that already reloaded for it.
   */
  reloadOnce(err: unknown): boolean {
    const history = this.history;
    if (!history || !isChunkLoadError(err)) {
      return false;
    }
    if (this.pageLeaving) {
      return true;
    }
    if (this.markedAtStart || isMarked(history.state)) {
      return false;
    }
    history.replaceState({ ...(history.state as object | null), [CHUNK_RELOAD_MARKER]: true }, '');
    this.reload();
    return true;
  }
}

function isMarked(state: unknown): boolean {
  return (
    typeof state === 'object' &&
    state !== null &&
    (state as Record<string, unknown>)[CHUNK_RELOAD_MARKER] === true
  );
}

/**
 * Reloads on a chunk load error, drops one the page is leaving over, and sends every other error, and a repeated
 * one, to the default handler and then to the server.
 */
@Injectable()
export class ChunkReloadErrorHandler extends ErrorHandler {
  private readonly chunkReload = inject(ChunkReload);
  private readonly injector = inject(Injector);
  private readonly reports = inject(BROWSER_REPORTS);
  private readonly reporterLoad = inject(ReporterLoad);

  override handleError(error: unknown): void {
    if (this.chunkReload.reloadOnce(error)) {
      return;
    }
    super.handleError(error);
    if (this.reports && !this.chunkReload.leaving) {
      // Nothing about reporting may raise an error of its own: the handler would take it again.
      this.reporterLoad
        .get()
        .then((reporter) => this.injector.get(reporter).report(error))
        .catch(() => undefined);
    }
  }
}
