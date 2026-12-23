import { create } from '@bufbuild/protobuf';
import { TestBed } from '@angular/core/testing';

import {
  ReadiedActionSchema,
  ReadiedKind,
  SpellTargetsSchema,
  TargetInReachSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { TurnOptionsSchema } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { ReadiedAimList } from './readied-aim';

describe('ReadiedAimList: past the number of the slot', () => {
  it('says it once, with one live status', async () => {
    const res = {
      options: create(TurnOptionsSchema, {}),
      attackTargets: [],
      spellTargets: [
        create(SpellTargetsSchema, {
          spellKey: 'spell:bane',
          maxTargets: 3,
          targets: ['a', 'b', 'c', 'd'].map((id) =>
            create(TargetInReachSchema, { combatantId: id, label: id }),
          ),
        }),
      ],
    };
    TestBed.configureTestingModule({
      providers: [{ provide: CombatClient, useValue: { moves: { turnOptions: async () => res } } }],
    });
    const fixture = TestBed.createComponent(ReadiedAimList);
    fixture.componentRef.setInput('campaignId', 'c');
    fixture.componentRef.setInput('encounterId', 'e');
    fixture.componentRef.setInput(
      'readied',
      create(ReadiedActionSchema, { kind: ReadiedKind.SPELL, actionKey: 'spell:bane' }),
    );
    fixture.componentRef.setInput('encounter', null);
    fixture.componentRef.setInput('reactorId', 'r');
    fixture.componentRef.setInput('master', true);
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.componentInstance.release.set({ chosen: ['a', 'b', 'c', 'd'], dealt: new Map() });
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    expect(el.textContent?.match(/Alvos demais/g)).toHaveLength(1);
    expect(el.querySelectorAll('[role="status"]')).toHaveLength(1);
  });
});
