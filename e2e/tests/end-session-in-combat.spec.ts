import { expect, type Page } from "@playwright/test";
import { test } from "./diagnostics";

import {
  beginAttackCombatRPC,
  startEncounterRPC,
  tableForCombat,
} from "./combat-support";
import {
  endOpenSessionRPC,
  openLive,
  openSessionMenu,
  openSessionPage,
} from "./live-session-support";
import { newSignedInContext } from "./support";

// MR-011 (#1626): ending the session takes an open combat with it, so both confirms say so first, before their
// question. On a phone: from the live page's "Sessão" menu with a running combat, and from the campaign page with
// one still being set up.

const running =
  'O combate acaba com a sessão e não volta na próxima. Para dar o XP, encerre antes com "Encerrar combate".';
const settingUp =
  "O combate que você está montando acaba com a sessão e não volta na próxima.";
const phone = { viewport: { width: 390, height: 844 } };

/** The confirm in place, found by its question: the warning is part of the same name, before it. */
const confirmOfTheEnd = (page: Page) =>
  page.getByRole("group", {
    name: /Encerrar a sessão \d+\? Ela não reabre depois\./,
  });

/** Ends what a failed run left open; nothing to end before the campaign was made. */
async function cleanUp(master: Page, campaignId: string): Promise<void> {
  if (campaignId) {
    await endOpenSessionRPC(master, campaignId);
  }
}

test(
  "no celular, o mestre encerra a sessão no meio de um combate pelo menu da sessão ao vivo e antes lê que o combate acaba junto",
  { tag: ["@MR-011"] },
  async ({ browser }) => {
    test.setTimeout(180_000);
    const masterContext = await newSignedInContext(
      browser,
      "Mestre Teste",
      phone,
    );
    const playerContext = await newSignedInContext(
      browser,
      "Jogador Teste",
      phone,
    );
    const master = await masterContext.newPage();
    const player = await playerContext.newPage();
    let campaignId = "";
    try {
      await master.goto("/");
      await player.goto("/");
      const table = await tableForCombat(
        master,
        player,
        `Encerrar em combate ${Date.now()}`,
      );
      campaignId = table.campaignId;
      await beginAttackCombatRPC(master, table, {
        Pensantus: 20,
        "Capitão Goblin": 15,
        "Goblin 1": 5,
        "Goblin 2": 4,
      });
      await openSessionPage(master, campaignId);

      await openSessionMenu(master);
      await master.getByRole("menuitem", { name: "Encerrar sessão" }).click();
      const ask = confirmOfTheEnd(master);
      await expect(ask).toHaveAccessibleName(
        `${running} Encerrar a sessão 1? Ela não reabre depois.`,
      );
      await ask.getByRole("button", { name: "Confirmar encerramento" }).click();

      await expect(
        master.getByRole("heading", { name: "Sessão encerrada" }),
      ).toBeVisible();
    } finally {
      await cleanUp(master, campaignId);
      await masterContext.close();
      await playerContext.close();
    }
  },
);

test(
  "no celular, o mestre encerra a sessão pela página da campanha com um combate em preparação e antes lê que ele acaba junto",
  { tag: ["@MR-011"] },
  async ({ browser }) => {
    test.setTimeout(180_000);
    const masterContext = await newSignedInContext(
      browser,
      "Mestre Teste",
      phone,
    );
    const playerContext = await newSignedInContext(
      browser,
      "Jogador Teste",
      phone,
    );
    const master = await masterContext.newPage();
    const player = await playerContext.newPage();
    let campaignId = "";
    try {
      await master.goto("/");
      await player.goto("/");
      const table = await tableForCombat(
        master,
        player,
        `Encerrar montando ${Date.now()}`,
      );
      campaignId = table.campaignId;
      await startEncounterRPC(master, table, [
        { characterId: table.captainId, count: 1 },
      ]);
      // The campaign page of a master with a session open keeps the session's stream: not `open`.
      await openLive(master, `/campaigns/${campaignId}`);

      await master
        .getByRole("button", { name: "Mais ações da sessão" })
        .click();
      await master.getByRole("menuitem", { name: "Encerrar sessão" }).click();
      const ask = confirmOfTheEnd(master);
      await expect(ask).toHaveAccessibleName(
        `${settingUp} Encerrar a sessão 1? Ela não reabre depois.`,
      );
      await ask.getByRole("button", { name: "Confirmar encerramento" }).click();

      await expect(
        master.getByRole("region", { name: "Sessões anteriores · 1" }),
      ).toBeVisible();
      await expect(
        master.getByRole("button", { name: "Iniciar sessão" }),
      ).toBeVisible();
    } finally {
      await cleanUp(master, campaignId);
      await masterContext.close();
      await playerContext.close();
    }
  },
);
