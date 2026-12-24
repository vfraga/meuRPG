import { effect, untracked } from '@angular/core';

/** Runs `work` once at the start and each time `value` moves to another value; what `work` reads is not followed. Called in an injection context. */
export function onChange(value: () => unknown, work: () => void): void {
  let seen: { readonly value: unknown } | null = null;
  effect(() => {
    const now = value();
    if (!seen || seen.value !== now) {
      seen = { value: now };
      untracked(work);
    }
  });
}
