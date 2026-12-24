import { Injectable } from '@angular/core';

/** A sheet's "may the page go?". */
type Ask = () => boolean | Promise<boolean>;

/**
 * The sheets open over the page that may hold something typed (#1641). The route guard asks them before the page: a page
 * behind a dialog is `aria-hidden`, so each draws its own question. Only the guard and `asksInSheet` use it.
 */
@Injectable({ providedIn: 'root' })
export class OpenSheets {
  private readonly sheets = new Set<Ask>();

  add(ask: Ask): () => void {
    this.sheets.add(ask);
    return () => this.sheets.delete(ask);
  }

  /** Each sheet in turn, then the page; `false` as soon as one keeps the person there. */
  ask(page: Ask): boolean | Promise<boolean> {
    const asks = [...this.sheets, page];
    const next = (i: number): boolean | Promise<boolean> => {
      const answer = asks[i]();
      const go = (leave: boolean) => (leave && i + 1 < asks.length ? next(i + 1) : leave);
      return typeof answer === 'boolean' ? go(answer) : answer.then(go);
    };
    return next(0);
  }
}
