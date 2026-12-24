// Helpers for a fight on the prepared map.
import { W, ids, maps, npc, at, tokens } from './st.mjs';
const M = W.mestre;
export const closeFight = async () => { const e = (await M.c('Combat/GetEncounter', {}, { quiet: true })).encounter; if (e && !/ENDED/.test(e.status)) await M.c('Combat/EndEncounter', { encounterId: e.id, key: true }); };
export const session = async () => { let l = await M.c('Play/GetLiveSession', {}, { quiet: true }); if (l.ERR) { await M.c('Play/StartGameSession', { key: true }); l = await M.c('Play/GetLiveSession'); } return l.gameSession; };
export const enc = async (p = M) => (await p.c('Combat/GetEncounter')).encounter;
export const who = (e, n) => e.combatants.find(c => c.label.startsWith(n));
export const fight = async ({ names = Object.keys(ids), foes = [npc.goblin], order, map = maps.terreo, hidden = false, extra = {} } = {}) => {
  await closeFight(); await M.c('Play/SetCurrentMap', { mapId: map }); let r = await M.c('Combat/StartEncounter', { name: 'Luta', mode: 'ENCOUNTER_MODE_GRID', participants: [...names.map(n => ({ characterId: ids[n] })), ...foes.map(f => ({ characterId: f, count: 1, hidden }))], key: true, ...extra }); if (r.ERR) return r;
  let e = r.encounter; for (const c of e.combatants) if (!c.creatureId && (c.initiative == null || order)) { const i = order?.findIndex(o => c.label.startsWith(o)) ?? -1; const x = await M.c('Combat/SubmitInitiative', { encounterId: e.id, combatantId: c.id, d20Face: i >= 0 ? Math.max(1, 20 - i * 4) : 1, key: true }); }
  r = await M.c('Combat/BeginCombat', { encounterId: e.id, key: true }); return r.encounter ?? r;
};
export const line = e => `r${e.round} vez:${e.combatants.find(c => c.id === e.currentCombatantId)?.label ?? (e.masterTurn ? 'mestre' : '?')} | ` + e.combatants.map(c => `${c.label}@${c.col ?? 0},${c.row ?? 0} ${c.hitPointsCurrent ?? c.state?.slice(16)}${(c.conditions ?? []).length ? ' ' + c.conditions : ''}${c.concentrationSpell ? ' conc:' + c.concentrationSpell : ''}${c.hidden ? ' (esc)' : ''}`).join(' ; ');
export const endTurn = async (p, e) => p.c('Combat/EndTurn', { encounterId: e.id, expectedCombatantId: e.currentCombatantId, expectedRound: e.round, key: true });
