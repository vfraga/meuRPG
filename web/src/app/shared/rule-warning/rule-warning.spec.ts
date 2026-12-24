import { TestBed } from '@angular/core/testing';
import { MatDialog } from '@angular/material/dialog';
import { Code, ConnectError } from '@connectrpc/connect';
import { of } from 'rxjs';
import { create } from '@bufbuild/protobuf';

import { CombatantKind, CoverSource, EncounterSchema } from '../../../gen/meurpg/play/v1/combat_pb';
import { MasterRule } from '../../../gen/meurpg/play/v1/rule_warning_pb';
import { combatErrorMessage, MASTER_RULE_TEXT } from '../../core/combat/combat-errors';
import {
  combatSubject,
  ruleRows,
  ruleWarningOf,
  RULE_CANCELLED,
} from '../../core/combat/rule-warning';
import { describeConnectError } from '../../core/connect/connect-errors';
import { MasterWarning } from './master-warning';
import { openRuleWarning, ruleWarningData } from './rule-warning-sheet';
import { warningError } from './rule-warning-testing';
import { nextTurn } from '../../../test-settle';

function dialogText(): string {
  return document.querySelector('app-rule-warning-sheet')?.textContent ?? '';
}

function button(name: string): HTMLButtonElement {
  return Array.from(
    document.querySelectorAll<HTMLButtonElement>('app-rule-warning-sheet button'),
  ).find((b) => b.textContent?.trim() === name)!;
}

const spell = warningError(
  [MasterRule.SPELL_RANGE, MasterRule.TOTAL_COVER],
  [
    { rule: MasterRule.SPELL_RANGE, targetId: 'a', missingFt: 15 },
    { rule: MasterRule.SPELL_RANGE, targetId: 'b', missingFt: 5 },
    { rule: MasterRule.TOTAL_COVER, targetId: 'a' },
  ],
);
const subject = {
  subtitle: 'Mira · Bane',
  actingFor: 'Mira',
  target: (id: string) => ({ name: id === 'a' ? 'Ogre' : 'Goblin', coverSource: CoverSource.MAP }),
};

describe('the master warning', () => {
  afterEach(() => TestBed.inject(MatDialog).closeAll());

  it('has a sentence for every rule', () => {
    const rules = Object.values(MasterRule).filter((r) => typeof r === 'number' && r !== 0);
    expect(rules).toHaveLength(14);
    for (const rule of rules) {
      expect(MASTER_RULE_TEXT.get(rule as MasterRule)).toBeTruthy();
    }
  });

  it('reads the typed detail only', () => {
    expect(ruleWarningOf(spell)?.rules).toHaveLength(2);
    expect(ruleWarningOf(new ConnectError('x', Code.FailedPrecondition))).toBeNull();
  });

  it('counts rules, puts the breaks of one rule together and says who sees the log', () => {
    const data = ruleWarningData(ruleWarningOf(spell)!, subject, false);
    expect(data.title).toBe('Isso quebra 2 regras');
    expect(data.quiet).toBe(
      'Se você seguir, o registro guarda as regras. Só você e o dono de Mira veem.',
    );
    expect(data.rows.map((r) => r.lines.length)).toEqual([2, 1]);
    expect(data.rows[1].lines[0]).toEqual({ left: 'Ogre', right: 'do mapa' });
    const one = ruleRows(
      ruleWarningOf(
        warningError([MasterRule.TARGET_COUNT], [{ rule: MasterRule.TARGET_COUNT, limit: 3 }]),
      )!,
      { subtitle: '', picked: 4 },
    );
    expect(one[0].lines).toEqual([{ left: '4 escolhidos', right: 'no máximo 3' }]);
  });

  it('draws an alert dialog with the list, the focus on "Cancelar", and Esc answering no', async () => {
    const dialog = TestBed.inject(MatDialog);
    const answers: unknown[] = [];
    openRuleWarning(dialog, ruleWarningOf(spell)!, subject).subscribe((a) => answers.push(a));
    await nextTurn();
    const container = document.querySelector('[role="alertdialog"]')!;
    expect(container.getAttribute('aria-labelledby')).toBe('rule-warning-t');
    expect(container.getAttribute('aria-describedby')).toBe('rule-warning-list');
    expect(dialogText()).toContain('Fora do alcance da magia');
    expect(document.activeElement).toBe(button('Cancelar'));
    button('Cancelar').dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }),
    );
    await nextTurn();
    expect(answers).toEqual([false]);
  });

  describe('the shared catch', () => {
    const answer = (yes: boolean) =>
      vi
        .spyOn(TestBed.inject(MatDialog), 'open')
        .mockReturnValue({ afterClosed: () => of(yes) } as never);

    it('sends once when nothing is broken', async () => {
      const open = answer(true);
      const send = vi.fn().mockResolvedValue('ok');
      await expect(TestBed.inject(MasterWarning).send(() => subject, 'k', send)).resolves.toBe(
        'ok',
      );
      expect(send).toHaveBeenCalledExactlyOnceWith(undefined, 'k');
      expect(open).not.toHaveBeenCalled();
    });

    it('on a yes sends the listed rules with another key, and asks again for a new list', async () => {
      const open = answer(true);
      const send = vi
        .fn()
        .mockRejectedValueOnce(warningError([MasterRule.REACH]))
        .mockRejectedValueOnce(warningError([MasterRule.REACH, MasterRule.ACTION_USED]))
        .mockResolvedValue('ok');
      await expect(TestBed.inject(MasterWarning).send(() => subject, 'k', send)).resolves.toBe(
        'ok',
      );
      expect(open).toHaveBeenCalledTimes(2);
      expect(send.mock.calls.map((c) => c[0])).toEqual([
        undefined,
        [MasterRule.REACH],
        [MasterRule.REACH, MasterRule.ACTION_USED],
      ]);
      expect(new Set(send.mock.calls.map((c) => c[1])).size).toBe(3);
    });

    it('keeps the key of a confirmed request for its retry', async () => {
      answer(true);
      const keys: string[] = [];
      const send = async (rules: MasterRule[] | undefined, key: string) => {
        if (!rules) {
          throw warningError([MasterRule.REACH]);
        }
        keys.push(key);
        throw new ConnectError('lost', Code.Unavailable);
      };
      const warning = TestBed.inject(MasterWarning);
      await expect(warning.send(() => subject, 'k', send)).rejects.toThrow();
      await expect(warning.send(() => subject, 'k', send)).rejects.toThrow();
      expect(keys[0]).toBe(keys[1]);
    });

    it('on "Cancelar" answers cancelled and sends nothing more', async () => {
      answer(false);
      const send = vi.fn().mockRejectedValue(warningError([MasterRule.REACH]));
      await expect(TestBed.inject(MasterWarning).send(() => subject, 'k', send)).resolves.toBe(
        RULE_CANCELLED,
      );
      expect(send).toHaveBeenCalledTimes(1);
    });

    it('lets another refusal through', async () => {
      const open = answer(true);
      const refusal = new ConnectError('no', Code.PermissionDenied);
      await expect(
        TestBed.inject(MasterWarning).send(
          () => subject,
          'k',
          () => Promise.reject(refusal),
        ),
      ).rejects.toBe(refusal);
      expect(open).not.toHaveBeenCalled();
    });
  });

  describe('a confirmed send whose answer was lost', () => {
    type Send = (rules: MasterRule[] | undefined, key: string) => Promise<string>;
    const lost = () => new ConnectError('lost', Code.Unavailable);
    const reach = () => warningError([MasterRule.REACH]);
    const answer = () =>
      vi
        .spyOn(TestBed.inject(MatDialog), 'open')
        .mockReturnValue({ afterClosed: () => of(true) } as never);
    const run = (key: string, send: Send) =>
      TestBed.inject(MasterWarning).send(() => subject, key, send);

    it.each([
      ['unavailable', lost()],
      ['past its deadline', new ConnectError('x', Code.DeadlineExceeded)],
      ['unknown', new ConnectError('x', Code.Unknown)],
      ['a network failure', new TypeError('Failed to fetch')],
    ])('repeats the same rules and key with no dialog (%s)', async (_how, failure) => {
      const open = answer();
      const send = vi
        .fn<Send>()
        .mockRejectedValueOnce(reach())
        .mockRejectedValueOnce(failure)
        .mockResolvedValue('ok');
      await expect(run('k', send)).rejects.toBe(failure);
      send.mockClear();
      open.mockClear();
      await expect(run('k', send)).resolves.toBe('ok');
      expect(send).toHaveBeenCalledExactlyOnceWith([MasterRule.REACH], expect.any(String));
      expect(send.mock.calls[0][1]).not.toBe('k');
      expect(open).not.toHaveBeenCalled();
    });

    it('sends a changed form, under its own key, unconfirmed', async () => {
      answer();
      const send = vi.fn<Send>().mockRejectedValueOnce(reach()).mockRejectedValueOnce(lost());
      await expect(run('k', send)).rejects.toThrow();
      send.mockReset().mockResolvedValue('ok');
      await run('changed', send);
      expect(send).toHaveBeenCalledExactlyOnceWith(undefined, 'changed');
    });

    it('asks again when the retry gets a warning with a new rule', async () => {
      const open = answer();
      const both = [MasterRule.REACH, MasterRule.ACTION_USED];
      const send = vi.fn<Send>().mockRejectedValueOnce(reach()).mockRejectedValueOnce(lost());
      await expect(run('k', send)).rejects.toThrow();
      const first = send.mock.calls[1][1];
      open.mockClear();
      send.mockReset().mockRejectedValueOnce(warningError(both)).mockResolvedValue('ok');
      await expect(run('k', send)).resolves.toBe('ok');
      expect(open).toHaveBeenCalledTimes(1);
      expect(send.mock.calls.map((c) => c[0])).toEqual([[MasterRule.REACH], both]);
      expect(send.mock.calls[1][1]).not.toBe(first);
    });

    it('keeps each caller its own when two are lost at once', async () => {
      answer();
      const sender = (rule: MasterRule) =>
        vi
          .fn<Send>()
          .mockRejectedValueOnce(warningError([rule]))
          .mockRejectedValueOnce(lost())
          .mockResolvedValue('ok');
      const a = sender(MasterRule.REACH);
      const b = sender(MasterRule.TOTAL_COVER);
      await Promise.allSettled([run('a', a), run('b', b)]);
      await run('a', a);
      await run('b', b);
      expect(a.mock.calls[2]).toEqual(a.mock.calls[1]);
      expect(b.mock.calls[2]).toEqual(b.mock.calls[1]);
      expect(a.mock.calls[2][1]).not.toBe(b.mock.calls[2][1]);
    });

    it.each([
      ['a result', () => Promise.resolve('ok')],
      ['a refusal', () => Promise.reject(new ConnectError('no', Code.PermissionDenied))],
    ])('is forgotten after %s: the same action asks again with a new key', async (_w, then) => {
      const open = answer();
      const send = vi.fn<Send>().mockRejectedValueOnce(reach()).mockImplementationOnce(then);
      await run('k', send).catch(() => undefined);
      const first = send.mock.calls[1][1];
      send.mockReset().mockRejectedValueOnce(reach()).mockResolvedValue('ok');
      open.mockClear();
      await run('k', send);
      expect(send.mock.calls[0]).toEqual([undefined, 'k']);
      expect(open).toHaveBeenCalledTimes(1);
      expect(send.mock.calls[1][1]).not.toBe(first);
    });
  });

  describe('who the warning says reads the log', () => {
    const encounter = create(EncounterSchema, {
      combatants: [
        { id: 'p', kind: CombatantKind.PLAYER, characterId: 'c', label: 'Mira' },
        { id: 'w', kind: CombatantKind.CREATURE, ownerCharacterId: 'c', label: 'Lobo' },
        { id: 'n', kind: CombatantKind.NPC, label: 'Ogre' },
      ],
    });

    it.each([
      ['p', 'Só você e o dono de Mira veem.'],
      ['w', 'Só você e o dono de Mira veem.'],
      ['n', 'Só você vê.'],
    ])('%s', (id, who) => {
      const data = ruleWarningData(
        ruleWarningOf(spell)!,
        combatSubject(encounter, id, 'Mordida'),
        false,
      );
      expect(data.quiet).toContain(who);
    });
  });

  describe('the focus after the real dialog', () => {
    let opener: HTMLButtonElement;
    beforeEach(() => {
      opener = document.body.appendChild(document.createElement('button'));
      opener.focus();
    });
    afterEach(() => opener.remove());

    async function rendered(): Promise<void> {
      for (let i = 0; i < 3; i++) {
        TestBed.tick();
        await nextTurn();
      }
    }

    it.each([
      ['Cancelar', false],
      ['Cancelar', true],
      ['Fazer mesmo assim', false],
      ['Fazer mesmo assim', true],
    ])('goes back to the opener after "%s" (disabled meanwhile: %s)', async (name, disabled) => {
      let answerCall: (value: string) => void = () => undefined;
      const send = vi
        .fn()
        .mockRejectedValueOnce(warningError([MasterRule.REACH]))
        .mockReturnValue(new Promise<string>((resolve) => (answerCall = resolve)));
      const done = TestBed.inject(MasterWarning)
        .send(() => subject, 'k', send)
        // As a screen does: its button is busy until the whole call ends.
        .finally(() => (opener.disabled = false));
      opener.disabled = disabled;
      if (disabled) {
        opener.blur();
      }
      await rendered();
      button(name).click();
      await rendered();
      answerCall('ok');
      await done;
      await rendered();
      expect(document.activeElement).toBe(opener);
    });
  });

  // A tab older than the server does not know the detail: it reads the shared Portuguese fallback (C3).
  it('reads the shared sentence for a refusal whose detail it does not know', () => {
    const unknown = new ConnectError('x', Code.FailedPrecondition);
    const fallback = 'Não foi possível falar com o servidor agora. Tente de novo em instantes.';
    expect(combatErrorMessage(unknown, 'conjurar a magia')).toBe(fallback);
    expect(describeConnectError(unknown, {})).toBe(fallback);
  });
});
