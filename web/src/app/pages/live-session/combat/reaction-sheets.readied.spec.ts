import { DiceMode, DicePreference } from '../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import { create } from '@bufbuild/protobuf';
import { timestampFromMs } from '@bufbuild/protobuf/wkt';
import { of } from 'rxjs';

import {
  CombatantKind,
  HeldRollKind,
  ReactionKind,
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

function setup(windows: 'open' | 'none' = 'open') {
  const opened: { data: ReadiedWindowSheetData }[] = [];
  const dialog = {
    open: (_c: unknown, config: { data: ReadiedWindowSheetData }) => {
      opened.push(config);
      return { afterClosed: () => of(undefined) };
    },
  };
  const state = new CombatState();
  const enc = encounter({
    combatants: [
      combatant({ id: 'pen', label: 'Pensantus', kind: CombatantKind.PLAYER, readied: spell }),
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
  return { sheets: new ReactionSheets(ctx, () => undefined, release), opened, release };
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
