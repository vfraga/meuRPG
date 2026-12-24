import { type Injector, afterNextRender } from '@angular/core';

/**
 * The server takes another number of d20 for the one attack (the mode changed since the options were read): the fields change, what
 * was typed and still fits is typed again, and this is the sentence that says why.
 */
export function askDice(count: 1 | 2, host: HTMLElement, injector: Injector): string {
  const fields = () =>
    Array.from(
      host.querySelectorAll<HTMLInputElement>(
        '[data-roll] :is(app-extra-dice, app-roll-picker, app-multi-roll) input',
      ),
    );
  const kept = fields().map((f) => f.value);
  afterNextRender(
    () =>
      fields().forEach((field, i) => {
        if (kept[i]) {
          field.value = kept[i];
          field.dispatchEvent(new Event('input'));
        }
      }),
    { injector },
  );
  return count === 1
    ? 'O ataque leva só um d20: digite de novo.'
    : 'O ataque leva dois d20: digite os dois.';
}
