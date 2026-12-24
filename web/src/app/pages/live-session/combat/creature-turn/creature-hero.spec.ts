import { TestBed } from '@angular/core/testing';

import { CombatantKind } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { mineTabs } from '../../../../core/combat/mine';
import { flat } from '../../../../core/creatures/creatures-testing';
import { CreatureBar } from './creature-bar';
import { CreatureHero } from './creature-hero';

const nadia = combatant({
  id: 'b',
  label: 'Nádia',
  kind: CombatantKind.PLAYER,
  characterId: 'char-b',
  mine: true,
  controlledByMe: true,
});
const canhao = combatant({
  id: 'c',
  label: 'Canhão',
  kind: CombatantKind.CREATURE,
  ownerCharacterId: 'char-b',
  controlledByMe: true,
  actsOnOwnerBonus: true,
});
const e = encounter({
  name: 'Torre de Vidro',
  round: 2,
  combatants: [nadia, canhao, combatant({ id: 'g', label: 'Goblin 1' })],
  currentCombatantId: 'b',
  turnGroupIds: ['b'],
});
const tab = mineTabs(e).find((t) => t.id === 'c')!;

describe('the header and the bar of a commanded creature (#874)', () => {
  afterEach(() => vi.unstubAllGlobals());

  function hero(owner: typeof nadia | null, wide = true) {
    vi.stubGlobal('matchMedia', () => ({
      matches: wide,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
    }));
    const fixture = TestBed.createComponent(CreatureHero);
    fixture.componentRef.setInput('encounter', e);
    fixture.componentRef.setInput('tab', tab);
    fixture.componentRef.setInput('ownerTurn', owner);
    fixture.detectChanges();
    return { fixture, el: fixture.nativeElement as HTMLElement };
  }

  it("has the title, the accent on the owner's turn and the owner's Encerrar turno", () => {
    const { el, fixture } = hero(nadia);
    expect(flat(el.querySelector('[role=status][aria-live=polite] h2'))).toBe(
      'O Canhão age com a sua ação bônus',
    );
    expect(el.querySelector('.hero')!.classList).toContain('hero--turn');
    expect(flat(el)).toContain('Rodada 2 · Torre de Vidro · depois de você: Goblin 1');
    let ended = 0;
    fixture.componentInstance.endOwnTurn.subscribe(() => ended++);
    const button = Array.from(el.querySelectorAll('button')).find(
      (b) => flat(b) === 'flag Encerrar turno' || flat(b) === 'Encerrar turno',
    )!;
    button.click();
    fixture.detectChanges();
    Array.from(el.querySelectorAll('button'))
      .find((b) => /Encerrar/.test(flat(b) ?? '') && b !== button)
      ?.click();
    expect(ended).toBe(1);
  });

  it('keeps the title off the turn, with no frame and no button', () => {
    const { el } = hero(null);
    expect(flat(el.querySelector('h2'))).toBe('O Canhão age com a sua ação bônus');
    expect(el.querySelector('.hero')!.classList).not.toContain('hero--turn');
    expect(el.querySelector('button')).toBeNull();
  });

  function bar(inputs: Record<string, unknown>) {
    const fixture = TestBed.createComponent(CreatureBar);
    fixture.componentRef.setInput('tabs', mineTabs(e));
    fixture.componentRef.setInput('tab', tab);
    for (const [k, v] of Object.entries({ ownerTurn: nadia, ...inputs })) {
      fixture.componentRef.setInput(k, v);
    }
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  }

  it('fills the desktop button, as the board draws it', () => {
    const { el } = hero(nadia);
    expect(el.querySelector('app-end-turn button')!.classList).toContain('end--filled');
  });

  it('says "Passar o turno" to a surprised owner, in the header and in the bar', () => {
    const { el, fixture } = hero(nadia);
    fixture.componentRef.setInput('surprised', true);
    fixture.detectChanges();
    expect(flat(el.querySelector('app-end-turn'))).toContain('Passar o turno');
    expect(flat(bar({ surprised: true }).querySelector('app-end-turn'))).toContain(
      'Passar o turno',
    );
  });

  it('in a joint turn with another player only ends the part, asking first', () => {
    const { el, fixture } = hero(nadia);
    fixture.componentRef.setInput('joint', ['Nanquim']);
    fixture.detectChanges();
    for (const root of [el, bar({ joint: ['Nanquim'] })]) {
      expect(root.querySelector('app-end-turn')).toBeNull();
      expect(flat(root.querySelector('app-end-part'))).toContain('Encerrar a minha parte');
    }
    let ended = 0;
    fixture.componentInstance.endOwnTurn.subscribe(() => ended++);
    el.querySelector<HTMLButtonElement>('app-end-part button')!.click();
    fixture.detectChanges();
    expect(ended).toBe(0);
  });

  it('takes the focus to the title when it appears, as the button that opened the tab is gone', async () => {
    const { el } = hero(null);
    document.body.appendChild(el);
    await Promise.resolve();
    expect(document.activeElement).toBe(el.querySelector('h2'));
    el.remove();
  });

  it("the phone's bar has the tabs and the owner's Encerrar turno", () => {
    const fixture = TestBed.createComponent(CreatureBar);
    fixture.componentRef.setInput('tabs', mineTabs(e));
    fixture.componentRef.setInput('tab', tab);
    fixture.componentRef.setInput('ownerTurn', nadia);
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    expect(el.querySelector('app-mine-tabs')).not.toBeNull();
    expect(flat(el.querySelector('app-end-turn'))).toContain('Encerrar turno');
    fixture.componentRef.setInput('ownerTurn', null);
    fixture.detectChanges();
    expect(el.querySelector('app-end-turn')).toBeNull();
  });
});
