import { expect } from '@playwright/test';
import { test } from './diagnostics';

import { allyRollsOn, ANSWER_REACTION, bardTable, passWindow } from './cutting-words-support';

// The bard's switch "Também nas jogadas de aliados" (#1524): the bard's player turns it on in the settings of the row, and an ally
// of the bard (a creature the master put on the players' side) rolls an attack: the roll waits for the bard's window. Off, it does not (RN-31).

test(
  'com a chave "Também nas jogadas de aliados" ligada, o ataque de um aliado do bardo espera a janela dele, que diz "do seu lado"',
  { tag: ['@PM-04', '@RN-31'] },
  async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await bardTable(browser);
    try {
      await allyRollsOn(t.p);
      const answer = await t.attack();
      expect(answer.roll.heldForReaction, 'the roll waits for the bard').toBe(true);
      const window = t.p.getByRole('alertdialog');
      await expect(window.locator('.frame__sub')).toHaveText('handshakeO Goblin 1, do seu lado, ataca o Capitão Goblina 1,5 m de você · Rodada 1');
      await expect(window.locator('.frame__sub mat-icon')).toHaveText('handshake');
      const more = window.locator('.frame__sub .frame__sub-more');
      expect((await more.textContent())?.replace(/\u00a0/g, ' ')).toBe('a 1,5 m de você · Rodada 1');
      // The two header lines read as a pair: line 2 starts at most 4 px under the text of line 1.
      const gap = await window.locator('.frame__sub').evaluate((sub) => {
        const more = sub.lastElementChild!;
        const range = document.createRange();
        range.selectNodeContents(sub);
        range.setEndBefore(more);
        const rects = [...range.getClientRects()].filter((x) => x.width > 0);
        return more.getBoundingClientRect().top - Math.max(...rects.map((x) => x.bottom));
      });
      expect(gap, 'gap between the two header lines').toBeLessThanOrEqual(4);
      await expect(window.locator('.quiet')).toContainText('Pergunta ligada em "Também nas jogadas de aliados".');
      await expect(window).not.toContainText('Aliado');
      await passWindow(t.p, window);
    } finally {
      await t.done();
    }
  },
);

test(
  'com a chave desligada, o ataque de um aliado do bardo não abre janela',
  { tag: ['@PM-04', '@RN-31'] },
  async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await bardTable(browser);
    try {
      const answer = await t.attack();
      expect(answer.roll.heldForReaction, 'the roll does not wait for the bard').toBeUndefined();
      expect(answer.pendingDamage).toBeDefined();
      await expect(t.p.getByRole('alertdialog')).toHaveCount(0);
    } finally {
      await t.done();
    }
  },
);

const READS = '**/meurpg.play.v1.CombatService/GetEncounter';

// While the server's answer to "Deixar passar" is out (it can take seconds on a busy host) the window keeps its place with its buttons
// off, and it closes on the answer itself: no read of the combat is waited for. The answer and the reads are held here by the test.
test(
  'com a resposta de "Deixar passar" ainda no ar, a janela do bardo fica com os botões desligados e fecha quando a resposta chega, sem esperar a leitura do combate',
  { tag: ['@PM-04', '@RN-31'] },
  async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await bardTable(browser);
    let answer: () => void = () => undefined;
    let reached: () => void = () => undefined;
    const arrived = new Promise<void>((resolve) => {
      reached = resolve;
    });
    let reads: () => void = () => undefined;
    const answerHeld = new Promise<void>((resolve) => {
      answer = resolve;
    });
    const readsHeld = new Promise<void>((resolve) => {
      reads = resolve;
    });
    try {
      await allyRollsOn(t.p);
      await t.attack();
      const window = t.p.getByRole('alertdialog');
      await expect(window).toContainText('do seu lado');
      await t.p.route(ANSWER_REACTION, async (route) => {
        reached();
        await answerHeld;
        await route.continue();
      });
      await t.p.route(READS, async (route) => {
        await readsHeld;
        await route.continue();
      });
      const answered = t.p.waitForResponse((res) => res.url().endsWith('CombatService/AnswerReaction'));
      await window.getByRole('button', { name: 'Deixar passar' }).click();
      await arrived;
      await expect(window.getByRole('button', { name: 'Deixar passar' })).toBeDisabled();
      await expect(window.locator('.pair__btn').first()).toBeDisabled();
      await expect(window).toBeVisible();
      answer();
      expect((await answered).ok()).toBe(true);
      await expect(window).toHaveCount(0);
    } finally {
      answer();
      reads();
      await t.done();
    }
  },
);
