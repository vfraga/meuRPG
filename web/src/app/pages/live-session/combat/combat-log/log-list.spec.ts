import { TestBed } from '@angular/core/testing';
import { create } from '@bufbuild/protobuf';

import {
  AttackOutcome,
  CombatLogEntrySchema,
  CombatLogKind,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { RollMode } from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import { logGroups } from '../../../../core/combat/combat-log';
import { LogList } from './log-list';
import { MasterRule } from '../../../../../gen/meurpg/play/v1/rule_warning_pb';
import type { LogContext } from '../../../../core/combat/combat-log';

describe('LogList: the d20 pair and the notes of a line', () => {
  it('draws both faces with the counted one in words, and the mode under the line', () => {
    const attack = create(CombatLogEntrySchema, {
      id: 'a',
      kind: CombatLogKind.ATTACK,
      actorLabel: 'Toren',
      targetLabel: 'Goblin',
      outcome: AttackOutcome.HIT,
      attackRoll: { diceCount: 2, diceSides: 20, faces: [4, 17], total: 22, countedIndex: 1 },
      modeChange: {
        suggestedMode: RollMode.NORMAL,
        mode: RollMode.ADVANTAGE,
        reason: 'ataque descuidado',
      },
    });
    const fixture = TestBed.createComponent(LogList);
    fixture.componentRef.setInput(
      'groups',
      logGroups([{ round: 1, entries: [attack] }] as never, 1, '', {
        master: true,
        players: new Set(),
      }),
    );
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const dice = Array.from(el.querySelectorAll('.die'), (d) =>
      d.textContent?.replace(/\s+/g, ' ').trim(),
    );
    expect(dice).toEqual(['4 não conta', '17 conta']);
    expect(el.querySelector('.die--counts')?.textContent).toContain('17');
    expect(el.querySelector('.line__notes')?.textContent).toContain(
      'Vantagem (sugerido: Normal) — ataque descuidado',
    );
  });

  it('draws a line with a single d20 without a pair', () => {
    const attack = create(CombatLogEntrySchema, {
      id: 'a',
      kind: CombatLogKind.ATTACK,
      actorLabel: 'Toren',
      targetLabel: 'Goblin',
      outcome: AttackOutcome.MISS,
      attackRoll: { diceCount: 1, diceSides: 20, faces: [3], total: 6 },
    });
    const fixture = TestBed.createComponent(LogList);
    fixture.componentRef.setInput(
      'groups',
      logGroups([{ round: 1, entries: [attack] }] as never, 1, '', {
        master: false,
        players: new Set(),
      }),
    );
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    expect(el.querySelector('.die')).toBeNull();
    expect(el.querySelector('.line__notes')).toBeNull();
  });
});

describe('LogList: the rules the master went past (mw-06)', () => {
  const owners = new Map([
    ['brisa', 'Brisa'],
    ['wight', ''],
  ]);
  const master: LogContext = { master: true, players: new Set(['Brisa']), owners };
  const player: LogContext = { master: false, players: new Set(['Brisa']), owners };

  const attack = (actorId: string, rulesPassed: MasterRule[]) =>
    create(CombatLogEntrySchema, {
      id: actorId,
      kind: CombatLogKind.ATTACK,
      actorId,
      actorLabel: actorId === 'brisa' ? 'Brisa' : 'Wight',
      targetLabel: 'Toren',
      outcome: AttackOutcome.MISS,
      rulesPassed,
    });

  function draw(entry: ReturnType<typeof attack>, ctx: LogContext) {
    const fixture = TestBed.createComponent(LogList);
    fixture.componentRef.setInput(
      'groups',
      logGroups([{ round: 1, entries: [entry] }] as never, 1, '', ctx),
    );
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const line = el.querySelector('app-rules-past-line');
    const words = line?.querySelector('.past__text')?.cloneNode(true) as HTMLElement | undefined;
    words?.querySelectorAll('mat-icon').forEach((i) => i.remove());
    return {
      el,
      text: words?.textContent?.replace(/\s+/g, ' ').trim(),
      icons: Array.from(line?.querySelectorAll('mat-icon') ?? [], (i) => i.textContent?.trim()),
    };
  }

  it("tells the master alone of an NPC's call", () => {
    const { text, icons } = draw(attack('wight', [MasterRule.REACH]), master);
    expect(text).toBe('O mestre seguiu mesmo assim: fora do alcance Só você vê');
    expect(icons).toEqual(['gavel', 'visibility_off']);
  });

  it("names the character whose player also reads it, on the master's screen", () => {
    const { text, icons } = draw(attack('brisa', [MasterRule.SPELL_RANGE]), master);
    expect(text).toBe(
      'O mestre seguiu mesmo assim: fora do alcance da magia Você e o dono de Brisa veem',
    );
    expect(icons).toEqual(['gavel', 'visibility']);
  });

  it("tells the owner who else reads it, on the owner's screen", () => {
    const { text } = draw(attack('brisa', [MasterRule.SPELL_RANGE]), player);
    expect(text).toBe(
      'O mestre seguiu mesmo assim: fora do alcance da magia Só você e o mestre veem',
    );
  });

  it('joins three rules, each in lower case', () => {
    const rules = [MasterRule.REACH, MasterRule.TOTAL_COVER, MasterRule.ATTACKS_USED];
    expect(draw(attack('wight', rules), master).text).toBe(
      'O mestre seguiu mesmo assim: fora do alcance; o alvo está atrás de cobertura total; ' +
        'os ataques da ação Atacar já foram feitos Só você vê',
    );
  });

  it('says no audience when the combatant is not in the combat any more', () => {
    expect(draw(attack('gone', [MasterRule.REACH]), master).text).toBe(
      'O mestre seguiu mesmo assim: fora do alcance',
    );
  });

  it('draws nothing under a line with no rules, as another player reads it', () => {
    const { el } = draw(attack('brisa', []), player);
    expect(el.querySelector('app-rules-past-line')).toBeNull();
    expect(el.textContent).not.toContain('mesmo assim');
  });

  it("reads the reactor, not the mover, as the breaker of the master's offer", () => {
    const offer = create(CombatLogEntrySchema, {
      id: 'o',
      kind: CombatLogKind.OPPORTUNITY_OFFERED,
      actorId: 'brisa',
      actorLabel: 'Brisa',
      targetId: 'wight',
      targetLabel: 'Wight',
      rulesPassed: [MasterRule.REACTION_USED],
    });
    expect(draw(offer, master).text).toBe(
      'O mestre seguiu mesmo assim: a reação já foi usada Só você vê',
    );
  });

  it("says a feature's rule once, and keeps the old ending with no rules", () => {
    const use = (rulesPassed: MasterRule[]) =>
      create(CombatLogEntrySchema, {
        id: 'f',
        kind: CombatLogKind.FEATURE_USED,
        actorId: 'wight',
        actorLabel: 'Wight',
        featureUsed: { namePt: 'Fúria', overridden: true },
        rulesPassed,
      });
    const old = draw(use([]), master);
    expect(old.el.textContent).toContain('o mestre usou mesmo assim');
    expect(old.text).toBeUndefined();
    const now = draw(use([MasterRule.BONUS_ACTION_USED]), master);
    expect(now.el.textContent).not.toContain('usou mesmo assim');
    expect(now.text).toContain('a ação bônus deste turno já foi usada');
  });

  it("names no owner on a line the players do not get, except a reaction's", () => {
    const hidden = (kind: CombatLogKind) =>
      create(CombatLogEntrySchema, {
        id: 'h',
        kind,
        actorId: 'brisa',
        actorLabel: 'Brisa',
        hidden: true,
        reactionTextPt: 'Brisa usou a reação.',
        rulesPassed: [MasterRule.REACTION_USED],
      });
    expect(draw(hidden(CombatLogKind.ATTACK), master).text).toBe(
      'O mestre seguiu mesmo assim: a reação já foi usada Só você vê',
    );
    expect(draw(hidden(CombatLogKind.REACTION_WINDOW), master).text).toBe(
      'O mestre seguiu mesmo assim: a reação já foi usada Você e o dono de Brisa veem',
    );
  });
});
