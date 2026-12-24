import {
  type CombatLogEntry,
  type CombatLogSpellTarget,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { castTargetText, struckCastText } from './combat-log-attack';
import { listNames } from './conditions';
import { durationPt } from './creature-action';
import { inThe, the } from './combat-log-words';
import type { LogContext } from './combat-log-types';

/**
 * The line of an NPC's action that is no attack roll (`CombatLogKind.SPELL_CAST` with `creature_action`): "usou Sopro de fogo:
 * Brisa falhou (CD 13), 14 de dano; Toren resistiu (CD 13), 7 de dano. Amedrontado: Brisa, por 1 minuto. Não teve efeito no
 * Goblin". The stat block's
 * numbers (the DC, the key) arrive only for the master, so only what arrives is written. An action with no roll is a reminder.
 */
export function creatureActionText(e: CombatLogEntry, ctx: LogContext): string {
  const a = e.creatureAction;
  const name = a?.actionNamePt || e.keyNamePt || 'uma ação';
  if (!a || a.reminder) {
    return ` usou ${name}: lembrete, a ação foi gasta`;
  }
  const targets = e.spell?.targets ?? [];
  const struck = struckCastText(name, targets, 'usou');
  let out = struck || ` usou ${name}`;
  if (!struck && targets.length > 0) {
    out += `: ${targets.map((t) => castTargetText(t, ctx)).join('; ')}`;
  }
  if (a.conditionNamePt && a.conditionTargetIds.length > 0) {
    const labels = a.conditionTargetIds.map((id) => {
      return the(targets.find((t) => t.targetId === id)?.targetLabel || 'alguém');
    });
    const duration = a.durationText ? `, por ${durationPt(a.durationText)}` : '';
    const repeat = a.repeatSave ? '; repete o teste no fim de cada turno dele' : '';
    out = out.replace(/\.$/, '');
    out += `. ${a.conditionNamePt}: ${listNames(labels)}${duration}${repeat}`;
  }
  return withKeptOff(out, targets);
}

/**
 * The line ending in "Não teve efeito no Toren (motivo); a condição não teve efeito no Goblin": a clause for each target a
 * ward or an immunity kept the condition off. A target that was hurt all the same reads that it was the condition. The reason
 * arrives for the master alone.
 */
function withKeptOff(line: string, targets: readonly CombatLogSpellTarget[]): string {
  const clauses = targets
    .filter((t) => t.noEffect)
    .map((t) => {
      const what = t.damage ? 'a condição não teve efeito' : 'não teve efeito';
      const why = t.noEffectReason ? ` (${t.noEffectReason})` : '';
      return `${what} ${inThe(t.targetLabel || 'alguém')}${why}`;
    });
  if (clauses.length === 0) {
    return line;
  }
  const text = clauses.join('; ');
  return `${line.replace(/\.$/, '')}. ${text.charAt(0).toUpperCase()}${text.slice(1)}`;
}
