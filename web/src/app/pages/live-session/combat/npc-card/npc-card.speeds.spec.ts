import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { create } from '@bufbuild/protobuf';

import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import type { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { CreaturesClient } from '../../../../core/creatures/creatures-client';
import { CreatureSchema } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { settle } from '../../../../../test-settle';
import { NpcCard } from './npc-card';

/** The card of an NPC that walks 9 m; `over` adds to it, `hover` is the stat block's. */
async function movement(over: object, hover = false): Promise<string> {
  TestBed.resetTestingModule();
  const statBlock = vi.fn(async () => create(CreatureSchema, { hover }));
  TestBed.configureTestingModule({
    providers: [
      provideRouter([]),
      { provide: CombatClient, useValue: fakeCombatClient({}) },
      { provide: CreaturesClient, useValue: { statBlock } },
    ],
  });
  const fixture = TestBed.createComponent(NpcCard);
  const npc = combatant({ id: 'npc', label: 'Bicho', speedFt: 30, speedDft: 300, ...over });
  fixture.componentRef.setInput('campaignId', 'c');
  fixture.componentRef.setInput('encounter', encounter({ combatants: [npc] }));
  fixture.componentRef.setInput('subject', npc);
  fixture.componentRef.setInput('state', { apply: vi.fn() } as unknown as CombatState);
  await settle(fixture);
  const stats = [...(fixture.nativeElement as HTMLElement).querySelectorAll('.stat')];
  const stat = stats.find((s) => s.textContent?.includes('Deslocamento'));
  const value = stat?.querySelector('.stat__val')?.textContent ?? '';
  return value.replace(/\s+/g, ' ').trim();
}

describe("NpcCard: the creature's other speeds (#1046)", () => {
  // The server's speed on the floor is the better of walking and flying.
  const flying = { speedFlyFt: 60, speedBurrowFt: 20, speedDft: 600 };
  const key = { bestiaryCreatureKey: 'monster:will-o-wisp' };

  it('lists flying, with "(paira)" for a stat block that hovers, and burrowing after the walk', async () => {
    expect(await movement({ ...flying, ...key }, true)).toMatch(
      /^9(,0)? m · 6 quadrados, voo 18(,0)? m \(paira\), escava 6(,0)? m$/,
    );
  });

  it('says no "(paira)" for a flier that does not hover', async () => {
    expect(await movement({ ...flying, ...key })).toMatch(
      /^9(,0)? m · 6 quadrados, voo 18(,0)? m, escava 6(,0)? m$/,
    );
  });

  it('says no "(paira)" without a stat block', async () => {
    expect(await movement(flying, true)).toMatch(
      /^9(,0)? m · 6 quadrados, voo 18(,0)? m, escava 6(,0)? m$/,
    );
  });

  it('reads as before for an NPC that only walks', async () => {
    expect(await movement(key)).toBe('9,0 m · 6 quadrados');
  });

  // The server sends what exhaustion and a Dash leave of each speed, in tenths of a foot; the sheet's numbers stay.
  const griffon = { speedFt: 30, speedFlyFt: 80 };

  it('halves every speed of a griffon at two levels of exhaustion', async () => {
    const over = { ...griffon, speedDft: 400, speedsNow: { walkDft: 150, flyDft: 400 } };
    expect(await movement(over)).toMatch(/^4,5 m · 3 quadrados, voo 12(,0)? m$/);
  });

  it('doubles every speed of a griffon that took Dash', async () => {
    const over = {
      ...griffon,
      dashed: true,
      speedDft: 1600,
      speedsNow: { walkDft: 600, flyDft: 1600 },
    };
    expect(await movement(over)).toMatch(/^18(,0)? m · 12 quadrados, voo 48(,0)? m$/);
  });
});
