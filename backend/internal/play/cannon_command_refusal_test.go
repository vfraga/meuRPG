package play

import (
	"testing"

	"connectrpc.com/connect"

	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Why an order is refused: the same reason in the call, in the turn and move options and in command_block.

const (
	ownerFarCol  = 1
	cannonAt60   = 13 // twelve squares from the owner at column 1
	cannonPast60 = 14
)

// farFromOwner puts the owner at column 1 and the cannon past the distance.
func farFromOwner(t *testing.T, c *ordered) {
	t.Helper()
	c.put(t, cannonOwner, ownerFarCol, cannonStartLine)
	c.put(t, "Canhão", cannonPast60, cannonStartLine) // forced: it spends nothing, player or not
}

type refusalCase struct {
	setup  func(t *testing.T, c *ordered)
	reason playv1.EncounterBlockedReason
	code   rulesv1.DisabledReasonCode
	// spent says the owner's bonus action is already spent by the setup.
	spent bool
	prone []string
}

func refusalCases() map[string]refusalCase {
	return map[string]refusalCase{
		"the bonus action is spent": {setup: func(t *testing.T, c *ordered) {
			t.Helper()
			c.useOwnersBonus(t)
		}, reason: blockedBonus, code: codeBonus, spent: true},
		"the owner cannot act": {setup: func(t *testing.T, c *ordered) {
			t.Helper()
			c.setConditions(t, c.e, cannonOwner, cmdIncapacitated)
		}, reason: blockedOwner, code: codeOwner},
		"the owner is down": {setup: func(t *testing.T, c *ordered) {
			t.Helper()
			c.correct(t, c.gaia, hpIs(0))
		}, reason: blockedOwner, code: codeOwner},
		"the creature cannot act": {
			setup: func(t *testing.T, c *ordered) {
				t.Helper()
				c.setConditions(t, c.e, "Canhão", cmdIncapacitated)
			},
			reason: blockedCannot, code: codeCannot, prone: []string{cmdIncapacitated, cmdProne},
		},
		"too far": {setup: farFromOwner, reason: blockedRange, code: codeRange},
		"the reasons in order: the creature first": {
			setup: func(t *testing.T, c *ordered) {
				t.Helper()
				farFromOwner(t, c)
				c.useOwnersBonus(t)
				c.correct(t, c.gaia, hpIs(0))
				c.setConditions(t, c.e, "Canhão", cmdIncapacitated)
			},
			reason: blockedCannot, code: codeCannot, spent: true, prone: []string{cmdIncapacitated, cmdProne},
		},
		"the reasons in order: the owner before the bonus and the distance": {
			setup: func(t *testing.T, c *ordered) {
				t.Helper()
				farFromOwner(t, c)
				c.useOwnersBonus(t)
				c.correct(t, c.gaia, hpIs(0))
			},
			reason: blockedOwner, code: codeOwner, spent: true,
		},
		"the reasons in order: the bonus before the distance": {
			setup: func(t *testing.T, c *ordered) {
				t.Helper()
				farFromOwner(t, c)
				c.useOwnersBonus(t)
			},
			reason: blockedBonus, code: codeBonus, spent: true,
		},
	}
}

func TestCannonCommandRefusals(t *testing.T) {
	t.Parallel()
	for name, tc := range refusalCases() {
		t.Run(name, func(t *testing.T) {
			t.Helper()
			t.Parallel()
			c := newOrdered(t, false)
			key := c.shotKey(t)
			tc.setup(t, c)
			col := c.cannonOf(t, c.master).GetCol()

			c.wantBlockEverywhere(t, tc.code)
			wantBlockedBy(t, "walk", c.walk(t, c.ana, col, cannonStartLine+2), tc.reason)
			wantBlockedBy(t, "GetMoveOptions", c.moveOptionsErr(t, c.ana), tc.reason)
			_, err := c.shoot(t, c.ana, key)
			wantBlockedBy(t, "RollAttack", err, tc.reason)
			_, err = c.useText(t, c.ana)
			wantBlockedBy(t, "UseCreatureAction", err, tc.reason)
			prone := tc.prone
			if prone == nil {
				prone = []string{cmdProne}
			}
			c.setConditions(t, c.e, "Canhão", prone...)
			wantBlockedBy(t, "StandUp", c.standCannon(t, c.ana), tc.reason)

			got := c.stored(t)
			if got.OwnerBonus != tc.spent || got.Commanded || got.Acted || got.MovedDft != 0 {
				t.Errorf("after the refusals: stored = %+v, want nothing spent (bonus %v)", got, tc.spent)
			}
		})
	}
}

// wantBlockEverywhere is command_block and the options of the owner and the master.
func (c *ordered) wantBlockEverywhere(t *testing.T, code rulesv1.DisabledReasonCode) {
	t.Helper()
	for who, u := range map[string]*user{"master": c.master, "owner": c.ana} {
		if got := c.cannonOf(t, u).GetCommandBlock(); got != code {
			t.Errorf("%s: command_block = %v, want %v", who, got, code)
		}
		if shot, text := c.optionCodes(t, u); shot != code || text != code {
			t.Errorf("%s: codes of the options = %v, %v; want %v", who, shot, text, code)
		}
	}
}

// Off the owner's turn, and after the owner's part ended in a joint turn, there is no order.
func TestCannonCommandNotOnTheOwnersTurn(t *testing.T) {
	t.Parallel()
	c := newOrdered(t, false)
	c.turnOf(t, "Sálvia")
	wantBlockedBy(t, "walk off the turn", c.walk(t, c.ana, 11, 5), blockedNotTurn)
	wantBlockedBy(t, "GetMoveOptions off the turn", c.moveOptionsErr(t, c.ana), blockedNotTurn)
	_, err := c.useText(t, c.ana)
	wantBlockedBy(t, "UseCreatureAction off the turn", err, blockedNotTurn)
	if shot, _ := c.optionCodes(t, c.ana); shot != codeNotTurn {
		t.Errorf("code off the turn = %v, want %v", shot, codeNotTurn)
	}
	c.wantCommand(t, "off the turn", false, false)
}

func TestCannonCommandAfterTheOwnersPartOfAJointTurn(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	f.summonBefore(t)
	p := f.cannonPlan(true)
	p.setup, p.players = true, map[string]int32{cannonOwner: 15, "Toren": 15, "Sálvia": 10}
	e := f.start(t, p)
	f.orderTie(t, e, cannonOwner, "Toren")
	e = f.begin(t, e)
	f.mustEndPart(t, f.ana, e, cannonOwner)
	wantBlockedBy(t, "feet after the part ended", f.feet(t, f.ana, 5), blockedNotTurn)
	_, err := f.useText(t, f.ana)
	wantBlockedBy(t, "UseCreatureAction after the part ended", err, blockedNotTurn)
	f.wantCommand(t, "after the part ended", false, false)
}

// No distance is measured when the entry states none, without a map, or with a side that has no square.
func TestCannonCommandWithNoDistanceToMeasure(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		theatre bool
		setup   func(t *testing.T, c *ordered)
	}{
		"the entry states none": {setup: func(t *testing.T, c *ordered) {
			t.Helper()
			farFromOwner(t, c)
			c.execSQL(t, `UPDATE combatants SET command_range_ft = NULL WHERE id = $1`, c.cannonOf(t, c.master).GetId())
		}},
		"without a map": {theatre: true, setup: func(*testing.T, *ordered) {}},
		"the owner has no square": {setup: func(t *testing.T, c *ordered) {
			t.Helper()
			farFromOwner(t, c)
			c.execSQL(t, `UPDATE combatants SET grid_col = NULL, grid_row = NULL WHERE id = $1`, c.id(t, cannonOwner))
		}},
		"the creature has no square": {setup: func(t *testing.T, c *ordered) {
			t.Helper()
			farFromOwner(t, c)
			c.execSQL(t, `UPDATE combatants SET grid_col = NULL, grid_row = NULL WHERE id = $1`, c.cannonOf(t, c.master).GetId())
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Helper()
			t.Parallel()
			c := newOrdered(t, tc.theatre)
			tc.setup(t, c)
			if got := c.cannonOf(t, c.ana).GetCommandBlock(); got != codeNone {
				t.Errorf("command_block = %v, want none", got)
			}
			if _, err := c.useText(t, c.ana); err != nil {
				t.Fatalf("UseCreatureAction: %v", err)
			}
			c.wantCommand(t, "after", true, true)
		})
	}
}

func TestCannonCommandAtExactlyTheDistance(t *testing.T) {
	t.Parallel()
	c := newOrdered(t, false)
	c.put(t, cannonOwner, ownerFarCol, cannonStartLine)
	c.putCannon(t, cannonAt60, cannonStartLine)
	if got := c.cannonOf(t, c.ana).GetCommandBlock(); got != codeNone {
		t.Errorf("command_block at 60 ft = %v, want none", got)
	}
	if err := c.walk(t, c.ana, cannonAt60, cannonStartLine+1); err != nil {
		t.Fatalf("walk at 60 ft: %v", err)
	}
	c.wantCommand(t, "after", true, true)
}

// Once commanded, what happens to the owner or to the distance changes nothing.
func TestCannonCommandedKeepsItsOrder(t *testing.T) {
	t.Parallel()
	for name, then := range map[string]func(t *testing.T, c *ordered){
		"the owner falls": func(t *testing.T, c *ordered) {
			t.Helper()
			c.correct(t, c.gaia, hpIs(0))
		},
		"the distance grows": func(t *testing.T, c *ordered) {
			t.Helper()
			c.put(t, cannonOwner, ownerFarCol, cannonStartLine)
		},
		"the owner cannot act": func(t *testing.T, c *ordered) {
			t.Helper()
			c.setConditions(t, c.e, cannonOwner, cmdIncapacitated)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Helper()
			t.Parallel()
			c := newOrdered(t, false)
			c.putCannon(t, cannonPast60, cannonStartLine)
			c.put(t, cannonOwner, cannonAt60, cannonStartLine+2)
			if err := c.walk(t, c.ana, cannonPast60, cannonStartLine+1); err != nil {
				t.Fatalf("first walk: %v", err)
			}
			then(t, c)
			if err := c.walk(t, c.ana, cannonPast60, cannonStartLine+2); err != nil {
				t.Errorf("walk again: %v", err)
			}
			if _, err := c.useText(t, c.ana); err != nil {
				t.Errorf("act: %v", err)
			}
			c.wantCommand(t, "after", true, true)
			if got := c.cannonOf(t, c.ana).GetCommandBlock(); got != codeNone {
				t.Errorf("command_block = %v, want none", got)
			}
		})
	}
}

// Another player and the table screen read the same whether the creature is within the distance or past it.
func TestCannonCommandDistanceIsNotToldToTheOthers(t *testing.T) {
	t.Parallel()
	c := newOrdered(t, false)
	c.put(t, cannonOwner, ownerFarCol, cannonStartLine)
	c.putCannon(t, cannonAt60, cannonStartLine)
	read := func() (other *playv1.Encounter, screen *playv1.TableScreenStage) {
		res, err := c.master.screen.GetTableScreen(t.Context(), connect.NewRequest(&playv1.GetTableScreenRequest{CampaignId: c.campaignID}))
		if err != nil {
			t.Fatalf("GetTableScreen: %v", err)
		}
		return c.get(t, c.caio), res.Msg.GetStage()
	}
	inOther, inScreen := read()
	id := c.cannonOf(t, c.master).GetId()
	c.execSQL(t, `UPDATE combatants SET command_range_ft = 5 WHERE id = $1`, id)
	if got := c.cannonOf(t, c.ana).GetCommandBlock(); got != codeRange {
		t.Fatalf("the owner reads command_block %v, want %v", got, codeRange)
	}
	outOther, outScreen := read()
	if !proto.Equal(inOther, outOther) {
		t.Errorf("another player reads a difference:\n%v\n%v", inOther, outOther)
	}
	if !proto.Equal(inScreen, outScreen) {
		t.Errorf("the table screen differs:\n%v\n%v", inScreen, outScreen)
	}
	other := c.cannonOf(t, c.caio)
	if other.GetCommanded() || other.GetCommandBlock() != codeNone || other.GetCommandRangeFt() != 0 {
		t.Errorf("another player reads %v", other)
	}
	_, err := c.options(t, c.caio, c.e, "Canhão")
	wantCode(t, "GetTurnOptions by another player", err, connect.CodePermissionDenied)
}
