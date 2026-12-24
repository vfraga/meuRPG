import type { DamageFigureKind } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import type { AttackEffects } from '../../../../core/combat/combat-client-types';
import { figureOf } from './attack-figure-state';
import type { AttackSheetData } from './attack-sheet-types';
import type { PowerTrade } from './power-trade';

/** What rides on the attack besides the d20: the effects' dice, the table die, the power attack trade, the Inspiração and the damage figure chosen. */
export function attackEffects(
  data: AttackSheetData,
  extra: readonly number[],
  maneuverKey: string,
  trade: ReturnType<PowerTrade['picked']>,
  spend: boolean,
  figure?: DamageFigureKind,
): AttackEffects {
  return {
    extraDieFaces: extra,
    useExtraAction: data.useExtraAction ?? false,
    ...(maneuverKey ? { maneuverKey } : {}),
    ...(trade ? { powerAttackKey: trade.key } : {}),
    legendaryOption: data.legendary?.option ?? '',
    ...(spend ? { spendFavor: true } : {}),
    ...figureOf(figure),
  };
}
