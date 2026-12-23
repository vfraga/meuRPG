package plan

func scores(str, dex, con, intelligence, wis, cha int32) Scores {
	return Scores{Str: str, Dex: dex, Con: con, Int: intelligence, Wis: wis, Cha: cha}
}

// party is the six SRD characters, one class each: three that fight with
// weapons and three that cast. The spells stop at the second circle, so every
// level from 3 to 5 takes them.
func party() []Character {
	return []Character{
		{
			Name: "Brasa", RaceKey: "race:human", ClassKey: "class:fighter", SubclassKey: "subclass:champion",
			ArmorKey: "equipment:chain-mail", Shield: true, Scores: scores(16, 13, 15, 10, 12, 8),
			Skills: []string{"skill:athletics", "skill:perception"}, Weapons: []string{"equipment:longsword", "equipment:longbow"},
		},
		{
			Name: "Pensa", RaceKey: "race:gnome", SubraceKey: "subrace:rock-gnome", ClassKey: "class:wizard", SubclassKey: "subclass:evocation",
			Scores: scores(8, 14, 14, 16, 12, 10),
			Skills: []string{"skill:arcana", "skill:history"}, Weapons: []string{"equipment:dagger"},
			Cantrips: []string{"spell:fire-bolt", "spell:ray-of-frost", "spell:light"},
			Spells:   []string{"spell:magic-missile", "spell:burning-hands", "spell:shield", "spell:scorching-ray"},
		},
		{
			Name: "Vela", RaceKey: "race:dwarf", SubraceKey: "subrace:hill-dwarf", ClassKey: "class:cleric", SubclassKey: "subclass:life",
			ArmorKey: "equipment:chain-mail", Shield: true, Scores: scores(14, 10, 14, 8, 16, 12),
			Skills: []string{"skill:medicine", "skill:religion"}, Weapons: []string{"equipment:warhammer"},
			Cantrips: []string{"spell:sacred-flame", "spell:guidance", "spell:light"},
			Spells:   []string{"spell:bless", "spell:cure-wounds", "spell:healing-word", "spell:guiding-bolt"},
		},
		{
			Name: "Sombra", RaceKey: "race:halfling", SubraceKey: "subrace:lightfoot-halfling", ClassKey: "class:rogue", SubclassKey: "subclass:thief",
			ArmorKey: "equipment:leather-armor", Scores: scores(8, 16, 14, 12, 12, 13),
			Skills: []string{"skill:stealth", "skill:sleight-of-hand", "skill:perception", "skill:deception"}, Weapons: []string{"equipment:shortsword", "equipment:shortbow"},
		},
		{
			Name: "Chama", RaceKey: "race:tiefling", ClassKey: "class:sorcerer", SubclassKey: "subclass:draconic",
			Scores: scores(8, 14, 14, 12, 10, 16),
			Skills: []string{"skill:arcana", "skill:persuasion"}, Weapons: []string{"equipment:dagger"},
			Cantrips: []string{"spell:fire-bolt", "spell:ray-of-frost", "spell:light", "spell:prestidigitation"},
			Spells:   []string{"spell:magic-missile", "spell:burning-hands", "spell:shield", "spell:scorching-ray"},
		},
		{
			Name: "Rocha", RaceKey: "race:half-orc", ClassKey: "class:barbarian", SubclassKey: "subclass:berserker",
			Scores: scores(16, 14, 15, 8, 12, 10),
			Skills: []string{"skill:athletics", "skill:survival"}, Weapons: []string{"equipment:greataxe", "equipment:handaxe"},
		},
	}
}
