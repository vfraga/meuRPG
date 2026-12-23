package advantage

import (
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// ShownSourcesHiding writes the sources of a saving throw or an ability check; the ones hide says read "Outra fonte" (RN-10). The
// master hides none of them (nil).
func ShownSourcesHiding(sources []combat.Source, names func(string) string, hide func(combat.Source) bool) []*playv1.AdvantageSource {
	ctx := TextContext{Self: true, Names: names}
	var out []*playv1.AdvantageSource
	for _, src := range sources {
		out = append(out, SourceProto(src, ctx, hide))
	}
	return out
}

// SourceProto writes one source; one the viewer may not know the origin of reads
// "Outra fonte" with the effect and no key.
func SourceProto(src combat.Source, ctx TextContext, hide func(combat.Source) bool) *playv1.AdvantageSource {
	if hide != nil && hide(src) {
		text := "Outra fonte: vantagem"
		if src.Effect == combat.ModeDisadvantage {
			text = "Outra fonte: desvantagem"
		}
		return &playv1.AdvantageSource{Kind: playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_OTHER_SOURCE, Effect: ModeToProto[src.Effect], TextPt: text}
	}
	return &playv1.AdvantageSource{Kind: sourceKindToProto[src.Kind], Effect: ModeToProto[src.Effect], TextPt: ctx.Sentence(src)}
}

// HideWhatItIs hides, besides what hide hides, each source that is not among plain: the sources the
// same roll has when it does not say what it is against. A reader who may not read what a save is
// against reads those as "Outra fonte" (RN-10).
func HideWhatItIs(hide func(combat.Source) bool, plain []combat.Source) func(combat.Source) bool {
	return func(src combat.Source) bool {
		return !slices.Contains(plain, src) || (hide != nil && hide(src))
	}
}
