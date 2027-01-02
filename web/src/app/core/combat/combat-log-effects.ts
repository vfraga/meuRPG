import {
  CombatEffect,
  type CombatLogEffect,
  CombatLogEffectChange,
  type CombatLogEntry,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { listNames } from './conditions';
import { article } from '../format/article';
import { dcLabel } from '../format/save-dc';
import { naturalMark } from './natural-mark';
import { effectTreatedNote } from './combat-log-dice';
import { luckyText } from './lucky';
import { LogContext, LogLine } from './combat-log-types';
import { ofSubject, subject, the } from './combat-log-words';
import { upFirst } from '../format/text';
import { abilityName } from '../effects/ability-choice';
import { SPHERE_SPELL_KEY } from './sphere-spell';

/** Who an effect line is about, after the preposition ("em"/"a") or alone: "em Brisa e no Goblin 2", "Brisa e o Goblin 2". */
function effectTargets(fx: CombatLogEffect, ctx: LogContext, prep: '' | 'em' | 'a' = ''): string {
  const names = fx.targetLabels.map((label) => {
    if (prep === '') {
      return subject(label, ctx);
    }
    if (ctx.players.has(label)) {
      return `${prep} ${label}`;
    }
    const feminine = article(label) === 'a';
    const joined = prep === 'em' ? (feminine ? 'na' : 'no') : feminine ? 'à' : 'ao';
    return `${joined} ${label}`;
  });
  if (names.length === 0) {
    return prep === '' ? 'alguém' : `${prep} alguém`;
  }
  return listNames(names);
}

type EffectLine = (fx: CombatLogEffect, ctx: LogContext, actor: string) => string;

/** "(d20 12, total 15 contra CD 14)": the numbers of a saving throw against an effect, for the master. The rolling
 * player reads "(CD 14)" when the table shows the DC and the server sent it. */
function effectSaveNumbers(fx: CombatLogEffect, ctx: LogContext): string {
  if (!ctx.master) {
    const dc = dcLabel(fx.dc);
    return dc ? ` (${dc})` : '';
  }
  if (fx.total === undefined || fx.dc === undefined) {
    return '';
  }
  // "20 natural" is information only: a saving throw has no automatic success or failure (SRD 5.1).
  const natural = fx.d20 !== undefined ? naturalMark(fx.d20) : '';
  return ` (${fx.d20 !== undefined ? `d20 ${fx.d20}, ` : ''}${natural ? `${natural}, ` : ''}total ${fx.total} contra CD ${fx.dc})`;
}

/** The master's line of a save he made a success (the server sends `resisted` to nobody else): the roll that failed and the
 * choice, "Dragão falhou no teste de Sabedoria contra Imobilizar Pessoa (d20 3, total 10 contra CD 15) e usou Resistência
 * Lendária: sucesso (restam 2)", or `null` for every other line. */
function resistedSave(fx: CombatLogEffect, ctx: LogContext): string | null {
  if (!fx.resisted || !ctx.master) {
    return null;
  }
  return `${upFirst(effectTargets(fx, ctx))} falhou no teste${effectSaveWords(fx)} contra ${fx.sourceNamePt}${effectSaveNumbers(fx, ctx)} e usou Resistência Lendária: sucesso (restam ${fx.resistedLeft})`;
}

function effectSaveWords(fx: CombatLogEffect): string {
  const name = abilityName(fx.ability, fx.abilityNamePt);
  return name ? ` de ${name}` : '';
}

/** "entrou no Raio Lunar" or "começou o turno na Teia": how a creature met a zone (`reason` zone_enter, zone_start, zone_cast, zone_end, zone_move, zone_ram), or `''`. */
function zoneMeeting(fx: CombatLogEffect): string {
  const feminine = article(fx.sourceNamePt) === 'a';
  const inSpell = `${feminine ? 'na' : 'no'} ${fx.sourceNamePt}`;
  const ofSpell = `${feminine ? 'da' : 'do'} ${fx.sourceNamePt}`;
  switch (fx.reason) {
    case 'zone_enter':
      return `entrou ${inSpell}`;
    case 'zone_start':
      return `começou o turno ${inSpell}`;
    case 'zone_cast':
      return `estava ${inSpell} quando a magia foi conjurada`;
    case 'zone_end':
      // Nobody is inside the sphere: the turn ended near it.
      return fx.sourceKey === SPHERE_SPELL_KEY
        ? `terminou o turno perto ${ofSpell}`
        : `terminou o turno ${inSpell}`;
    case 'zone_ram':
      return `levou a batida ${ofSpell}`;
    case 'zone_move':
      return `andou ${inSpell}`;
    default:
      return '';
  }
}

/** "Tor começou o turno na Teia e passou no teste de Destreza (…)", or `null` when the line is no zone catch. */
function zoneCatch(fx: CombatLogEffect, ctx: LogContext, then: string): string | null {
  const met = zoneMeeting(fx);
  return met ? `${upFirst(effectTargets(fx, ctx))} ${met} e ${then}` : null;
}

/** Why a zone (or an effect) ended, as the end of the line: "a concentração acabou". */
const ENDED_WHY: Readonly<Record<string, string>> = {
  concentration: 'a concentração acabou',
  duration: 'o tempo da magia passou',
  ended_by_master: 'o mestre a encerrou',
  damage: 'sofreu dano',
  left_area: 'saiu da área',
  cured: 'uma cura a encerrou',
};

function endedLine(fx: CombatLogEffect, ctx: LogContext, actor: string): string {
  if (fx.reason === 'concentration_replaced') {
    // A zone's caster is its only target (the server writes the caster as the label).
    const caster = fx.targetLabels[0] ?? 'alguém';
    return `${fx.sourceNamePt} ${ofSubject(caster, ctx)} acabou: ${caster} começou outra magia de concentração`;
  }
  const why = ENDED_WHY[fx.reason];
  const base = `${fx.sourceNamePt} acabou ${effectTargets(fx, ctx, 'em')}`;
  // An on-hit effect that ended with its hit still waiting. The entry's actor is its caster, named when the line's
  // targets have them; otherwise the reader gets the creature alone (a mark's targets are the marked one and the caster).
  let said = base;
  if (fx.unused) {
    said = fx.targetLabels.includes(actor)
      ? `${upFirst(the(fx.sourceNamePt))} ${ofSubject(actor, ctx)} acabou sem golpe`
      : `${base} sem golpe`;
  }
  return why ? `${said}: ${why}` : said;
}

/** The words of an effect's harm that is still to be rolled or was thrown away, or `null` when it was dealt. */
function unsettledHarm(fx: CombatLogEffect, of = ''): string | null {
  if (fx.awaitsRoll) {
    return `o dano${of} ainda vai ser rolado`;
  }
  if (!fx.discarded) {
    return null;
  }
  return fx.amount ? `${harmText(fx)}${of} descartado` : `o dano${of} foi descartado`;
}

function harmText(fx: CombatLogEffect): string {
  return `${fx.amount} de dano${fx.damageTypePt ? ` ${fx.damageTypePt}` : ''}`;
}

/** How the line of a zone's saving throw ends: the damage as the server sends it to this reader (RN-20), or nothing. */
function saveHarm(fx: CombatLogEffect): string {
  if (!zoneMeeting(fx)) {
    return '';
  }
  const dealt = fx.amount || fx.damageTypePt ? harmText(fx) : null;
  const harm = unsettledHarm(fx) ?? dealt;
  // A save Resistência Lendária made a success already has a colon.
  return harm ? `${fx.resisted ? ',' : ':'} ${harm}` : '';
}

/** The damage of an effect. A damage that waits (a zone's, or one a mark opens when its bearer moves, `reason` moved)
 * says it is not rolled yet (`awaitsRoll`) or was thrown away (`discarded`), never 0; the mark's names its spell. */
function damageLine(fx: CombatLogEffect, ctx: LogContext): string {
  const moved = fx.reason === 'moved';
  const met = moved ? 'se moveu' : zoneMeeting(fx);
  const of = moved ? ` de ${fx.sourceNamePt}` : '';
  const harm = harmText(fx);
  const said = (met ? unsettledHarm(fx, of) : null) ?? (zoneMeeting(fx) ? harm : null);
  return said
    ? `${upFirst(effectTargets(fx, ctx))} ${met}: ${said}`
    : `${fx.sourceNamePt} causou ${harm} ${effectTargets(fx, ctx, 'a')}`;
}

const EFFECT_LINES: Partial<Record<CombatLogEffectChange, EffectLine>> = {
  [CombatLogEffectChange.ADDED]: (fx, ctx) =>
    `${fx.sourceNamePt} foi aplicado ${effectTargets(fx, ctx, 'em')}`,
  [CombatLogEffectChange.ENDED]: endedLine,
  [CombatLogEffectChange.ZONE_MOVED]: (fx, ctx) =>
    `${fx.sourceNamePt} ${ofSubject(fx.targetLabels[0] ?? 'alguém', ctx)} mudou de lugar`,
  [CombatLogEffectChange.DURATION_CHANGED]: (fx, ctx) =>
    `A duração de ${fx.sourceNamePt} ${effectTargets(fx, ctx, 'em')} mudou`,
  [CombatLogEffectChange.SAVED]: (fx, ctx) =>
    (resistedSave(fx, ctx) ??
      zoneCatch(fx, ctx, `passou no teste${effectSaveWords(fx)}${effectSaveNumbers(fx, ctx)}`) ??
      `${upFirst(effectTargets(fx, ctx))} passou no teste${effectSaveWords(fx)} contra ${fx.sourceNamePt}${effectSaveNumbers(fx, ctx)}`) +
    saveHarm(fx),
  [CombatLogEffectChange.SAVE_FAILED]: (fx, ctx) =>
    (zoneCatch(fx, ctx, `falhou no teste${effectSaveWords(fx)}${effectSaveNumbers(fx, ctx)}`) ??
      `${upFirst(effectTargets(fx, ctx))} falhou no teste${effectSaveWords(fx)} contra ${fx.sourceNamePt}${effectSaveNumbers(fx, ctx)}`) +
    saveHarm(fx),
  [CombatLogEffectChange.SAVE_SKIPPED]: (fx, ctx) =>
    `${upFirst(effectTargets(fx, ctx))} não fez o teste${effectSaveWords(fx)} contra ${fx.sourceNamePt}`,
  [CombatLogEffectChange.DAMAGE]: damageLine,
  [CombatLogEffectChange.TEMP_HP]: (fx, ctx) =>
    `${fx.sourceNamePt} deu ${fx.amount} PV temporários ${effectTargets(fx, ctx, 'a')}`,
};

/** The line of a lasting effect, with the d20 the halfling's Lucky rolled again on its saving throw as a note
 * ("Sortudo: 1 → 14", sent only to whoever may read the roll). */
function effectLine(
  base: Pick<LogLine, 'id' | 'actor' | 'hidden' | 'undoable'>,
  fx: CombatLogEffect,
  ctx: LogContext,
  actorLabel: string,
): LogLine {
  const notes = [luckyText(fx), effectTreatedNote(fx)].filter(Boolean);
  return {
    ...base,
    icon: 'auto_awesome',
    actor: '',
    text: effectLogText(fx, ctx, actorLabel),
    ...(notes.length > 0 ? { notes } : {}),
  };
}

/** The line of a lasting effect: "Heroísmo deu 5 PV temporários a Brisa", "Brisa passou no teste de Destreza contra Teia". */
function effectLogText(fx: CombatLogEffect, ctx: LogContext, actor: string): string {
  const named = fx.sourceNamePt ? fx : { ...fx, sourceNamePt: 'Um efeito' };
  const line = EFFECT_LINES[fx.change];
  return line ? line(named, ctx, actor) : `${named.sourceNamePt}: ${effectTargets(fx, ctx)}`;
}

/** The line of an `EFFECT` entry that has one: an edit of who is in an area, or a lasting effect. */
export function effectEntryLine(
  base: Pick<LogLine, 'id' | 'actor' | 'hidden' | 'undoable'>,
  e: CombatLogEntry,
  ctx: LogContext,
): LogLine | null {
  if (!e.effect) {
    return null;
  }
  return e.effect.change === CombatLogEffectChange.ZONE_MEMBERS_SET
    ? zoneMembersLine(base, e, ctx)
    : effectLine(base, e.effect, ctx, e.actorLabel);
}

/** "Raio Lunar: Goblin 3 entrou; Goblin 1 saiu.": the master's line of an edit of who is in an area. */
function zoneMembersLine(
  base: Pick<LogLine, 'id' | 'actor' | 'hidden' | 'undoable'>,
  e: CombatLogEntry,
  ctx: LogContext,
): LogLine {
  const change = e.zoneMembers;
  const spell = e.effect?.sourceNamePt || 'Uma zona';
  const names = (ids: readonly string[]) => ids.map((id) => ctx.labels?.get(id) ?? 'alguém');
  const part = (ids: readonly string[], one: string, many: string) =>
    ids.length === 0 ? [] : [`${listNames(names(ids))} ${ids.length === 1 ? one : many}`];
  const sphere = e.effect?.sourceKey === SPHERE_SPELL_KEY;
  const parts = [
    ...part(change?.addedIds ?? [], 'entrou', 'entraram'),
    ...(sphere
      ? part(change?.nearIds ?? [], 'chegou perto', 'chegaram perto')
      : part(
          change?.nearIds ?? [],
          'ficou perto do lado que queima',
          'ficaram perto do lado que queima',
        )),
    ...part(change?.removedIds ?? [], 'saiu', 'saíram'),
  ];
  return {
    ...base,
    icon: 'auto_awesome',
    actor: '',
    text: `${spell}: ${parts.join('; ') || 'quem está na área mudou'}.`,
  };
}

/** "Brisa agora tem exaustão de nível 2". */
export function exhaustionLogText(fx: CombatLogEffect, ctx: LogContext): string {
  const who = upFirst(effectTargets(fx, ctx));
  if (fx.reason === 'frenzy') {
    // The end of a frenzied rage (SRD 5.1, Berserker): "Frenesi: +1 nível de exaustão · Ragna agora tem exaustão de nível 1".
    return `Frenesi: +1 nível de exaustão · ${who} agora tem exaustão de nível ${fx.exhaustionLevel}`;
  }
  return fx.exhaustionLevel > 0
    ? `${who} agora tem exaustão de nível ${fx.exhaustionLevel}`
    : `${who} ficou sem exaustão`;
}

/** "O Escudo Arcano de Pensantus acabou", "A Ajuda de Sálvia acabou" and, for the master, who has the numbers
 * (the server sends them to nobody else: zero), ": PV 43 → 38". */
export function effectEndedText(e: CombatLogEntry, ctx: LogContext): string {
  const end = e.effectEnd;
  const label = e.actorLabel || e.targetLabel || 'alguém';
  const of = ofSubject(label, ctx);
  if (end?.effect === CombatEffect.SHIELD) {
    return `O Escudo Arcano ${of} acabou`;
  }
  if (end?.effect !== CombatEffect.AID) {
    return `Um efeito ${of} acabou`;
  }
  const base = `A Ajuda ${of} acabou`;
  if (!ctx.master || end.hitPointsMaxBefore <= 0) {
    return base;
  }
  return end.hitPointsBefore === end.hitPointsAfter
    ? `${base}: PV ${end.hitPointsAfter}, máximo ${end.hitPointsMaxBefore} → ${end.hitPointsMaxAfter}`
    : `${base}: PV ${end.hitPointsBefore} → ${end.hitPointsAfter}`;
}
