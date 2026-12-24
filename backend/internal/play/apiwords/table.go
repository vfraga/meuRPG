package apiwords

import (
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/tablerules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/puzzle"
)

// TableCriticalRule is the table's critical rule as the API says it, for the
// screen's hint ("role os dados duas vezes" or "o máximo mais uma rolagem").
func TableCriticalRule(r tablerules.Rules) playv1.CriticalDamageRule {
	return CriticalRule(true, r.CriticalMaxPlusRoll)
}

// PuzzleSymbols are a puzzle's symbols as the API says them.
func PuzzleSymbols(in []puzzle.Symbol) []*playv1.PuzzleSymbol {
	out := make([]*playv1.PuzzleSymbol, len(in))
	for i, s := range in {
		out[i] = &playv1.PuzzleSymbol{Key: s.Key, NamePt: s.NamePT}
	}
	return out
}
