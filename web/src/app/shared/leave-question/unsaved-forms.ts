import { DestroyRef, Injectable, inject, signal } from '@angular/core';

/** A form of the map's open point: the page words it with the point's own name ("em <nome>"). */
export const IN_POINT = '';

/** Where a small form holds something typed and not saved ("nas notas"), or `null`. */
type Where = () => string | null;

/**
 * The small forms of one page, so its one question covers them all (#1641). The page provides it; each form registers
 * with `keepsTyped` and is taken off when it is destroyed. A form only opened, or holding what the server has, says `null`.
 */
@Injectable()
export class UnsavedForms {
  private readonly forms = signal<readonly Where[]>([]);

  /** The first form that holds something typed, or `null`. */
  where(): string | null {
    for (const form of this.forms()) {
      const where = form();
      if (where !== null) {
        return where;
      }
    }
    return null;
  }

  add(form: Where): () => void {
    this.forms.update((forms) => [...forms, form]);
    return () => this.forms.update((forms) => forms.filter((f) => f !== form));
  }
}

/** Registers a small form with its page, if the page keeps any. Call it in the form's constructor. */
export function keepsTyped(where: Where): void {
  const forms = inject(UnsavedForms, { optional: true });
  if (forms) {
    inject(DestroyRef).onDestroy(forms.add(where));
  }
}
