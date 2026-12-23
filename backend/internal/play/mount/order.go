package mount

// Seat is what the turn order reads of a combatant: its id, the mount it rides (empty for none) and whether, as a mount, its
// rider controls it.
type Seat struct {
	ID, MountedOn string
	Controlled    bool
}

// AfterRiders puts every controlled mount that carries a rider right after its rider, in the order in is: a mount follows its
// rider wherever the totals would put it.
func AfterRiders[T any](in []T, seat func(T) Seat) []T {
	behind := map[string]T{}     // rider ID to its controlled mount
	follows := map[string]bool{} // the mounts that are not placed on their own
	for _, rider := range in {
		on := seat(rider).MountedOn
		if on == "" {
			continue
		}
		for _, m := range in {
			if s := seat(m); s.ID == on && s.Controlled {
				behind[seat(rider).ID], follows[s.ID] = m, true
			}
		}
	}
	if len(behind) == 0 {
		return in
	}
	out := make([]T, 0, len(in))
	for _, c := range in {
		id := seat(c).ID
		if follows[id] {
			continue
		}
		out = append(out, c)
		if m, ok := behind[id]; ok {
			out = append(out, m)
		}
	}
	return out
}
