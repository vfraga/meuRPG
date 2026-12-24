import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { vi } from 'vitest';

import { Nudger } from '../../../core/combat/nudger';

import { VitalsVm } from '../../../core/play/live-session.types';
import { SessionXp } from '../session-xp/session-xp';
import { pensantusVitals } from '../../../core/play/live-testing';
import { PartyPanel } from './party-panel';

@Component({
  selector: 'app-session-xp',
  template: '',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
class SessionXpStub {
  readonly campaignId = input('');
  readonly campaignName = input('');
}

describe('PartyPanel: a druid in Wild Shape (MR-037)', () => {
  const wolf = (current: number) => ({
    beastKey: 'monster:wolf',
    beastNamePt: 'Lobo',
    hitPointsCurrent: current,
    hitPointsMax: 11,
  });
  const flat = (n: Element | null | undefined) => n?.textContent?.replace(/\s+/g, ' ').trim();

  function render(party: readonly VitalsVm[]) {
    // The XP button reads the campaign's experience; the party rows do not need it.
    TestBed.configureTestingModule({}).overrideComponent(PartyPanel, {
      remove: { imports: [SessionXp] },
      add: { imports: [SessionXpStub] },
    });
    const fixture = TestBed.createComponent(PartyPanel);
    fixture.componentRef.setInput('campaignId', 'camp');
    fixture.componentRef.setInput('party', party);
    fixture.detectChanges();
    return fixture;
  }

  it("shows the beast and its pool beside the druid's own, updates when the beast takes damage, and drops it when the form ends", () => {
    const fixture = render([pensantusVitals({ wildShape: wolf(11) })]);
    const el = fixture.nativeElement as HTMLElement;
    expect(flat(el.querySelector('.js-beast'))).toBe('Lobo 11 de 11 PV');

    fixture.componentRef.setInput('party', [pensantusVitals({ wildShape: wolf(8) })]);
    fixture.detectChanges();
    expect(flat(el.querySelector('.js-beast'))).toBe('Lobo 8 de 11 PV');

    fixture.componentRef.setInput('party', [pensantusVitals({ wildShape: null })]);
    fixture.detectChanges();
    expect(el.querySelector('.js-beast')).toBeNull();
  });

  it('shows no beast for a character in its own shape, or when the read carries no form', () => {
    const el = render([pensantusVitals(), pensantusVitals({ characterId: 'b' })])
      .nativeElement as HTMLElement;
    expect(el.querySelectorAll('.member').length).toBe(2);
    expect(el.querySelector('.js-beast')).toBeNull();
  });
});

describe('PartyPanel under Ajuda (PM-03a)', () => {
  const flat = (n: Element | null | undefined) => n?.textContent?.replace(/\s+/g, ' ').trim();

  it('says "+5 Ajuda" by the maximum the master reads, and nothing without it', () => {
    TestBed.configureTestingModule({}).overrideComponent(PartyPanel, {
      remove: { imports: [SessionXp] },
      add: { imports: [SessionXpStub] },
    });
    const fixture = TestBed.createComponent(PartyPanel);
    fixture.componentRef.setInput('campaignId', 'camp');
    fixture.componentRef.setInput('party', [
      pensantusVitals({ hitPointsCurrent: 31, hitPointsMax: 43, hitPointsMaxBonus: 5 }),
    ]);
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    expect(flat(el.querySelector('.js-aid'))).toBe('+5 Ajuda');
    fixture.componentRef.setInput('party', [pensantusVitals()]);
    fixture.detectChanges();
    expect(el.querySelector('.js-aid')).toBeNull();
  });
});

describe('PartyPanel: Chamar a atenção', () => {
  it("has the master call each character by name from the row's menu, and calls with that character", async () => {
    TestBed.configureTestingModule({}).overrideComponent(PartyPanel, {
      remove: { imports: [SessionXp] },
      add: { imports: [SessionXpStub] },
    });
    const call = vi.spyOn(TestBed.inject(Nudger), 'call').mockResolvedValue(undefined);
    const fixture = TestBed.createComponent(PartyPanel);
    fixture.componentRef.setInput('campaignId', 'camp');
    fixture.componentRef.setInput('party', [
      pensantusVitals(),
      pensantusVitals({ characterId: 'b', name: 'Brisa' }),
    ]);
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const menus = el.querySelectorAll<HTMLButtonElement>('.member__more');
    expect([...menus].map((b) => b.getAttribute('aria-label'))).toEqual([
      'Mais ações de Pensantus',
      'Mais ações de Brisa',
    ]);
    menus[1].click();
    fixture.detectChanges();
    await fixture.whenStable();
    const item = document.querySelector<HTMLButtonElement>('.js-nudge')!;
    expect(item.getAttribute('aria-label')).toBe('Chamar a atenção de Brisa');
    item.click();
    expect(call).toHaveBeenCalledWith('camp', 'b');
  });
});

describe('PartyPanel: the "No escuro" badge (B3)', () => {
  const flat = (n: Element | null | undefined) => n?.textContent?.replace(/\s+/g, ' ').trim();

  function render(dark: ReadonlySet<string> | undefined) {
    TestBed.configureTestingModule({}).overrideComponent(PartyPanel, {
      remove: { imports: [SessionXp] },
      add: { imports: [SessionXpStub] },
    });
    const fixture = TestBed.createComponent(PartyPanel);
    fixture.componentRef.setInput('campaignId', 'camp');
    fixture.componentRef.setInput('party', [
      pensantusVitals(),
      pensantusVitals({ characterId: 'b', name: 'Brisa' }),
    ]);
    if (dark) {
      fixture.componentRef.setInput('dark', dark);
    }
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  }

  it('puts the amber badge with the moon beside the name of the one in the dark, and only there', () => {
    const el = render(new Set(['b']));
    const rows = el.querySelectorAll('.member');
    expect(rows[0].querySelector('.js-dark')).toBeNull();
    const badge = rows[1].querySelector('.js-dark');
    expect(flat(badge)).toContain('No escuro');
    expect(badge?.querySelector('mat-icon')?.textContent?.trim()).toBe('dark_mode');
    expect(rows[1].querySelector('.member__who .js-dark')).not.toBeNull();
  });

  it('has no badge when nobody is in the dark', () => {
    expect(render(new Set()).querySelector('.js-dark')).toBeNull();
  });

  it('has no badge when the page gives no list (a player never has one)', () => {
    expect(render(undefined).querySelector('.js-dark')).toBeNull();
  });
});

describe('PartyPanel: a floor on the armor class (Pele de Árvore)', () => {
  function tag(over: Parameters<typeof pensantusVitals>[0]) {
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({}).overrideComponent(PartyPanel, {
      remove: { imports: [SessionXp] },
      add: { imports: [SessionXpStub] },
    });
    const fixture = TestBed.createComponent(PartyPanel);
    fixture.componentRef.setInput('campaignId', 'camp');
    fixture.componentRef.setInput('party', [pensantusVitals(over)]);
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    return el.querySelector('.js-armor-base')?.textContent?.trim();
  }

  it('says the floor, or the base an effect gives when that is higher', () => {
    expect(tag({ armorClassMin: 16 })).toBe('CA mínima 16 (efeito)');
    expect(tag({ armorClassMin: 16, armorClassBase: 15 })).toBe('CA mínima 16 (efeito)');
    expect(tag({ armorClassMin: 16, armorClassBase: 17 })).toBe('CA 17 (efeito)');
  });
});
