package reaction

import "fmt"

// Closed is a window that closed by itself, as its sentence needs it.
type Closed struct {
	Kind    Kind
	Reason  Reason
	SpentOn Kind
	// Label is the reactor's, and Down says it is defeated or unconscious.
	Label            string
	HasReactor, Down bool
}

// masterClosedText is the sentence a window that closed by itself leaves for the master. The window of
// Legendary Resistance is his alone, with no reactor to name.
func masterClosedText(n Closed, name string) string {
	if n.Kind == LegendaryResistance {
		return "A Resistência Lendária fechou: o gatilho não vale mais."
	}
	switch n.Reason {
	case ReasonReactionSpent:
		return fmt.Sprintf("%s de %s fechou: a reação já foi usada.", name, n.Label)
	case ReasonReactorIncapacitated:
		return fmt.Sprintf("%s de %s fechou: não pode reagir.", name, n.Label)
	}
	switch n.Kind {
	case CounterspellKind:
		return fmt.Sprintf("A Contramágica de %s fechou: a magia já foi anulada.", n.Label)
	case Concentration:
		return fmt.Sprintf("O teste de concentração de %s fechou: a concentração já acabou.", n.Label)
	}
	return fmt.Sprintf("%s de %s fechou: o gatilho não vale mais.", name, n.Label)
}

// ClosedText is the sentence a window that closed by itself leaves: the reactor reads
// only the reason about itself (never that another reactor acted), the master the
// reason in the fight's words (PM-04c, 11).
func ClosedText(n Closed, forMaster bool) string {
	name := Names[n.Kind]
	if forMaster {
		return masterClosedText(n, name)
	}
	switch n.Reason {
	case ReasonReactionSpent:
		if used, ok := Names[n.SpentOn]; ok && n.SpentOn != "" {
			return fmt.Sprintf("%s fechou. Você já usou a sua reação (%s). Ela volta no começo do seu próximo turno.", name, used)
		}
		return fmt.Sprintf("%s fechou. Você já usou a sua reação. Ela volta no começo do seu próximo turno.", name)
	case ReasonReactorIncapacitated:
		if n.HasReactor && n.Down {
			return fmt.Sprintf("%s fechou. Você está inconsciente e não pode reagir.", name)
		}
		return fmt.Sprintf("%s fechou. Você não pode reagir agora.", name)
	}
	return name + " fechou."
}
