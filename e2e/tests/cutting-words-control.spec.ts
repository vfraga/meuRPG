import { expect } from '@playwright/test';
import { test } from './diagnostics';

import { allyRollsOn, bardTable } from './cutting-words-support';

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
      await expect(window.locator('.frame__sub')).toHaveText('handshakeO Goblin 1, do seu lado, ataca o Capitão Goblin');
      await expect(window.locator('.frame__sub mat-icon')).toHaveText('handshake');
      await expect(window.locator('.ally')).toHaveText(/^a\s\d+(,\d)?\sm\sde\svocê\s·\sRodada \d+$/);
      await expect(window.locator('.quiet')).toContainText('Pergunta ligada em "Também nas jogadas de aliados".');
      await expect(window).not.toContainText('Aliado');
      await window.getByRole('button', { name: 'Deixar passar' }).click();
      await expect(window).toHaveCount(0);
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
