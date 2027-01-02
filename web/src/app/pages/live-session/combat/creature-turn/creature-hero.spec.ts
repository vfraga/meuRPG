import { TestBed } from '@angular/core/testing';

import { CombatantKind } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { mineTabs } from '../../../../core/combat/mine';
import { flat } from '../../../../core/creatures/creatures-testing';
import { expectPartWaits } from '../joint-turn/end-part-testing';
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

  it('asks the owner about the beams still to fire, in the header and in the bar', () => {
    const { el, fixture } = hero(nadia);
    fixture.componentRef.setInput('stillToMake', 'Ainda faltam 2 raios de Rajada Mística.');
    fixture.detectChanges();
    for (const root of [el, bar({ stillToMake: 'Ainda faltam 2 raios de Rajada Mística.' })]) {
      root.querySelector<HTMLButtonElement>('app-end-turn button')!.click();
      TestBed.tick();
      expect(flat(root.querySelector('[role="alertdialog"]'))).toContain(
        'Ainda faltam 2 raios de Rajada Mística. Encerrar mesmo?',
      );
    }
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

  it("says what is still to make in the question of the owner's part, in the header and in the bar", () => {
    const words = 'Ainda falta 1 raio de Rajada Mística.';
    const { el, fixture } = hero(nadia);
    fixture.componentRef.setInput('joint', ['Nanquim']);
    fixture.componentRef.setInput('stillToMake', words);
    fixture.detectChanges();
    for (const root of [el, bar({ joint: ['Nanquim'], stillToMake: words })]) {
      root.querySelector<HTMLButtonElement>('app-end-part button')!.click();
      TestBed.tick();
      expect(flat(root.querySelector('app-end-part .ask__text'))).toContain(words);
    }
  });

  it("says the owner's attack still to make in the question of the part, in the header and in the bar", () => {
    const owner = { ...nadia, actionUsed: true };
    const { el, fixture } = hero(owner);
    fixture.componentRef.setInput('joint', ['Nanquim']);
    fixture.componentRef.setInput('attacksLeft', 1);
    fixture.detectChanges();
    for (const root of [el, bar({ ownerTurn: owner, joint: ['Nanquim'], attacksLeft: 1 })]) {
      root.querySelector<HTMLButtonElement>('app-end-part button')!.click();
      TestBed.tick();
      expect(flat(root.querySelector('app-end-part .ask__text'))).toContain(
        'Ainda falta 1 ataque desta ação.',
      );
    }
  });

  it.each([
    [2, 1],
    [1, 0],
  ] as const)("the owner's part waits for the options: %i attacks, then %i", (before, after) => {
    const owner = { ...nadia, actionUsed: true };
    for (const component of [CreatureHero, CreatureBar]) {
      vi.stubGlobal('matchMedia', () => ({
        matches: true,
        addEventListener: () => undefined,
        removeEventListener: () => undefined,
      }));
      const fixture = TestBed.createComponent<CreatureHero | CreatureBar>(component);
      if (component === CreatureHero) {
        fixture.componentRef.setInput('encounter', e);
      } else {
        fixture.componentRef.setInput('tabs', mineTabs(e));
      }
      fixture.componentRef.setInput('tab', tab);
      fixture.componentRef.setInput('ownerTurn', owner);
      fixture.componentRef.setInput('joint', ['Nanquim']);
      expectPartWaits(fixture, 'settling', [before, after]);
    }
  });

  it("keeps the owner's attacks out of the question of the creatures' part", () => {
    const pack = { ...tab, command: undefined, state: 'turn' as const };
    const members = [
      { ...canhao, actionUsed: true },
      { ...canhao, id: 'c2', actionUsed: true },
    ];
    const el = bar({ tab: { ...pack, members, acting: members }, attacksLeft: 1 });
    el.querySelector<HTMLButtonElement>('app-end-part button')!.click();
    TestBed.tick();
    expect(flat(el.querySelector('app-end-part .ask__text'))).not.toContain('ataque desta ação');
  });

  it("lists nothing left of a surprised owner's part, in the header and in the bar (#2089)", () => {
    const { el, fixture } = hero(nadia);
    fixture.componentRef.setInput('joint', ['Nanquim']);
    fixture.componentRef.setInput('surprised', true);
    fixture.detectChanges();
    for (const root of [el, bar({ joint: ['Nanquim'], surprised: true })]) {
      root.querySelector<HTMLButtonElement>('app-end-part button')!.click();
      TestBed.tick();
      expect(flat(root.querySelector('app-end-part .ask__text'))).not.toContain('Ainda sobram');
    }
  });

  it('counts no surprised creature in the question of a group (#2089)', () => {
    const pack = { ...tab, command: undefined, state: 'turn' as const };
    const members = [canhao, { ...canhao, id: 'c2', label: 'Nanquim' }];
    const group = { ...pack, members, acting: members };
    const el = bar({ tab: group, surprisedIds: ['c'] });
    el.querySelector<HTMLButtonElement>('app-end-part button')!.click();
    TestBed.tick();
    expect(flat(el.querySelector('app-end-part .ask__text'))).toContain(
      'O Nanquim ainda tem ação e movimento.',
    );
  });

  it('ends the turn of a surprised creature without asking (#2089)', () => {
    const alone = { ...tab, command: undefined, state: 'turn' as const };
    const one = { ...alone, members: [canhao], acting: [canhao] };
    const el = bar({ tab: one, surprisedIds: ['c'] });
    el.querySelector<HTMLButtonElement>('app-end-turn button')!.click();
    TestBed.tick();
    expect(el.querySelector('[role="alertdialog"]')).toBeNull();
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

describe('the end of the turn of one creature with an attack left', () => {
  afterEach(() => vi.unstubAllGlobals());

  const wolf = combatant({
    id: 'w',
    label: 'Lobo',
    kind: CombatantKind.CREATURE,
    ownerCharacterId: 'char-b',
    controlledByMe: true,
    actionUsed: true,
  });
  const enc = encounter({
    round: 2,
    combatants: [nadia, wolf],
    currentCombatantId: 'w',
    turnGroupIds: ['w'],
  });
  /** The same creature's turn joint with another one's. */
  const joint = encounter({
    ...enc,
    combatants: [nadia, wolf, combatant({ id: 'x', label: 'Brisa', kind: CombatantKind.PLAYER })],
    turnGroupIds: ['w', 'x'],
  });

  function mount(
    kind: typeof CreatureHero | typeof CreatureBar,
    left: number,
    settling = false,
    at = enc,
  ) {
    const tabOfIt = mineTabs(at).find((t) => t.id === 'w')!;
    vi.stubGlobal('matchMedia', () => ({
      matches: kind === CreatureHero,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
    }));
    const fixture = TestBed.createComponent<CreatureHero | CreatureBar>(kind);
    if (kind === CreatureHero) {
      fixture.componentRef.setInput('encounter', at);
    } else {
      fixture.componentRef.setInput('tabs', mineTabs(at));
    }
    fixture.componentRef.setInput('tab', tabOfIt);
    fixture.componentRef.setInput('creatureAttacksLeft', left);
    fixture.componentRef.setInput('creatureSettling', settling);
    let ended = 0;
    fixture.componentInstance.endPart.subscribe(() => ended++);
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const press = () => {
      Array.from(el.querySelectorAll('button'))
        .find((b) => /Encerrar a vez/.test(flat(b) ?? ''))!
        .click();
      fixture.detectChanges();
    };
    return { fixture, el, press, ended: () => ended };
  }

  it.each([CreatureHero, CreatureBar])('asks, naming it (%o)', (kind) => {
    const m = mount(kind, 1);
    m.press();
    expect(flat(m.el.querySelector('.ask__text'))).toBe(
      'Ainda tem 1 ataque desta ação. Encerrar mesmo?',
    );
    expect(m.ended()).toBe(0);
  });

  it.each([CreatureHero, CreatureBar])('asks in a joint turn too (%o)', (kind) => {
    const m = mount(kind, 1, false, joint);
    m.press();
    expect(flat(m.el.querySelector('.ask__text'))).toBe(
      'Ainda tem 1 ataque desta ação. Encerrar mesmo?',
    );
    expect(m.ended()).toBe(0);
  });

  it.each([CreatureHero, CreatureBar])('ends at once with none left (%o)', (kind) => {
    const m = mount(kind, 0);
    m.press();
    expect(m.ended()).toBe(1);
  });

  it.each([CreatureHero, CreatureBar])('waits while its options are read (%o)', (kind) => {
    const m = mount(kind, 0, true);
    m.press();
    expect(m.ended()).toBe(0);
    m.fixture.componentRef.setInput('creatureSettling', false);
    m.fixture.detectChanges();
    expect(m.ended()).toBe(1);
  });
});
