import { TestBed } from '@angular/core/testing';
import { create } from '@bufbuild/protobuf';

import {
  GetTurnOptionsResponseSchema,
  ReadiedActionSchema,
  ReadiedKind,
  TargetInReachSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { encounter } from '../../../../core/combat/combat-testing';
import { settle } from '../../../../../test-settle';
import { ReadiedAimList } from './readied-aim';

const text = (n: Element | null | undefined) => (n?.textContent ?? '').replace(/\s+/g, ' ').trim();
const near = create(TargetInReachSchema, { combatantId: 'g1', label: 'Goblin 1' });
const far = create(TargetInReachSchema, { combatantId: 'g2', label: 'Goblin 2', tooFar: true });

async function mount(targets: (typeof near)[], master: boolean) {
  const turnOptions = vi.fn().mockResolvedValue(
    create(GetTurnOptionsResponseSchema, {
      attackTargets: [{ attackKey: 'attack:bow', targets }],
    }),
  );
  TestBed.configureTestingModule({
    providers: [{ provide: CombatClient, useValue: fakeCombatClient({ turnOptions }) }],
  });
  const fixture = TestBed.createComponent(ReadiedAimList);
  const readied = create(ReadiedActionSchema, {
    kind: ReadiedKind.ATTACK,
    actionKey: 'attack:bow',
  });
  for (const [name, value] of Object.entries({
    campaignId: 'c',
    encounterId: 'enc',
    readied,
    encounter: encounter(),
    reactorId: 'me',
    master,
  })) {
    fixture.componentRef.setInput(name, value);
  }
  await settle(fixture);
  const el = fixture.nativeElement as HTMLElement;
  const input = (label: string) =>
    Array.from(el.querySelectorAll('label'))
      .find((l) => text(l).includes(label))!
      .querySelector('input')!;
  const described = (n: Element) =>
    el.querySelector(`[id="${n.getAttribute('aria-describedby')}"]`);
  const gavels = () =>
    Array.from(el.querySelectorAll('mat-icon')).filter((i) => text(i) === 'gavel');
  return { el, input, described, gavels };
}

describe('ReadiedAimList: the targets of a readied attack', () => {
  it('keeps a target out of reach pickable for the master, with the gavel and the sentence', async () => {
    const { el, input, described } = await mount([near, far], true);
    const marked = input('Goblin 2');
    expect(marked.disabled).toBe(false);
    expect(text(described(marked))).toContain('gavelFora de alcance: até');
    expect(text(described(el.querySelector('fieldset')!))).toContain('Fora da regra:');
  });

  it('draws no gavel and no sentence for the master in legal play', async () => {
    const { el, input, gavels } = await mount([near], true);
    expect(input('Goblin 1').disabled).toBe(false);
    expect(gavels()).toEqual([]);
    expect(text(el)).not.toContain('Fora da regra');
  });

  it("leaves a player's target out of reach off, with today's words", async () => {
    const { el, input, gavels } = await mount([near, far], false);
    expect(input('Goblin 2').disabled).toBe(true);
    expect(text(el)).toContain('blockFora de alcance: até');
    expect(gavels()).toEqual([]);
    expect(text(el)).not.toContain('Fora da regra');
  });
});
