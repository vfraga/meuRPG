import {
  ActionEconomy,
  AttackKind,
  DisabledReasonCode,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';

/** Turn options of an NPC caster for specs; SRD names only. */
export const spell = (
  key: string,
  namePt: string,
  level: number,
  over: Record<string, unknown> & { concentration?: boolean } = {},
) => {
  const { concentration = false, ...rest } = over;
  return {
    spell: { key, namePt, name: namePt, level, concentration },
    economy: ActionEconomy.ACTION,
    enabled: true,
    slots: level > 0 ? [{ level, pact: false, free: 3, total: 3 }] : [],
    ...rest,
  };
};

export const cantripAttack = (key: string, namePt: string, saveDc = 0, over: object = {}) => ({
  attack: {
    key,
    namePt,
    name: namePt,
    kind: AttackKind.SPELL,
    saveDc,
    attackBonus: 9,
    damage: '4d10',
    damageTypePt: 'fogo',
    rangeFt: 120,
    longRangeFt: 0,
  },
  enabled: true,
  ...over,
});

export const off = (code: DisabledReasonCode) => ({ enabled: false, reason: { code } });

export const slot = (level: number, free: number, total: number) => ({
  level,
  pact: false,
  free,
  total,
  resource: '',
});

export function turnOptions(spells: unknown[], attacks: unknown[] = [], slots: unknown[] = []) {
  return {
    options: { attacks, spells },
    spellTargets: [],
    attackTargets: [],
    pendingDamages: [],
    npcSpellSlots: slots,
  } as never;
}
