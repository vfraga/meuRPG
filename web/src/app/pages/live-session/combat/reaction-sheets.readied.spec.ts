import { DiceMode, DicePreference } from '../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import { create } from '@bufbuild/protobuf';
import { timestampFromMs } from '@bufbuild/protobuf/wkt';
import { of } from 'rxjs';

import {
  CombatantKind,
  type Encounter,
  HeldRollKind,
  ReactionKind,
  ReactionWaitSchema,
  ReadiedActionSchema,
  ReadiedKind,
  ReadiedStatus,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import { CombatState } from '../../../core/combat/combat-state';
import { combatant, encounter, reactionWindow } from '../../../core/combat/combat-testing';
import type { CombatSheetsContext } from './combat-sheets-context';
import { ReactionSheets } from './reaction-sheets';
import type { ReadiedWindowSheetData } from './readied-window-sheet/readied-window-sheet';

const spell = create(ReadiedActionSchema, {
  id: 'r1',
  kind: ReadiedKind.SPELL,
  actionKey: 'spell:fireball',
  actionNamePt: 'Bola de Fogo',
  status: ReadiedStatus.WAITING,
});

function setup(
  windows: 'open' | 'none' = 'open',
  over: { detail?: string; row?: typeof spell } = {},
) {
  const opened: { data: ReadiedWindowSheetData }[] = [];
  const dialog = {
    open: (_c: unknown, config: { data: ReadiedWindowSheetData }) => {
      opened.push(config);
      return { afterClosed: () => of(undefined) };
    },
  };
  const state = new CombatState();
  const combat = (detail: string | undefined) =>
    encounter({
      reactionWait:
        detail === undefined
          ? undefined
          : create(ReactionWaitSchema, { titlePt: 'Esperando o mestre', detailPt: detail }),
      combatants: [
        combatant({
          id: 'pen',
          label: 'Pensantus',
          kind: CombatantKind.PLAYER,
          readied: over.row ?? spell,
        }),
      ],
      reactionWindows:
        windows === 'open'
          ? [
              reactionWindow({
                id: 'w1',
                kind: ReactionKind.READIED,
                reactorId: 'pen',
                reactorLabel: 'Pensantus',
              } as never),
            ]
          : [],
    } as never);
  let enc = combat(over.detail);
  const ctx = {
    dialog,
    bottomSheet: {},
    campaignId: () => 'c',
    encounter: () => enc,
    state: () => state,
    own: () => null,
    vitals: () => [],
    diceMode: () => DiceMode.PHYSICAL,
    preference: () => DicePreference.PHYSICAL,
  } as unknown as CombatSheetsContext;
  const release = vi.fn();
  /** A newer combat that waits again. */
  const waiting = () => (enc = combat(over.detail));
  /** The combat with the wait over. */
  const answered = () => (enc = combat(undefined));
  return {
    sheets: new ReactionSheets(ctx, () => undefined, release),
    opened,
    release,
    answered,
    waiting,
    now: () => enc,
  };
}

describe('ReactionSheets, the window of a readied action (#857, #856)', () => {
  it('hands the window the way to the map: "Soltar no mapa" opens the release for that window', () => {
    const { sheets, opened, release } = setup();
    sheets.reaction(encounterWindow());
    opened[0].data.toMap?.(null);
    expect(release).toHaveBeenCalledWith('w1');
  });

  it("hands the window the table's dice mode and the player's preference, as the reaction sheet has them (#938)", () => {
    const { sheets, opened } = setup();
    sheets.reaction(encounterWindow());
    expect(opened[0].data.diceMode).toBe(DiceMode.PHYSICAL);
    expect(opened[0].data.preference).toBe(DicePreference.PHYSICAL);
  });

  it('shows the window again for a player who went back from the map', () => {
    const { sheets, opened } = setup();
    sheets.reopenReadied('w1');
    expect(opened).toHaveLength(1);
    expect(opened[0].data.window.id).toBe('w1');
  });

  it("brings no window back for the character's spell question under a creature's window (#938)", () => {
    const { sheets, opened } = setup();
    const own = (held?: object) =>
      combatant({ id: 'toren', label: 'Toren', heldRollOffer: held as never });
    // The times the server sends, so only the window's reactor tells that the question is not its release's.
    const e = encounterWith([encounterWindow({ waitBeganAt: timestampFromMs(2000) })]);
    sheets.openOwn(e, own());
    sheets.openOwn(
      e,
      own({ holdId: 'h-spell', kind: HeldRollKind.SPELL_ATTACK, createdAt: timestampFromMs(3000) }),
    );
    expect(opened).toHaveLength(1);
  });

  const HELD = 'A sua conjuração se resolve quando ele responder.';
  const me = () => combatant({ id: 'pen', label: 'Pensantus' });

  it('keeps the window of a held release closed, by itself and after the map, until the wait ends', () => {
    const { sheets, opened, answered, now } = setup('open', { detail: HELD });
    sheets.openOwn(now(), me());
    sheets.reopenReadied('w1');
    expect(opened).toHaveLength(0);
    sheets.openOwn(answered(), me());
    expect(opened).toHaveLength(1);
  });

  it('opens a window it had shown once more when the held release is over and it is still listed', () => {
    const { sheets, opened, answered, now } = setup('open', { detail: HELD });
    sheets.reaction(encounterWindow());
    sheets.reactionHandled.add('w1');
    sheets.reopenReadied('w1');
    expect(opened).toHaveLength(1);
    sheets.openOwn(answered(), me());
    expect(opened).toHaveLength(2);
    expect(now().reactionWait).toBeUndefined();
  });

  it.each([
    [
      'a wait that is not of the player’s casting',
      { detail: 'O turno continua quando ele responder.' },
    ],
    [
      'a readied attack beside the held cast',
      { detail: HELD, row: create(ReadiedActionSchema, { ...spell, kind: ReadiedKind.ATTACK }) },
    ],
  ])('leaves the window as it is with %s', (_, over) => {
    const { sheets, opened } = setup('open', over);
    sheets.reopenReadied('w1');
    expect(opened).toHaveLength(1);
  });

  const OTHERS = 'O turno continua quando ele responder.';
  const heldOf = (before: Encounter) => ({ before, casterId: 'pen', release: true });

  it('keeps the window of its own held release closed, though another readied action holds the line', () => {
    const { sheets, opened, answered, now } = setup('open', { detail: OTHERS });
    sheets.releaseHeld('w1', heldOf(now()));
    sheets.reopenReadied('w1');
    sheets.openOwn(now(), me());
    expect(opened).toHaveLength(0);
    sheets.openOwn(answered(), me());
    expect(opened).toHaveLength(1);
  });

  it('forgets the held release once its wait ended, whatever holds the line after', () => {
    const { sheets, opened, answered, waiting, now } = setup('open', { detail: OTHERS });
    sheets.releaseHeld('w1', heldOf(now()));
    answered();
    sheets.reopenReadied('w1');
    expect(opened).toHaveLength(1);
    waiting();
    sheets.reopenReadied('w1');
    expect(opened).toHaveLength(2);
  });

  it('keeps nothing closed when the reply’s own combat says the wait is over', () => {
    const { sheets, opened, answered } = setup('open', { detail: OTHERS });
    const late = answered();
    sheets.releaseHeld('w1', heldOf(late));
    sheets.openOwn(late, me());
    expect(opened).toHaveLength(1);
  });

  it('shows nothing again when the window is gone', () => {
    const { sheets, opened } = setup('none');
    sheets.reopenReadied('w1');
    expect(opened).toHaveLength(0);
  });
});

function encounterWith(windows: ReturnType<typeof encounterWindow>[]) {
  return encounter({
    combatants: [
      combatant({ id: 'pen', label: 'Pensantus', kind: CombatantKind.PLAYER, readied: spell }),
    ],
    reactionWindows: windows,
  } as never);
}

function encounterWindow(over: object = {}) {
  return reactionWindow({
    id: 'w1',
    kind: ReactionKind.READIED,
    reactorId: 'pen',
    reactorLabel: 'Pensantus',
    ...over,
  } as never);
}
