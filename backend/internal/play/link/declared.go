package link

import "context"

// declaredKey carries the spell of a cast already declared in the context of a read of the turn options.
type declaredKey struct{}

// Declaring marks a read of the caster's sheet as the one of a cast already declared (a readied spell, a cast held for a
// reaction or for a die, a casting under way outside a combat): its spell is then listed as prepared, so a later change of the prepared list does not stop
// it. Nothing else of the option changes. Unmarked when declared is false.
func Declaring(ctx context.Context, spellKey string, declared bool) context.Context {
	if !declared {
		return ctx
	}
	return context.WithValue(ctx, declaredKey{}, spellKey)
}

// DeclaredSpell is the spell Declaring marked, "" for none.
func DeclaredSpell(ctx context.Context) string {
	key, _ := ctx.Value(declaredKey{}).(string)
	return key
}
