import { create } from '@bufbuild/protobuf';
import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { vi } from 'vitest';

import { CuttingWordsAsk } from '../../../../../gen/meurpg/characters/v1/characters_pb';
import {
  CombatantCuttingWordsSchema,
  CombatantSchema,
  CombatantState,
  type Combatant,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { CuttingWordsClient } from '../../../../core/characters/cutting-words';
import { CombatReread } from '../../../../core/combat/combat-reread';
import { CuttingWordsRow } from './cutting-words-row';

function bard(ask: CuttingWordsAsk): Combatant {
  return create(CombatantSchema, {
    id: 'b1',
    label: 'Brisa',
    characterId: 'ch1',
    mine: true,
    state: CombatantState.UNHURT,
    cuttingWords: create(CombatantCuttingWordsSchema, { ask, allies: false, usesLeft: 3 }),
  });
}

@Component({
  selector: 'app-host',
  imports: [CuttingWordsRow],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `<app-cutting-words-row [own]="own()" campaignId="camp" />`,
})
class Host {
  readonly own = signal(bard(CuttingWordsAsk.ONLY_ATTACKS));
}

describe('CuttingWordsRow fed by a host input', () => {
  let fixture: ComponentFixture<Host>;
  let el: HTMLElement;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        { provide: CuttingWordsClient, useValue: { set: vi.fn().mockResolvedValue(undefined) } },
      ],
    });
    fixture = TestBed.createComponent(Host);
    el = fixture.nativeElement;
    fixture.detectChanges();
  });

  afterEach(() => {
    document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    document.querySelectorAll('.cdk-overlay-container').forEach((o) => (o.innerHTML = ''));
  });

  it("shows the master's value and says it when the read lands while the change detection runs before the control's last step", async () => {
    // The read after the calls is applied and the view is checked before the control has taken its last step: the row's effect
    // runs while the control is still busy and must run again when it is not (`settled`).
    TestBed.inject(CombatReread).plug(() => {
      fixture.componentInstance.own.set(bard(CuttingWordsAsk.NEVER));
      fixture.detectChanges();
      return Promise.resolve(true);
    });
    el.querySelector<HTMLButtonElement>('button.row__gear')!.click();
    fixture.detectChanges();
    document.querySelectorAll<HTMLInputElement>('[role="radiogroup"] input')[0].click();
    await fixture.whenStable();
    fixture.detectChanges();
    expect(el.querySelector('[data-testid="row-sentence"] > span')!.textContent!.trim()).toBe(
      'Não pergunta',
    );
    expect(el.querySelector('[role="status"]')!.textContent).toContain('O mestre mudou');
  });
});
