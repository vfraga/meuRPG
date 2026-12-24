package play

// The session events of package characters that change a locked sheet: a player's completion of its
// choices (CompleteCharacterChoices) and a changed list of prepared spells (SetPreparedSpells). They
// are listed here with the other kinds of session_events so
// TestSessionEventKindsMatchTheTable sees the whole table. Nothing in the combat log
// reads them.
const eventCharacterChoicesCompleted, eventCharacterSpellsPrepared = "character_choices_completed", "character_spells_prepared"
