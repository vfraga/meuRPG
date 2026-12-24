package leaktest

import (
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1/playv1connect"
)

// An asked check under an effect the master hides (RN-10, RN-20): the effect counts, and the character's player reads a
// total and one line "Outra fonte"; never its name or its key, in any field. Another player and the table screen read
// nothing of it. The master's reads name it: the positive control.

// askedOfToren closes the open check, asks another, has Toren's player roll a typed 10 (and the typed extra dice) and
// closes it. It returns the player's answer and the member it shows.
func (w *world) askedOfToren(skill string, extra []int32) (reply, *playv1.GroupCheckMemberView) {
	w.t.Helper()
	ctx, m := w.t.Context(), w.master
	if open := must(m.contests.GetGroupCheck(ctx, rq(&playv1.GetGroupCheckRequest{CampaignId: w.campaign}))).GetGroupCheck(); open.GetOpen() {
		must(m.contests.CloseGroupCheck(ctx, rq(&playv1.CloseGroupCheckRequest{CampaignId: w.campaign, IdempotencyKey: newKey(), GroupCheckId: open.GetId()})))
	}
	asked := must(m.contests.RequestGroupCheck(ctx, rq(&playv1.RequestGroupCheckRequest{CampaignId: w.campaign, IdempotencyKey: newKey(), SkillKey: skill, Dc: groupCheckDC}))).GetGroupCheck()
	own := w.caio.call(playv1connect.ContestServiceRollGroupCheckProcedure, &playv1.RollGroupCheckRequest{
		CampaignId: w.campaign, IdempotencyKey: newKey(), GroupCheckId: asked.GetId(),
		Roll:          &playv1.CheckRollInput{Roll: &playv1.CheckRollInput_D20Faces{D20Faces: &playv1.D20Faces{Faces: []int32{10}}}},
		ExtraDieFaces: extra,
	})
	if !own.ok() {
		w.t.Fatalf("Caio's roll of %s = %d %s", skill, own.status, own.body)
	}
	// reply.msg is a dynamic message: the answer is read again as the generated type.
	res := &playv1.RollGroupCheckResponse{}
	raw, err := proto.Marshal(own.msg)
	if err == nil {
		err = proto.Unmarshal(raw, res)
	}
	if err != nil {
		w.t.Fatalf("read Caio's answer to %s: %v", skill, err)
	}
	for _, mb := range res.GetGroupCheck().GetMembers() {
		if mb.GetCharacterId() == w.toren.GetId() {
			return own, mb
		}
	}
	w.t.Fatalf("Caio's answer has no member for Toren")
	return own, nil
}

// wantOnlyTotalAndLine fails unless the two rolls differ by nothing but the total (added more) and the one line.
func wantOnlyTotalAndLine(t *testing.T, plain, hidden *playv1.GroupCheckMemberView, line string, added int32) {
	t.Helper()
	got, ok := proto.Clone(hidden).(*playv1.GroupCheckMemberView)
	if !ok || got.GetRoll() == nil {
		t.Fatalf("the member has no roll: %v", hidden)
	}
	notes := got.GetRoll().GetNotes()
	got.Roll.Notes = slices.DeleteFunc(notes, func(n *playv1.RollNote) bool { return n.GetKind() == "effect_bonus" && n.GetLabelPt() == line })
	if len(got.Roll.GetNotes()) != len(plain.GetRoll().GetNotes()) {
		t.Errorf("the notes = %v, want the plain ones and %q", hidden.GetRoll().GetNotes(), line)
	}
	got.Roll.Total -= added
	if !proto.Equal(got, plain) {
		t.Errorf("Toren's player reads more than the total and %q:\nwithout the effect: %v\nwith it:            %v", line, plain, hidden)
	}
}

// wantEffectNamedToTheMasterAlone reads the check, the combat and its log as everyone, with the answer Caio got: the
// master reads the effect's name, and nobody else reads its name or its key.
func (w *world) wantEffectNamedToTheMasterAlone(t *testing.T, own reply, name, key *canary) {
	t.Helper()
	got := newAnswers()
	got.keep(w.caio, own)
	w.hints.Settle(t)
	prefixes := []string{"/meurpg.play.v1.ContestService/", "/meurpg.play.v1.CombatService/GetEncounter", "/meurpg.play.v1.CombatService/ListCombatLog"}
	for _, r := range reads {
		if slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(r.procedure, p) }) {
			w.runRead(t, r, got)
		}
	}
	if !got.holds(w.master, name) {
		t.Errorf("the master reads no %v in any read: the control is missing", name)
	}
	for _, other := range []*person{w.caio, w.ana, w.pending, w.stranger} {
		for _, k := range []*canary{name, key} {
			if got.holds(other, k) {
				t.Errorf("%s reads %v", other.name, k)
			}
		}
	}
}

func TestAHiddenEffectOnAnAskedCheckIsNamedToTheMasterAlone(t *testing.T) {
	for _, c := range []struct {
		name, key, word, skill, line string
		extra                        []int32
		added                        int32
	}{
		{"a die", "spell:guidance", "Orientação", "skill:perception", "Outra fonte +1d4: 3", []int32{3}, 3},
		{"a flat bonus", "spell:pass-without-trace", "Passos sem Pegadas", "skill:stealth", "Outra fonte +10", nil, 10},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			_, plain := w.askedOfToren(c.skill, nil)
			anchor := w.combatant(w.pens).GetId()
			must(w.master.lasting.AddLastingEffect(t.Context(), rq(&playv1.AddLastingEffectRequest{
				CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey(), CatalogKey: c.key,
				TargetIds:     []string{w.combatant(w.toren).GetId()}, // no caster: what a caster concentrates on is public
				Duration:      &playv1.EffectDurationChoice{Kind: playv1.EffectDurationKind_EFFECT_DURATION_KIND_ROUNDS, Rounds: 10, AnchorCombatantId: anchor},
				PlayerVisible: new(false),
			})))
			name := w.secrets.add(&canary{needle: c.word, kind: "hidden-effect-name"})
			key := w.secrets.add(&canary{needle: c.key, kind: "hidden-effect-key"})
			w.hints.Settle(t)
			own, hidden := w.askedOfToren(c.skill, c.extra)
			wantOnlyTotalAndLine(t, plain, hidden, c.line, c.added)

			w.wantEffectNamedToTheMasterAlone(t, own, name, key)
			w.readScreen(t, "after Toren's check under the hidden effect", w.tvReader(), nil)
		})
	}
}
