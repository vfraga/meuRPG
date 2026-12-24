// The block of a creature that acts with its owner's bonus action (#874).
import { create } from '@bufbuild/protobuf';
import { TestBed } from '@angular/core/testing';

import { CombatantKind, CreatureAttack } from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  ActionEconomy,
  AttackKind,
  AttackSchema,
  DisabledReasonCode,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { commandView } from '../../../../core/combat/commanded';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { CreaturesClient } from '../../../../core/creatures/creatures-client';
import { FakeCreaturesClient, flat, raven } from '../../../../core/creatures/creatures-testing';
import { CreatureBlock } from './creature-block';

function options(attacks: string[], standard: string[] = []) {
  return {
    options: {
      attacks: attacks.map((key) => ({
        enabled: true,
        attack: create(AttackSchema, {
          key,
          name: 'Bite',
          namePt: 'Mordida',
          notes: 'Melee Weapon Attack: +5 to hit. Hit: 7 (2d6 + 3) piercing damage.',
          attackBonus: 5,
          damage: '2d6+3',
          damageTypePt: 'perfurante',
          kind: AttackKind.WEAPON,
          rangeFt: 5,
          melee: true,
        }),
      })),
      standardActions: standard.map((k) => ({
        enabled: true,
        action: { key: `standard:${k}`, namePt: k, economy: ActionEconomy.ACTION },
      })),
    },
  } as never;
}

describe('CreatureBlock: a creature its owner commands (#874)', () => {
  function setup(
    over: Record<string, unknown>,
    opts: unknown,
    input: Record<string, unknown> = {},
  ) {
    const api = new FakeCreaturesClient();
    api.blocks.set('monster:dire-wolf', raven({ armorClass: 14 }));
    api.blocks.set('monster:raven', raven());
    TestBed.configureTestingModule({ providers: [{ provide: CreaturesClient, useValue: api }] });
    const fixture = TestBed.createComponent(CreatureBlock);
    fixture.componentRef.setInput('campaignId', 'camp');
    fixture.componentRef.setInput(
      'creature',
      combatant({
        id: 'w1',
        label: 'Lobo atroz 1',
        kind: CombatantKind.CREATURE,
        monsterKey: 'monster:dire-wolf',
        hitPointsCurrent: 37,
        hitPointsMax: 37,
        speedDft: 500,
        movementLeftDft: 500,
        speedFt: 15,
        movementLeftFt: 15,
        creatureAttack: CreatureAttack.FULL,
        ...over,
      }),
    );
    fixture.componentRef.setInput('options', opts);
    fixture.componentRef.setInput('acting', true);
    for (const [k, v] of Object.entries(input)) {
      fixture.componentRef.setInput(k, v);
    }
    fixture.detectChanges();
    return { fixture, el: fixture.nativeElement as HTMLElement };
  }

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
  const facts = {
    id: 'c',
    label: 'Canhão',
    ownerCharacterId: 'char-b',
    controlledByMe: true,
    actsOnOwnerBonus: true,
    commandRangeFt: 60,
    staysPt: 'Fica por até 1 hora.',
    speedDft: 150,
    movementLeftDft: 150,
  };
  const opts = (
    attack: { enabled: boolean; code?: DisabledReasonCode } = { enabled: true },
    textToo = false,
  ) => {
    const o = options(['monster:canhao#disparo']) as {
      options: {
        attacks: { enabled: boolean; reason?: { code: DisabledReasonCode } }[];
        standardActions: unknown[];
        featureActions?: unknown[];
      };
    };
    o.options.attacks[0].enabled = attack.enabled;
    if (attack.code) {
      o.options.attacks[0].reason = { code: attack.code };
    }
    o.options.standardActions = [
      {
        enabled: true,
        textPt: 'Quem estiver perto fica iluminado.',
        action: { key: 'x#sinal', namePt: 'Clarão de Aviso' },
      },
      { enabled: true, textPt: '', action: { key: 'standard:dash', namePt: 'Disparada' } },
    ];
    if (textToo) {
      Object.assign(o.options.standardActions[0] as object, {
        enabled: false,
        reason: { code: attack.code },
      });
    }
    o.options.featureActions = [];
    return o;
  };
  function commanded(
    over: Record<string, unknown> = {},
    input: Record<string, unknown> = {},
    bonus = false,
  ) {
    const creature = combatant({
      ...facts,
      kind: CombatantKind.CREATURE,
      monsterKey: 'monster:dire-wolf',
      creatureAttack: CreatureAttack.FULL,
      ...over,
    });
    const view = commandView(
      encounter({ combatants: [nadia(bonus), creature] }),
      creature,
      (input['locked'] as string) ?? '',
    );
    const { options: given = opts(), ...rest } = input;
    return setup({ ...facts, ...over }, given, { acting: false, command: view, ...rest });
  }
  const flatText = (el: Element | null) => (flat(el) ?? '').replace(/\u00a0/g, ' ');

  it('free: the bonus tile, the cost line, the rows on, the text action and where it stays', () => {
    const { el, fixture } = commanded();
    expect(flatText(el.querySelector('.eco'))).toContain('Bônus de Nádia Disponível');
    expect(el.querySelector('.eco app-economy-mark')).not.toBeNull();
    expect(flatText(el.querySelector('.why'))).toContain('Andar ou atacar gasta a sua ação bônus.');
    expect(el.querySelector('.atk button')!.getAttribute('aria-disabled')).not.toBe('true');
    expect(el.querySelector('.std')).toBeNull();
    const use = el.querySelector<HTMLButtonElement>('.text button')!;
    expect(flatText(el.querySelector('.text'))).toContain(
      'O app não rola esta ação: leia e resolva na mesa.',
    );
    expect(flatText(el.querySelector('.text'))).toContain('Quem estiver perto fica iluminado.');
    expect(use.getAttribute('aria-label')).toBe('Usar Clarão de Aviso: Canhão');
    expect(flatText(el.querySelector('.stays'))).toContain('Fica por até 1 hora.');
    const pressed: string[] = [];
    fixture.componentInstance.useText.subscribe((k) => pressed.push(k));
    use.click();
    expect(pressed).toEqual(['x#sinal']);
    expect(el.querySelector('.go')!.getAttribute('aria-label')).toBe('Mover o Canhão');
    expect(el.querySelector('.go')!.getAttribute('aria-disabled')).not.toBe('true');
  });

  it('commanded after its attack: a row the server turned off says the creature attacked', () => {
    const { el } = commanded(
      { commanded: true, actionUsed: true },
      {
        attacked: true,
        options: opts({ enabled: false, code: DisabledReasonCode.ACTION_USED }, true),
      },
      true,
    );
    expect(flatText(el.querySelector('.eco'))).toContain('Bônus de Nádia Gasta no Canhão');
    expect(el.querySelector('.why')).toBeNull();
    for (const row of el.querySelectorAll('.atk')) {
      expect(flatText(row.querySelector('.row__why'))).toContain('O Canhão já atacou neste turno.');
      expect(row.querySelector('button')!.getAttribute('aria-disabled')).toBe('true');
    }
    expect(el.querySelector('.go')!.getAttribute('aria-disabled')).not.toBe('true');
  });

  it('a multi-attack keeps the next row on after the first, as the server says', () => {
    const { el } = commanded({ commanded: true, actionUsed: true }, { attacked: true }, true);
    expect(el.querySelector('.atk button')!.getAttribute('aria-disabled')).not.toBe('true');
    expect(el.querySelector('.atk .row__why')).toBeNull();
  });

  it('a row off for another reason says that reason', () => {
    const { el } = commanded(
      { commanded: true, actionUsed: true },
      { options: opts({ enabled: false, code: DisabledReasonCode.NO_USES }) },
      true,
    );
    expect(flatText(el.querySelector('.atk .row__why'))).not.toContain('neste turno');
  });

  it('ties the cost line to the buttons it speaks of', () => {
    const { el } = commanded();
    const line = el.querySelector('.why')!;
    expect(line.id).not.toBe('');
    for (const b of el.querySelectorAll('.atk button, .text button, .go')) {
      expect(b.getAttribute('aria-describedby')).toBe(line.id);
    }
  });

  it('tags a creature of the table "Da mesa" beside its name, and no other', () => {
    const table = commanded({ monsterKey: 'monster:canhao@mesa' });
    expect(flatText(table.el.querySelector('.head__name'))).toContain('Da mesa');
    TestBed.resetTestingModule();
    const srd = commanded();
    expect(flatText(srd.el.querySelector('.head__name'))).not.toContain('Da mesa');
  });

  it('blocked: every control is off with the line', () => {
    const { el } = commanded({ commandBlock: DisabledReasonCode.COMMAND_OUT_OF_RANGE });
    expect(flatText(el.querySelector('.why'))).toContain(
      'Longe demais: ele obedece a até 18 m de Nádia.',
    );
    expect(el.querySelector('.go')!.getAttribute('aria-disabled')).toBe('true');
    for (const b of el.querySelectorAll('.atk button, .text button')) {
      expect(b.getAttribute('aria-disabled')).toBe('true');
    }
  });

  it("says the master's wait first", () => {
    const { el } = commanded({}, { locked: 'Esperando a reação do mestre' });
    expect(flatText(el.querySelector('.why'))).toContain('Esperando a reação do mestre');
    expect(el.querySelector('.atk button')!.getAttribute('aria-disabled')).toBe('true');
  });

  it('owed damage and the undo are said in the live region', () => {
    const undone = 'O mestre desfez o ataque do Canhão: a sua ação bônus voltou.';
    const { el } = commanded(
      {},
      { undone, pending: { id: 'p', attackKey: 'monster:canhao#disparo', attackerId: 'c' } },
    );
    const live = el.querySelector('.mr-live[role="status"]')!;
    expect(flatText(live)).toContain(undone);
    expect(flatText(live)).toContain('Role para poder encerrar o turno.');
  });
});
