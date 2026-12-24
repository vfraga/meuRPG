import { expect } from '@playwright/test';
import { test } from './diagnostics';
import {
  badge,
  battleMap,
  combatant,
  corridor,
  expectOutlineAt,
  ghost,
  holdOver,
  openMasterMap,
  outline,
  plate,
  spaceAlert,
  spaceSquares,
  spaceStatus,
  spaceTable,
  squeezedLegend,
  token,
  type Cell,
} from './space-support';

// The master's map with a big creature (RN-21, #973): the space outlined while
// the ogre is held, the refusals, the squeeze and the keyboard.

const ogre = spaceSquares['Ogro'];
const takes = 'Ogro ocupa 3\u00a0m por 3\u00a0m';

test(
  'o mestre arrasta o ogro: o espaço de 2 x 2 é contornado e o servidor guarda o quadrado onde ele é solto',
  { tag: ['@MR-034', '@RN-21'] },
  async ({ browser }) => {
    test.setTimeout(120_000);
    const t = await spaceTable(browser, 'Espaço livre');
    try {
      const { m, campaignId } = t;
      await openMasterMap(m, campaignId);
      const id = (await combatant(m, campaignId, 'Ogro')).id;
      await holdOver(m, ogre, [8, 8]);
      await expect(spaceStatus(m)).toHaveText(`${takes}. Solte para colocar aqui.`);
      await expectOutlineAt(m, [8, 8], 2);
      await expect(token(m, id)).toContainClass('cm__tk--held');
      await expect(ghost(m)).toBeVisible();
      await m.mouse.up();
      await expect(outline(m)).toHaveCount(0);
      await expect(spaceStatus(m)).toHaveCount(0);
      await expect
        .poll(async () => {
          const c = await combatant(m, campaignId, 'Ogro');
          return [c.col, c.row, c.squeezed ?? false];
        })
        .toEqual([8, 8, false]);
    } finally {
      await t.done();
    }
  },
);

test(
  'soltar o ogro sobre uma criatura é recusado: o contorno e a frase ficam, o token volta e o próximo toque os apaga',
  { tag: ['@MR-034', '@RN-21'] },
  async ({ browser }) => {
    test.setTimeout(120_000);
    const t = await spaceTable(browser, 'Espaço ocupado');
    try {
      const { m, campaignId } = t;
      await openMasterMap(m, campaignId);
      const id = (await combatant(m, campaignId, 'Ogro')).id;
      const refusal = `Não cabe aqui: Capitão Goblin está nesse espaço. ${takes}.`;
      await holdOver(m, ogre, [15, 7]);
      await expect(spaceStatus(m)).toHaveText(refusal);
      await m.mouse.up();
      await expect(spaceAlert(m)).toHaveText(refusal);
      await expectOutlineAt(m, [15, 7], 2);
      await expect(token(m, id)).not.toContainClass('cm__tk--held');
      const c = await combatant(m, campaignId, 'Ogro');
      expect([c.col, c.row]).toEqual(ogre);
      await battleMap(m).click({ position: { x: 5, y: 5 } });
      await expect(spaceAlert(m)).toHaveCount(0);
      await expect(outline(m)).toHaveCount(0);
    } finally {
      await t.done();
    }
  },
);

test(
  'sobre uma parede sem espaço menor o ogro não cabe, e na borda do mapa a frase diz que ele encosta nela',
  { tag: ['@MR-034', '@RN-21'] },
  async ({ browser }) => {
    test.setTimeout(120_000);
    const block: Cell[] = [
      [8, 8],
      [9, 8],
      [8, 9],
      [9, 9],
    ];
    // Near the right edge, so that the walk to it is within the ogre's movement.
    const near: Cell = [14, 2];
    const t = await spaceTable(browser, 'Parede e borda', { walls: block, at: { Ogro: near } });
    try {
      const { m, campaignId } = t;
      await openMasterMap(m, campaignId);
      await holdOver(m, near, [8, 8]);
      const refusal = `Não cabe aqui: há uma parede nesse espaço. ${takes}.`;
      await expect(spaceStatus(m)).toHaveText(refusal);
      await m.mouse.up();
      await expect(spaceAlert(m)).toHaveText(refusal);
      // Past the edge of the map the space stops at it: the last columns are as far as it goes.
      await holdOver(m, near, [19, 2]);
      await expect(spaceStatus(m)).toHaveText(
        `${takes} e encosta na borda do mapa. Solte para colocar aqui.`,
      );
      await expectOutlineAt(m, [18, 2], 2);
      await m.mouse.up();
      await expect.poll(async () => (await combatant(m, campaignId, 'Ogro')).col).toBe(18);
    } finally {
      await t.done();
    }
  },
);

test(
  'num corredor de um quadrado o ogro fica espremido, e tudo isso some quando ele sai',
  { tag: ['@MR-034', '@RN-21'] },
  async ({ browser }) => {
    test.setTimeout(120_000);
    // Just under the corridor's mouth: in and out again is within the ogre's movement.
    const mouth: Cell = [13, 6];
    const t = await spaceTable(browser, 'Corredor', { walls: corridor, at: { Ogro: mouth } });
    try {
      const { m, campaignId } = t;
      await openMasterMap(m, campaignId);
      await holdOver(m, mouth, [13, 4]);
      await expect(spaceStatus(m)).toHaveText(
        `Aqui só cabe espremendo-se. ${takes}. Solte para colocar.`,
      );
      await m.mouse.up();
      await expect(spaceStatus(m)).toHaveText(
        'Ogro: Espremido. Move-se pelo dobro, ataca com desvantagem e sofre ataques com vantagem.',
      );
      await expect(plate(m)).toHaveCount(1);
      await expect(badge(m)).toHaveCount(1);
      await expect(squeezedLegend(m)).toBeVisible();
      const squeezed = await combatant(m, campaignId, 'Ogro');
      expect(squeezed.squeezed).toBe(true);

      // The squeezed token is smaller and sits between its two squares: take it below the middle of the top one.
      await holdOver(m, [squeezed.col!, squeezed.row! + 0.4], mouth);
      await m.mouse.up();
      await expect(plate(m)).toHaveCount(0);
      await expect(badge(m)).toHaveCount(0);
      await expect(squeezedLegend(m)).toHaveCount(0);
      await expect(spaceStatus(m)).toHaveCount(0);
      // The map clears as the token is let go: the server's own word comes after its answer.
      await expect
        .poll(async () => (await combatant(m, campaignId, 'Ogro')).squeezed ?? false)
        .toBe(false);
    } finally {
      await t.done();
    }
  },
);

test(
  'pelo teclado o ogro é segurado, as setas movem o contorno, Enter o solta e Esc desiste',
  { tag: ['@MR-034', '@RN-21'] },
  async ({ browser }) => {
    test.setTimeout(120_000);
    const t = await spaceTable(browser, 'Teclado');
    try {
      const { m, campaignId } = t;
      await openMasterMap(m, campaignId);
      const id = (await combatant(m, campaignId, 'Ogro')).id;
      await battleMap(m).focus();
      await m.keyboard.press('ArrowRight');
      await m.keyboard.press('ArrowDown');
      await expect(spaceStatus(m)).toHaveText(`${takes}. Solte para colocar aqui.`);
      await expectOutlineAt(m, [ogre[0] + 1, ogre[1] + 1], 2);
      await m.keyboard.press('Escape');
      await expect(outline(m)).toHaveCount(0);
      await expect(spaceStatus(m)).toHaveCount(0);
      await expect(token(m, id)).not.toContainClass('cm__tk--held');

      await m.keyboard.press('ArrowDown');
      await expectOutlineAt(m, [ogre[0], ogre[1] + 1], 2);
      await m.keyboard.press('Enter');
      await expect
        .poll(async () => {
          const c = await combatant(m, campaignId, 'Ogro');
          return [c.col, c.row];
        })
        .toEqual([ogre[0], ogre[1] + 1]);
      await expect(outline(m)).toHaveCount(0);
    } finally {
      await t.done();
    }
  },
);
