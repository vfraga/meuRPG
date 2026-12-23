package leaktest

import (
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

const teleportSpell = "spell:misty-step"

// teleportWorld is a combat on Ana's character's turn, mounted on a creature the players do not see, with another
// such creature on a square next to it: a teleport to a free square lands, one to the other square fails.
// The master, Ana, Caio and the table screen read each.
type teleportWorld struct {
	*world
	streams []*streamWatcher // master, Ana, Caio
}

// teleportRead is what every reader got of one cast.
type teleportRead struct {
	answer, again *playv1.CastSpellResponse
	later         *playv1.CastSpellResponse // a cast onto the same square again, with the bonus action back
	laterErr      string
	logs          [3]*playv1.ListCombatLogResponse  // master, Ana, Caio
	fights        [2]*playv1.GetEncounterResponse   // Ana, Caio
	options       [2]*playv1.GetTurnOptionsResponse // Ana, Caio
	screen        *playv1.GetTableScreenResponse
	events        [3][]string
}

func newTeleportWorld(t *testing.T) *teleportWorld {
	t.Helper()
	w := newWorld(t)
	ctx := t.Context()
	now := must(w.master.characters.GetCharacter(ctx, rq(&charactersv1.GetCharacterRequest{CampaignId: w.campaign, CharacterId: w.pens.GetId()}))).GetCharacter()
	sheet := w.fullSheet("class:wizard", "race:gnome", 3)
	sheet.GetFull().KnownSpellKeys, sheet.GetFull().PreparedSpellKeys = []string{teleportSpell}, []string{teleportSpell}
	must(w.master.characters.UpdateCharacter(ctx, rq(&charactersv1.UpdateCharacterRequest{
		CampaignId: w.campaign, CharacterId: now.GetId(), Revision: now.GetRevision(), Name: now.GetName(), Sheet: sheet,
	})))
	w.toTurnOf(w.pens.GetId())
	e := w.encounter.GetId()
	rider, mount, other := w.combatant(w.pens), w.combatant(w.hiddenNPC), w.combatant(w.seenNPC)
	must(w.master.combat.SetCombatantHidden(ctx, rq(&playv1.SetCombatantHiddenRequest{CampaignId: w.campaign, EncounterId: e, CombatantId: other.GetId(), IdempotencyKey: newKey(), Hidden: true})))
	w.placeForced(w.master, e, placement{rider.GetId(), 9, 8}, placement{mount.GetId(), 9, 8}, placement{other.GetId(), 9, 7})
	must(w.master.combat.SetCombatantMount(ctx, rq(&playv1.SetCombatantMountRequest{CampaignId: w.campaign, EncounterId: e, CombatantId: mount.GetId(), IdempotencyKey: newKey(), Kind: "controlled"})))
	if _, err := w.pool.Exec(ctx, `UPDATE combatants SET mounted_on_id = $1 WHERE id = $2`, mount.GetId(), rider.GetId()); err != nil {
		t.Fatalf("put the rider on the mount: %v", err)
	}
	w.chooseScreen(t, must(w.master.screen.GetTableScreen(ctx, rq(&playv1.GetTableScreenRequest{CampaignId: w.campaign}))).GetChoiceRevision(), false, playv1.TableScreenKind_TABLE_SCREEN_KIND_COMBAT)
	tw := &teleportWorld{world: w}
	for _, p := range []*person{w.master, w.ana, w.caio} {
		tw.streams = append(tw.streams, w.watchStream(p))
	}
	return tw
}

// bonusBack gives the caster back the bonus action, so that a later cast is judged by the square.
func (w *world) bonusBack(t *testing.T, casterID string) {
	t.Helper()
	if _, err := w.pool.Exec(t.Context(), `UPDATE combatants SET bonus_action_used = false, bonus_spell_cast = false, spell_cast = false WHERE id = $1`, casterID); err != nil {
		t.Fatalf("give the bonus action back: %v", err)
	}
}

// later casts onto the same square again, with a new key.
func (tw *teleportWorld) later(t *testing.T, req *playv1.CastSpellRequest) (*playv1.CastSpellResponse, string) {
	t.Helper()
	tw.bonusBack(t, req.GetCasterId())
	next := proto.CloneOf(req)
	next.IdempotencyKey = newKey()
	res, err := tw.ana.combat.CastSpell(t.Context(), rq(next))
	if err != nil {
		return nil, err.Error()
	}
	return res.Msg, ""
}

// undoLast has the master take the last action back.
func (tw *teleportWorld) undoLast(t *testing.T) {
	t.Helper()
	e := tw.encounter.GetId()
	log := must(tw.master.combat.ListCombatLog(t.Context(), rq(&playv1.ListCombatLogRequest{CampaignId: tw.campaign, EncounterId: e})))
	must(tw.master.combat.UndoLastAction(t.Context(), rq(&playv1.UndoLastActionRequest{
		CampaignId: tw.campaign, EncounterId: e, IdempotencyKey: newKey(), ExpectedEventId: log.GetUndoableEventId(),
	})))
}

// cast casts the teleport to the square as Ana, casts it again, reads everything and takes both casts back.
func (tw *teleportWorld) cast(t *testing.T, col, row int32) teleportRead {
	t.Helper()
	ctx := t.Context()
	e := tw.encounter.GetId()
	req := &playv1.CastSpellRequest{
		CampaignId: tw.campaign, EncounterId: e, CasterId: tw.combatant(tw.pens).GetId(), SpellKey: teleportSpell,
		Slot: &playv1.SpellSlot{Level: 2}, Destination: &playv1.SpellOrigin{Col: col, Row: row}, IdempotencyKey: newKey(),
	}
	tw.settle(tw.streams...)
	var from [3]int
	for i, sw := range tw.streams {
		from[i] = sw.count()
	}
	var out teleportRead
	out.answer = must(tw.ana.combat.CastSpell(ctx, rq(req)))
	tw.settle(tw.streams...)
	for i, sw := range tw.streams {
		for _, ev := range sw.since(from[i]) {
			if c := eventCase(ev); c != "heartbeat" {
				out.events[i] = append(out.events[i], c)
			}
		}
	}
	out.again = must(tw.ana.combat.CastSpell(ctx, rq(req)))
	out.later, out.laterErr = tw.later(t, req)
	for i, p := range []*person{tw.master, tw.ana, tw.caio} {
		out.logs[i] = must(p.combat.ListCombatLog(ctx, rq(&playv1.ListCombatLogRequest{CampaignId: tw.campaign, EncounterId: e})))
	}
	own := []*charactersv1.Character{tw.pens, tw.toren}
	for i, p := range []*person{tw.ana, tw.caio} {
		out.fights[i] = must(p.combat.GetEncounter(ctx, rq(&playv1.GetEncounterRequest{CampaignId: tw.campaign})))
		out.options[i] = must(p.combat.GetTurnOptions(ctx, rq(&playv1.GetTurnOptionsRequest{CampaignId: tw.campaign, EncounterId: e, CombatantId: tw.combatant(own[i]).GetId()})))
	}
	out.screen = must(tw.master.screen.GetTableScreen(ctx, rq(&playv1.GetTableScreenRequest{CampaignId: tw.campaign})))
	if out.later != nil {
		tw.undoLast(t)
	}
	tw.undoLast(t)
	return out
}

// perWrite are the fields that number or date a write, not what it says: two casts in one world differ in them.
var perWrite = []protoreflect.Name{"cast_id", "revision", "seq", "last_seq", "undoable_event_id", "updated_at", "at"}

// unnumbered is m without the fields of perWrite and without the ids of the log's entries.
func unnumbered[M proto.Message](m M) M {
	out := proto.CloneOf(m)
	clearPerWrite(out.ProtoReflect())
	return out
}

func clearPerWrite(msg protoreflect.Message) {
	msg.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		if slices.Contains(perWrite, fd.Name()) || (fd.Name() == "id" && msg.Descriptor().Name() == "CombatLogEntry") {
			msg.Clear(fd)
		} else if fd.Kind() == protoreflect.MessageKind && !fd.IsMap() {
			clearIn(fd, v)
		}
		return true
	})
}

func clearIn(fd protoreflect.FieldDescriptor, v protoreflect.Value) {
	if !fd.IsList() {
		clearPerWrite(v.Message())
		return
	}
	for i := range v.List().Len() {
		clearPerWrite(v.List().Get(i).Message())
	}
}

func sameMessage[M proto.Message](t *testing.T, what string, a, b M) {
	t.Helper()
	if x, y := unnumbered(a), unnumbered(b); !proto.Equal(x, y) {
		t.Errorf("%s differs between the two casts:\n%s\n%s", what, jsonOf(x), jsonOf(y))
	}
}

// A teleport reads the same for the rider of a mount the players do not see and for a caster on foot, when it lands and when it
// fails, for every reader but the master.
func TestRN10_ATeleportReadsTheSameWithAndWithoutAHiddenMount(t *testing.T) {
	t.Parallel()
	tw := newTeleportWorld(t)
	rodeOn, rodeAt := tw.cast(t, 10, 8), tw.cast(t, 9, 7)
	if _, err := tw.pool.Exec(t.Context(), `UPDATE combatants SET mounted_on_id = NULL WHERE id = $1`, tw.combatant(tw.pens).GetId()); err != nil {
		t.Fatalf("take the rider off the mount: %v", err)
	}
	walkedOn, walkedAt := tw.cast(t, 10, 8), tw.cast(t, 9, 7)

	if rodeOn.answer.GetCast().GetFailed() || !rodeAt.answer.GetCast().GetFailed() {
		t.Fatalf("Ana's answers = %v and %v, want one that lands and one that fails", rodeOn.answer.GetCast(), rodeAt.answer.GetCast())
	}
	sameTeleport(t, "a landing", rodeOn, walkedOn)
	sameTeleport(t, "a failure", rodeAt, walkedAt)
	tw.checkCause(t, rodeAt)
}

func sameTeleport(t *testing.T, what string, a, b teleportRead) {
	t.Helper()
	sameMessage(t, what+": the answer", a.answer, b.answer)
	sameMessage(t, what+": the retried answer", a.again, b.again)
	sameMessage(t, what+": the retry", a.answer.GetCast(), a.again.GetCast())
	sameMessage(t, what+": Ana's log", a.logs[1], b.logs[1])
	sameMessage(t, what+": Caio's log", a.logs[2], b.logs[2])
	sameMessage(t, what+": the table screen", a.screen, b.screen)
	if a.laterErr != b.laterErr {
		t.Errorf("%s: a later cast is refused differently: %q / %q", what, a.laterErr, b.laterErr)
	}
	sameMessage(t, what+": a later cast", a.later, b.later)
	for i, name := range []string{"Ana", "Caio"} {
		sameMessage(t, what+": "+name+"'s combat", a.fights[i], b.fights[i])
		sameMessage(t, what+": "+name+"'s turn options", a.options[i], b.options[i])
		if !slices.Equal(a.events[i+1], b.events[i+1]) {
			t.Errorf("%s: %s hears %v for one cast and %v for the other", what, name, a.events[i+1], b.events[i+1])
		}
	}
}

// checkCause is the positive control: the master reads the cause and no other reader does.
func (tw *teleportWorld) checkCause(t *testing.T, got teleportRead) {
	t.Helper()
	const why = "Havia uma criatura no espaço escolhido."
	if master := jsonOf(got.logs[0]); !strings.Contains(master, why) {
		t.Errorf("the master's log does not read %q", why)
	}
	if !strings.Contains(jsonOf(got.screen), "a magia falhou") {
		t.Errorf("the table screen does not say that the spell failed: %s", jsonOf(got.screen))
	}
	others := jsonOf(got.answer) + jsonOf(got.again) + jsonOf(got.later) + got.laterErr + jsonOf(got.logs[1]) + jsonOf(got.logs[2]) + jsonOf(got.screen)
	if strings.Contains(others, why) || strings.Contains(others, "failedWhy") {
		t.Errorf("a reader that is not the master reads the cause %q", why)
	}
}
