import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';

import type { RayDie } from '../../core/combat/combat-client-types';
import type { RayDiceAsk } from '../../core/combat/ray-dice';

import { RayRoll, type RayDice, type RayRow } from './ray-roll';

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();

const ray = (id: string, number: number, targetName: string): RayRow => ({
  id,
  number,
  targetName,
  token: { initial: targetName[0], npc: true, creature: false },
});

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [RayRoll],
  template: `
    <app-ray-roll
      [rays]="rays()"
      [modifier]="modifier()"
      [dice]="dice()"
      spellName="Raio Ardente"
      confirmLabel="Confirmar os 2 raios"
      [blocked]="blocked()"
      [asked]="asked()"
      (confirmed)="sent.push($event)"
    >
      <button rayBack type="button">Voltar</button>
    </app-ray-roll>
  `,
})
class Host {
  readonly rays = signal<RayRow[]>([ray('a#0', 1, 'Goblin'), ray('b#0', 2, 'Esqueleto')]);
  readonly modifier = signal(-1);
  readonly dice = signal<RayDice>('one');
  readonly blocked = signal('');
  readonly asked = signal<RayDiceAsk | null>(null);
  readonly sent: RayDie[] = [];
}

describe('RayRoll', () => {
  async function setup() {
    const fixture = TestBed.createComponent(Host);
    const el = fixture.nativeElement as HTMLElement;
    const settle = async () => {
      fixture.detectChanges();
      await fixture.whenStable();
      fixture.detectChanges();
    };
    await settle();
    const fields = () => [...el.querySelectorAll<HTMLInputElement>('input')];
    const type = async (i: number, value: string) => {
      fields()[i].value = value;
      fields()[i].dispatchEvent(new Event('input'));
      await settle();
    };
    const button = () =>
      [...el.querySelectorAll('button')].find((b) => plain(b.textContent).startsWith('Confirmar'))!;
    const rows = () => [...el.querySelectorAll('li')].map((r) => plain(r.textContent));
    return { host: fixture.componentInstance, el, settle, fields, type, button, rows };
  }

  it('shows each ray with its total under it, a negative bonus subtracted, and no total of the cast', async () => {
    const s = await setup();
    expect(plain(s.el.textContent)).toContain('Role 2d20 para Raio Ardente (−1)');
    expect(s.fields()[1].getAttribute('aria-label')).toBe('d20 do raio 2, Esqueleto');
    await s.type(0, '15');
    expect(s.rows()[0]).toContain('15 − 1 = 14');
    expect(s.rows()[1]).toContain('1 a 20');
  });

  it('puts the projected button beside the confirm', async () => {
    const s = await setup();
    const row = s.button().parentElement!;
    expect([...row.querySelectorAll('button')].map((b) => plain(b.textContent))).toEqual([
      'Voltar',
      'Confirmar os 2 raios',
    ]);
  });

  it('sends the pair of each ray and says which counts', async () => {
    const s = await setup();
    s.host.dice.set('lower');
    await s.settle();
    for (const [i, v] of ['17', '8', '2', '19'].entries()) {
      await s.type(i, v);
    }
    expect(s.rows()[0]).toContain('Conta o menor: 8 − 1 = 7');
    s.button().click();
    expect(s.host.sent).toEqual([
      {
        rays: [
          [17, 8],
          [2, 19],
        ],
      },
    ]);
  });

  it('drops the fields of a ray that leaves, so it comes back empty, and keeps the others', async () => {
    const s = await setup();
    await s.type(0, '15');
    await s.type(1, '4');
    const [a, b] = s.host.rays();
    s.host.rays.set([a]);
    await s.settle();
    s.host.rays.set([a, b]);
    await s.settle();
    expect(s.fields().map((f) => f.value)).toEqual(['15', '']);
  });

  it('empties every field when the number of d20 a ray takes changes', async () => {
    const s = await setup();
    await s.type(0, '15');
    await s.type(1, '4');
    s.host.dice.set('higher');
    await s.settle();
    expect(s.fields().map((f) => f.value)).toEqual(['', '', '', '']);
    s.host.dice.set('one');
    await s.settle();
    expect(s.fields().map((f) => f.value)).toEqual(['', '']);
  });

  it('asks the d20s a refusal named, says the sentence and focuses the first emptied field', async () => {
    const s = await setup();
    await s.type(0, '15');
    await s.type(1, '4');
    s.host.asked.set({
      counts: [1, 2],
      from: 1,
      alert: 'Este raio leva dois d20: digite os dois.',
    });
    await s.settle();
    expect(s.fields().map((f) => f.value)).toEqual(['15', '', '']);
    expect(plain(s.el.querySelector('[role="alert"]')!.textContent)).toContain(
      'Este raio leva dois d20',
    );
    expect(s.el.textContent).toContain('Role 3d20 para Raio Ardente');
    expect(document.activeElement).toBe(s.fields()[1]);
    await s.type(1, '6');
    await s.type(2, '11');
    expect(s.rows()[1]).toContain('6 e 11');
    s.button().click();
    expect(s.host.sent).toEqual([{ rays: [[15], [6, 11]] }]);
  });

  describe('a ray at a creature with duplicates (Reflexos)', () => {
    const images = () => [
      { ...ray('a#0', 1, 'Goblin'), duplicate: true },
      ray('b#0', 2, 'Esqueleto'),
    ];

    it('asks their d20 in a row of its own, before the ray’s, and sends it beside the faces', async () => {
      const s = await setup();
      s.host.rays.set(images());
      await s.settle();
      expect(s.rows()).toHaveLength(3);
      expect(s.rows()[0]).toContain('Reflexos · raio 1, Goblin');
      expect(s.fields()[0].getAttribute('aria-label')).toBe('d20 dos reflexos do raio 1, Goblin');
      expect(plain(s.el.textContent)).toContain(
        'Faltam o d20 dos reflexos do raio 1, o d20 do raio 1 e o d20 do raio 2.',
      );
      await s.type(1, '15');
      await s.type(2, '4');
      expect(plain(s.el.textContent)).toContain('Falta o d20 dos reflexos do raio 1.');
      s.button().click();
      expect(s.host.sent).toEqual([]);
      await s.type(0, '14');
      expect(s.rows()[0]).toContain('d20 dos reflexos: 14.');
      s.button().click();
      expect(s.host.sent).toEqual([{ rays: [[15], [4]], duplicates: [14, 0] }]);
    });

    it('says a number out of range on that row alone', async () => {
      const s = await setup();
      s.host.rays.set(images());
      await s.settle();
      await s.type(0, '24');
      expect(s.rows()[0]).toContain('Digite um número de 1 a 20');
      expect(s.rows()[1]).toContain('1 a 20');
      expect(s.fields().map((f) => f.getAttribute('aria-invalid'))).toEqual([
        'true',
        'false',
        'false',
      ]);
    });

    it('keeps what was typed when the row comes after a refusal, in the order of the screen', async () => {
      const s = await setup();
      await s.type(0, '15');
      await s.type(1, '4');
      s.host.rays.set(images());
      await s.settle();
      expect(s.fields().map((f) => f.value)).toEqual(['', '15', '4']);
    });

    it('focuses the named ray’s own d20 when the server asks another number of them', async () => {
      const s = await setup();
      s.host.rays.set(images().map((r) => ({ ...r, duplicate: true })));
      await s.settle();
      s.host.asked.set({ counts: [1, 2], from: 1, alert: 'Este raio leva dois d20.' });
      await s.settle();
      expect((document.activeElement as HTMLElement).getAttribute('aria-label')).toBe(
        'Primeiro d20 do raio 2, Esqueleto',
      );
    });
  });

  it('says the outside reason in place of the missing one, and sends nothing', async () => {
    const s = await setup();
    await s.type(0, '15');
    await s.type(1, '4');
    s.host.blocked.set('Escolha o alvo.');
    await s.settle();
    expect(plain(s.el.textContent)).toContain('Escolha o alvo.');
    expect(s.button().getAttribute('aria-disabled')).toBe('true');
    s.button().click();
    expect(s.host.sent).toEqual([]);
  });
});
