// The damage of a spell attack with no damage of its own that hit the marked creature, as the server sends it: no dice of
// its own and no type, the spell's empty part, and the mark's die (its count already doubled on a critical hit).
import { CriticalDamageRule, PendingDamageStatus } from '../../../gen/meurpg/play/v1/combat_pb';
import type { PendingDamage } from '../../../gen/meurpg/play/v1/combat_pb';

export function noDamagePending(
  critical = false,
  over: Record<string, unknown> = {},
): PendingDamage {
  const part = { flat: 0, slotOptions: [], available: true, selected: true };
  return {
    id: 'p1',
    attackerId: 's',
    targetId: 't',
    attackKey: 'spell:farpa-firme@mesa',
    status: PendingDamageStatus.AWAITING_ROLL,
    critical,
    criticalRule: critical ? CriticalDamageRule.DOUBLED_DICE : CriticalDamageRule.UNSPECIFIED,
    criticalMax: 0,
    diceCount: 0,
    diceSides: 0,
    bonus: 0,
    extraDiceCount: 0,
    damageTypeKey: '',
    damageTypePt: '',
    steps: [],
    partRolls: [],
    parts: [
      {
        ...part,
        key: 'weapon',
        labelPt: 'Farpa Firme',
        diceCount: 0,
        diceSides: 0,
        damageTypeKey: '',
        damageTypePt: '',
      },
      {
        ...part,
        key: 'spell:marca@mesa',
        labelPt: 'Marca de Nanquim',
        diceCount: critical ? 2 : 1,
        diceSides: 8,
        auto: true,
        doubled: critical,
        damageTypeKey: 'damage-type:necrotic',
        damageTypePt: 'necrótico',
      },
    ],
    ...over,
  } as unknown as PendingDamage;
}

/** The face the mark's die shows. */
const FACE = 3;

/** What the two parts rolled: nothing for the spell's own, a 3 on the mark's die. */
export const NO_DAMAGE_ROLLS = [
  {
    partKey: 'weapon',
    labelPt: 'Farpa Firme',
    diceCount: 0,
    diceSides: 0,
    faces: [],
    flat: 0,
    sum: 0,
    counted: true,
    damageTypeKey: '',
  },
  {
    partKey: 'spell:marca@mesa',
    labelPt: 'Marca de Nanquim',
    diceCount: 1,
    diceSides: 8,
    faces: [FACE],
    flat: 0,
    sum: FACE,
    counted: true,
    damageTypeKey: 'damage-type:necrotic',
  },
];
