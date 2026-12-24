import { expect } from '@playwright/test';
import { test } from './diagnostics';
import { combatRPC, getEncounterRPC } from './combat-support';
import { openSessionPage } from './live-session-support';
import { tapSquare } from './move-support';
import {
  badge,
  combatant,
  corridor,
  moverAsHorse,
  passage,
  plate,
  spaceTable,
  token,
} from './space-support';

// The player's side of the space of a big creature (RN-21, #973): the Large mover's chosen space on "Mover", the other
// player's screen keeping up with the master's move, and nothing told about a creature the player does not see.

test(
  'o jogador grande escolhe onde só passa espremendo-se: o custo, o aviso e o espaço escolhido, e o servidor guarda o aperto',
  { tag: ['@MR-034', '@RN-21'] },
  async ({ browser }) => {
    test.setTimeout(150_000);
    const t = await moverAsHorse(browser, 'Cavalo espremido', { walls: passage });
    try {
      const { m, p, campaignId } = t;
      await tapSquare(p, 9, 7);
      await expect(p.getByText('Mover 10,5 m', { exact: true })).toBeVisible();
      await expect(p.getByText('+4,5 m espremendo-se')).toBeVisible();
      await expect(p.getByText('Você só passa espremendo-se.', { exact: true })).toBeVisible();
      await expect(p.getByText('Espaço escolhido', { exact: true })).toBeVisible();
      await p.getByRole('button', { name: 'Mover para cá' }).click();
      await expect
        .poll(async () => (await combatant(m, campaignId, 'Sálvia')).squeezed ?? false)
        .toBe(true);
      await expect(plate(p)).toHaveCount(1);
      await expect(badge(p)).toHaveCount(1);
    } finally {
      await t.done();
    }
  },
);

test(
  'o movimento para antes de uma criatura escondida sem dizer o que há lá',
  { tag: ['@MR-034', '@RN-21'] },
  async ({ browser }) => {
    test.setTimeout(150_000);
    const t = await moverAsHorse(browser, 'Cavalo e escondido', { hidden: ['Goblin 1'] });
    try {
      const { p } = t;
      // The player does not see it, so the square looks free: the server stops the move short of it.
      await tapSquare(p, 6, 11);
      await p.getByRole('button', { name: 'Mover para cá' }).click();
      await expect(
        p.getByRole('status').filter({ hasText: 'Você parou antes: algo bloqueou o caminho.' }),
      ).toBeVisible();
      await expect(p.getByText(/Goblin 1/)).toHaveCount(0);
    } finally {
      await t.done();
    }
  },
);

test(
  'a tela aberta do jogador mostra o ogro espremido depois do movimento do mestre, sem recarregar',
  { tag: ['@MR-034', '@RN-21'] },
  async ({ browser }) => {
    test.setTimeout(150_000);
    const t = await spaceTable(browser, 'Ao vivo', { walls: corridor, at: { Ogro: [13, 6] } });
    try {
      const { m, p, campaignId } = t;
      await openSessionPage(p, campaignId);
      const ogre = await combatant(m, campaignId, 'Ogro');
      await expect(token(p, ogre.id)).toBeVisible();
      await expect(plate(p)).toHaveCount(0);
      const encounter = await getEncounterRPC(m, campaignId);
      await combatRPC(m, 'MoveCombatant', {
        campaignId,
        encounterId: encounter.id,
        combatantId: ogre.id,
        col: 13,
        row: 4,
      });
      await expect(plate(p)).toHaveCount(1);
      await expect(badge(p)).toHaveCount(1);
    } finally {
      await t.done();
    }
  },
);

test(
  'o jogador não fica sabendo que um ogro escondido está espremido',
  { tag: ['@MR-034', '@RN-21'] },
  async ({ browser }) => {
    test.setTimeout(150_000);
    const t = await spaceTable(browser, 'Escondido espremido', {
      walls: corridor,
      at: { Ogro: [13, 6] },
      hidden: ['Ogro'],
    });
    try {
      const { m, p, campaignId } = t;
      await openSessionPage(p, campaignId);
      const ogre = await combatant(m, campaignId, 'Ogro');
      const encounter = await getEncounterRPC(m, campaignId);
      await combatRPC(m, 'MoveCombatant', {
        campaignId,
        encounterId: encounter.id,
        combatantId: ogre.id,
        col: 13,
        row: 4,
      });
      expect((await combatant(m, campaignId, 'Ogro')).squeezed).toBe(true);
      // A creature the player sees moves after it: once the page shows it there, it has had the ogre's squeeze too.
      const goblin = await combatant(m, campaignId, 'Goblin 1');
      await combatRPC(m, 'MoveCombatant', {
        campaignId,
        encounterId: encounter.id,
        combatantId: goblin.id,
        col: 4,
        row: 11,
      });
      await expect(p.getByText('Goblin 1, coluna 5, linha 12', { exact: true })).toBeAttached();
      await expect(token(p, ogre.id)).toHaveCount(0);
      await expect(plate(p)).toHaveCount(0);
      await expect(badge(p)).toHaveCount(0);
      await expect(p.getByText(/Espremido/)).toHaveCount(0);
    } finally {
      await t.done();
    }
  },
);
