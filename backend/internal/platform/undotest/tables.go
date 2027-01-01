// Package undotest is the comparison behind the tests of the master's undo: a picture of the tables
// a fight writes and of what its members read, taken before an action and after its undo.
// Only tests import it.
package undotest

// Read are the tables a picture holds: what an action of a fight, or a character's state in play,
// can write.
var Read = []string{
	"encounters", "combatants", "combatant_states", "pending_damages", "reaction_windows", "reaction_holds",
	"opportunity_offers", "hidden_reveals", "spell_casts", "spell_zones", "npc_spell_use", "readied_actions",
	"combat_hiding", "combat_hide_attempts", "combat_helps", "combat_contests", "combat_holds", "combat_reasons",
	"combat_surprised", "roll_holds", "hit_riders", "inspiration_holds", "trap_damages", "battle_encounters",
	"favor_passes", "favor_refund_prompts", "revivify_requests", "roll_mode_requests", "npc_check_asks",
	"group_checks", "group_check_members", "removed_rows", "game_sessions", "game_session_scene_players",
	"game_session_image_viewers", "stage_npcs",

	"characters", "character_vitals", "character_creatures", "character_effects", "character_wild_shapes",
	"character_inspiration", "character_favor", "character_ammunition", "character_item_charges",
	"character_infusions",

	"maps", "map_layers", "map_points", "map_tokens", "map_creature_tokens", "map_vision_memory",
	"map_point_reveals", "map_treasure_finders", "scene_actions", "scene_clues", "scene_clue_reveals",
	"scene_discoveries", "scene_player_discoveries",
}

const (
	aboutContent  = "Content of the campaign, which no action of a fight writes."
	aboutBuilding = "A sheet being built, leveled up or reviewed, outside a fight."
	aboutClaim    = "The claim of a character by an account, which no action of a fight writes."
	aboutGallery  = "An image of a gallery, which no action of a fight writes."
	aboutJob      = "A generation job, which no action of a fight writes."
	aboutMessage  = "A message of the table, which no action of a fight writes."
	aboutPuzzle   = "A puzzle, which no action of a fight writes."
)

// LeftOut are the written tables a picture does not hold, each with the reason.
var LeftOut = map[string]string{
	"session_events":              "The history keeps the action and its undo, by design.",
	"character_infusion_requests": "The answer of an infusion made or moved, kept for a retry of the same call: IDs and a hash, which no member reads.",
	"character_master_notes":      "The master's private notes about a character, which no action of a fight writes.",

	"session_messages":        aboutMessage,
	"session_message_readers": aboutMessage,
	"puzzles":                 aboutPuzzle,
	"puzzle_runs":             aboutPuzzle,
	"puzzle_moves":            aboutPuzzle,
	"puzzle_hint_tries":       aboutPuzzle,

	"campaign_content":         aboutContent,
	"campaign_content_imports": aboutContent,
	"campaign_content_off":     aboutContent,
	"campaign_content_state":   aboutContent,

	"character_ability_rolls":  aboutBuilding,
	"character_level_up_rolls": aboutBuilding,
	"character_level_ups":      aboutBuilding,
	"character_reviews":        aboutBuilding,

	"claim_links":    aboutClaim,
	"claim_sign_ins": aboutClaim,

	"campaign_left_image_viewers": aboutGallery,
	"campaign_left_images":        aboutGallery,
	"gallery_images":              aboutGallery,
	"map_point_images":            aboutGallery,

	"generated_dungeons": aboutJob,
	"image_requests":     aboutJob,
}
