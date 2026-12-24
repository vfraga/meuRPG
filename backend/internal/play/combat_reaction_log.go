package play

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"google.golang.org/protobuf/types/known/timestamppb"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/cutting"
	"github.com/PuraFome/meuRPG/backend/internal/play/effecttext"
	"github.com/PuraFome/meuRPG/backend/internal/play/lucky"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/reaction"
)

// The log's line of a reaction (PM-04c, 10): one line for each reaction used, written
// on the server for each reader so that the browser never has the master's text. The
// master's line has the numbers of the NPCs (the dice, the total against the armor
// class, the damage); the players' has none, and never names a reactor they do not see
// (a hidden NPC that countered a spell is "A Bola de Fogo de Pensantus foi anulada.").

// ordinalLevel writes a spell level as the app does: "3º nível".
func ordinalLevel(level int32) string { return fmt.Sprintf("%dº nível", level) }

// reactionView builds the log entry of an answered window for the viewer, and false
// when the viewer does not get it.
func (e *logEntry) reactionEntry(ctx context.Context, v combatViewer, byID map[string]playdb.Combatant, names *keyNames) (*playv1.CombatLogEntry, bool) {
	text, named := e.reactionLine(ctx, v, byID, names)
	if text == "" {
		return nil, false
	}
	// A player gets no line whose other side is hidden, then or now (RN-10), nor,
	// on a fogged map, one they did not see happen, even one that names nobody; a reactor's own player always has their line.
	otherHidden := e.ev.otherSideHidden(byID)
	if !v.master && (otherHidden || e.ev.noneSavedFor(v, byID) || !e.ev.seenByViewer(v)) && !v.owns(byID[e.ev.Actor]) {
		return nil, false
	}
	actor := byID[e.ev.Actor]
	out := &playv1.CombatLogEntry{
		Id: e.id, Kind: e.kind, At: timestamppb.New(e.at), Round: e.ev.Round, ReactionTextPt: text,
		RulesPassed: e.ev.rulesRead(v, byID),
	}
	if reaction.Kind(e.ev.Reaction.Kind) == reaction.Concentration && (v.master || v.owns(actor)) { // with the roll's dice: the master's and its own player's
		out.FavorTextPt = favorLine(e.ev, v, actor)
	}
	if v.master || named {
		out.ActorId, out.ActorLabel = actor.ID, actor.Label
	}
	if v.master {
		// The players' line, if they get one: a line they do not get is marked.
		playersText, _ := e.reactionLine(ctx, combatViewer{}, byID, names)
		out.Hidden = playersText == "" || otherHidden
		out.Undoable = false
	}
	return out, true
}

// otherSideHidden says every combatant the reaction was about, besides the reactor, is hidden: when it happened, or in byID, the
// combatants as they are now (nil reads the event alone, as the live hint does). Its line and its hint are then the reactor's own
// player's and the master's. The creatures a Feather Fall saved are its other side, and one of them in the open keeps the line for
// everyone. Cutting Words names the bard alone, so nobody it was about takes its line away.
func (ev actionEvent) otherSideHidden(byID map[string]playdb.Combatant) bool {
	re := ev.Reaction
	switch {
	case re != nil && re.Kind == string(reaction.CuttingWords):
		return false
	case re != nil && len(re.Saved2) > 0:
		return !slices.ContainsFunc(re.Saved2, func(id string) bool { return !re.savedHidden(byID[id], id) })
	}
	return ev.AttackerHidden || byID[ev.Target].Hidden
}

// savedHidden says a creature Feather Fall saved was hidden then or, as it is now, is.
func (re *reactionEvent) savedHidden(now playdb.Combatant, id string) bool {
	return now.Hidden || slices.Contains(re.SavedHidden, id)
}

// savedUnseen says a creature Feather Fall saved was an NPC in the fog that this player did not see then.
func (ev actionEvent) savedUnseen(userID, id string) bool {
	seen := ev.Reaction.SavedSeen
	i := slices.IndexFunc(seen, func(s effectSeen) bool { return s.Target == id })
	return i >= 0 && seen[i].unseenBy(ev.CoverUsers, userID)
}

// readsSaved says a player may read that Feather Fall saved the creature: not hidden, then or now, and seen when it was cast.
func (ev actionEvent) readsSaved(v combatViewer, now playdb.Combatant, id string) bool {
	return !ev.Reaction.savedHidden(now, id) && !ev.savedUnseen(v.userID, id)
}

// noneSavedFor says the line is a Feather Fall's and the player may read none of the creatures it saved.
func (ev actionEvent) noneSavedFor(v combatViewer, byID map[string]playdb.Combatant) bool {
	saved := ev.Reaction.Saved2
	return len(saved) > 0 && !slices.ContainsFunc(saved, func(id string) bool { return ev.readsSaved(v, byID[id], id) })
}

// reactionFacts are what every reaction's line shares: who the reactor and the other
// combatant are, and what the viewer may read of them.
type reactionFacts struct {
	ctx         context.Context
	e           *logEntry
	re          *reactionEvent
	v           combatViewer
	byID        map[string]playdb.Combatant
	names       *keyNames
	reactor     playdb.Combatant
	other       playdb.Combatant
	seesReactor bool
	seesOther   bool
	numbers     bool   // the dice and the damage numbers are the viewer's to read
	who         string // the reactor's label, "Alguém" when it left the combat
	by          string // " (respondido pelo mestre)" for the master's own answer to a player
}

// reactionLiner writes the line of one kind of reaction: the text, and whether it names the reactor.
type reactionLiner func(f *reactionFacts) (string, bool)

// reactionLiners are the lines by reaction kind; a kind with none (the Shield's is another
// entry) says nothing.
var reactionLiners = map[reaction.Kind]reactionLiner{
	reaction.CounterspellKind:   (*reactionFacts).counterspell,
	reaction.UncannyDodgeKind:   (*reactionFacts).uncannyDodge,
	reaction.ManeuverReduceKind: (*reactionFacts).maneuverReduce,
	reaction.ProtectionKind:     (*reactionFacts).protection,
	reaction.DeflectKind:        (*reactionFacts).deflect,
	reaction.CuttingWords:       (*reactionFacts).cuttingWords,
	reaction.HellishRebukeKind:  (*reactionFacts).hellishRebuke,
	reaction.FeatherFall:        (*reactionFacts).featherFall,
	reaction.SlowFall:           (*reactionFacts).slowFall,
	reaction.Concentration:      (*reactionFacts).concentration,
	reaction.ParryKind:          (*reactionFacts).parry,
	reaction.Dismount:           (*reactionFacts).dismount,
}

// reactionLine is the line for the viewer, and whether it names the reactor.
func (e *logEntry) reactionLine(ctx context.Context, v combatViewer, byID map[string]playdb.Combatant, names *keyNames) (string, bool) {
	if e.ev.Reaction == nil {
		return "", false
	}
	re := e.reactionFor(v)
	f := e.reactionFacts(ctx, re, v, byID, names)
	if re.Kind == reactionHeldDropped {
		return f.heldDropped()
	}
	if line, ok := reactionLiners[reaction.Kind(re.Kind)]; ok {
		return line(f)
	}
	return "", false
}

func (e *logEntry) reactionFacts(ctx context.Context, re *reactionEvent, v combatViewer, byID map[string]playdb.Combatant, names *keyNames) *reactionFacts {
	reactor, other := byID[e.ev.Actor], byID[e.ev.Target]
	f := &reactionFacts{
		ctx: ctx, e: e, re: re, v: v, byID: byID, names: names, reactor: reactor, other: other,
		// The reactor is named to a player only when they see it: a combatant the master
		// hid, now or when it happened, is not (RN-10).
		seesReactor: v.master || (!reactor.Hidden && !e.ev.Secret) || v.owns(reactor),
		// The other combatant of the line (the caster, the attacker, the aggressor) the same.
		seesOther: v.master || (other.ID != "" && !other.Hidden && !e.ev.AttackerHidden),
		who:       reactor.Label,
	}
	if reactor.ID == "" {
		f.who = "Alguém"
	}
	if re.ByMaster && reactor.Kind == kindPlayer && (v.master || v.owns(reactor)) {
		f.by = " (respondido pelo mestre)"
	}
	f.numbers = v.master || v.owns(reactor) // the reactor's own dice are theirs, an NPC's are the master's
	if reactor.Kind != kindPlayer {
		f.numbers = v.master
	}
	return f
}

func (f *reactionFacts) spellName(key string) string {
	if key == concentrationReadied {
		return "a magia preparada"
	}
	if n := f.names.contentName(f.ctx, key); n != "" {
		return n
	}
	return key
}

// heldDropped is the master's line of a held action that could not happen after the answers.
func (f *reactionFacts) heldDropped() (string, bool) {
	if !f.v.master {
		return "", false
	}
	return cutting.Dropped(f.re.Roll, f.who, f.re.Why), true
}

func (f *reactionFacts) counterspell() (string, bool) {
	re := f.re
	if !re.Used {
		return "", false
	}
	cast := f.spellName(re.Spell)
	owner := ""
	if f.seesOther && f.other.Label != "" {
		owner = " de " + f.other.Label
	}
	who, by := f.who, f.by
	if f.numbers { // the use of Stroke of Luck on the check is the reactor's player's and the master's to read
		by = strokeNote(re.Stroke) + by
	}
	switch {
	case re.Countered && f.seesReactor && f.v.master:
		how := "sem teste"
		if re.CheckDC > 0 {
			how = fmt.Sprintf("teste de habilidade %d contra CD %d", re.Check, re.CheckDC)
		}
		return fmt.Sprintf("%s usou Contramágica (espaço de %s): a %s%s (%s) foi anulada, %s.%s", who, slotText(re), cast, owner, ordinalLevel(re.Level), how, by), true
	case re.Countered && f.seesReactor:
		return fmt.Sprintf("%s usou Contramágica: a %s%s foi anulada.%s", who, cast, owner, by), true
	case re.Countered:
		return fmt.Sprintf("A %s%s foi anulada.", cast, owner), false
	case f.seesReactor && f.v.master:
		return fmt.Sprintf("%s usou Contramágica (espaço de %s): a %s%s (%s) não foi anulada: teste de habilidade %d contra CD %d.%s", who, slotText(re), cast, owner, ordinalLevel(re.Level), re.Check, re.CheckDC, by), true
	case f.seesReactor:
		return fmt.Sprintf("%s usou Contramágica, mas a %s%s não foi anulada.%s", who, cast, owner, by), true
	}
	return "", false // a reactor the players do not see, and the spell went on: nothing to say
}

func (f *reactionFacts) uncannyDodge() (string, bool) {
	re := f.re
	if !re.Used || !f.seesReactor {
		return "", false
	}
	if f.numbers && f.v.master {
		return fmt.Sprintf("%s usou Esquiva Sobrenatural: o dano de %s caiu de %d para %d.%s", f.who, f.other.Label, re.Before, re.After, f.by), true
	}
	return fmt.Sprintf("%s usou Esquiva Sobrenatural: o dano caiu pela metade.%s", f.who, f.by), true
}

// protection is the line of a used Protection: who protected whom, with no number (the roll it
// changed is rolled after, and has its own line).
func (f *reactionFacts) protection() (string, bool) {
	if !f.re.Used || !f.seesReactor {
		return "", false
	}
	return fmt.Sprintf("%s usou Proteção: o ataque tem desvantagem.%s", f.who, f.by), true
}

func (f *reactionFacts) maneuverReduce() (string, bool) {
	re := f.re
	if !re.Used || !f.seesReactor {
		return "", false
	}
	name := re.ManeuverName
	if name == "" {
		name = "uma manobra"
	}
	if f.numbers && re.Die > 0 {
		return fmt.Sprintf("%s usou %s: 1d%d (%d) reduziu o dano, de %d, a %d.%s", f.who, name, re.DieSides, re.Die, re.Before, re.After, f.by), true
	}
	return fmt.Sprintf("%s usou %s: o dano caiu.%s", f.who, name, f.by), true
}

func (f *reactionFacts) deflect() (string, bool) {
	re := f.re
	if !re.Used || !f.seesReactor || re.Die == 0 && !re.Caught {
		return "", false
	}
	if f.numbers && re.Die > 0 {
		return fmt.Sprintf("%s usou Defletir Projéteis: 1d10 (%d) reduziu o dano, de %d, a %d%s.%s", f.who, re.Die, re.Before, re.After, caughtText(re.Caught), f.by), true
	}
	return fmt.Sprintf("%s usou Defletir Projéteis: o dano caiu%s.%s", f.who, caughtTextPlayers(re), f.by), true
}

func (f *reactionFacts) cuttingWords() (string, bool) {
	re := f.re
	if !re.Used || !f.seesReactor {
		return "", false
	}
	line := cutting.Line{
		Bard: f.who, By: f.by, Die: re.Die, Sides: re.DieSides, Roll: re.Roll, Other: f.other.Label, Full: f.v.master,
		Ineffect: re.Ineffect, NeverRolled: re.NeverRolled, Waiting: re.Asked, AC: re.AC, Before: re.Before, After: re.After,
		Hit: re.Outcome == outcomeHit || re.Outcome == outcomeCrit,
	}
	if f.seesOther {
		line.Roller = f.other.Label
	}
	return line.Text(), true
}

func (f *reactionFacts) hellishRebuke() (string, bool) {
	re := f.re
	if !re.Used || re.SaveDC == 0 || !f.seesReactor {
		return "", false
	}
	if f.v.master {
		return f.hellishRebukeMaster(), true
	}
	if !f.seesOther {
		return fmt.Sprintf("%s usou Repreensão Infernal.%s", f.who, f.by), true
	}
	agg := " contra " + f.other.Label
	dc := ""
	if f.v.saveDCFor(f.other) { // the player of the aggressor, whose save the app rolled, when the table shows the DC
		dc = fmt.Sprintf(" (CD %d)", re.SaveDC)
	}
	if re.Saved {
		return fmt.Sprintf("%s usou Repreensão Infernal%s: %s passou no teste de resistência%s e sofreu metade do fogo.%s", f.who, agg, f.other.Label, dc, f.by), true
	}
	return fmt.Sprintf("%s usou Repreensão Infernal%s: %s falhou no teste de resistência%s e sofreu fogo.%s", f.who, agg, f.other.Label, dc, f.by), true
}

// hellishRebukeMaster is the master's line, with the aggressor's save.
func (f *reactionFacts) hellishRebukeMaster() string {
	re := f.re
	agg := ""
	if f.seesOther {
		agg = " contra " + f.other.Label
	}
	result := "passou"
	if !re.Saved {
		result = "falhou"
	}
	// The d20 the app rolled again for a halfling player's save (combat_lucky.go), with the numbers.
	return fmt.Sprintf("%s usou Repreensão Infernal (%s) %s: teste de Destreza 1d20 (%s) + %d = %d contra CD %d: %s; %d de fogo.%s%s", f.who, rebukeCost(re), agg[1:], f.e.ev.FaceText(re.SaveD20), re.SaveBonus, f.e.ev.Value(re.SaveD20)+re.SaveBonus, re.SaveDC, result, re.Fire, lucky.Note(f.e.ev.Lucky), f.by)
}

func (f *reactionFacts) featherFall() (string, bool) {
	if !f.re.Used || !f.seesReactor {
		return "", false
	}
	return fmt.Sprintf("%s usou Queda Suave%s.%s", f.who, fallText(f.e.ev, f.byID, f.v), f.by), true
}

// concentration is the line of a concentration save. The spell is named to the master and the reactor's own player
// alone (RN-10), shown or not; anybody else reads only that the concentration was kept.
func (f *reactionFacts) concentration() (string, bool) {
	re := f.re
	named := f.v.master || f.v.owns(f.reactor)
	if !f.seesReactor || (re.Spell == concentrationReadied && !named) { // a held spell is the readier's secret
		return "", false
	}
	on := "" // " em <spell>" for who reads the name
	if named {
		on = " em " + f.spellName(cmp.Or(re.Held, re.Spell))
	}
	if f.e.ev.Resisted {
		return f.resistedConcentration(on), true
	}
	lucky := lucky.Note(f.e.ev.Lucky) + indomitableNote(f.e.ev.Indomitable) // the d20 Lucky or Indomitable rolled again, with the numbers
	if re.Kept {
		if f.numbers && re.SaveD20 > 0 {
			return fmt.Sprintf("%s manteve a concentração%s: %s.%s%s", f.who, on, f.concentrationRoll(), lucky, f.by), true
		}
		return fmt.Sprintf("%s manteve a concentração%s.%s", f.who, on, f.by), true
	}
	if f.numbers {
		return fmt.Sprintf("%s falhou no teste de concentração%s: %s.%s%s", f.who, on, f.concentrationRoll(), lucky, f.by), true
	}
	return "", false // the line that says the concentration ended is the conditions one
}

// resistedConcentration is the line of a concentration save the master made a success: the master reads the
// roll that failed and the choice, a player the line of a save that was kept. on is concentration's.
func (f *reactionFacts) resistedConcentration(on string) string {
	re := f.re
	if !f.v.master {
		return fmt.Sprintf("%s manteve a concentração%s.", f.who, on)
	}
	return fmt.Sprintf("%s falhou no teste de concentração%s (rolou %d%s contra CD %d) e usou Resistência Lendária: sucesso (restam %d).%s",
		f.who, on, f.e.ev.Value(re.SaveD20)+re.SaveBonus, f.e.ev.CountedNote(re.SaveD20), re.SaveDC, f.e.ev.ResistLeft, f.by)
}

// concentrationRoll is the roller's save of a concentration as the line says it: the d20, the bonus and
// the total, against the DC when the viewer reads it (the master, and the roller's player when the table
// shows the DC of a saving throw).
func (f *reactionFacts) concentrationRoll() string {
	re := f.re
	counted := f.e.ev.countedRoll
	roll := fmt.Sprintf("1d20 (%s) + %d = %d", counted.FaceText(re.SaveD20), re.SaveBonus, counted.Value(re.SaveD20)+re.SaveBonus)
	if f.v.saveDCFor(f.reactor) {
		roll += fmt.Sprintf(" contra CD %d", re.SaveDC)
	}
	return roll
}

func slotText(re *reactionEvent) string {
	if re.Slot == nil {
		return ""
	}
	return ordinalLevel(re.Slot.Level)
}

func orSomeone(label string) string {
	if label == "" {
		return "o alvo"
	}
	return label
}

func outcomeWord(o string) string {
	if o == outcomeHit || o == outcomeCrit {
		return "acertou"
	}
	return "errou"
}

func caughtText(caught bool) string {
	if caught {
		return "; apanhou o projétil"
	}
	return ""
}

func caughtTextPlayers(re *reactionEvent) string {
	if re.Caught {
		return " a 0 e apanhou o projétil"
	}
	return ""
}

func rebukeCost(re *reactionEvent) string {
	if re.Racial {
		return fmt.Sprintf("%s, Legado Infernal", ordinalLevel(re.Level))
	}
	return fmt.Sprintf("espaço de %s", ordinalLevel(re.Level))
}

// fallText names the creatures a Feather Fall saved, the ones the reader may read of; with none of them it says nothing of the fall.
func fallText(ev actionEvent, byID map[string]playdb.Combatant, v combatViewer) string {
	var labels []string
	for _, id := range ev.Reaction.Saved2 {
		if x, ok := byID[id]; ok && (v.master || v.owns(x) || ev.readsSaved(v, x, id)) {
			labels = append(labels, x.Label)
		}
	}
	switch len(labels) {
	case 0:
		if len(ev.Reaction.Saved2) == 0 {
			return ": ninguém sofre dano de queda"
		}
		return ""
	case 1:
		return ": " + labels[0] + " não sofre dano de queda"
	}
	return ": " + effecttext.JoinAnd(labels) + " não sofrem dano de queda"
}
