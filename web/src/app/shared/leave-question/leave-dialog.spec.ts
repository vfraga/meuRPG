import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';

import { LeaveDialog } from './leave-dialog';
import type { LeaveQuestion, LeaveWords } from './leave-question';

const question = signal<LeaveWords | null>(null);

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [LeaveDialog],
  template: `
    <main>
      <p class="app-loading">Abrindo a página...</p>
      <app-leave-question [leave]="leave" />
    </main>
  `,
})
class Shell {
  readonly leave = { question, answer: () => undefined } as unknown as LeaveQuestion;
}

describe('LeaveDialog', () => {
  it('hides "Abrindo a página..." while the question waits, and only then', async () => {
    question.set(null);
    const fixture = TestBed.createComponent(Shell);
    await fixture.whenStable();
    const line = (fixture.nativeElement as HTMLElement).querySelector('.app-loading')!;
    expect(getComputedStyle(line).display).not.toBe('none');

    question.set({ lost: 'O que você escreveu nas notas ainda não foi salvo.', detail: '' });
    await fixture.whenStable();
    expect(getComputedStyle(line).display).toBe('none');

    question.set(null);
    await fixture.whenStable();
    expect(getComputedStyle(line).display).not.toBe('none');
  });
});
