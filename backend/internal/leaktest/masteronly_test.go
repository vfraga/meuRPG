package leaktest

import (
	"google.golang.org/protobuf/reflect/protoreflect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The fields a player always reads empty (layer 3 of inspect). Each entry names the
// message and the field, and why: the comment in the .proto file says the same. A field
// is listed here when no value of it is ever a player's; a field that is the player's in
// some cases (their own character's) carries an `unless`. TestMasterOnlyFieldsExist fails
// when a name here is not in the descriptors, so a rename cannot hide a field.

// own is true when the message is the caller's own: `mine` says it in map tokens and in
// combatants.
func own(w *world, p *person, m protoreflect.Message) bool {
	fd := m.Descriptor().Fields().ByName("mine")
	return (fd != nil && m.Get(fd).Bool()) || ownsCreature(w, p, m)
}

// ownVitals is true for the vitals of the caller's own character.
func ownVitals(w *world, p *person, m protoreflect.Message) bool {
	fd := m.Descriptor().Fields().ByName("character_id")
	return fd != nil && m.Get(fd).String() == w.ownCharacter(p).GetId() && (p == w.ana || p == w.caio || p == w.pending)
}

// ownsCreature is true for a creature combatant whose owner is the caller's character: its player plays it, so the
// numbers of its turn are theirs.
func ownsCreature(w *world, p *person, m protoreflect.Message) bool {
	kind, owner := m.Descriptor().Fields().ByName("kind"), m.Descriptor().Fields().ByName("owner_character_id")
	if kind == nil || owner == nil || m.Get(kind).Enum() != 3 { // COMBATANT_KIND_CREATURE
		return false
	}
	return m.Get(owner).String() == w.ownCharacter(p).GetId() && (p == w.ana || p == w.caio || p == w.pending)
}

// actorIsOwnCreature is true for a log entry whose actor is a creature combatant the caller's character owns.
func actorIsOwnCreature(w *world, p *person, m protoreflect.Message) bool {
	fd := m.Descriptor().Fields().ByName("actor_id")
	if fd == nil || w.encounter == nil {
		return false
	}
	for _, c := range w.encounter.GetCombatants() {
		if c.GetId() == m.Get(fd).String() {
			return ownsCreature(w, p, c.ProtoReflect())
		}
	}
	return false
}

// playsTheBreaker is true for the player of the combatant that broke the rules of the fixture's line, who need not be the
// line's actor.
func playsTheBreaker(w *world, p *person, _ protoreflect.Message) bool { return p == w.breaker }

// notAPlayerCharacter is true for a combatant that is an NPC or a creature.
func playerCharacter(_ *world, _ *person, m protoreflect.Message) bool {
	fd := m.Descriptor().Fields().ByName("kind")
	return fd != nil && m.Get(fd).Enum() == 1 // COMBATANT_KIND_PLAYER
}

// targetsPlayer is true for a damage on a player's character, as the master's copy of the
// combat says who that is.
func targetsPlayer(w *world, m protoreflect.Message) bool {
	fd := m.Descriptor().Fields().ByName("target_id")
	if fd == nil || w.encounter == nil {
		return false
	}
	for _, c := range w.encounter.GetCombatants() {
		if c.GetId() == m.Get(fd).String() {
			return c.GetKind() == playv1.CombatantKind_COMBATANT_KIND_PLAYER
		}
	}
	return false
}

// riderNumbers is true for a rider's line that carries the roll of the save: the master's, and the target's player's.
func riderNumbers(_ *world, _ *person, m protoreflect.Message) bool {
	fd := m.Descriptor().Fields().ByName("numbers")
	return fd != nil && m.Get(fd).Bool()
}

// featureWindow is true for the window of a reaction feature: its trigger names the creature that triggered it and the feature,
// and the reactor's player reads it (a hidden creature's window is never sent to a player at all).
func featureWindow(_ *world, _ *person, m protoreflect.Message) bool {
	fd := m.Descriptor().Fields().ByName("kind")
	return fd != nil && m.Get(fd).Enum() == protoreflect.EnumNumber(playv1.ReactionKind_REACTION_KIND_FEATURE)
}

func ownOrAnyPlayerCharacter(w *world, p *person, m protoreflect.Message) bool {
	return own(w, p, m) || playerCharacter(w, p, m)
}

// ownFeyWords is ownTarget for the one reason the owner of a character may read: Fey Ancestry's words.
func ownFeyWords(id, reason protoreflect.Name) func(*world, *person, protoreflect.Message) bool {
	own := ownTarget(id)
	return func(w *world, p *person, m protoreflect.Message) bool {
		fd := m.Descriptor().Fields().ByName(reason)
		return own(w, p, m) && fd != nil && m.Get(fd).String() == feyWords
	}
}

// ownTarget is true for a spell's line or answer about the caller's own character, named by the id field.
func ownTarget(id protoreflect.Name) func(*world, *person, protoreflect.Message) bool {
	return func(w *world, p *person, m protoreflect.Message) bool {
		fd := m.Descriptor().Fields().ByName(id)
		if fd == nil || w.encounter == nil {
			return false
		}
		for _, c := range w.encounter.GetCombatants() {
			if c.GetId() == m.Get(fd).String() {
				return c.GetCharacterId() != "" && c.GetCharacterId() == w.ownCharacter(p).GetId()
			}
		}
		return false
	}
}

var masterOnly = []masterOnlyField{
	// --- maps
	{"meurpg.maps.v1.Map", "base_light", "the light of an unlit square is the master's setting", nil},
	{"meurpg.maps.v1.Map", "generated_dungeon", "only the master reads a dungeon's rooms", nil},
	{"meurpg.maps.v1.MapImage", "name", "the gallery is the master's preparation", nil},
	{"meurpg.maps.v1.MapPoint", "hooks", "the master's private text on a scene (RN-20)", nil},
	{"meurpg.maps.v1.MapPoint", "clues", "a clue not revealed is the master's; revealed ones are in the notes", nil},
	{"meurpg.maps.v1.MapPoint", "light", "a player never receives a light point", nil},
	{"meurpg.maps.v1.MapPoint", "trap_revealed_to", "who knows a trap is the master's card", nil},
	{"meurpg.maps.v1.MapPoint", "treasure_converted", "XP bookkeeping", nil},
	{"meurpg.maps.v1.TrapSpec", "preset_key", "RN-10: a player gets a trap's area and state only", nil},
	{"meurpg.maps.v1.TrapSpec", "notice_dc", "RN-10", nil},
	{"meurpg.maps.v1.TrapSpec", "find_dc", "RN-10", nil},
	{"meurpg.maps.v1.TrapSpec", "trigger", "RN-10", nil},
	{"meurpg.maps.v1.TrapSpec", "effect", "RN-10", nil},
	{"meurpg.maps.v1.SceneAction", "dc", "the fixture never turns \"Mostrar a CD\" on (RN-20)", nil},
	{"meurpg.maps.v1.MapToken", "hidden", "a hidden token is not sent to a player at all", nil},
	{"meurpg.maps.v1.MapToken", "carried_light", "only the master and the character's own player", own},

	// --- characters: reserved characters and claim links (MR-049)
	{"meurpg.characters.v1.CharacterSummary", "reserved", "only the master's list holds a reserved character", nil},
	{"meurpg.characters.v1.CharacterSummary", "claim_state", "the state of a claim link is the master's", nil},
	{"meurpg.characters.v1.CharacterSummary", "claim_expires_at", "when a claim link ends is the master's", nil},
	{"meurpg.characters.v1.CharacterSummary", "claimed_by_display_name", "who took a character through a link is the master's", nil},

	// --- rules: the table's content
	{"meurpg.rules.v1.ListTableEntriesResponse", "left_out", "the entries the rules refuse are left out of the content, and only the master reads which, how many (the campaign page's notice counts them from here) and why", nil},

	// --- play: the open scene and the stage
	{"meurpg.play.v1.OpenSceneInfo", "hooks", "the master's private text (RN-20)", nil},
	{"meurpg.play.v1.OpenSceneInfo", "clues", "the clues are in the player's notes, not on the scene", nil},
	{"meurpg.play.v1.StageNpc", "character_id", "a player gets an NPC's name and portrait only (RN-20)", nil},
	{"meurpg.play.v1.GroupCheckMemberView", "auto_fail", "who will fail with no die is the master's while unanswered", nil},
	{"meurpg.play.v1.GroupCheckMemberView", "auto_fail_reason_pt", "why, the master's (RN-10)", nil},
	{"meurpg.play.v1.SceneActionView", "dc", "the fixture never turns \"Mostrar a CD\" on (RN-20)", nil},

	// --- the dead (RN-10, Revivify): the reasons a creature cannot be revived are the master's
	{"meurpg.characters.v1.Character", "revivify_blocked", "the master's switch \"Revivificar não funciona nesta morte\"", nil},
	{"meurpg.play.v1.CombatDeath", "fits_revivify", "whether the minute has run out is the master's", nil},
	{"meurpg.play.v1.CombatDeath", "revivify_blocked", "the master's switch", nil},
	{"meurpg.play.v1.PreviewRevivifyResponse", "unavailable", "why a creature is not a target is the master's alone", nil},

	// --- play: the combat (RN-20)
	{"meurpg.play.v1.Encounter", "map_point_id", "the battle point the master started from", nil},
	{"meurpg.play.v1.Encounter", "pending_hidden_reveals", "the questions an area spell left the master: they name the hidden creatures it hit", nil},
	{"meurpg.play.v1.Encounter", "sunlight_on", "whether the combat is in sunlight is the master's: a player reads only the roll's result (RN-20, RN-29)", nil},
	{"meurpg.play.v1.Encounter", "sunlight_scope", "where the sunlight reaches is the master's (RN-20, RN-29)", nil},
	{"meurpg.play.v1.Encounter", "sunlight_squares", "the squares the master painted as sunlit are his alone, on a fogged map too (RN-20, RN-29)", nil},
	{"meurpg.play.v1.Combatant", "in_sunlight", "who stands in sunlight is the master's (RN-20, RN-29)", nil},
	{"meurpg.play.v1.Combatant", "sunlight_trait", "which creature has Sunlight Sensitivity or Weakness is the master's (RN-20, RN-29)", nil},
	{"meurpg.play.v1.CastSpellResponse", "hidden_hits", "the hidden creatures an area hit are the master's", nil},
	{"meurpg.play.v1.CastSpellResponse", "pending_reveal_id", "a question exists only when the spell hit a hidden creature", nil},
	{"meurpg.play.v1.AreaTarget", "hidden", "who is hidden is the master's", nil},
	{"meurpg.play.v1.CombatLogSpellTarget", "hidden", "who was hidden when the spell hit is the master's", nil},
	{"meurpg.play.v1.Combatant", "hidden", "a hidden combatant is not sent to a player", nil},
	{"meurpg.play.v1.Combatant", "tie_unresolved", "the master's bookkeeping", nil},
	{"meurpg.play.v1.Combatant", "armor_class", "a player never learns an armor class", nil},
	{"meurpg.play.v1.Combatant", "armor_class_min", "the floor under an armor class (Barkskin) is the master's and the bearer's player's (RN-20)", own},
	{"meurpg.play.v1.CharacterVitals", "armor_class_min", "the floor under a character's armor class is the master's and the character's player's", ownVitals},
	{"meurpg.play.v1.Combatant", "death_save_mode", "how a character's death save rolls is its player's and the master's, at any table rule (RN-10)", own},
	{"meurpg.play.v1.Combatant", "death_save_sources", "as death_save_mode", own},
	{"meurpg.play.v1.Combatant", "xp_value", "what an NPC gives is the master's", nil},
	{"meurpg.play.v1.Combatant", "portrait_url", "a player sees a portrait only on the stage", nil},
	{"meurpg.play.v1.Combatant", "bestiary_creature_key", "which creature an NPC is", nil},
	{"meurpg.play.v1.Combatant", "challenge_rating", "which creature an NPC is", nil},
	{"meurpg.play.v1.Combatant", "legendary", "a creature's legendary actions, resistance and options are the master's (RN-20, RN-29)", nil},
	{"meurpg.play.v1.Combatant", "parry_ask", "whether the master answers a creature's Parry or the server decides it is the master's (RN-10, RN-31)", nil},
	{"meurpg.play.v1.Combatant", "cutting_words", "a bard's Cutting Words settings are the master's and the bard's own player's (RN-31)", own},
	{"meurpg.play.v1.Combatant", "limited_actions", "what a creature spent of its Recharge and N/day actions is the master's and the player's who controls it (RN-20, RN-29)", ownsCreature},
	{"meurpg.play.v1.CombatLogEntry", "recharge", "the d6 the server rolls for a creature's Recharge action is the master's and the player's who controls the creature (RN-20, RN-29)", actorIsOwnCreature},
	{"meurpg.play.v1.CombatLogEntry", "rules_passed", "the rules the master went past are the master's and the player's of the combatant that broke them (#1257)", playsTheBreaker},
	{"meurpg.play.v1.CombatLogEffect", "resisted", "a save the master made a success reads as a save that passed to a player (RN-20, RN-29)", nil},
	{"meurpg.play.v1.CombatLogEffect", "resisted_left", "the uses of a creature's trait left are the master's (RN-20, RN-29)", nil},
	{"meurpg.play.v1.SpellTargetResult", "no_effect_reason_master", "why a spell did nothing to a target (a creature's type, an immunity) is the master's: a player reads only that nothing happened (RN-10, RN-20), but for Fey Ancestry on their own character", ownFeyWords("combatant_id", "no_effect_reason_master")},
	{"meurpg.play.v1.CombatLogSpellTarget", "no_effect_reason", "as SpellTargetResult.no_effect_reason_master", ownFeyWords("target_id", "no_effect_reason")},
	{"meurpg.play.v1.SpellTargetResult", "effect_text_pt", "the line of what a spell did, with the target's own numbers, is the master's, the caster's player's and the target's player's (RN-20); a caster's player reads it in the answer of their own cast, which no sweep calls", ownTarget("combatant_id")},
	{"meurpg.play.v1.OutsideCastTarget", "effect_text_pt", "the line of what a spell did to a target, with its own numbers, is the master's, the caster's player's and the target's player's (RN-20)", ownVitals},
	{"meurpg.play.v1.SpellEffectResult", "reason", "why a spell that reads hit points did not reach a target is the master's (RN-10, RN-20)", nil},
	{"meurpg.play.v1.SaveResult", "resisted", "only the master makes a save a success, and reads that he did", nil},
	{"meurpg.play.v1.SaveResult", "resisted_left", "the uses of a creature's trait left are the master's", nil},
	{"meurpg.play.v1.ReactionWindow", "parry", "a creature's Parry is offered to the master, who answers for it (RN-20, RN-31)", nil},
	{"meurpg.play.v1.ReactionWindow", "legendary_resistance", "the offer to turn a creature's failed save into a success is the master's (RN-20, RN-29)", nil},
	{"meurpg.play.v1.EffectSaveResult", "resisted", "only the master makes a save a success, and reads that he did", nil},
	{"meurpg.play.v1.EffectSaveResult", "resisted_left", "the uses of a creature's trait left are the master's", nil},
	{"meurpg.play.v1.ConcentrationSaveResult", "resisted", "only the master makes a save a success, and reads that he did", nil},
	{"meurpg.play.v1.ConcentrationSaveResult", "resisted_left", "the uses of a creature's trait left are the master's", nil},
	{"meurpg.play.v1.CombatLogHitRider", "resisted", "a rider's save the master made a success reads as a save that passed to a player (RN-20, RN-29)", nil},
	{"meurpg.play.v1.CombatLogHitRider", "resisted_left", "the uses of a creature's trait left are the master's (RN-20, RN-29)", nil},
	{"meurpg.play.v1.CombatLogHitRider", "treated_as", "what the save d20 counted as goes with the roll: only the master and the target's player (the line carries numbers)", riderNumbers},
	{"meurpg.play.v1.CombatLogHitRider", "treated_as_source", "the feature that raised the save d20 goes with the roll: only the master and the target's player", riderNumbers},
	{"meurpg.play.v1.CombatLogHitRider", "treated_as_source_name", "the name of that feature goes with its key: only the master and the target's player; a retired entry has none (RN-23)", riderNumbers},
	{"meurpg.play.v1.ChannelDivinityTurn", "treated_as", "an undead's save counts by its own sheet, which holds no table feature; the line is the master's and the cleric's player's", nil},
	{"meurpg.play.v1.ChannelDivinityTurn", "treated_as_source", "same as treated_as", nil},
	{"meurpg.play.v1.ChannelDivinityTurn", "treated_as_source_name", "same as treated_as", nil},
	{"meurpg.play.v1.Combatant", "character_id", "an NPC's character id is the master's", func(w *world, p *person, m protoreflect.Message) bool { return playerCharacter(w, p, m) }},
	{"meurpg.play.v1.Combatant", "hit_points_current", "an NPC's numbers", func(w *world, p *person, m protoreflect.Message) bool { return ownOrAnyPlayerCharacter(w, p, m) }},
	{"meurpg.play.v1.Combatant", "hit_points_max", "an NPC's numbers", func(w *world, p *person, m protoreflect.Message) bool { return ownOrAnyPlayerCharacter(w, p, m) }},
	{"meurpg.play.v1.Combatant", "hit_points_temporary", "an NPC's numbers", func(w *world, p *person, m protoreflect.Message) bool { return ownOrAnyPlayerCharacter(w, p, m) }},
	{"meurpg.play.v1.Combatant", "initiative_bonus", "only the master and the combatant's player", own},
	{"meurpg.play.v1.Combatant", "first_turn", "only the master and the combatant's player", own},
	{"meurpg.play.v1.Combatant", "initiative_face", "only the master and the combatant's player", own},
	{"meurpg.play.v1.Combatant", "initiative_treated_as", "what the initiative d20 counted as goes with the face: only the master and the combatant's player", own},
	{"meurpg.play.v1.Combatant", "initiative_treated_as_source", "the feature that raised the initiative d20 goes with the face: only the master and the combatant's player", own},
	{"meurpg.play.v1.Combatant", "initiative_treated_as_source_name", "the name of that feature goes with its key: only the master and the combatant's player; a retired entry has none (RN-23)", own},
	{"meurpg.play.v1.Combatant", "death_successes", "the table keeps the death saves to the owner and the master (RN-24)", own},
	{"meurpg.play.v1.PendingDamage", "steps", "an NPC's resistances are the master's; a player's character's go to its owner", func(w *world, _ *person, m protoreflect.Message) bool { return targetsPlayer(w, m) }},
	{"meurpg.play.v1.PendingDamage", "amount_after_steps", "the damage after an NPC's resistances is the master's", func(w *world, _ *person, m protoreflect.Message) bool { return targetsPlayer(w, m) }},
	{"meurpg.play.v1.PendingDamage", "instant_death", "from which amount the damage kills outright is the master's, the target's own player included", nil},
	{"meurpg.play.v1.TrapDamage", "instant_death", "from which amount the damage kills outright is the master's", nil},
	{"meurpg.play.v1.ReactionWindow", "trigger", "the numbers of what happened (total, armor class, damage) are the master's (RN-20); a FEATURE window names the creature and the feature to the reactor's player, and holds no number of an attack", featureWindow},
	{"meurpg.play.v1.ReactionWindow", "answer_now", "the order the master answers in is his", nil},
	{"meurpg.play.v1.Combatant", "death_failures", "the table keeps the death saves to the owner and the master (RN-24)", own},
	{"meurpg.play.v1.Combatant", "reaction_kind", "which reaction a combatant spent is the master's and its player's; a joint-turn partner reads reaction_used only, and an NPC's never reaches a player", own},
	{"meurpg.play.v1.Combatant", "reaction_round", "the round a combatant spent its reaction in is the master's and its player's", own},

	// --- play: the contests and the special actions (RN-10, RN-20)
	{"meurpg.play.v1.ContestView", "escape_dc", "the fixed escape DC of a grapple that came from an attack is the master's", nil},
	{"meurpg.play.v1.GrappleView", "escape_dc", "the fixed escape DC of a grapple that came from an attack is the master's", nil},
	{"meurpg.play.v1.HideAttemptView", "observers", "who could see a hider, and what the app compares, is the master's", nil},
	{"meurpg.play.v1.HideObserver", "combatant_id", "who noticed a hider is the master's", nil},
	{"meurpg.play.v1.HideObserver", "passive_perception", "a creature's passive Perception is the master's", nil},
	{"meurpg.play.v1.HideObserver", "known", "whether the app knows a creature's Perception is the master's", nil},
	{"meurpg.play.v1.HideObserver", "noticed", "who noticed a hider is the master's", nil},
	{"meurpg.play.v1.GroupCheckView", "dc", "the DC of a group check is never a player's, even when the master shows passed and failed", nil},
	{"meurpg.play.v1.GroupCheckView", "passed_count", "how many passed is the master's", nil},
	{"meurpg.play.v1.GroupCheckView", "asked_count", "how many characters the master asked is the master's", nil},
	{"meurpg.play.v1.GroupCheckView", "needed", "how many are needed is the master's", nil},
}
