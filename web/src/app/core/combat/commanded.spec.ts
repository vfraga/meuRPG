import { create } from '@bufbuild/protobuf';

import { CombatantKind } from '../../../gen/meurpg/play/v1/combat_pb';
import {
  ActionEconomy,
  ActionOptionSchema,
  DisabledReasonCode as Code,
  TurnOptionsSchema,
} from '../../../gen/meurpg/rules/v1/rules_pb';
import {
  actedReason,
  commandView,
  commandable,
  downText,
  heroTitle,
  textActions,
  undoText,
} from './commanded';
import { combatant, encounter } from './combat-testing';

const nadia = (bonusActionUsed = false) =>
  combatant({
    id: 'b',
    label: 'Nádia',
    kind: CombatantKind.PLAYER,
    characterId: 'char-b',
    mine: true,
    controlledByMe: true,
    bonusActionUsed,
  });
const canhao = (over = {}) =>
  combatant({
    id: 'c',
    label: 'Canhão',
    kind: CombatantKind.CREATURE,
    ownerCharacterId: 'char-b',
    controlledByMe: true,
    actsOnOwnerBonus: true,
    commandRangeFt: 60,
    ...over,
  });
const flat = (s: string | undefined) => (s ?? '').replace(/\u00a0/g, ' ');

describe('the creature its owner commands (#874): one place decides the words', () => {
  interface Row {
    readonly name: string;
    readonly block: Code;
    readonly commanded: boolean;
    readonly spent: boolean;
    readonly tab: string;
    readonly accent: boolean;
    readonly tile: string;
    readonly line: readonly [string, string] | null;
    readonly off: boolean;
  }
  const rows: Row[] = [
    {
      name: 'free',
      block: Code.UNSPECIFIED,
      commanded: false,
      spent: false,
      tab: 'Com o seu bônus',
      accent: true,
      tile: 'Disponível',
      line: ['info', 'Andar ou atacar gasta a sua ação bônus.'],
      off: false,
    },
    {
      name: 'commanded',
      block: Code.UNSPECIFIED,
      commanded: true,
      spent: true,
      tab: 'Age agora',
      accent: true,
      tile: 'Gasta no Canhão',
      line: null,
      off: false,
    },
    {
      name: 'done',
      block: Code.COMMAND_DONE,
      commanded: true,
      spent: true,
      tab: 'Já agiu',
      accent: false,
      tile: 'Gasta no Canhão',
      line: ['block', 'O Canhão já andou e atacou neste turno.'],
      off: true,
    },
    {
      name: 'the bonus action went elsewhere',
      block: Code.BONUS_ACTION_USED,
      commanded: false,
      spent: true,
      tab: 'Sem ação bônus',
      accent: false,
      tile: 'Usada',
      line: ['block', 'Ação bônus já usada'],
      off: true,
    },
    {
      name: 'the owner cannot act',
      block: Code.COMMAND_OWNER_CANNOT_ACT,
      commanded: false,
      spent: false,
      tab: 'Sem ação bônus',
      accent: false,
      tile: 'Indisponível',
      line: ['block', 'Nádia não pode agir: o Canhão não recebe ordem.'],
      off: true,
    },
    {
      name: 'too far',
      block: Code.COMMAND_OUT_OF_RANGE,
      commanded: false,
      spent: false,
      tab: 'Longe demais',
      accent: false,
      tile: 'Disponível',
      line: ['block', 'Longe demais: ele obedece a até 18 m de Nádia.'],
      off: true,
    },
    {
      name: 'not the owner turn, bonus free',
      block: Code.NOT_YOUR_TURN,
      commanded: false,
      spent: false,
      tab: 'Espera a sua vez',
      accent: false,
      tile: 'Disponível',
      line: ['block', 'Só na sua vez.'],
      off: true,
    },
    {
      name: 'not the owner turn, bonus spent',
      block: Code.NOT_YOUR_TURN,
      commanded: false,
      spent: true,
      tab: 'Espera a sua vez',
      accent: false,
      tile: 'Usada',
      line: ['block', 'Só na sua vez.'],
      off: true,
    },
    {
      name: "the creature's own state",
      block: Code.INCAPACITATED,
      commanded: false,
      spent: false,
      tab: 'Não pode agir',
      accent: false,
      tile: 'Disponível',
      line: ['block', 'O Canhão não pode agir.'],
      off: true,
    },
  ];

  it.each(rows)('$name: tab, tile, line and controls', (row) => {
    const c = canhao({ commanded: row.commanded, commandBlock: row.block });
    const view = commandView(encounter({ combatants: [nadia(row.spent), c] }), c);
    expect(view.tab).toBe(row.tab);
    expect(view.accent).toBe(row.accent);
    expect(view.tileName).toBe('Bônus de Nádia');
    expect(view.tile).toBe(row.tile);
    expect(view.line ? [view.line.icon, flat(view.line.text)] : null).toEqual(row.line);
    expect(view.off).toBe(row.off);
    expect(view.tileUsed).toBe(row.tile !== 'Disponível');
  });

  it('a lock (the wait for the master) is the first reason of all', () => {
    const c = canhao();
    const view = commandView(
      encounter({ combatants: [nadia(), c] }),
      c,
      'Esperando a reação do mestre',
    );
    expect(view.line).toEqual({ icon: 'block', text: 'Esperando a reação do mestre' });
    expect(view.off).toBe(true);
  });

  it('takes the article of a feminine name', () => {
    const c = canhao({ label: 'Balista', commandBlock: Code.COMMAND_DONE });
    const view = commandView(encounter({ combatants: [nadia(true), c] }), c);
    expect(view.tile).toBe('Gasta na Balista');
    expect(view.line?.text).toBe('A Balista já andou e atacou neste turno.');
    expect(heroTitle(c)).toBe('A Balista age com a sua ação bônus');
  });

  it('says the titles and the sentences of the boards', () => {
    const c = canhao();
    expect(heroTitle(c)).toBe('O Canhão age com a sua ação bônus');
    expect(actedReason(c, true)).toBe('O Canhão já atacou neste turno.');
    expect(actedReason(c, false)).toBe('O Canhão já agiu neste turno.');
    expect(downText(c)).toBe('O Canhão chegou a 0 PV e saiu do combate.');
    expect(undoText(c, 'attack')).toBe(
      'O mestre desfez o ataque do Canhão: a sua ação bônus voltou.',
    );
    expect(undoText(c, 'walk')).toBe(
      'O mestre desfez o movimento do Canhão: a sua ação bônus voltou.',
    );
    expect(undoText(c, 'action')).toBe(
      'O mestre desfez a ação do Canhão: a sua ação bônus voltou.',
    );
  });

  it('may be ordered only when the server blocks nothing', () => {
    expect(commandable(canhao())).toBe(true);
    expect(commandable(canhao({ commandBlock: Code.NOT_YOUR_TURN }))).toBe(false);
    expect(commandable(canhao({ actsOnOwnerBonus: false }))).toBe(false);
    expect(commandable(canhao({ controlledByMe: false }))).toBe(false);
    expect(commandable(canhao({ defeated: true }))).toBe(false);
  });

  it('reads the text actions from the standard and the feature lists', () => {
    const option = (key: string, textPt: string) =>
      create(ActionOptionSchema, {
        enabled: true,
        textPt,
        action: { key, namePt: key, economy: ActionEconomy.ACTION },
      });
    const options = create(TurnOptionsSchema, {
      standardActions: [option('standard:dash', ''), option('a', 'Texto A')],
      featureActions: [option('b', 'Texto B')],
    });
    expect(textActions(options).map((a) => a.action?.key)).toEqual(['a', 'b']);
    expect(textActions(undefined)).toEqual([]);
  });
});
