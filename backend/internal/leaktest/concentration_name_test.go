package leaktest

import (
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The name of what a combatant concentrates on (RN-10, RN-22): who does not read it gets the same whole
// answers whatever the spell is. The rows compare GetEncounter, the turn options of the reader's own
// combatant, the combat log, the cast list and the table screen's answer.

const (
	teiaKey, teiaPt         = "spell:web", "Teia"
	paralyzeKey, paralyzePt = "spell:hold-person", "Imobilizar Pessoa"
	concentrationReaders    = 4 // the master, the two players and the table screen
)

// nameTable is a combat on the bandit's turn: the bandit seen by both players and next to Toren.
type nameTable struct {
	w      *world
	bandit string
	// own is the combatant each person asks the turn options of.
	own map[*person]string
}

func newNameTable(t *testing.T) *nameTable {
	t.Helper()
	w := newWorld(t)
	ctx := t.Context()
	bandit, toren, pens := w.combatant(w.bandit), w.combatant(w.toren), w.combatant(w.pens)
	must(w.master.play.AdjustCharacterVitals(ctx, rq(&playv1.AdjustCharacterVitalsRequest{
		CampaignId: w.campaign, CharacterId: w.pens.GetId(), IdempotencyKey: newKey(), ExpectedRevision: w.master.revisionOf(w, w.pens.GetId()), HitPointsCurrent: proto.Int32(4),
	})))
	must(w.master.combat.SetCombatantHidden(ctx, rq(&playv1.SetCombatantHiddenRequest{CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: bandit.GetId(), IdempotencyKey: newKey(), Hidden: false})))
	w.placeForced(w.master, w.encounter.GetId(), placement{toren.GetId(), 12, 14}, placement{bandit.GetId(), 13, 14}, placement{pens.GetId(), 12, 13})
	return &nameTable{w: w, bandit: bandit.GetId(), own: map[*person]string{w.master: bandit.GetId(), w.ana: pens.GetId(), w.caio: toren.GetId()}}
}

// concentrate writes what the bandit concentrates on, so the two reads differ in the spell alone.
func (n *nameTable) concentrate(t *testing.T, spell string) {
	t.Helper()
	if _, err := n.w.pool.Exec(t.Context(), `UPDATE combatants SET concentration_spell = $2 WHERE id = $1`, n.bandit, spell); err != nil {
		t.Fatalf("set the bandit's concentration: %v", err)
	}
}

// reads are the whole answers of each reader, the table screen's under a nil person.
func (n *nameTable) reads(t *testing.T) map[*person][]proto.Message {
	t.Helper()
	ctx, w := t.Context(), n.w
	out := map[*person][]proto.Message{}
	for p, id := range n.own {
		out[p] = []proto.Message{
			must(p.combat.GetEncounter(ctx, rq(&playv1.GetEncounterRequest{CampaignId: w.campaign}))),
			must(p.combat.GetTurnOptions(ctx, rq(&playv1.GetTurnOptionsRequest{CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: id}))),
			must(p.combat.ListCombatLog(ctx, rq(&playv1.ListCombatLogRequest{CampaignId: w.campaign, EncounterId: w.encounter.GetId()}))),
			must(p.casting.ListSpellCasts(ctx, rq(&playv1.ListSpellCastsRequest{CampaignId: w.campaign}))),
		}
	}
	out[nil] = []proto.Message{must(w.master.screen.GetTableScreen(ctx, rq(&playv1.GetTableScreenRequest{CampaignId: w.campaign})))}
	if len(out) != concentrationReaders {
		t.Fatalf("readers = %d, want %d", len(out), concentrationReaders)
	}
	return out
}

// banditOf is the bandit as a reader's GetEncounter has it.
func (n *nameTable) banditOf(t *testing.T, got []proto.Message) *playv1.Combatant {
	t.Helper()
	for _, c := range got[0].(*playv1.GetEncounterResponse).GetEncounter().GetCombatants() {
		if c.GetId() == n.bandit {
			return c
		}
	}
	t.Fatal("a reader does not see the bandit: the row would compare nothing")
	return nil
}

// compare reads the table with each of the two spells. The players in named read each spell's name; every
// other reader but the master reads the same answers for both, and no name.
func (n *nameTable) compare(t *testing.T, step string, named ...*person) {
	t.Helper()
	n.concentrate(t, teiaKey)
	web := n.reads(t)
	n.concentrate(t, paralyzeKey)
	hold := n.reads(t)
	w := n.w
	seen := map[*person]bool{w.master: true}
	for _, p := range named {
		seen[p] = true
	}
	for p, who := range map[*person]string{w.master: "the master", w.ana: "Ana", w.caio: "Caio"} {
		n.checkName(t, step+": "+who, web[p], seen[p], teiaPt)
		n.checkName(t, step+": "+who, hold[p], seen[p], paralyzePt)
		if p != w.master && n.banditOf(t, web[p]).ConcentrationNameSeen != nil {
			t.Errorf("%s: %s reads the master's choice", step, who)
		}
		if !seen[p] {
			sameAnswers(t, step, who, web[p], hold[p])
		}
	}
	sameAnswers(t, step, "the table screen", web[nil], hold[nil])
}

// checkName checks what one reader reads of the bandit's concentration: that it concentrates, and the
// spell's name only when they read it.
func (n *nameTable) checkName(t *testing.T, step string, got []proto.Message, named bool, spell string) {
	t.Helper()
	want := ""
	if named {
		want = spell
	}
	c := n.banditOf(t, got)
	if !c.GetConcentrating() || c.GetConcentrationSpellNamePt() != want {
		t.Errorf("%s reads concentrating %v and the name %q, want true and %q", step, c.GetConcentrating(), c.GetConcentrationSpellNamePt(), want)
	}
}

func sameAnswers(t *testing.T, step, who string, a, b []proto.Message) {
	t.Helper()
	for i := range a {
		if !proto.Equal(a[i], b[i]) {
			t.Errorf("%s: %s reads the two spells differently:\n%v\n%v", step, who, a[i], b[i])
		}
	}
}

func (n *nameTable) choose(seen bool) {
	must(n.w.master.combat.SetConcentrationNameSeen(n.w.t.Context(), rq(&playv1.SetConcentrationNameSeenRequest{
		CampaignId: n.w.campaign, EncounterId: n.w.encounter.GetId(), CombatantId: n.bandit, IdempotencyKey: newKey(), Seen: seen,
	})))
}

func (n *nameTable) makeAlly() {
	must(n.w.master.combat.SetCombatantSide(n.w.t.Context(), rq(&playv1.SetCombatantSideRequest{
		CampaignId: n.w.campaign, EncounterId: n.w.encounter.GetId(), CombatantId: n.bandit, IdempotencyKey: newKey(), Side: playv1.CombatantSide_COMBATANT_SIDE_PARTY,
	})))
}

func TestRN10_TheNameOfAnEnemysConcentrationIsTheMastersUntilSetSeen(t *testing.T) {
	n := newNameTable(t)
	n.compare(t, "an enemy")
	n.choose(true)
	n.compare(t, "an enemy set to seen", n.w.ana, n.w.caio)
}

func TestRN10_TheNameOfAnAllysConcentrationFollowsTheMastersChoice(t *testing.T) {
	n := newNameTable(t)
	n.makeAlly()
	n.compare(t, "an ally", n.w.ana, n.w.caio)
	n.choose(false)
	n.compare(t, "an ally set to not seen")
}

// An effect the master added by hand, with the enemy as its caster and hidden from the players.
func TestRN10_AHiddenEffectsConcentrationOfAnEnemyIsNotNamed(t *testing.T) {
	n := newNameTable(t)
	w := n.w
	must(w.master.lasting.AddLastingEffect(t.Context(), rq(&playv1.AddLastingEffectRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey(), CatalogKey: "spell:bless",
		CasterId: n.bandit, TargetIds: []string{n.bandit}, PlayerVisible: proto.Bool(false), Concentration: proto.Bool(true),
	})))
	got := n.reads(t)
	if c := n.banditOf(t, got[w.master]); c.GetConcentrationSpell() != "spell:bless" {
		t.Fatalf("the master reads the concentration %q, want spell:bless", c.GetConcentrationSpell())
	}
	for p, who := range map[*person]string{w.ana: "Ana", w.caio: "Caio", nil: "the table screen"} {
		for _, m := range got[p] {
			body, err := protojson.Marshal(m)
			if err != nil {
				t.Fatalf("marshal the answer: %v", err)
			}
			if contains(body, "spell:bless") || contains(body, "Bênção") {
				t.Errorf("%s reads the spell of the hidden effect: %s", who, body)
			}
		}
	}
	n.compare(t, "an enemy with a hidden effect")
}

// The choice for a combatant that concentrates on nothing changes nothing a player reads: only the
// master's stream hears.
func TestRN10_ChoosingWithNoConcentrationSendsPlayersNoHint(t *testing.T) {
	n := newNameTable(t)
	got := n.w.hiddenOnlyEvents(func() {
		n.choose(true)
		n.choose(false)
	})
	requireOnlyMaster(t, n.w, got, "the name of no concentration being chosen")
}

// endedLine is the line of a reader's log that says the combatant stopped concentrating, by its conditions or by a new cast.
func endedLine(t *testing.T, got []proto.Message, combatantID string) *playv1.CombatLogEntry {
	t.Helper()
	for _, r := range got[2].(*playv1.ListCombatLogResponse).GetRounds() {
		for _, e := range r.GetEntries() {
			conditions := e.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_CONDITIONS_CHANGED && e.GetTargetId() == combatantID
			cast := e.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_SPELL_CAST && e.GetActorId() == combatantID
			if conditions || cast {
				return e
			}
		}
	}
	t.Fatal("a reader has no line of the end of the concentration")
	return nil
}

// endedOf is what a line says of the concentration that ended: that it did, and on which spell.
func endedOf(e *playv1.CombatLogEntry) (bool, string) {
	if s := e.GetSpell(); s != nil {
		return s.GetConcentrationEnded(), s.GetConcentrationEndedKey()
	}
	return e.GetConcentrationEnded(), e.GetConcentrationEndedKey()
}

// compareEnded compares the answers after the enemy's concentration on Teia ended, with the key the event stored and with
// another in its place: every player reads the same for both, and the master reads each key.
func (n *nameTable) compareEnded(t *testing.T, step string) {
	t.Helper()
	read := func(from, key string) map[*person][]proto.Message {
		tag, err := n.w.pool.Exec(t.Context(), `UPDATE session_events SET payload = jsonb_set(payload, '{conc_ended}', to_jsonb($2::text)) WHERE payload->>'conc_ended' = $1`, from, key)
		if err != nil || tag.RowsAffected() != 1 {
			t.Fatalf("switch the ended spell: %v, %d rows", err, tag.RowsAffected())
		}
		got := n.reads(t)
		for p := range n.own {
			ended, k := endedOf(endedLine(t, got[p], n.bandit))
			want := ""
			if p == n.w.master {
				want = key
			}
			if !ended || k != want {
				t.Errorf("%s: %s reads ended %v and the key %q, want true and %q", step, p.name, ended, k, want)
			}
		}
		return got
	}
	web := read(teiaKey, teiaKey)
	hold := read(teiaKey, paralyzeKey)
	read(paralyzeKey, teiaKey)
	sameAnswers(t, step, "Ana", web[n.w.ana], hold[n.w.ana])
	sameAnswers(t, step, "Caio", web[n.w.caio], hold[n.w.caio])
	sameAnswers(t, step, "the table screen", web[nil], hold[nil])
}

func TestRN10_TheLogOfAnEnemysEndedConcentrationNamesNoSpellToAPlayer(t *testing.T) {
	n := newNameTable(t)
	n.concentrate(t, teiaKey)
	must(n.w.master.combat.SetCombatantConditions(t.Context(), rq(&playv1.SetCombatantConditionsRequest{
		CampaignId: n.w.campaign, EncounterId: n.w.encounter.GetId(), CombatantId: n.bandit, IdempotencyKey: newKey(), EndConcentration: true,
	})))
	n.compareEnded(t, "ended by the master")
	n.choose(true)
	n.compareEnded(t, "ended by the master, the name seen")
}

// The same for a concentration that a new cast ended: a mage next to Toren casts Detect Magic over it.
func TestRN10_TheLogOfAnEnemysReplacedConcentrationNamesNoSpellToAPlayer(t *testing.T) {
	n := newNameTable(t)
	w := n.w
	w.placeForced(w.master, w.encounter.GetId(), placement{n.bandit, 11, 13})
	n.bandit = w.monsterOnTurn("monster:mage", "Maga", false).GetId()
	n.own[w.master] = n.bandit
	n.concentrate(t, teiaKey)
	must(w.master.combat.CastSpell(t.Context(), rq(&playv1.CastSpellRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CasterId: n.bandit, SpellKey: "spell:detect-magic", Slot: &playv1.SpellSlot{Level: 1}, IdempotencyKey: newKey(),
	})))
	n.compareEnded(t, "replaced by a cast")
	n.choose(true)
	n.compareEnded(t, "replaced by a cast, the name seen")
}

// carriedCast has Caio's wizard cast Detect Magic outside a combat and starts a second one, which carries the
// concentration; it returns the world and the cast.
func carriedCast(t *testing.T) (*world, string) {
	t.Helper()
	return carriedCastOf(t, "spell:detect-magic", 1)
}

// carriedCastOf is carriedCast with the spell the wizard casts, and the level of the slot.
func carriedCastOf(t *testing.T, spell string, level int32) (*world, string) {
	t.Helper()
	w := newWorld(t)
	ctx, m := t.Context(), w.master
	must(m.combat.EndEncounter(ctx, rq(&playv1.EndEncounterRequest{CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey()})))
	toren := must(m.characters.GetCharacter(ctx, rq(&charactersv1.GetCharacterRequest{CampaignId: w.campaign, CharacterId: w.toren.GetId()}))).GetCharacter()
	sheet := w.fullSheet("class:wizard", "race:human", 3)
	sheet.GetFull().PreparedSpellKeys = []string{spell}
	sheet.GetFull().KnownSpellKeys = []string{spell}
	must(m.characters.UpdateCharacter(ctx, rq(&charactersv1.UpdateCharacterRequest{
		CampaignId: w.campaign, CharacterId: toren.GetId(), Revision: toren.GetRevision(), Name: toren.GetName(), Sheet: sheet,
	})))
	cast := must(w.caio.casting.CastSpellOutsideCombat(ctx, rq(&playv1.CastSpellOutsideCombatRequest{
		CampaignId: w.campaign, CasterCharacterId: toren.GetId(), SpellKey: spell, Slot: &playv1.SpellSlot{Level: level}, IdempotencyKey: newKey(),
	}))).GetCast()
	revealed := false
	w.encounter = must(m.combat.StartEncounter(ctx, rq(&playv1.StartEncounterRequest{
		CampaignId: w.campaign, IdempotencyKey: newKey(), Name: w.secrets.public("second-encounter-name"), MapPointId: w.pts["battle"].GetId(),
		Participants: []*playv1.Participant{{CharacterId: w.bandit.GetId(), Hidden: &revealed}},
	}))).GetEncounter()
	return w, cast.GetId()
}

// A player's character brings a cast of its own into a new combat. Another player reads that its caster concentrates on it
// only with the name of the combatant's concentration; the cast stays listed.
func TestRN10_ACastCarriedIntoACombatIsConcentratedOnForWhoReadsTheName(t *testing.T) {
	w, castID := carriedCast(t)
	m := w.master
	n := &nameTable{w: w, bandit: w.combatant(w.toren).GetId()}
	for _, seen := range []bool{false, true} {
		n.choose(seen)
		for p, want := range map[*person]bool{m: true, w.caio: true, w.ana: seen} {
			got := w.castsOf(p)[castID]
			if got == nil || got.GetConcentrating() != want {
				t.Errorf("the name seen %v: %s reads the cast %v, want it listed with concentrating %v", seen, p.name, got, want)
			}
		}
	}
}

// A carried cast whose caster has no combatant in the combat: the master and the caster's player read the
// concentration.
func TestRN10_ACastOfACasterOutOfTheCombatIsConcentratedOnForTheMasterAndItsPlayer(t *testing.T) {
	w, castID := carriedCast(t)
	m := w.master
	must(m.combat.RemoveCombatant(t.Context(), rq(&playv1.RemoveCombatantRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: w.combatant(w.toren).GetId(), IdempotencyKey: newKey(),
	})))
	for p, want := range map[*person]bool{m: true, w.caio: true, w.ana: false} {
		got := w.castsOf(p)[castID]
		if got == nil || got.GetConcentrating() != want {
			t.Errorf("%s reads the cast %v, want it listed with concentrating %v", p.name, got, want)
		}
	}
}

// The choice for a combatant whose concentration holds a readied spell is heard by the master alone.
func TestRN10_ChoosingOverAReadiedSpellSendsPlayersNoHint(t *testing.T) {
	w := newWorld(t)
	w.onTorenTurnAsWizard()
	toren := w.combatant(w.toren).GetId()
	must(w.caio.ready.ReadyAction(t.Context(), rq(&playv1.ReadyActionRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: toren, IdempotencyKey: newKey(),
		TriggerText: "quando o goblin se mexer", Kind: playv1.ReadiedKind_READIED_KIND_SPELL, SpellKey: "spell:hold-person", SlotLevel: 2,
	})))
	n := &nameTable{w: w, bandit: toren}
	got := w.hiddenOnlyEvents(func() { n.choose(false) })
	requireOnlyMaster(t, w, got, "the name of a readied spell's concentration being chosen")
}

// The choice for a visible combatant that concentrates on a spell is heard by the players who see it.
func TestRN10_ChoosingOverASpellTellsThePlayersWhoSeeTheCombatant(t *testing.T) {
	n := newNameTable(t)
	n.concentrate(t, teiaKey)
	got := n.w.hiddenOnlyEvents(func() { n.choose(true) })
	for _, p := range []*person{n.w.master, n.w.ana, n.w.caio} {
		if !slices.ContainsFunc(got[p.name], func(line string) bool { return strings.HasPrefix(line, "encounter_changed ") }) {
			t.Errorf("%s did not hear that the combat changed: %v", p.name, got[p.name])
		}
	}
}
