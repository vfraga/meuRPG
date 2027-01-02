// What "Encerrar combate" would lose (#1655): the damages and healings still open, by who takes each, in initiative order.
import {
  type Combatant,
  type Encounter,
  type PendingDamage,
  PendingDamageStatus,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { article } from '../format/article';
import { landingAmount } from './amount-ignoring';
import { openPendingDamages } from './attack-flow';
import { isPlayer } from './combat-view';
import { listNames } from './joint-turn';

/** "em Toren", "no Goblin 2", "na Espada voadora". */
export function onCombatant(c: Combatant): string {
  const at = isPlayer(c) ? 'em' : article(c.label) === 'a' ? 'na' : 'no';
  return `${at} ${c.label}`;
}

/** "9 de dano", "dano por rolar", "cura por rolar": the damages or the healings one target is about to lose. */
function lostOf(pendings: readonly PendingDamage[], healing: boolean): string[] {
  const word = healing ? 'cura' : 'dano';
  const mine = pendings.filter((p) => p.healing === healing);
  // A damage a reaction holds may be rolled already (a trap's fall); a healing never waits with its number.
  const rolled = mine.filter(
    (p) =>
      !healing &&
      (p.status === PendingDamageStatus.ROLLED ||
        (p.status === PendingDamageStatus.AWAITING_REACTION && (!!p.roll || p.amount > 0))),
  );
  const total = rolled.reduce((n, p) => n + landingAmount(p), 0);
  return [
    ...(rolled.length ? [`${total} de ${word}`] : []),
    ...(mine.length > rolled.length ? [`${word} por rolar`] : []),
  ];
}

/** "Será descartado: 9 de dano no Goblin 2 e 5 de dano em Toren.", or `''` with nothing to lose. A trap's rolled damage
 * is not lost: the end of the fight keeps it for the master. */
export function endLossLine(e: Encounter | null, pendings: readonly PendingDamage[]): string {
  const open = openPendingDamages(pendings).filter(
    (p) => !p.trapPointId || p.status !== PendingDamageStatus.ROLLED,
  );
  const lost = (e?.combatants ?? []).flatMap((c) => {
    const mine = open.filter((p) => p.targetId === c.id);
    return [false, true].flatMap((healing) =>
      lostOf(mine, healing).map((what) => `${what} ${onCombatant(c)}`),
    );
  });
  return lost.length ? `Será descartado: ${listNames(lost)}.` : '';
}
