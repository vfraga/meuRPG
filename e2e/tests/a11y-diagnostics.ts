import type { Page } from '@playwright/test';

/** The combat reads whose responses decide when the master's roll buttons leave "busy" (see `npc-card`'s `canRoll`). */
const READS = ['GetTurnOptions', 'GetEncounter'] as const;

/** How long ago, in ms, each read last answered the page (`null`: not yet). */
export type ReadAges = () => Record<(typeof READS)[number], number | null>;

/** Starts listening to the page's responses; the returned function reads how old the last answer of each read is. */
export function watchReads(page: Page): ReadAges {
  const last = new Map<string, number>();
  page.on('response', (response) => {
    for (const name of READS) {
      if (response.url().endsWith(`/meurpg.play.v1.CombatService/${name}`)) {
        last.set(name, Date.now());
      }
    }
  });
  return () => {
    const now = Date.now();
    const age = (name: (typeof READS)[number]) => (last.has(name) ? now - last.get(name)! : null);
    return { GetTurnOptions: age('GetTurnOptions'), GetEncounter: age('GetEncounter') };
  };
}

/** What the roll buttons of the NPC card are at this moment: the attributes axe judges them by, and the colour they show. */
export async function pickerState(page: Page): Promise<unknown> {
  try {
    return await page.evaluate(() =>
      [...document.querySelectorAll<HTMLButtonElement>('app-npc-card app-roll-picker button')].map((button) => {
        const label = button.querySelector('.mdc-button__label') ?? button;
        return {
          text: (button.textContent ?? '').trim(),
          ariaDisabled: button.getAttribute('aria-disabled'),
          disabled: button.disabled,
          className: button.className,
          color: getComputedStyle(label).color,
        };
      }),
    );
  } catch (error) {
    return `not read: ${String(error)}`;
  }
}
