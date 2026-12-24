// The "Mover" page of a commanded creature (#874): what was walked and what is left are the creature's, never "você".
import { TestBed } from '@angular/core/testing';
import { create } from '@bufbuild/protobuf';

import { GetMoveOptionsResponseSchema } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { JumpLimitsSchema } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { nadia, canhao, fight } from '../../../../core/combat/commanded-testing';
import { jumpCardText, provokeWarning } from '../../../../core/combat/move-plan';
import { flat } from '../../../../core/creatures/creatures-testing';
import { MovePage } from './move-page';

function open() {
  const walker = canhao({
    col: 8,
    row: 7,
    speedDft: 300,
    speedFt: 30,
    movementUsedDft: 100,
    movementLeftDft: 200,
    movementLeftFt: 20,
  });
  const fixture = TestBed.createComponent(MovePage);
  const ref = fixture.componentRef;
  ref.setInput('encounter', fight([nadia({ mine: true }), walker]));
  ref.setInput('moverId', 'c');
  ref.setInput('image', { url: '/images/x', width: 2000, height: 1400 });
  ref.setInput(
    'options',
    create(GetMoveOptionsResponseSchema, {
      movementLeftDft: 200,
    }),
  );
  ref.setInput(
    'jumps',
    create(JumpLimitsSchema, {
      longRunningDft: 500,
      longStandingDft: 400,
      highRunningDft: 60,
      highStandingDft: 30,
    }),
  );
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  const choose = (col: number, row: number) => {
    const surface = el.querySelector<HTMLElement>('.cm__surface')!;
    surface.getBoundingClientRect = () =>
      ({ left: 0, top: 0, width: 200, height: 140, right: 200, bottom: 140 }) as DOMRect;
    surface.dispatchEvent(
      new MouseEvent('click', { clientX: col * 10 + 5, clientY: row * 10 + 5, bubbles: true }),
    );
    fixture.detectChanges();
  };
  const jump = () => {
    el.querySelectorAll<HTMLInputElement>('input[type="radio"]')[1].click();
    fixture.detectChanges();
  };
  const height = () => {
    el.querySelectorAll<HTMLInputElement>('input[type="radio"]')[3].click();
    fixture.detectChanges();
  };
  return { choose, jump, height, text: () => flat(el) ?? '' };
}

describe('MovePage: a commanded creature', () => {
  beforeEach(() => {
    vi.stubGlobal('matchMedia', (query: string) => ({
      matches: false,
      media: query,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
    }));
  });
  afterEach(() => vi.unstubAllGlobals());

  it('says the creature walked, and what is past what it has', () => {
    const t = open();
    expect(t.text()).toContain('O Canhão já se moveu 3,0 m.');
    t.choose(15, 7);
    expect(t.text()).toContain('mais do que os 6,0 m que o Canhão tem.');
    expect(t.text()).not.toContain('Você já se moveu');
  });

  it("says the creature's run and movement for a jump", () => {
    const t = open();
    t.jump();
    expect(t.text()).toContain('O Canhão ainda não andou');
    t.choose(14, 7);
    expect(t.text()).toContain('O Canhão só tem 6,0 m de movimento.');
  });

  it('says the creature reaches, in the legend', () => {
    const t = open();
    expect(t.text()).toContain('O Canhão alcança');
    expect(t.text()).not.toContain('Você alcança');
  });

  it('says the creature rises in a high jump', () => {
    const t = open();
    t.jump();
    t.height();
    expect(t.text()).toContain('O Canhão sobe sem mudar de quadrado');
    expect(t.text()).not.toContain('Você sobe');
  });

  it("says how far the creature's jump goes, and that it is already there", () => {
    const t = open();
    t.jump();
    t.choose(18, 7);
    expect(t.text()).toContain('O salto do Canhão vai até');
    t.choose(8, 7);
    expect(t.text()).toContain('O Canhão já está aqui');
    expect(t.text()).not.toMatch(/Seu salto|Você já está/);
  });

  it('names the creature in the warnings of a jump', () => {
    expect(provokeWarning(['Goblin 1'], 'salto', 'O Canhão')).toContain('atacar o Canhão de graça');
    expect(jumpCardText(100, 50, 'Fosso', 'O Canhão')).toContain('só dispara onde o Canhão cai.');
    expect(provokeWarning(['Goblin 1'], 'salto')).toContain('atacar você de graça');
    expect(jumpCardText(100, 50, 'Fosso')).toContain('só dispara onde você cai.');
  });
});
